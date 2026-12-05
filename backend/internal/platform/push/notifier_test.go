package push

import (
	"context"
	"testing"

	"github.com/brocados-lanches/api/internal/domain"
)

type fakeStore struct {
	admin  []domain.PushSubscription
	public []domain.PushSubscription
}

func (f *fakeStore) ListAdminSubscriptions(context.Context) ([]domain.PushSubscription, error) {
	return f.admin, nil
}
func (f *fakeStore) ListPublicSubscriptionsByOrder(context.Context, domain.Order) ([]domain.PushSubscription, error) {
	return f.public, nil
}
func (f *fakeStore) RemoveEndpoint(context.Context, string) {}
func (f *fakeStore) MarkSuccess(context.Context, string)    {}
func (f *fakeStore) MarkError(context.Context, string)      {}

func TestBuildAdminMessage(t *testing.T) {
	created, err := buildAdminMessage(domain.WebhookEvent{Type: domain.WebhookEventOrderCreated, Order: domain.Order{ID: "1", Number: 42}})
	if err != nil || created.URL != "/admin/pedidos" || created.Body == "" {
		t.Fatalf("unexpected created message: %+v err=%v", created, err)
	}
	updated, err := buildAdminMessage(domain.WebhookEvent{Type: domain.WebhookEventOrderUpdated, Order: domain.Order{ID: "1", Number: 42, Status: domain.OrderStatusPreparing}})
	if err != nil || updated.Tag != "admin-order-1-preparing" {
		t.Fatalf("unexpected updated message: %+v err=%v", updated, err)
	}
}

func TestBuildPublicMessage(t *testing.T) {
	msg, err := buildPublicMessage(domain.WebhookEvent{Type: domain.WebhookEventOrderUpdated, Order: domain.Order{PublicID: "pub", Number: 7, Status: domain.OrderStatusReady}})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if msg.URL != "/pedido/pub" || msg.Tag != "order-pub-ready" {
		t.Fatalf("unexpected message: %+v", msg)
	}
	if _, err := buildPublicMessage(domain.WebhookEvent{Type: domain.WebhookEventOrderCreated, Order: domain.Order{PublicID: "pub"}}); err == nil {
		t.Fatalf("expected created event to be ignored for public")
	}
}

func TestNewNotifierDisabledWithoutConfig(t *testing.T) {
	n := NewNotifier(&fakeStore{}, Config{}, nil)
	if n != nil {
		t.Fatalf("expected nil notifier when disabled")
	}
}
