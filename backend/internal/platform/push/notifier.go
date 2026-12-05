package push

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"

	webpush "github.com/SherClockHolmes/webpush-go"
	"github.com/brocados-lanches/api/internal/domain"
)

const defaultTimeout = 5 * time.Second

// SubscriptionStore resolve destinatários e remove inscrições inválidas.
type SubscriptionStore interface {
	ListAdminSubscriptions(ctx context.Context) ([]domain.PushSubscription, error)
	ListPublicSubscriptionsByOrder(ctx context.Context, order domain.Order) ([]domain.PushSubscription, error)
	RemoveEndpoint(ctx context.Context, endpoint string)
	MarkSuccess(ctx context.Context, endpoint string)
	MarkError(ctx context.Context, endpoint string)
}

// Config reúne as credenciais VAPID.
type Config struct {
	PublicKey  string
	PrivateKey string
	Subject    string
}

// Enabled indica se o envio está configurado.
func (c Config) Enabled() bool {
	return strings.TrimSpace(c.PublicKey) != "" && strings.TrimSpace(c.PrivateKey) != ""
}

// Notifier envia Web Push de forma assíncrona e best-effort.
type Notifier struct {
	store   SubscriptionStore
	client  *http.Client
	logger  *slog.Logger
	config  Config
	timeout time.Duration
}

// NewNotifier cria o notificador. Sem store ou sem configuração VAPID, devolve
// nil para desabilitar o recurso sem afetar o restante da aplicação.
func NewNotifier(store SubscriptionStore, cfg Config, logger *slog.Logger) *Notifier {
	if store == nil || !cfg.Enabled() {
		return nil
	}
	if logger == nil {
		logger = slog.Default()
	}
	return &Notifier{
		store:   store,
		client:  &http.Client{Timeout: 0},
		logger:  logger,
		config:  cfg,
		timeout: defaultTimeout,
	}
}

// Notify agenda o envio. O contexto da requisição é desacoplado para não
// cancelar o envio após a resposta HTTP.
func (n *Notifier) Notify(ctx context.Context, event domain.WebhookEvent) {
	if n == nil {
		return
	}
	base := context.WithoutCancel(ctx)
	go n.deliver(base, event)
}

func (n *Notifier) deliver(base context.Context, event domain.WebhookEvent) {
	ctx, cancel := context.WithTimeout(base, n.timeout)
	defer cancel()

	adminMessage, adminErr := buildAdminMessage(event)
	publicMessage, publicErr := buildPublicMessage(event)

	adminSubs, err := n.store.ListAdminSubscriptions(ctx)
	if err != nil {
		n.logger.Warn("push skipped: admin subscriptions unavailable")
		adminSubs = nil
	}

	var publicSubs []domain.PushSubscription
	// Cliente recebe apenas mudanças de status dos seus pedidos.
	if event.Type == domain.WebhookEventOrderUpdated && strings.TrimSpace(event.Order.AccessTokenHash) != "" {
		publicSubs, err = n.store.ListPublicSubscriptionsByOrder(ctx, event.Order)
		if err != nil {
			n.logger.Warn("push skipped: public subscriptions unavailable")
			publicSubs = nil
		}
	}

	seen := make(map[string]struct{}, len(adminSubs)+len(publicSubs))
	if adminErr == nil {
		payload, err := json.Marshal(adminMessage)
		if err == nil {
			for _, sub := range adminSubs {
				endpoint := strings.TrimSpace(sub.Endpoint)
				if endpoint == "" {
					continue
				}
				if _, ok := seen[endpoint]; ok {
					continue
				}
				seen[endpoint] = struct{}{}
				n.send(ctx, sub, payload)
			}
		}
	}
	if publicErr == nil {
		payload, err := json.Marshal(publicMessage)
		if err == nil {
			for _, sub := range publicSubs {
				endpoint := strings.TrimSpace(sub.Endpoint)
				if endpoint == "" {
					continue
				}
				if _, ok := seen[endpoint]; ok {
					continue
				}
				seen[endpoint] = struct{}{}
				n.send(ctx, sub, payload)
			}
		}
	}
}

