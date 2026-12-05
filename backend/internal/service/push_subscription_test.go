package service

import (
	"context"
	"testing"
	"time"

	"github.com/brocados-lanches/api/internal/domain"
)

type fakePushRepo struct {
	subs []domain.PushSubscription
}

func (f *fakePushRepo) Upsert(_ context.Context, sub domain.PushSubscription) error {
	f.subs = append(f.subs, sub)
	return nil
}
func (f *fakePushRepo) DeleteByEndpointAndAdmin(context.Context, string, string) error { return nil }
func (f *fakePushRepo) DeleteByEndpointAndAccessTokenHash(context.Context, string, string) error {
	return nil
}
func (f *fakePushRepo) DeleteByEndpoint(context.Context, string) error { return nil }
func (f *fakePushRepo) ListAdmin(context.Context) ([]domain.PushSubscription, error) {
	return f.subs, nil
}
func (f *fakePushRepo) ListByAccessTokenHash(context.Context, string) ([]domain.PushSubscription, error) {
	return f.subs, nil
}
func (f *fakePushRepo) MarkSuccess(context.Context, string, time.Time) error { return nil }
func (f *fakePushRepo) MarkError(context.Context, string, time.Time) error   { return nil }

func TestPushSubscriptionService_SubscribePublicRequiresToken(t *testing.T) {
	svc, err := NewPushSubscriptionService(&fakePushRepo{}, "pub", nil)
	if err != nil {
		t.Fatalf("new service: %v", err)
	}
	err = svc.SubscribePublic(context.Background(), " ", domain.PushSubscriptionInput{
		Endpoint: "https://push.example.test/a",
		Keys:     domain.PushSubscriptionKeys{P256DH: "p", Auth: "a"},
	})
	if err == nil {
		t.Fatalf("expected error")
	}
}

func TestPushSubscriptionService_SubscribeAdminValidates(t *testing.T) {
	repo := &fakePushRepo{}
	svc, err := NewPushSubscriptionService(repo, "pub", nil)
	if err != nil {
		t.Fatalf("new service: %v", err)
	}
	err = svc.SubscribeAdmin(context.Background(), "admin-1", domain.PushSubscriptionInput{
		Endpoint: "https://push.example.test/a",
		Keys:     domain.PushSubscriptionKeys{P256DH: "p", Auth: "a"},
	})
	if err != nil {
		t.Fatalf("subscribe: %v", err)
	}
	if len(repo.subs) != 1 || repo.subs[0].AdminUserID != "admin-1" || repo.subs[0].Kind != domain.PushSubscriptionKindAdmin {
		t.Fatalf("unexpected subs: %+v", repo.subs)
	}
}
