package httpapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/brocados-lanches/api/internal/domain"
)

type fakePushService struct {
	publicKey string
	lastAdmin string
	lastToken string
}

func (f *fakePushService) PublicKey() string { return f.publicKey }
func (f *fakePushService) SubscribeAdmin(_ context.Context, adminUserID string, _ domain.PushSubscriptionInput) error {
	f.lastAdmin = adminUserID
	return nil
}
func (f *fakePushService) UnsubscribeAdmin(context.Context, string, domain.PushSubscriptionInput) error {
	return nil
}
func (f *fakePushService) SubscribePublic(_ context.Context, accessToken string, _ domain.PushSubscriptionInput) error {
	f.lastToken = accessToken
	return nil
}
func (f *fakePushService) UnsubscribePublic(context.Context, string, domain.PushSubscriptionInput) error {
	return nil
}

func TestHandlePushPublicKey(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/api/v1/push/public-key", nil)
	rec := httptest.NewRecorder()
	handlePushPublicKey("pub-key").ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "pub-key") {
		t.Fatalf("missing key: %s", rec.Body.String())
	}
}

func TestHandleUpsertPublicPushSubscriptionRequiresToken(t *testing.T) {
	svc := &fakePushService{publicKey: "pub"}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/push/subscriptions", strings.NewReader(`{"endpoint":"https://push.example.test/x","keys":{"p256dh":"p","auth":"a"}}`))
	rec := httptest.NewRecorder()
	handleUpsertPublicPushSubscription(svc, nil).ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
}
