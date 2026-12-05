package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/brocados-lanches/api/internal/domain"
)

type fakeAdminPrintHandlerService struct {
	settings domain.PrintSettings
	err      error
	received domain.PrintSettingsPatch
	actorID  string
	calls    int
}

func (f *fakeAdminPrintHandlerService) Get(context.Context) (domain.PrintSettings, error) {
	return f.settings, f.err
}

func (f *fakeAdminPrintHandlerService) Update(_ context.Context, actorID string, patch domain.PrintSettingsPatch) (domain.PrintSettings, error) {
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
	if patch.Token != nil {
		updated.Token = *patch.Token
	}
	if patch.ClearToken != nil && *patch.ClearToken {
		updated.Token = ""
	}
	return updated, f.err
}

type fakeOrderPrinter struct {
	notified []domain.Order
	content  string
	err      error
}

func (f *fakeOrderPrinter) Notify(_ context.Context, order domain.Order) {
	f.notified = append(f.notified, order)
}

func (f *fakeOrderPrinter) Send(_ context.Context, content string) error {
	f.content = content
	return f.err
}

func newAdminPrintTestRouter(auth AdminAuthService, printService AdminPrintService, orders AdminOrderService, printer OrderPrinter) http.Handler {
	return NewRouter(Dependencies{
		AdminAuth:   auth,
		AdminCookie: AdminCookieConfig{Name: "brocados_admin"},
		AdminOrders: orders,
		Print:       printService,
		Printer:     printer,
		Notifier:    &fakeOrderNotifier{},
		Logger:      slog.New(slog.NewTextHandler(io.Discard, nil)),
	})
}

func TestAdminPrintSettingsGetAndUpdate(t *testing.T) {
	service := &fakeAdminPrintHandlerService{settings: domain.PrintSettings{URL: "http://127.0.0.1:9100/print", Active: true}}
	router := newAdminPrintTestRouter(newAdminOwnerAuth(), service, &fakeAdminOrdersHandlerService{}, &fakeOrderPrinter{})

	getResponse := httptest.NewRecorder()
	router.ServeHTTP(getResponse, newAdminRequest(http.MethodGet, "/api/v1/admin/integrations/print", ""))
	if getResponse.Code != http.StatusOK {
		t.Fatalf("GET status = %d", getResponse.Code)
	}
	var getBody adminItemEnvelope[adminPrintSettingsResponse]
	if err := json.NewDecoder(getResponse.Body).Decode(&getBody); err != nil {
		t.Fatalf("decode GET: %v", err)
	}
	if getBody.Data.URL != service.settings.URL || !getBody.Data.Active {
		t.Fatalf("GET data = %+v", getBody.Data)
	}
	if getBody.Data.TokenConfigured {
		t.Fatal("GET não deveria indicar token sem segredo gravado")
	}

	updateResponse := httptest.NewRecorder()
	router.ServeHTTP(updateResponse, newAdminRequest(http.MethodPatch, "/api/v1/admin/integrations/print", `{"url":"http://127.0.0.1:9200/print","active":true}`))
	if updateResponse.Code != http.StatusOK {
		t.Fatalf("PATCH status = %d body=%s", updateResponse.Code, updateResponse.Body.String())
	}
	if service.calls != 1 || service.actorID != testActorIDForHTTP || service.received.URL == nil || *service.received.URL != "http://127.0.0.1:9200/print" {
		t.Fatalf("service calls=%d actor=%q patch=%+v", service.calls, service.actorID, service.received)
	}
}

func TestAdminPrintSettingsTokenIsWriteOnly(t *testing.T) {
	service := &fakeAdminPrintHandlerService{settings: domain.PrintSettings{
		URL: "http://127.0.0.1:9100/print", Active: true, Token: "segredo-local",
	}}
	router := newAdminPrintTestRouter(newAdminOwnerAuth(), service, &fakeAdminOrdersHandlerService{}, &fakeOrderPrinter{})

	getResponse := httptest.NewRecorder()
	router.ServeHTTP(getResponse, newAdminRequest(http.MethodGet, "/api/v1/admin/integrations/print", ""))
	if getResponse.Code != http.StatusOK {
		t.Fatalf("GET status = %d", getResponse.Code)
	}
	if strings.Contains(getResponse.Body.String(), "segredo-local") {
		t.Fatal("GET expôs o token gravado")
	}
	var getBody adminItemEnvelope[adminPrintSettingsResponse]
	if err := json.NewDecoder(getResponse.Body).Decode(&getBody); err != nil {
		t.Fatalf("decode GET: %v", err)
	}
	if !getBody.Data.TokenConfigured {
		t.Fatal("GET deveria indicar que existe token configurado")
	}

	updateResponse := httptest.NewRecorder()
	router.ServeHTTP(updateResponse, newAdminRequest(http.MethodPatch, "/api/v1/admin/integrations/print", `{"token":"  novo-token  "}`))
	if updateResponse.Code != http.StatusOK {
		t.Fatalf("PATCH status = %d body=%s", updateResponse.Code, updateResponse.Body.String())
	}
	if service.received.Token == nil || *service.received.Token != "  novo-token  " {
		t.Fatalf("token recebido = %+v", service.received.Token)
	}
	if strings.Contains(updateResponse.Body.String(), "novo-token") {
		t.Fatal("PATCH devolveu o token")
	}
}

func TestAdminPrintSettingsRequireOwner(t *testing.T) {
	router := newAdminPrintTestRouter(newAdminOperatorAuth(), &fakeAdminPrintHandlerService{}, &fakeAdminOrdersHandlerService{}, &fakeOrderPrinter{})

	response := httptest.NewRecorder()
	router.ServeHTTP(response, newAdminRequest(http.MethodGet, "/api/v1/admin/integrations/print", ""))
	if response.Code != http.StatusForbidden {
		t.Fatalf("operator status = %d, want 403", response.Code)
	}
}

