package domain

import (
	"strings"
	"time"
	"unicode/utf8"
)

// AdminOrderListQuery descreve os filtros da fila administrativa. A ordenação
// é conferida contra allowlist no service; o repositório nunca recebe um campo
// arbitrário vindo da requisição.
type AdminOrderListQuery struct {
	Page        int
	PageSize    int
	Sort        string
	Order       string
	Status      string
	Fulfillment Fulfillment
	From        *time.Time
	To          *time.Time
	Search      string
}

// AdminOrderListItem é a visão da fila administrativa. O painel é autenticado,
// então a lista expõe os dados necessários para identificar e operar o pedido.
type AdminOrderListItem struct {
	ID               string
	Number           int64
	PublicID         string
	Status           string
	Fulfillment      Fulfillment
	CustomerName     string
	Phone            string
	ItemCount        int
	Items            []AdminOrderListItemLine
	SubtotalCents    int64
	DeliveryFeeCents int64
	CardFeeCents     int64
	TotalCents       int64
	CreatedAt        time.Time
	UpdatedAt        time.Time
}

// AdminOrderListItemLine resume um item do pedido para identificação rápida na
// fila, sem expor observações livres do cliente.
type AdminOrderListItemLine struct {
	Name           string
	Quantity       int
	LineTotalCents int64
}

// NewAdminOrderListItem converte um pedido para a visão da fila administrativa.
func NewAdminOrderListItem(order Order) AdminOrderListItem {
	items := make([]AdminOrderListItemLine, 0, len(order.Items))
	for _, item := range order.Items {
		items = append(items, AdminOrderListItemLine{
			Name:           item.Name,
			Quantity:       item.Quantity,
			LineTotalCents: item.LineTotalCents,
		})
	}
	return AdminOrderListItem{
		ID:               order.ID,
		Number:           order.Number,
		PublicID:         order.PublicID,
		Status:           order.Status,
		Fulfillment:      order.Fulfillment,
		CustomerName:     order.Customer.Name,
		Phone:            order.Customer.Phone,
		ItemCount:        len(order.Items),
		Items:            items,
		SubtotalCents:    order.SubtotalCents,
		DeliveryFeeCents: order.DeliveryFeeCents,
		CardFeeCents:     order.CardFeeCents,
		TotalCents:       order.TotalCents,
		CreatedAt:        order.CreatedAt,
		UpdatedAt:        order.UpdatedAt,
	}
}

// MaskPhone mantém apenas os últimos quatro dígitos, permitindo conferir um
// pedido sem expor o telefone completo na fila.
func MaskPhone(phone string) string {
	visible := 0
	for index := len(phone) - 1; index >= 0; index-- {
		if phone[index] < '0' || phone[index] > '9' {
			continue
		}
		visible++
		if visible == 4 {
			return "****" + phone[index:]
		}
	}
	return strings.Repeat("*", len(phone))
}

// MaskName preserva a inicial de cada parte do nome; o detalhe autorizado é
// o único lugar que mostra o nome completo.
func MaskName(name string) string {
	parts := strings.Fields(name)
	for index, part := range parts {
		letter, _ := utf8.DecodeRuneInString(part)
		parts[index] = string(letter) + "***"
	}
	return strings.Join(parts, " ")
}

// AdminOrderSummaryQuery filtra a totalização do caixa. Reaproveita as mesmas
// regras de filtro da fila, sem paginação nem ordenação.
type AdminOrderSummaryQuery struct {
	Status      string
	Fulfillment Fulfillment
	From        *time.Time
	To          *time.Time
	Search      string
}

// AdminOrderSummary agrega valores dos pedidos filtrados para o caixa.
type AdminOrderSummary struct {
	OrderCount       int64
	SubtotalCents    int64
	DeliveryFeeCents int64
	CardFeeCents     int64
	TotalCents       int64
	ByStatus         []AdminOrderStatusSummary
	ByPaymentMethod  []AdminOrderPaymentSummary
}

// AdminOrderStatusSummary totaliza pedidos por status.
type AdminOrderStatusSummary struct {
	Status     string
	Count      int64
	TotalCents int64
}

// AdminOrderPaymentSummary totaliza pedidos por forma de pagamento.
type AdminOrderPaymentSummary struct {
	Method     string
	Count      int64
	TotalCents int64
}
