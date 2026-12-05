package service

import (
	"fmt"
	"strings"

	"github.com/brocados-lanches/api/internal/domain"
)

const publicOrderBaseURL = "https://brocados-lanches.onrender.com"

// BuildWebhookMessage reaproveita o snapshot congelado do pedido, acrescenta o
// status quando o evento é uma transição e inclui o link público de
// acompanhamento do cliente. Status futuros entram sem lista fixa: o rótulo cai
// para o próprio identificador persistido.
func BuildWebhookMessage(event domain.WebhookEvent) string {
	message := BuildOrderMessage(event.Order)
	if event.Type == domain.WebhookEventOrderUpdated {
		message += fmt.Sprintf("\n✅ Status: %s\n", statusLabel(event.Order.Status))
	}
	if link := publicOrderURL(event.Order.PublicID); link != "" {
		message += fmt.Sprintf("\n🔗 Acompanhar pedido: %s\n", link)
	}
	return message
}

// NewWebhookMessageBuilder devolve o construtor exigido pelo notificador.
func NewWebhookMessageBuilder() func(domain.WebhookEvent) string {
	return BuildWebhookMessage
}

// publicOrderURL monta o link público de acompanhamento. PublicID vazio omite o
// link; o webhook continua válido e nenhuma URL quebrada é enviada ao destino.
func publicOrderURL(publicID string) string {
	id := strings.TrimSpace(publicID)
	if id == "" {
		return ""
	}
	return publicOrderBaseURL + "/pedido/" + id
}

func statusLabel(status string) string {
	labels := map[string]string{
		domain.OrderStatusPending:        "Pendente",
		domain.OrderStatusConfirmed:      "Confirmado",
		domain.OrderStatusPreparing:      "Em preparação",
		domain.OrderStatusReady:          "Pronto",
		domain.OrderStatusOutForDelivery: "Saiu para entrega",
		domain.OrderStatusPickedUp:       "Retirado",
		domain.OrderStatusDelivered:      "Entregue",
		domain.OrderStatusCancelled:      "Cancelado",
	}
	if label, ok := labels[status]; ok {
		return label
	}
	return status
}
