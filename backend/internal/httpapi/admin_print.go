package httpapi

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/brocados-lanches/api/internal/domain"
	"github.com/brocados-lanches/api/internal/service"
	"github.com/go-chi/chi/v5"
)

// AdminPrintService é a dependência dos handlers de configuração da impressão.
type AdminPrintService interface {
	Get(ctx context.Context) (domain.PrintSettings, error)
	Update(ctx context.Context, actorID string, patch domain.PrintSettingsPatch) (domain.PrintSettings, error)
}

// OrderPrinter entrega o conteúdo do pedido para a extensão de impressão.
// Notify é assíncrono (criação do pedido); Send é síncrono (envio manual).
type OrderPrinter interface {
	Notify(ctx context.Context, order domain.Order)
	Send(ctx context.Context, content string) error
}

type adminPrintSettingsRequest struct {
	URL        *string `json:"url"`
	Active     *bool   `json:"active"`
	Token      *string `json:"token"`
	ClearToken *bool   `json:"clearToken"`
}

type adminPrintSettingsResponse struct {
	URL             string `json:"url"`
	Active          bool   `json:"active"`
	TokenConfigured bool   `json:"tokenConfigured"`
	CreatedAt       string `json:"createdAt"`
	UpdatedAt       string `json:"updatedAt"`
}

type adminPrintResultResponse struct {
	OrderNumber int64  `json:"orderNumber"`
	Status      string `json:"status"`
	PrintedAt   string `json:"printedAt"`
}

func handleAdminGetPrint(service AdminPrintService, logger *slog.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if service == nil {
			writeUnconfigured(w, r, logger, "admin print service")
			return
		}
		settings, err := service.Get(r.Context())
		if err != nil {
			writeError(w, r, logger, err)
			return
		}
		writeJSON(w, http.StatusOK, adminItemEnvelope[adminPrintSettingsResponse]{Data: newAdminPrintSettingsResponse(settings)})
	}
}

func handleAdminUpdatePrint(service AdminPrintService, logger *slog.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if service == nil {
			writeUnconfigured(w, r, logger, "admin print service")
			return
		}
		var request adminPrintSettingsRequest
		if err := decodeAdminRequest(w, r, &request); err != nil {
			writeError(w, r, logger, err)
			return
		}
		actor, ok := adminFromContext(r.Context())
		if !ok {
			writeError(w, r, logger, domain.ErrUnauthorized)
			return
		}
		patch := domain.PrintSettingsPatch{
			URL:        request.URL,
			Active:     request.Active,
			Token:      request.Token,
			ClearToken: request.ClearToken,
		}
		settings, err := service.Update(r.Context(), actor.ID, patch)
		if err != nil {
			writeError(w, r, logger, err)
			return
		}
		writeJSON(w, http.StatusOK, adminItemEnvelope[adminPrintSettingsResponse]{Data: newAdminPrintSettingsResponse(settings)})
	}
}

// handleAdminPrintOrder reenvia manualmente um pedido já persistido para a
// extensão. A falha externa não altera o pedido e não pode virar erro interno
// monitorado: por isso o mapeamento de erro é próprio.
func handleAdminPrintOrder(orders AdminOrderService, printer OrderPrinter, logger *slog.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if orders == nil || printer == nil {
			writeUnconfigured(w, r, logger, "order printer")
			return
		}
		order, err := orders.Get(r.Context(), chi.URLParam(r, "id"))
		if err != nil {
			writeError(w, r, logger, err)
			return
		}
		if err := printer.Send(r.Context(), service.BuildPrintContent(order)); err != nil {
			writePrintError(w, r, logger, err)
			return
		}
		writeJSON(w, http.StatusOK, adminItemEnvelope[adminPrintResultResponse]{Data: adminPrintResultResponse{
			OrderNumber: order.Number,
			Status:      "sent",
			PrintedAt:   formatAdminTime(time.Now().UTC()),
		}})
	}
}

// writePrintError traduz falhas da extensão sem acionar o reporter de 5xx:
// impressora offline ou mal configurada é operação, não bug da API. Qualquer
// outro erro (por exemplo, leitura da configuração) segue o fluxo normal.
func writePrintError(w http.ResponseWriter, r *http.Request, logger *slog.Logger, err error) {
	status := http.StatusBadGateway
	body := errorBody{
		Code:    codePrintFailed,
		Message: "Não foi possível imprimir o pedido. Verifique a impressora e tente novamente.",
	}
	switch {
	case errors.Is(err, domain.ErrPrintNotConfigured):
		status = http.StatusConflict
		body = errorBody{
			Code:    codePrintNotConfigured,
			Message: "A impressão não está configurada ou está desativada.",
		}
	case errors.Is(err, domain.ErrPrintTimeout):
		status = http.StatusGatewayTimeout
		body = errorBody{
			Code:    codePrintTimeout,
			Message: "A impressora demorou demais para responder. Tente novamente.",
		}
	case errors.Is(err, domain.ErrPrintUnauthorized):
		status = http.StatusBadGateway
		body = errorBody{
			Code:    codePrintUnauthorized,
			Message: "A extensão recusou o token de autenticação. Confira o token em Integrações → Impressão.",
		}
	case !errors.Is(err, domain.ErrPrintFailed):
		writeError(w, r, logger, err)
		return
	}
	if logger != nil {
		// Só a categoria é registrada: o conteúdo do pedido tem dados pessoais.
		logger.Warn("print delivery failed", "reason", printFailureReason(err))
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, status, errorEnvelope{Error: body})
}

func printFailureReason(err error) string {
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

func newAdminPrintSettingsResponse(settings domain.PrintSettings) adminPrintSettingsResponse {
	return adminPrintSettingsResponse{
		URL:             settings.URL,
		Active:          settings.Active,
		TokenConfigured: settings.Token != "",
		CreatedAt:       formatAdminTime(settings.CreatedAt),
		UpdatedAt:       formatAdminTime(settings.UpdatedAt),
	}
}
