package domain

import (
	"net/url"
	"strings"
	"time"
)

// MaxPrintURLLength limita o endpoint de impressão configurado. Como no
// webhook de notificações, qualquer esquema absoluto é aceito; a extensão local
// é a responsável por falar com a impressora.
const MaxPrintURLLength = 2048

// PrintSettings é a configuração da integração de impressão. O conteúdo enviado
// contém dados do pedido (incluindo telefone e endereço), por isso a tela é
// restrita a owner e a auditoria guarda apenas se a URL está preenchida.
type PrintSettings struct {
	URL       string
	Active    bool
	Token     string
	CreatedAt time.Time
	UpdatedAt time.Time
}

// Validate confere o endpoint antes de gravar. Uma integração inativa pode ser
// salva sem URL, permitindo desligar a impressão sem perder a configuração.
func (s PrintSettings) Validate() error {
	value := strings.TrimSpace(s.URL)
	if err := validateIntegrationToken(s.Token); err != nil {
		return err
	}
	if s.Active && value == "" {
		return invalid("url", CodeRequired, "is required when print webhook is active")
	}
	if value == "" {
		return nil
	}
	if err := validateMaxLength("url", value, MaxPrintURLLength); err != nil {
		return err
	}

	parsed, err := url.Parse(value)
	if err != nil || parsed.Scheme == "" {
		return invalid("url", CodeInvalid, "must be an absolute URL with a scheme")
	}
	return nil
}

// PrintSettingsPatch contém apenas os campos editáveis pelo painel. Token nil
// preserva o segredo atual; ClearToken remove o token gravado.
type PrintSettingsPatch struct {
	URL        *string
	Active     *bool
	Token      *string
	ClearToken *bool
}

// Empty indica que o PATCH não trouxe nenhum campo conhecido.
func (p PrintSettingsPatch) Empty() bool {
	return p.URL == nil && p.Active == nil && p.Token == nil && p.ClearToken == nil
}

// Apply devolve a configuração resultante sem alterar a atual.
func (p PrintSettingsPatch) Apply(current PrintSettings) PrintSettings {
	updated := current
	if p.URL != nil {
		updated.URL = strings.TrimSpace(*p.URL)
	}
	applyBool(p.Active, &updated.Active)
	updated.Token = applyIntegrationToken(current.Token, p.Token, p.ClearToken)
	return updated
}