func TestAdminPrintSettingsRequireCSRF(t *testing.T) {
	router := newAdminPrintTestRouter(newAdminOwnerAuth(), &fakeAdminPrintHandlerService{}, &fakeAdminOrdersHandlerService{}, &fakeOrderPrinter{})

	request := newAdminRequest(http.MethodPatch, "/api/v1/admin/integrations/print", `{"active":false}`)
	request.Header.Set("Origin", "http://evil.example")
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	if response.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want 403", response.Code)
	}
}

func TestAdminPrintOrderSendsPersistedContent(t *testing.T) {
	orders := &fakeAdminOrdersHandlerService{order: adminOrderDetailFixture()}
	printer := &fakeOrderPrinter{}
	router := newAdminPrintTestRouter(newAdminOwnerAuth(), &fakeAdminPrintHandlerService{}, orders, printer)

	response := httptest.NewRecorder()
	router.ServeHTTP(response, newAdminRequest(http.MethodPost, "/api/v1/admin/orders/665f1c2a9b1e4a0012a3b4f1/print", ""))
	if response.Code != http.StatusOK {
		t.Fatalf("status = %d body=%s", response.Code, response.Body.String())
	}
	if orders.id != "665f1c2a9b1e4a0012a3b4f1" {
		t.Fatalf("id consultado = %q", orders.id)
	}
	if !strings.Contains(printer.content, "Pedido #42") {
		t.Fatalf("conteúdo impresso inesperado: %q", printer.content)
	}
	var body adminItemEnvelope[adminPrintResultResponse]
	if err := json.NewDecoder(response.Body).Decode(&body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if body.Data.OrderNumber != 42 || body.Data.Status != "sent" {
		t.Fatalf("data = %+v", body.Data)
	}
}

func TestAdminPrintOrderMapsExternalErrors(t *testing.T) {
	tests := []struct {
		name   string
		err    error
		status int
		code   string
	}{
		{name: "não configurado", err: domain.ErrPrintNotConfigured, status: http.StatusConflict, code: codePrintNotConfigured},
		{name: "timeout", err: domain.ErrPrintTimeout, status: http.StatusGatewayTimeout, code: codePrintTimeout},
		{name: "token recusado", err: domain.ErrPrintUnauthorized, status: http.StatusBadGateway, code: codePrintUnauthorized},
		{name: "falha", err: domain.ErrPrintFailed, status: http.StatusBadGateway, code: codePrintFailed},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			router := newAdminPrintTestRouter(
				newAdminOwnerAuth(),
				&fakeAdminPrintHandlerService{},
				&fakeAdminOrdersHandlerService{order: adminOrderDetailFixture()},
				&fakeOrderPrinter{err: test.err},
			)
			response := httptest.NewRecorder()
			router.ServeHTTP(response, newAdminRequest(http.MethodPost, "/api/v1/admin/orders/665f1c2a9b1e4a0012a3b4f1/print", ""))
			if response.Code != test.status {
				t.Fatalf("status = %d, want %d", response.Code, test.status)
			}
			var body errorEnvelope
			if err := json.NewDecoder(response.Body).Decode(&body); err != nil {
				t.Fatalf("decode: %v", err)
			}
			if body.Error.Code != test.code {
				t.Fatalf("code = %q, want %q", body.Error.Code, test.code)
			}
		})
	}
}

func TestAdminPrintOrderSettingsFailureIsInternal(t *testing.T) {
	router := newAdminPrintTestRouter(
		newAdminOwnerAuth(),
		&fakeAdminPrintHandlerService{},
		&fakeAdminOrdersHandlerService{order: adminOrderDetailFixture()},
		&fakeOrderPrinter{err: errors.New("mongo down")},
	)
	response := httptest.NewRecorder()
	router.ServeHTTP(response, newAdminRequest(http.MethodPost, "/api/v1/admin/orders/665f1c2a9b1e4a0012a3b4f1/print", ""))
	if response.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", response.Code)
	}
	if strings.Contains(response.Body.String(), "mongo down") {
		t.Fatalf("resposta expõe erro interno: %s", response.Body.String())
	}
}

func TestAdminPrintOrderMissingOrder(t *testing.T) {
	router := newAdminPrintTestRouter(
		newAdminOwnerAuth(),
		&fakeAdminPrintHandlerService{},
		&fakeAdminOrdersHandlerService{err: domain.ErrNotFound},
		&fakeOrderPrinter{},
	)
	response := httptest.NewRecorder()
	router.ServeHTTP(response, newAdminRequest(http.MethodPost, "/api/v1/admin/orders/665f1c2a9b1e4a0012a3b4f1/print", ""))
	if response.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", response.Code)
	}
}

func TestAdminPrintSettingsPropagatesServiceError(t *testing.T) {
	router := newAdminPrintTestRouter(
		newAdminOwnerAuth(),
		&fakeAdminPrintHandlerService{err: errors.New("mongo down")},
		&fakeAdminOrdersHandlerService{},
		&fakeOrderPrinter{},
	)
	response := httptest.NewRecorder()
	router.ServeHTTP(response, newAdminRequest(http.MethodGet, "/api/v1/admin/integrations/print", ""))
	if response.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", response.Code)
	}
	if strings.Contains(response.Body.String(), "mongo down") {
		t.Fatalf("resposta expõe erro interno: %s", response.Body.String())
	}
}
