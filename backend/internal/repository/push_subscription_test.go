package repository

import (
	"context"
	"testing"
	"time"

	"github.com/brocados-lanches/api/internal/domain"
)

func TestNewPushSubscriptionRepositoryRequiresDatabase(t *testing.T) {
	if _, err := NewPushSubscriptionRepository(nil); err == nil {
		t.Fatal("NewPushSubscriptionRepository(nil) error = nil, want error")
	}
}

func TestEnsurePushSubscriptionIndexesRequiresDatabase(t *testing.T) {
	if err := EnsurePushSubscriptionIndexes(context.Background(), nil); err == nil {
		t.Fatal("EnsurePushSubscriptionIndexes(nil) error = nil, want error")
	}
}

func TestPushSubscriptionRepositoryUpsertListAndDelete(t *testing.T) {
	ctx := testContext(t)
	database := openCatalogTestDatabase(t)
	if err := EnsurePushSubscriptionIndexes(ctx, database); err != nil {
		t.Fatalf("EnsurePushSubscriptionIndexes() error = %v", err)
	}
	repo, err := NewPushSubscriptionRepository(database)
	if err != nil {
		t.Fatalf("NewPushSubscriptionRepository() error = %v", err)
	}

	now := time.Date(2026, 12, 5, 12, 0, 0, 0, time.UTC)
	adminSub := domain.PushSubscription{
		Kind:        domain.PushSubscriptionKindAdmin,
		AdminUserID: "admin-1",
		Endpoint:    "https://push.example.test/admin-1",
		P256DH:      "p",
		Auth:        "a",
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	publicSub := domain.PushSubscription{
		Kind:            domain.PushSubscriptionKindPublic,
		AccessTokenHash: "hash-1",
		Endpoint:        "https://push.example.test/public-1",
		P256DH:          "p2",
		Auth:            "a2",
		CreatedAt:       now,
		UpdatedAt:       now,
	}
	if err := repo.Upsert(ctx, adminSub); err != nil {
		t.Fatalf("Upsert(admin) error = %v", err)
	}
	if err := repo.Upsert(ctx, publicSub); err != nil {
		t.Fatalf("Upsert(public) error = %v", err)
	}

	admins, err := repo.ListAdmin(ctx)
	if err != nil {
		t.Fatalf("ListAdmin() error = %v", err)
	}
	if len(admins) != 1 || admins[0].Endpoint != adminSub.Endpoint {
		t.Fatalf("ListAdmin() = %+v", admins)
	}

	publics, err := repo.ListByAccessTokenHash(ctx, "hash-1")
	if err != nil {
		t.Fatalf("ListByAccessTokenHash() error = %v", err)
	}
	if len(publics) != 1 || publics[0].Endpoint != publicSub.Endpoint {
		t.Fatalf("ListByAccessTokenHash() = %+v", publics)
	}

	if err := repo.DeleteByEndpointAndAccessTokenHash(ctx, publicSub.Endpoint, "hash-1"); err != nil {
		t.Fatalf("DeleteByEndpointAndAccessTokenHash() error = %v", err)
	}
	publics, err = repo.ListByAccessTokenHash(ctx, "hash-1")
	if err != nil {
		t.Fatalf("ListByAccessTokenHash() after delete error = %v", err)
	}
	if len(publics) != 0 {
		t.Fatalf("expected no public subs, got %+v", publics)
	}
}
