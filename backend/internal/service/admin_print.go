package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/brocados-lanches/api/internal/domain"
)

// AdminPrintRepository reaproveita o documento único da loja e a auditoria
// transacional existente, sem criar outra coleção.
type AdminPrintRepository interface {
	GetStoreSettings(ctx context.Context) (domain.StoreSettings, error)
	AdminUpdatePrintSettings(ctx context.Context, settings domain.StoreSettings, audit domain.AuditLog) error
}

// AdminPrintService valida e persiste a integração de impressão. A URL é
// sensível porque o conteúdo impresso contém dados do pedido: a auditoria
// registra apenas se ela está preenchida, nunca o valor.
type AdminPrintService struct {
	repo AdminPrintRepository
	now  func() time.Time
}

// NewAdminPrintService valida as dependências do serviço de impressão.
func NewAdminPrintService(repo AdminPrintRepository) (*AdminPrintService, error) {
	if repo == nil {
		return nil, errors.New("admin print repository is required")
	}
	return &AdminPrintService{repo: repo, now: time.Now}, nil
}

// Get devolve a configuração atual da integração de impressão.
func (s *AdminPrintService) Get(ctx context.Context) (domain.PrintSettings, error) {
	settings, err := s.repo.GetStoreSettings(ctx)
	if err != nil {
		return domain.PrintSettings{}, fmt.Errorf("get print settings: %w", err)
	}
	return settings.Print, nil
}

// Update aplica um PATCH parcial, valida o resultado e grava a auditoria.
func (s *AdminPrintService) Update(ctx context.Context, actorID string, patch domain.PrintSettingsPatch) (domain.PrintSettings, error) {
	if patch.Empty() {
		return domain.PrintSettings{}, &domain.ValidationError{Field: "body", Code: domain.CodeRequired, Message: "at least one field is required"}
	}

	current, err := s.repo.GetStoreSettings(ctx)
	if err != nil {
		return domain.PrintSettings{}, fmt.Errorf("get store settings for print update: %w", err)
	}
	before := printSnapshot(current.Print)
	updated := patch.Apply(current.Print)
	if err := updated.Validate(); err != nil {
		return domain.PrintSettings{}, err
	}

	now := s.now().UTC()
	if updated.CreatedAt.IsZero() {
		updated.CreatedAt = now
	}
	updated.UpdatedAt = now
	current.Print = updated
	current.UpdatedAt = now

	audit := domain.AuditLog{
		ActorID:   actorID,
		Action:    domain.AuditActionUpdate,
		Entity:    domain.AuditEntityPrint,
		EntityID:  domain.StoreSettingsID,
		Before:    before,
		After:     printSnapshot(updated),
		CreatedAt: now,
	}
	if err := s.repo.AdminUpdatePrintSettings(ctx, current, audit); err != nil {
		return domain.PrintSettings{}, err
	}
	return updated, nil
}

// printSnapshot evita gravar a URL na auditoria. Nenhum conteúdo de pedido é
// registrado aqui: a impressão manual não altera o pedido nem gera snapshot.
func printSnapshot(settings domain.PrintSettings) map[string]any {
	return map[string]any{
		"active":          settings.Active,
		"urlConfigured":   settings.URL != "",
		"tokenConfigured": settings.Token != "",
	}
}
