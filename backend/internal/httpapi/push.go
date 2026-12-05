package httpapi

import (
	"context"
	"log/slog"
	"net/http"
	"strings"

	"github.com/brocados-lanches/api/internal/domain"
)

// PushSubscriptionService é a dependência dos handlers de inscrição push.
type PushSubscriptionService interface {
	PublicKey() string
	SubscribeAdmin(ctx context.Context, adminUserID string, input domain.PushSubscriptionInput) error
	UnsubscribeAdmin(ctx context.Context, adminUserID string, input domain.PushSubscriptionInput) error
	SubscribePublic(ctx context.Context, accessToken string, input domain.PushSubscriptionInput) error
	UnsubscribePublic(ctx context.Context, accessToken string, input domain.PushSubscriptionInput) error
}

type pushPublicKeyResponse struct {
	PublicKey string `json:"publicKey"`
	Enabled   bool   `json:"enabled"`
}

type pushSubscriptionRequest struct {
	Endpoint string `json:"endpoint"`
	Keys     struct {
		P256DH string `json:"p256dh"`
		Auth   string `json:"auth"`
	} `json:"keys"`
}

func (r pushSubscriptionRequest) toInput() domain.PushSubscriptionInput {
	return domain.PushSubscriptionInput{
		Endpoint: r.Endpoint,
		Keys: domain.PushSubscriptionKeys{
			P256DH: r.Keys.P256DH,
			Auth:   r.Keys.Auth,
		},
	}
}

type pushUnsubscribeRequest struct {
	Endpoint string `json:"endpoint"`
}

func handlePushPublicKey(publicKey string) http.HandlerFunc {
	key := strings.TrimSpace(publicKey)
	return func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{
			"data": pushPublicKeyResponse{PublicKey: key, Enabled: key != ""},
		})
	}
}

func handleUpsertAdminPushSubscription(service PushSubscriptionService, logger *slog.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if service == nil {
			writeUnconfigured(w, r, logger, "push subscription service")
			return
		}
		actor, ok := adminFromContext(r.Context())
		if !ok {
			writeError(w, r, logger, domain.ErrUnauthorized)
			return
		}
		var request pushSubscriptionRequest
		if err := decodeAdminRequest(w, r, &request); err != nil {
			writeError(w, r, logger, err)
			return
		}
		if err := service.SubscribeAdmin(r.Context(), actor.ID, request.toInput()); err != nil {
			writeError(w, r, logger, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}

func handleDeleteAdminPushSubscription(service PushSubscriptionService, logger *slog.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if service == nil {
			writeUnconfigured(w, r, logger, "push subscription service")
			return
		}
		actor, ok := adminFromContext(r.Context())
		if !ok {
			writeError(w, r, logger, domain.ErrUnauthorized)
			return
		}
		var request pushUnsubscribeRequest
		if err := decodeAdminRequest(w, r, &request); err != nil {
			writeError(w, r, logger, err)
			return
		}
		if err := service.UnsubscribeAdmin(r.Context(), actor.ID, domain.PushSubscriptionInput{Endpoint: request.Endpoint}); err != nil {
			writeError(w, r, logger, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}

func handleUpsertPublicPushSubscription(service PushSubscriptionService, logger *slog.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if service == nil {
			writeUnconfigured(w, r, logger, "push subscription service")
			return
		}
		accessToken, err := parseOrderAccessToken(r)
		if err != nil {
			writeError(w, r, logger, err)
			return
		}
		if strings.TrimSpace(accessToken) == "" {
			writeError(w, r, logger, domain.ErrUnauthorized)
			return
		}
		var request pushSubscriptionRequest
		if err := decodeAdminRequest(w, r, &request); err != nil {
			writeError(w, r, logger, err)
			return
		}
		if err := service.SubscribePublic(r.Context(), accessToken, request.toInput()); err != nil {
			writeError(w, r, logger, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}

func handleDeletePublicPushSubscription(service PushSubscriptionService, logger *slog.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if service == nil {
			writeUnconfigured(w, r, logger, "push subscription service")
			return
		}
		accessToken, err := parseOrderAccessToken(r)
		if err != nil {
			writeError(w, r, logger, err)
			return
		}
		if strings.TrimSpace(accessToken) == "" {
			writeError(w, r, logger, domain.ErrUnauthorized)
			return
		}
		var request pushUnsubscribeRequest
		if err := decodeAdminRequest(w, r, &request); err != nil {
			writeError(w, r, logger, err)
			return
		}
		if err := service.UnsubscribePublic(r.Context(), accessToken, domain.PushSubscriptionInput{Endpoint: request.Endpoint}); err != nil {
			writeError(w, r, logger, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}
