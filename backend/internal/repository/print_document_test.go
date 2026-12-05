package repository

import (
	"testing"
	"time"

	"github.com/brocados-lanches/api/internal/domain"
)

func TestStoreSettingsDocumentRoundTripsPrint(t *testing.T) {
	t.Parallel()

	createdAt := time.Date(2026, 12, 4, 10, 0, 0, 0, time.UTC)
	updatedAt := time.Date(2026, 12, 4, 12, 0, 0, 0, time.UTC)
	settings := domain.StoreSettings{
		Name: "Brocados Lanches",
		Print: domain.PrintSettings{
			URL:       "http://127.0.0.1:9100/print",
			Active:    true,
			Token:     "segredo-local",
			CreatedAt: createdAt,
			UpdatedAt: updatedAt,
		},
		CreatedAt: createdAt,
		UpdatedAt: updatedAt,
	}

	document := newStoreSettingsDocument(settings)
	if document.Print.URL != settings.Print.URL || !document.Print.Active {
		t.Fatalf("print document = %+v", document.Print)
	}
	if !document.Print.CreatedAt.Equal(createdAt) || !document.Print.UpdatedAt.Equal(updatedAt) {
		t.Fatalf("print timestamps = %+v", document.Print)
	}

	restored := document.toDomain()
	if restored.Print != settings.Print {
		t.Errorf("print restaurado = %+v, want %+v", restored.Print, settings.Print)
	}
}

func TestStoreSettingsDocumentLegacyWithoutPrint(t *testing.T) {
	t.Parallel()

	settings := storeSettingsDocument{ID: domain.StoreSettingsID}.toDomain()
	if settings.Print.Active || settings.Print.URL != "" {
		t.Fatalf("configuração legada virou impressão ativa: %+v", settings.Print)
	}
}
