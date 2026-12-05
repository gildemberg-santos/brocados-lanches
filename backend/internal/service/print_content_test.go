package service

import (
	"strings"
	"testing"
	"time"

	"github.com/brocados-lanches/api/internal/domain"
)

func printOrderFixture() domain.Order {
	return domain.Order{
		ID:            "6b0913ed4c6162f4586e7774",
		Number:        1042,
		Status:        domain.OrderStatusConfirmed,
		Fulfillment:   domain.FulfillmentDelivery,
		Customer:      domain.OrderCustomer{Name: "Maria Silva", Phone: "+5585992358708"},
		Address:       &domain.OrderAddress{Street: "Rua das Flores", Number: "123", District: "Centro", City: "Aquiraz", State: "CE", ZipCode: "61700000"},
		Zone:          &domain.OrderZone{ID: "zone-1", Name: "Centro", FeeCents: 500},
		Items:         []domain.OrderItem{{Name: "Burguer", Quantity: 2, Options: []domain.OrderItemOption{{Name: "Cheddar"}}, Note: "sem cebola", LineTotalCents: 5400}},
		SubtotalCents: 5400, DeliveryFeeCents: 500, TotalCents: 5900,
		Payment:   domain.OrderPayment{Method: domain.PaymentMethodCash},
		Note:      "Entregar no portão",
		CreatedAt: time.Date(2026, 12, 4, 20, 30, 0, 0, time.UTC),
	}
}

func TestBuildPrintContentUsesFrozenOrder(t *testing.T) {
	content := BuildPrintContent(printOrderFixture())

	for _, expected := range []string{
		"BROCADOS LANCHES",
		"Pedido #1042",
		"Cliente: Maria Silva",
		"Telefone: +55 (85) 99235-8708",
		"Entrega",
		"Rua das Flores, 123",
		"Centro, Aquiraz/CE",
		"Zona: Centro",
		"2x Burguer (Cheddar)",
		"Obs: sem cebola",
		"Observação: Entregar no portão",
		"Subtotal: R$ 54,00",
		"Taxa de entrega: R$ 5,00",
		"Total: R$ 59,00",
		"Pagamento: dinheiro",
	} {
		if !strings.Contains(content, expected) {
			t.Fatalf("conteúdo sem %q:\n%s", expected, content)
		}
	}
	if strings.Contains(content, "*") || strings.Contains(content, "🍔") {
		// Impressora térmica recebe texto puro, sem markdown nem emoji.
		t.Fatalf("conteúdo deveria ser texto puro:\n%s", content)
	}
}

func TestBuildPrintContentPickupOmitsDeliveryData(t *testing.T) {
	order := printOrderFixture()
	order.Fulfillment = domain.FulfillmentPickup
	order.Address = nil
	order.Zone = nil
	order.DeliveryFeeCents = 0
	order.TotalCents = 5400

	content := BuildPrintContent(order)
	if !strings.Contains(content, "Retirada na loja") {
		t.Fatalf("conteúdo sem retirada:\n%s", content)
	}
	if strings.Contains(content, "Rua das Flores") || strings.Contains(content, "Zona:") {
		t.Fatalf("retirada não deve exibir endereço:\n%s", content)
	}
}

func TestBuildPrintContentIncludesCardFee(t *testing.T) {
	order := printOrderFixture()
	order.Payment = domain.OrderPayment{Method: domain.PaymentMethodCard}
	order.CardFeeCents = 177
	order.CardFeePercent = 3
	order.TotalCents = 6077

	content := BuildPrintContent(order)
	if !strings.Contains(content, "Taxa de cartão (3%): R$ 1,77") {
		t.Fatalf("conteúdo sem taxa de cartão:\n%s", content)
	}
	if !strings.Contains(content, "Pagamento: cartão na entrega") {
		t.Fatalf("conteúdo sem forma de pagamento:\n%s", content)
	}
}
