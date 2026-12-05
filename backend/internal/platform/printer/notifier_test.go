package printer

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/brocados-lanches/api/internal/domain"
)

type fakeSettings struct {
	settings domain.PrintSettings
	err      error
}

func (f *fakeSettings) Get(context.Context) (domain.PrintSettings, error) {
	return f.settings, f.err
}

func TestNewNotifierRequiresDependencies(t *testing.T) {
	if _, err := NewNotifier(nil, nil, func(domain.Order) string { return "" }); err == nil {
		t.Fatal("esperava erro sem leitor de configuração")
	}
	if _, err := NewNotifier(&fakeSettings{}, nil, nil); err == nil {
		t.Fatal("esperava erro sem construtor de conteúdo")
	}
}

func TestNotifierSendPostsExactPayload(t *testing.T) {
	var mu sync.Mutex
	var received Payload
	var method string
	var contentType string
	var authorization string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		method = r.Method
		contentType = r.Header.Get("Content-Type")
		authorization = r.Header.Get("Authorization")
		_ = json.NewDecoder(r.Body).Decode(&received)
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"ok":true,"printer":"padrao","copies":1}`))
	}))
	defer server.Close()

	notifier, err := NewNotifier(&fakeSettings{settings: domain.PrintSettings{URL: server.URL, Active: true, Token: "segredo-local"}}, nil, func(domain.Order) string { return "conteudo" })
	if err != nil {
		t.Fatalf("NewNotifier: %v", err)
	}
	if err := notifier.Send(context.Background(), "Pedido #1"); err != nil {
		t.Fatalf("Send: %v", err)
	}

	mu.Lock()
	defer mu.Unlock()
	if method != http.MethodPost || contentType != "application/json" {
		t.Fatalf("requisição = %s %s", method, contentType)
	}
	if received.Content != "Pedido #1" {
		t.Fatalf("conteúdo enviado = %q", received.Content)
	}
	if authorization != "Bearer segredo-local" {
		t.Fatalf("Authorization = %q, want Bearer segredo-local", authorization)
	}
}

func TestNotifierSendOmitsAuthorizationWithoutToken(t *testing.T) {
	var authorization string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authorization = r.Header.Get("Authorization")
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	notifier, err := NewNotifier(&fakeSettings{settings: domain.PrintSettings{URL: server.URL, Active: true}}, nil, func(domain.Order) string { return "" })
	if err != nil {
		t.Fatalf("NewNotifier: %v", err)
	}
	if err := notifier.Send(context.Background(), "conteudo"); err != nil {
		t.Fatalf("Send: %v", err)
	}
	if authorization != "" {
		t.Fatalf("Authorization = %q, esperado cabeçalho ausente", authorization)
	}
}

func TestNotifierSendNotConfigured(t *testing.T) {
	tests := []struct {
		name     string
		settings domain.PrintSettings
	}{
		{name: "inativa", settings: domain.PrintSettings{URL: "http://127.0.0.1:9100/print", Active: false}},
		{name: "sem url", settings: domain.PrintSettings{Active: true}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			notifier, err := NewNotifier(&fakeSettings{settings: test.settings}, nil, func(domain.Order) string { return "" })
			if err != nil {
				t.Fatalf("NewNotifier: %v", err)
			}
			if err := notifier.Send(context.Background(), "conteudo"); !errors.Is(err, domain.ErrPrintNotConfigured) {
				t.Fatalf("err = %v, want ErrPrintNotConfigured", err)
			}
		})
	}
}

func TestNotifierSendFailureStatus(t *testing.T) {
	tests := []struct {
		status int
		want   error
	}{
		{status: http.StatusBadRequest, want: domain.ErrPrintFailed},
		{status: http.StatusUnauthorized, want: domain.ErrPrintUnauthorized},
		{status: http.StatusForbidden, want: domain.ErrPrintUnauthorized},
		{status: http.StatusBadGateway, want: domain.ErrPrintFailed},
		{status: http.StatusServiceUnavailable, want: domain.ErrPrintFailed},
	}
	for _, test := range tests {
		t.Run(http.StatusText(test.status), func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(test.status)
			}))
			defer server.Close()

			notifier, err := NewNotifier(&fakeSettings{settings: domain.PrintSettings{URL: server.URL, Active: true}}, nil, func(domain.Order) string { return "" })
			if err != nil {
				t.Fatalf("NewNotifier: %v", err)
			}
			if err := notifier.Send(context.Background(), "conteudo"); !errors.Is(err, test.want) {
				t.Fatalf("err = %v, want %v", err, test.want)
			}
		})
	}
}

func TestNotifierSendTimeout(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		time.Sleep(200 * time.Millisecond)
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	notifier, err := NewNotifier(&fakeSettings{settings: domain.PrintSettings{URL: server.URL, Active: true}}, nil, func(domain.Order) string { return "" })
	if err != nil {
		t.Fatalf("NewNotifier: %v", err)
	}
	notifier.timeout = 20 * time.Millisecond

	if err := notifier.Send(context.Background(), "conteudo"); !errors.Is(err, domain.ErrPrintTimeout) {
		t.Fatalf("err = %v, want ErrPrintTimeout", err)
	}
}

func TestNotifierSendInvalidURL(t *testing.T) {
	notifier, err := NewNotifier(&fakeSettings{settings: domain.PrintSettings{URL: "http://[::1", Active: true}}, slog.New(slog.NewTextHandler(io.Discard, nil)), func(domain.Order) string { return "" })
	if err != nil {
		t.Fatalf("NewNotifier: %v", err)
	}
	if err := notifier.Send(context.Background(), "conteudo"); !errors.Is(err, domain.ErrPrintFailed) {
		t.Fatalf("err = %v, want ErrPrintFailed", err)
	}
}

func TestNotifierDeliverBuildsOrderContent(t *testing.T) {
	var body string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		payload, _ := io.ReadAll(r.Body)
		body = string(payload)
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	var built domain.Order
	notifier, err := NewNotifier(
		&fakeSettings{settings: domain.PrintSettings{URL: server.URL, Active: true}},
		slog.New(slog.NewTextHandler(io.Discard, nil)),
		func(order domain.Order) string { built = order; return "Pedido #1042" },
	)
	if err != nil {
		t.Fatalf("NewNotifier: %v", err)
	}

	notifier.deliver(context.Background(), domain.Order{Number: 1042})
	if built.Number != 1042 {
		t.Fatalf("pedido não foi enviado ao construtor: %+v", built)
	}
	if body == "" {
		t.Fatal("nenhum corpo foi enviado")
	}
}

func TestNotifierNotifyNilIsSafe(t *testing.T) {
	var notifier *Notifier
	notifier.Notify(context.Background(), domain.Order{})
}
