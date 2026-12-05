package service

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"time"

	"github.com/brocados-lanches/api/internal/domain"
	"github.com/brocados-lanches/api/internal/platform/token"
)

// PushSubscriptionRepository persiste inscrições Web Push.
type PushSubscriptionRepository interface {
	Upsert(ctx context.Context, subscription domain.PushSubscription) error
	DeleteByEndpointAndAdmin(ctx context.Context, endpoint, adminUserID string) error
	DeleteByEndpointAndAccessTokenHash(ctx context.Context, endpoint, accessTokenHash string) error
	DeleteByEndpoint(ctx context.Context, endpoint string) error
	ListAdmin(ctx context.Context) ([]domain.PushSubscription, error)
	ListByAccessTokenHash(ctx context.Context, accessTokenHash string) ([]domain.PushSubscription, error)
	MarkSuccess(ctx context.Context, endpoint string, at time.Time) error
	MarkError(ctx context.Context, endpoint string, at time.Time) error
}

// PushSubscriptionService gerencia inscrições e resolve destinatários.
type PushSubscriptionService struct {
	repo      PushSubscriptionRepository
	now       func() time.Time
	logger    *slog.Logger
	publicKey string
}

// NewPushSubscriptionService valida dependências.
func NewPushSubscriptionService(repo PushSubscriptionRepository, publicKey string, logger *slog.Logger) (*PushSubscriptionService, error) {
	if repo == nil {
		return nil, errors.New("push subscription repository is required")
	}
	if logger == nil {
		logger = discardLogger()
	}
	return &PushSubscriptionService{repo: repo, now: time.Now, logger: logger, publicKey: strings.TrimSpace(publicKey)}, nil
}

// PublicKey devolve a chave VAPID pública (pode ser vazia quando desabilitado).
func (s *PushSubscriptionService) PublicKey() string { return s.publicKey }

// SubscribeAdmin registra/atualiza uma inscrição do painel.
func (s *PushSubscriptionService) SubscribeAdmin(ctx context.Context, adminUserID string, input domain.PushSubscriptionInput) error {
	input = input.Normalize()
	if err := input.Validate(); err != nil {
		return err
	}
	if strings.TrimSpace(adminUserID) == "" {
		return domain.ErrUnauthorized
	}
	now := s.now().UTC()
	return s.repo.Upsert(ctx, domain.PushSubscription{
		Kind:        domain.PushSubscriptionKindAdmin,
		AdminUserID: strings.TrimSpace(adminUserID),
		Endpoint:    input.Endpoint,
		P256DH:      input.Keys.P256DH,
		Auth:        input.Keys.Auth,
		CreatedAt:   now,
		UpdatedAt:   now,
	})
}

// UnsubscribeAdmin remove uma inscrição do painel.
func (s *PushSubscriptionService) UnsubscribeAdmin(ctx context.Context, adminUserID string, input domain.PushSubscriptionInput) error {
	input = input.Normalize()
	if strings.TrimSpace(input.Endpoint) == "" {
		return invalidField("endpoint", domain.CodeRequired, "is required")
	}
	return s.repo.DeleteByEndpointAndAdmin(ctx, input.Endpoint, strings.TrimSpace(adminUserID))
}

// SubscribePublic registra/atualiza uma inscrição do cliente usando o token
// de histórico. Só o hash do token é persistido.
func (s *PushSubscriptionService) SubscribePublic(ctx context.Context, accessToken string, input domain.PushSubscriptionInput) error {
	input = input.Normalize()
	if err := input.Validate(); err != nil {
		return err
	}
	hash, err := hashOrderAccessToken(accessToken)
	if err != nil {
		return err
	}
	now := s.now().UTC()
	return s.repo.Upsert(ctx, domain.PushSubscription{
		Kind:            domain.PushSubscriptionKindPublic,
		AccessTokenHash: hash,
		Endpoint:        input.Endpoint,
		P256DH:          input.Keys.P256DH,
		Auth:            input.Keys.Auth,
		CreatedAt:       now,
		UpdatedAt:       now,
	})
}

// UnsubscribePublic remove uma inscrição do cliente.
func (s *PushSubscriptionService) UnsubscribePublic(ctx context.Context, accessToken string, input domain.PushSubscriptionInput) error {
	input = input.Normalize()
	if strings.TrimSpace(input.Endpoint) == "" {
		return invalidField("endpoint", domain.CodeRequired, "is required")
	}
	hash, err := hashOrderAccessToken(accessToken)
	if err != nil {
		return err
	}
	return s.repo.DeleteByEndpointAndAccessTokenHash(ctx, input.Endpoint, hash)
}

// ListAdminSubscriptions devolve inscrições administrativas.
func (s *PushSubscriptionService) ListAdminSubscriptions(ctx context.Context) ([]domain.PushSubscription, error) {
	return s.repo.ListAdmin(ctx)
}

// ListPublicSubscriptionsByOrder devolve inscrições públicas associadas ao
// token de histórico do pedido. O hash já está no pedido; nenhum token em claro
// é necessário.
func (s *PushSubscriptionService) ListPublicSubscriptionsByOrder(ctx context.Context, order domain.Order) ([]domain.PushSubscription, error) {
	if strings.TrimSpace(order.AccessTokenHash) == "" {
		return nil, nil
	}
	return s.repo.ListByAccessTokenHash(ctx, order.AccessTokenHash)
}

// RemoveEndpoint remove uma inscrição inválida (ex.: 404/410 no provedor).
func (s *PushSubscriptionService) RemoveEndpoint(ctx context.Context, endpoint string) {
	if err := s.repo.DeleteByEndpoint(ctx, endpoint); err != nil {
		s.logger.Warn("push subscription cleanup failed")
	}
}

// MarkSuccess registra sucesso sem expor endpoint.
func (s *PushSubscriptionService) MarkSuccess(ctx context.Context, endpoint string) {
	if err := s.repo.MarkSuccess(ctx, endpoint, s.now().UTC()); err != nil {
		s.logger.Warn("push subscription mark success failed")
	}
}

// MarkError registra falha sem expor endpoint.
func (s *PushSubscriptionService) MarkError(ctx context.Context, endpoint string) {
	if err := s.repo.MarkError(ctx, endpoint, s.now().UTC()); err != nil {
		s.logger.Warn("push subscription mark error failed")
	}
}

func hashOrderAccessToken(accessToken string) (string, error) {
	accessToken = strings.TrimSpace(accessToken)
	if accessToken == "" {
		return "", domain.ErrUnauthorized
	}
	return token.Hash(accessToken), nil
}
