package domain

import (
	"strings"
	"unicode"
)

// MaxIntegrationTokenLength limita o token de autenticação das integrações de
// saída (webhook de notificações e impressão). O token é opcional: a extensão
// pode rodar sem autenticação e, nesse caso, nenhum cabeçalho é enviado.
const MaxIntegrationTokenLength = 512

// validateIntegrationToken confere o segredo antes de gravar. Espaços e
// caracteres de controle quebrariam o cabeçalho Authorization; o valor nunca é
// registrado em log, auditoria ou resposta da API.
func validateIntegrationToken(token string) error {
	value := strings.TrimSpace(token)
	if value == "" {
		return nil
	}
	if err := validateMaxLength("token", value, MaxIntegrationTokenLength); err != nil {
		return err
	}
	for _, char := range value {
		if unicode.IsSpace(char) || unicode.IsControl(char) {
			return invalid("token", CodeInvalid, "must not contain spaces or control characters")
		}
	}
	return nil
}

// applyIntegrationToken preserva o segredo atual quando o campo não é enviado.
// Remover tem precedência sobre definir, para que um formulário com o campo
// preenchido e "remover" marcado não recrie o token por engano.
func applyIntegrationToken(current string, token *string, clear *bool) string {
	if clear != nil && *clear {
		return ""
	}
	if token != nil {
		if value := strings.TrimSpace(*token); value != "" {
			return value
		}
	}
	return current
}
