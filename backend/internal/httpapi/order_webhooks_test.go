package httpapi

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/brocados-lanches/api/internal/domain"
	"github.com/brocados-lanches/api/internal/platform/printer"
	"github.com/brocados-lanches/api/internal/platform/webhook"
	"github.com/brocados-lanches/api/internal/service"
)

// staticWebhookNotification entrega a configuração do webhook de notificações
// sem passar pelo Mongo, mantendo o notificador real no caminho do teste.
type staticWebhookNotification struct {
	notification domain.WebhookNotification
}

func (s staticWebhookNotification) GetNotification(context.Context) (domain.WebhookNotification, error) {
	return s.notification, nil
}

// staticPrintSettings faz o mesmo para a integração de impressão.
type staticPrintSettings struct {
	settings domain.PrintSettings
}

func (s staticPrintSettings) Get(context.Context) (domain.PrintSettings, error) {
	return s.settings, nil
}

type capturedWebhook struct {
	event       string
	contentType string
	payload     webhook.Payload
}

// TestCreateOrderDeliversWhatsAppAndPrintWebhooks liga os dois notificadores
// reais a servidores HTTP locais e confirma que a criação do pedido dispara,
// de fato, o webhook de notificação (WhatsApp) e o webhook de impressão.
func TestCreateOrderDeliversWhatsAppAndPrintWebhooks(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))

	webhookRequests := make(chan capturedWebhook, 1)
	webhookServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var payload webhook.Payload
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			t.Errorf("decode webhook: %v", err)
		}
		webhookRequests <- capturedWebhook{
			event:       r.Header.Get("X-Brocados-Event"),
			contentType: r.Header.Get("Content-Type"),
			payload:     payload,
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer webhookServer.Close()

	printRequests := make(chan printer.Payload, 1)
	printServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var payload printer.Payload
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			t.Errorf("decode impressão: %v", err)
		}
		printRequests <- payload
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"ok":true,"printer":"padrao","copies":1}`))
	}))
	defer printServer.Close()

	notifier, err := webhook.NewNotifier(
		staticWebhookNotification{notification: domain.WebhookNotification{
			Settings: domain.WebhookSettings{
				URL:    webhookServer.URL,
				Active: true,
				Events: []string{domain.WebhookEventOrderCreated},
			},
			StoreNumber: "+5585992358708",
		}},
		logger,
		func(event domain.WebhookEvent) string { return service.BuildWebhookMessage(event, "") },
	)
	if err != nil {
		t.Fatalf("webhook.NewNotifier: %v", err)
	}

	printNotifier, err := printer.NewNotifier(
		staticPrintSettings{settings: domain.PrintSettings{URL: printServer.URL, Active: true}},
		logger,
		service.BuildPrintContent,
	)
	if err != nil {
		t.Fatalf("printer.NewNotifier: %v", err)
	}

	orders := &fakeOrderService{
		created: adminOrderDetailFixture(),
		store:   domain.StoreSettings{WhatsApp: "(85) 99999-9999"},
	}
	router := NewRouter(Dependencies{
		Pinger:   fakePinger{},
		Orders:   orders,
		Notifier: notifier,
		Printer:  printNotifier,
		Logger:   logger,
	})

	response := performCreateOrderRequest(router, testOrderHeaderKey, validOrderBody)
	if response.Code != http.StatusCreated {
		t.Fatalf("status = %d, want 201; body = %s", response.Code, response.Body.String())
	}

	select {
	case received := <-webhookRequests:
		if received.event != domain.WebhookEventOrderCreated {
			t.Errorf("X-Brocados-Event = %q", received.event)
		}
		if received.contentType != "application/json" {
			t.Errorf("Content-Type = %q", received.contentType)
		}
		if received.payload.Number != "+5585992358708" {
			t.Errorf("telefone do cliente = %q", received.payload.Number)
		}
		if received.payload.StoreNumber != "+5585992358708" {
			t.Errorf("telefone da loja = %q", received.payload.StoreNumber)
		}
		if !strings.Contains(received.payload.Message, "Pedido #42") ||
			!strings.Contains(received.payload.Message, "Burguer") {
			t.Errorf("mensagem do WhatsApp sem o snapshot: %q", received.payload.Message)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("webhook de notificação (WhatsApp) não foi enviado")
	}

	select {
	case received := <-printRequests:
		if !strings.Contains(received.Content, "Pedido #42") {
			t.Errorf("conteúdo impresso sem o número: %q", received.Content)
		}
		if !strings.Contains(received.Content, "Maria Silva") {
			t.Errorf("conteúdo impresso sem o cliente: %q", received.Content)
		}
		if !strings.Contains(received.Content, "Burguer") {
			t.Errorf("conteúdo impresso sem o item: %q", received.Content)
		}
		if !strings.Contains(received.Content, "Total: R$ 28,00") {
			t.Errorf("conteúdo impresso sem o total congelado: %q", received.Content)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("webhook de impressão não foi enviado")
	}
}
