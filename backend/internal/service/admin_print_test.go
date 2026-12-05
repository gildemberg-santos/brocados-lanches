package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/brocados-lanches/api/internal/domain"
)

type fakeAdminPrintRepository struct {
	settings  domain.StoreSettings
	getErr    error
	updateErr error
	received  domain.StoreSettings
	audit     domain.AuditLog
	updates   int
}

func (f *fakeAdminPrintRepository) GetStoreSettings(context.Context) (domain.StoreSettings, error) {
	return f.settings, f.getErr
}

func (f *fakeAdminPrintRepository) AdminUpdatePrintSettings(_ context.Context, settings domain.StoreSettings, audit domain.AuditLog) error {
	if f.updateErr != nil {
		return f.updateErr
	}
	f.received = settings
	f.audit = audit
	f.updates++
	return nil
}

func TestAdminPrintUpdatePersistsWithoutLeakingURL(t *testing.T) {
	now := time.Date(2026, 12, 4, 12, 0, 0, 0, time.UTC)
	repo := &fakeAdminPrintRepository{settings: domain.StoreSettings{
		Name:  "Brocados Lanches",
		Print: domain.PrintSettings{URL: "http://127.0.0.1:9100/antigo", Active: true, Token: "token-antigo"},
	}}
	service, err := NewAdminPrintService(repo)
	if err != nil {
		t.Fatalf("NewAdminPrintService: %v", err)
	}
	service.now = func() time.Time { return now }

	url := "  http://127.0.0.1:9100/print  "
	token := "  token-novo  "
	updated, err := service.Update(context.Background(), "owner-1", domain.PrintSettingsPatch{URL: &url, Token: &token})
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	if updated.URL != "http://127.0.0.1:9100/print" || !updated.Active || updated.Token != "token-novo" {
		t.Fatalf("configuração inesperada: %+v", updated)
	}
	if repo.received.Print.URL != updated.URL || repo.received.Print.Token != "token-novo" || repo.received.UpdatedAt != now {
		t.Fatal("configuração não foi gravada no documento da loja")
	}
	if repo.audit.Entity != domain.AuditEntityPrint || repo.audit.ActorID != "owner-1" {
		t.Fatalf("auditoria inesperada: %+v", repo.audit)
	}
	if repo.audit.After["urlConfigured"] != true || repo.audit.After["active"] != true || repo.audit.After["tokenConfigured"] != true {
		t.Fatalf("auditoria deveria registrar apenas se URL e token estão preenchidos: %+v", repo.audit.After)
	}
	for side, snapshot := range map[string]map[string]any{
		"before": repo.audit.Before,
		"after":  repo.audit.After,
	} {
		for key, value := range snapshot {
			if text, ok := value.(string); ok && (text == updated.URL || text == updated.Token) {
				t.Fatalf("segredo da impressão vazou na auditoria (%s.%s)", side, key)
			}
		}
	}
}

func TestAdminPrintUpdateClearsToken(t *testing.T) {
	repo := &fakeAdminPrintRepository{settings: domain.StoreSettings{
		Print: domain.PrintSettings{URL: "http://127.0.0.1:9100/print", Active: true, Token: "token-antigo"},
	}}
	service, err := NewAdminPrintService(repo)
	if err != nil {
		t.Fatalf("NewAdminPrintService: %v", err)
	}

	clear := true
	updated, err := service.Update(context.Background(), "owner-1", domain.PrintSettingsPatch{ClearToken: &clear})
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	if updated.Token != "" || repo.received.Print.Token != "" {
		t.Fatalf("token não foi removido: %+v", updated)
	}
	if repo.audit.After["tokenConfigured"] != false {
		t.Fatalf("auditoria deveria indicar token removido: %+v", repo.audit.After)
	}
}

func TestAdminPrintUpdateValidationErrors(t *testing.T) {
	service, err := NewAdminPrintService(&fakeAdminPrintRepository{})
	if err != nil {
		t.Fatalf("NewAdminPrintService: %v", err)
	}

	if _, err := service.Update(context.Background(), "owner-1", domain.PrintSettingsPatch{}); err == nil {
		t.Fatal("esperava erro para patch vazio")
	}
	active := true
	if _, err := service.Update(context.Background(), "owner-1", domain.PrintSettingsPatch{Active: &active}); err == nil {
		t.Fatal("esperava erro ao ativar sem URL")
	}
}

func TestAdminPrintUpdateKeepsCreatedAt(t *testing.T) {
	created := time.Date(2026, 11, 30, 9, 0, 0, 0, time.UTC)
	repo := &fakeAdminPrintRepository{settings: domain.StoreSettings{
		Print: domain.PrintSettings{URL: "http://127.0.0.1:9100/print", Active: true, CreatedAt: created},
	}}
	service, err := NewAdminPrintService(repo)
	if err != nil {
		t.Fatalf("NewAdminPrintService: %v", err)
	}
	service.now = func() time.Time { return created.Add(48 * time.Hour) }

	inactive := false
	updated, err := service.Update(context.Background(), "owner-1", domain.PrintSettingsPatch{Active: &inactive})
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	if !updated.CreatedAt.Equal(created) {
		t.Fatalf("createdAt = %v, want %v", updated.CreatedAt, created)
	}
}

func TestAdminPrintGetPropagatesRepositoryError(t *testing.T) {
	service, err := NewAdminPrintService(&fakeAdminPrintRepository{getErr: errors.New("indisponível")})
	if err != nil {
		t.Fatalf("NewAdminPrintService: %v", err)
	}
	if _, err := service.Get(context.Background()); err == nil {
		t.Fatal("esperava erro do repositório")
	}
}

func TestAdminPrintUpdatePropagatesRepositoryError(t *testing.T) {
	repo := &fakeAdminPrintRepository{
		settings:  domain.StoreSettings{Print: domain.PrintSettings{URL: "http://127.0.0.1:9100/print", Active: true}},
		updateErr: errors.New("indisponível"),
	}
	service, err := NewAdminPrintService(repo)
	if err != nil {
		t.Fatalf("NewAdminPrintService: %v", err)
	}
	inactive := false
	if _, err := service.Update(context.Background(), "owner-1", domain.PrintSettingsPatch{Active: &inactive}); err == nil {
		t.Fatal("esperava erro do repositório")
	}
}
