// Package printer entrega conteúdo de pedido para a extensão local de
// impressão. O envio automático é best-effort e assíncrono; o envio manual é
// síncrono para que o painel saiba se a impressora aceitou o trabalho.
package printer

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/brocados-lanches/api/internal/domain"
)

const (
	defaultTimeout    = 10 * time.Second
	maxResponseBytes  = 1024
	contentTypeHeader = "application/json"
	userAgent         = "Brocados-Lanches-Printer/1.0"
)

var (
	errSettingsRequired = errors.New("print settings reader is required")
	errBuilderRequired  = errors.New("print content builder is required")
)

// Payload é o corpo exato exigido pela extensão de impressão.
type Payload struct {
	Content string `json:"content"`
}

// SettingsReader é a parcela do serviço administrativo necessária ao disparo.
type SettingsReader interface {
	Get(ctx context.Context) (domain.PrintSettings, error)
}

// ContentBuilder monta o texto a partir do pedido persistido.
type ContentBuilder func(domain.Order) string

// Notifier publica trabalhos de impressão. Notify devolve imediatamente ao
// handler; Send espera a resposta da extensão.
type Notifier struct {
	settings SettingsReader
	client   *http.Client
	logger   *slog.Logger
	build    ContentBuilder
	timeout  time.Duration
}

// NewNotifier valida as dependências. Sem leitor de configuração ou construtor
// de conteúdo, o notificador não é criado; sem logger, usa o padrão do processo.
func NewNotifier(settings SettingsReader, logger *slog.Logger, build ContentBuilder) (*Notifier, error) {
	if settings == nil {
		return nil, errSettingsRequired
	}
	if build == nil {
		return nil, errBuilderRequired
	}
	if logger == nil {
		logger = slog.Default()
	}
	return &Notifier{
		settings: settings,
		// O timeout é aplicado pelo contexto em send. CheckRedirect impede que
		// um 307/308 repita o POST com dados do pedido em destino não configurado.
		client: &http.Client{
			Timeout: 0,
			CheckRedirect: func(*http.Request, []*http.Request) error {
				return http.ErrUseLastResponse
			},
		},
		logger:  logger,
		build:   build,
		timeout: defaultTimeout,
	}, nil
}

// Notify agenda a impressão fora do contexto da requisição, que é cancelado
// logo após a resposta HTTP. Falha externa nunca altera o pedido.
func (n *Notifier) Notify(ctx context.Context, order domain.Order) {
	if n == nil {
		return
	}
	base := context.WithoutCancel(ctx)
	go n.deliver(base, order)
}

// deliver executa uma tentativa. É separado de Notify para permitir teste
// determinístico sem depender de agendamento de goroutine.
func (n *Notifier) deliver(base context.Context, order domain.Order) {
	if err := n.Send(base, n.build(order)); err != nil {
		n.logger.Warn("print delivery failed", "reason", failureReason(err))
		return
	}
	n.logger.Info("print delivered")
}

// Send envia o conteúdo agora e devolve o resultado. Uma integração inativa ou
// sem URL devolve ErrPrintNotConfigured, que o handler traduz em 409.
func (n *Notifier) Send(ctx context.Context, content string) error {
	if n == nil {
		return domain.ErrPrintNotConfigured
	}

	settings, err := n.settings.Get(ctx)
	if err != nil {
		return fmt.Errorf("read print settings: %w", err)
	}
	if !settings.Active || strings.TrimSpace(settings.URL) == "" {
		return domain.ErrPrintNotConfigured
	}

	return n.send(ctx, strings.TrimSpace(settings.URL), strings.TrimSpace(settings.Token), content)
}

func (n *Notifier) send(parent context.Context, endpoint, token, content string) error {
	ctx, cancel := context.WithTimeout(parent, n.timeout)
	defer cancel()

	body, err := json.Marshal(Payload{Content: content})
	if err != nil {
		return domain.ErrPrintFailed
	}

	request, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		// O erro do http inclui a URL; por isso só a categoria é registrada.
		n.logger.Warn("print skipped: invalid configured URL")
		return domain.ErrPrintFailed
	}
	request.Header.Set("Content-Type", contentTypeHeader)
	request.Header.Set("User-Agent", userAgent)
	// A extensão local exige o mesmo token do webhook de notificações. Sem
	// token configurado, nenhum cabeçalho é enviado.
	if token != "" {
		request.Header.Set("Authorization", "Bearer "+token)
	}

	response, err := n.client.Do(request)
	if err != nil {
		if isTimeout(err) {
			return domain.ErrPrintTimeout
		}
		return domain.ErrPrintFailed
	}
	defer func() { _ = response.Body.Close() }()
	_, _ = io.Copy(io.Discard, io.LimitReader(response.Body, maxResponseBytes))
	if response.StatusCode >= http.StatusMultipleChoices {
		// 401/403 significam token ausente ou inválido, não impressora offline.
		if response.StatusCode == http.StatusUnauthorized || response.StatusCode == http.StatusForbidden {
			return domain.ErrPrintUnauthorized
		}
		return domain.ErrPrintFailed
	}
	return nil
}

func failureReason(err error) string {
	switch {
	case errors.Is(err, domain.ErrPrintNotConfigured):
		return "not_configured"
	case errors.Is(err, domain.ErrPrintTimeout):
		return "timeout"
	case errors.Is(err, domain.ErrPrintUnauthorized):
		return "unauthorized"
	case errors.Is(err, domain.ErrPrintFailed):
		return "delivery"
	default:
		return "settings"
	}
}

func isTimeout(err error) bool {
	type timeout interface{ Timeout() bool }
	if checker, ok := err.(timeout); ok && checker.Timeout() {
		return true
	}
	return errors.Is(err, context.DeadlineExceeded)
}
