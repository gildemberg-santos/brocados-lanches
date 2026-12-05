package httpapi

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/brocados-lanches/api/internal/domain"
)

type fakeAdminWebhookHandlerService struct {
	settings domain.WebhookSettings
	err      error
	received domain.WebhookSettingsPatch
	actorID  string
	calls    int
}

func (f *fakeAdminWebhookHandlerService) Get(context.Context) (domain.WebhookSettings, error) {
	return f.settings, f.err
}

func (f *fakeAdminWebhookHandlerService) Update(_ context.Context, actorID string, patch domain.WebhookSettingsPatch) (domain.WebhookSettings, error) {
	f.calls++
	f.actorID = actorID
	f.received = patch
	updated := f.settings
	if patch.URL != nil {
		updated.URL = *patch.URL
	}
	if patch.Active != nil {
		updated.Active = *patch.Active
	}
	if patch.Events != nil {
		updated.Events = append([]string(nil), (*patch.Events)...)
	}
	if patch.Token != nil {
		updated.Token = *patch.Token
	}
	if patch.ClearToken != nil && *patch.ClearToken {
		updated.Token = ""
	}
	return updated, f.err
}

func TestAdminGetWebhookReturnsSettingsEnvelope(t *testing.T) {
	service := &fakeAdminWebhookHandlerService{settings: domain.WebhookSettings{
		URL: "https://hooks.exemplo.invalid/path", Active: true,
		Events: []string{domain.WebhookEventKeyCreated, domain.WebhookEventKeyCancelled},
	}}
	handler := handleAdminGetWebhook(service, slog.Default())

	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/v1/admin/integrations/webhook", nil))
	if response.Code != http.StatusOK {
		t.Fatalf("status = %d", response.Code)
	}
	body := response.Body.String()
	if !strings.Contains(body, `"url":"https://hooks.exemplo.invalid/path"`) {
		t.Fatalf("resposta inesperada: %s", body)
	}
	if !strings.Contains(body, `"events":["order.created","order.cancelled"]`) {
		t.Fatalf("seleção de eventos ausente: %s", body)
	}
}

func TestAdminGetWebhookExpandsLegacyEventSelection(t *testing.T) {
	service := &fakeAdminWebhookHandlerService{settings: domain.WebhookSettings{
		URL: "https://hooks.exemplo.invalid/path", Active: true,
	}}
	response := httptest.NewRecorder()
	handleAdminGetWebhook(service, slog.Default()).ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/v1/admin/integrations/webhook", nil))

	if !strings.Contains(response.Body.String(), `"events":["order.created","order.confirmed"`) {
		t.Fatalf("configuração legada deveria mostrar todos os eventos: %s", response.Body.String())
	}
}

func TestAdminUpdateWebhookUsesAuthenticatedActor(t *testing.T) {
	service := &fakeAdminWebhookHandlerService{settings: domain.WebhookSettings{}}
	router := NewRouter(Dependencies{
		AdminAuth:   newAdminOwnerAuth(),
		AdminCookie: AdminCookieConfig{Name: "brocados_admin"},
		Webhooks:    service,
		Logger:      slog.New(slog.NewTextHandler(io.Discard, nil)),
	})

	request := newAdminRequest(
		http.MethodPatch,
		"/api/v1/admin/integrations/webhook",
		`{"url":"http://127.0.0.1:5678/hook","active":true,"events":["order.created","order.delivered"]}`,
	)
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", response.Code, response.Body.String())
	}
	if service.actorID != testActorIDForHTTP {
		t.Fatalf("actorID = %q", service.actorID)
	}
	if service.received.URL == nil || *service.received.URL != "http://127.0.0.1:5678/hook" {
		t.Fatalf("url não recebida: %+v", service.received)
	}
	if service.received.Events == nil || len(*service.received.Events) != 2 ||
		(*service.received.Events)[1] != domain.WebhookEventKeyDelivered {
		t.Fatalf("eventos não recebidos: %+v", service.received)
	}
}

func TestAdminWebhookTokenIsWriteOnly(t *testing.T) {
	service := &fakeAdminWebhookHandlerService{settings: domain.WebhookSettings{
		URL: "https://hooks.exemplo.invalid/hook", Active: true, Token: "segredo-local",
	}}
	router := NewRouter(Dependencies{
		AdminAuth:   newAdminOwnerAuth(),
		AdminCookie: AdminCookieConfig{Name: "brocados_admin"},
		Webhooks:    service,
		Logger:      slog.New(slog.NewTextHandler(io.Discard, nil)),
	})

	getResponse := httptest.NewRecorder()
	router.ServeHTTP(getResponse, newAdminRequest(http.MethodGet, "/api/v1/admin/integrations/webhook", ""))
	if getResponse.Code != http.StatusOK {
		t.Fatalf("GET status = %d", getResponse.Code)
	}
	if strings.Contains(getResponse.Body.String(), "segredo-local") {
		t.Fatal("GET expôs o token gravado")
	}
	if !strings.Contains(getResponse.Body.String(), `"tokenConfigured":true`) {
		t.Fatalf("GET deveria indicar token configurado: %s", getResponse.Body.String())
	}

	updateResponse := httptest.NewRecorder()
	router.ServeHTTP(updateResponse, newAdminRequest(
		http.MethodPatch,
		"/api/v1/admin/integrations/webhook",
		`{"token":"novo-token"}`,
	))
	if updateResponse.Code != http.StatusOK {
		t.Fatalf("PATCH status = %d body=%s", updateResponse.Code, updateResponse.Body.String())
	}
	if service.received.Token == nil || *service.received.Token != "novo-token" {
		t.Fatalf("token recebido = %+v", service.received.Token)
	}
	if strings.Contains(updateResponse.Body.String(), "novo-token") {
		t.Fatal("PATCH devolveu o token")
	}
	if !strings.Contains(updateResponse.Body.String(), `"tokenConfigured":true`) {
		t.Fatalf("PATCH deveria indicar token configurado: %s", updateResponse.Body.String())
	}
}

func TestAdminWebhookRouteIsOwnerOnly(t *testing.T) {
	router := NewRouter(Dependencies{
		AdminAuth:   newAdminOperatorAuth(),
		AdminCookie: AdminCookieConfig{Name: "brocados_admin"},
		Webhooks:    &fakeAdminWebhookHandlerService{},
		Logger:      slog.New(slog.NewTextHandler(io.Discard, nil)),
	})

	for _, method := range []string{http.MethodGet, http.MethodPatch} {
		response := httptest.NewRecorder()
		router.ServeHTTP(response, newAdminRequest(method, "/api/v1/admin/integrations/webhook", ""))
		if response.Code != http.StatusForbidden {
			t.Fatalf("%s status = %d, esperado 403", method, response.Code)
		}
	}
}