func (n *Notifier) send(ctx context.Context, sub domain.PushSubscription, payload []byte) {
	resp, err := webpush.SendNotificationWithContext(ctx, payload, &webpush.Subscription{
		Endpoint: sub.Endpoint,
		Keys: webpush.Keys{
			Auth:   sub.Auth,
			P256dh: sub.P256DH,
		},
	}, &webpush.Options{
		Subscriber:      n.config.Subject,
		VAPIDPublicKey:  n.config.PublicKey,
		VAPIDPrivateKey: n.config.PrivateKey,
		TTL:             60,
		HTTPClient:      n.client,
	})
	if err != nil {
		n.store.MarkError(ctx, sub.Endpoint)
		n.logger.Warn("push delivery failed", "reason", "transport")
		return
	}
	defer func() { _ = resp.Body.Close() }()
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 512))

	switch resp.StatusCode {
	case http.StatusCreated, http.StatusOK, http.StatusAccepted, http.StatusNoContent:
		n.store.MarkSuccess(ctx, sub.Endpoint)
	case http.StatusGone, http.StatusNotFound:
		// Inscrição expirada/removida pelo navegador.
		n.store.RemoveEndpoint(ctx, sub.Endpoint)
		n.logger.Info("push subscription removed", "reason", "expired")
	default:
		n.store.MarkError(ctx, sub.Endpoint)
		n.logger.Warn("push delivery failed", "status", resp.StatusCode)
	}
}

func buildAdminMessage(event domain.WebhookEvent) (domain.PushMessage, error) {
	order := event.Order
	title := "Brocados Lanches"
	url := "/admin/pedidos"
	tag := "admin-order-" + order.ID

	switch event.Type {
	case domain.WebhookEventOrderCreated:
		return domain.PushMessage{
			Title: title,
			Body:  fmtOrderNumber(order.Number) + "Novo pedido recebido.",
			URL:   url,
			Tag:   tag + "-created",
		}, nil
	case domain.WebhookEventOrderUpdated:
		return domain.PushMessage{
			Title: title,
			Body:  fmtOrderNumber(order.Number) + statusLabel(order.Status),
			URL:   url,
			Tag:   tag + "-" + order.Status,
		}, nil
	default:
		return domain.PushMessage{}, errors.New("unsupported event")
	}
}

func buildPublicMessage(event domain.WebhookEvent) (domain.PushMessage, error) {
	order := event.Order
	if event.Type != domain.WebhookEventOrderUpdated || strings.TrimSpace(order.PublicID) == "" {
		return domain.PushMessage{}, errors.New("unsupported event")
	}
	return domain.PushMessage{
		Title: "Brocados Lanches",
		Body:  fmtOrderNumber(order.Number) + statusLabel(order.Status),
		URL:   "/pedido/" + order.PublicID,
		Tag:   "order-" + order.PublicID + "-" + order.Status,
	}, nil
}

func fmtOrderNumber(number int64) string {
	if number <= 0 {
		return ""
	}
	return "Pedido #" + fmtInt(number) + ": "
}

func fmtInt(v int64) string {
	if v == 0 {
		return "0"
	}
	neg := v < 0
	if neg {
		v = -v
	}
	var buf [32]byte
	i := len(buf)
	for v > 0 {
		i--
		buf[i] = byte('0' + v%10)
		v /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}

func statusLabel(status string) string {
	switch status {
	case domain.OrderStatusPending:
		return "Recebido"
	case domain.OrderStatusConfirmed:
		return "Confirmado"
	case domain.OrderStatusPreparing:
		return "Em preparo"
	case domain.OrderStatusReady:
		return "Pronto"
	case domain.OrderStatusOutForDelivery:
		return "Saiu para entrega"
	case domain.OrderStatusPickedUp:
		return "Retirado"
	case domain.OrderStatusDelivered:
		return "Entregue"
	case domain.OrderStatusCancelled:
		return "Cancelado"
	default:
		return "Status atualizado"
	}
}
