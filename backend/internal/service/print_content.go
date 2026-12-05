package service

import (
	"fmt"
	"strings"

	"github.com/brocados-lanches/api/internal/domain"
)

// BuildPrintContent monta o texto enviado à extensão de impressão. Diferente da
// mensagem do WhatsApp, o conteúdo é texto puro, sem markdown nem emoji, para
// sair legível em impressora térmica. Os valores vêm do snapshot congelado.
func BuildPrintContent(order domain.Order) string {
	var text strings.Builder

	text.WriteString("BROCADOS LANCHES\n")
	fmt.Fprintf(&text, "Pedido #%d\n", order.Number)
	if createdAt := formatOrderDateTime(order.CreatedAt); createdAt != "" {
		fmt.Fprintf(&text, "%s\n", createdAt)
	}
	text.WriteString("\n")

	fmt.Fprintf(&text, "Cliente: %s\n", order.Customer.Name)
	fmt.Fprintf(&text, "Telefone: %s\n", formatPhoneForMessage(order.Customer.Phone))
	if order.Fulfillment == domain.FulfillmentDelivery {
		text.WriteString("Entrega\n")
		if order.Address != nil {
			fmt.Fprintf(&text, "%s, %s\n", order.Address.Street, order.Address.Number)
			if order.Address.Complement != "" {
				fmt.Fprintf(&text, "Complemento: %s\n", order.Address.Complement)
			}
			fmt.Fprintf(&text, "%s, %s/%s\n", order.Address.District, order.Address.City, order.Address.State)
			if zip := formatZipCode(order.Address.ZipCode); zip != "" {
				fmt.Fprintf(&text, "CEP %s\n", zip)
			}
		}
		if order.Zone != nil {
			fmt.Fprintf(&text, "Zona: %s\n", order.Zone.Name)
		}
	} else {
		text.WriteString("Retirada na loja\n")
	}

	text.WriteString("\nITENS\n")
	for _, item := range order.Items {
		fmt.Fprintf(&text, "%dx %s", item.Quantity, item.Name)
		if len(item.Options) > 0 {
			options := make([]string, 0, len(item.Options))
			for _, option := range item.Options {
				options = append(options, option.Name)
			}
			fmt.Fprintf(&text, " (%s)", strings.Join(options, ", "))
		}
		text.WriteString("\n")
		if item.Note != "" {
			fmt.Fprintf(&text, "  Obs: %s\n", item.Note)
		}
		fmt.Fprintf(&text, "  R$ %s\n", formatCents(item.LineTotalCents))
	}
	if order.Note != "" {
		fmt.Fprintf(&text, "\nObservação: %s\n", order.Note)
	}

	text.WriteString("\nRESUMO\n")
	fmt.Fprintf(&text, "Subtotal: R$ %s\n", formatCents(order.SubtotalCents))
	fmt.Fprintf(&text, "Taxa de entrega: R$ %s\n", formatCents(order.DeliveryFeeCents))
	if order.CardFeeCents > 0 {
		fmt.Fprintf(&text, "Taxa de cartão (%s): R$ %s\n", formatPercent(order.CardFeePercent), formatCents(order.CardFeeCents))
	}
	fmt.Fprintf(&text, "Total: R$ %s\n", formatCents(order.TotalCents))
	fmt.Fprintf(&text, "Pagamento: %s\n", paymentLabel(order.Payment))
	text.WriteString("\nPedido gerado pelo site.\n")

	return text.String()
}
