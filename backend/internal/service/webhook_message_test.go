package service

import (
	"strings"
	"testing"

	"github.com/brocados-lanches/api/internal/domain"
)

func TestBuildWebhookMessageUsesFrozenOrderAndStatus(t *testing.T) {
	order := domain.Order{
		ID:            "6b0913ed4c6162f4586e7774",
		PublicID:      "AQAZ922yT5jN8RPCva248g",
		Number:        1042,
		Status:        domain.OrderStatusConfirmed,
		Fulfillment:   domain.FulfillmentDelivery,
		Customer:      domain.OrderCustomer{Name: "Cliente", Phone: "+5511999991234"},
		SubtotalCents: 2000,
		TotalCents:    2000,
	}
	event := domain.WebhookEvent{Type: domain.WebhookEventOrderUpdated, Order: order}

	message := BuildWebhookMessage(event)
	if !strings.Contains(message, "Pedido #1042") {
		t.Fatalf("mensagem sem número: %q", message)
	}
	if !strings.Contains(message, "Status: Confirmado") {
		t.Fatalf("mensagem sem status: %q", message)
	}
	if !strings.Contains(message, "https://brocados-lanches.onrender.com/pedido/AQAZ922yT5jN8RPCva248g") {
		t.Fatalf("mensagem sem link público do pedido: %q", message)
	}
	if strings.Contains(message, "/admin/pedidos/") {
		t.Fatalf("mensagem não deve expor link administrativo: %q", message)
	}
	if strings.Contains(message, domain.WebhookEventOrderUpdated) {
		// Apenas o rótulo amigável deve aparecer; o identificador do evento é do cabeçalho.
		t.Fatalf("identificador do evento vazou na mensagem: %q", message)
	}
}

func TestBuildWebhookMessageAcceptsFutureStatus(t *testing.T) {
	order := domain.Order{PublicID: "pub-1", Number: 1, Status: "novo_status_futuro"}
	message := BuildWebhookMessage(domain.WebhookEvent{
		Type:  domain.WebhookEventOrderUpdated,
		Order: order,
	})
	if !strings.Contains(message, "Status: novo_status_futuro") {
		t.Fatalf("mensagem não cobriu status futuro: %q", message)
	}
}

func TestPublicOrderURL(t *testing.T) {
	tests := []struct {
		name     string
		publicID string
		want     string
	}{
		{name: "id publico valido", publicID: "AQAZ922yT5jN8RPCva248g", want: "https://brocados-lanches.onrender.com/pedido/AQAZ922yT5jN8RPCva248g"},
		{name: "com espacos", publicID: "  AQAZ922yT5jN8RPCva248g  ", want: "https://brocados-lanches.onrender.com/pedido/AQAZ922yT5jN8RPCva248g"},
		{name: "vazio", publicID: "", want: ""},
		{name: "apenas espacos", publicID: "   ", want: ""},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := publicOrderURL(test.publicID); got != test.want {
				t.Fatalf("publicOrderURL = %q, want %q", got, test.want)
			}
		})
	}
}

func TestBuildWebhookMessageOmitsLinkWithoutPublicID(t *testing.T) {
	message := BuildWebhookMessage(domain.WebhookEvent{
		Type:  domain.WebhookEventOrderCreated,
		Order: domain.Order{Number: 1042},
	})
	if strings.Contains(message, "/pedido/") {
		t.Fatalf("link inesperado sem publicId: %q", message)
	}
}

func TestNewWebhookMessageBuilderUsesFixedPublicURL(t *testing.T) {
	builder := NewWebhookMessageBuilder()
	message := builder(domain.WebhookEvent{
		Type:  domain.WebhookEventOrderCreated,
		Order: domain.Order{PublicID: "AQAZ922yT5jN8RPCva248g", Number: 1042},
	})
	if !strings.Contains(message, "https://brocados-lanches.onrender.com/pedido/AQAZ922yT5jN8RPCva248g") {
		t.Fatalf("construtor não usou a URL pública fixa: %q", message)
	}
}
