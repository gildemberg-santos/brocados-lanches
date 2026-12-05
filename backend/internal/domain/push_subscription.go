package domain

import (
	"net/url"
	"strings"
	"time"
)

const (
	PushSubscriptionKindAdmin  = "admin"
	PushSubscriptionKindPublic = "public"

	MaxPushEndpointLength = 2048
	MaxPushKeyLength      = 512
)

// PushSubscription guarda a inscrição Web Push de um navegador. O endpoint e
// as chaves são dados sensíveis do dispositivo; nunca entram em log nem em
// resposta de listagem pública.
type PushSubscription struct {
	ID string

	Kind string

	// AdminUserID identifica o operador dono da inscrição administrativa.
	AdminUserID string

	// AccessTokenHash vincula a inscrição pública ao token de histórico
	// (D-041). Só o hash é persistido, nunca o token.
	AccessTokenHash string

	Endpoint string
	P256DH   string
	Auth     string

	CreatedAt     time.Time
	UpdatedAt     time.Time
	LastSuccessAt *time.Time
	LastErrorAt   *time.Time
}

// PushSubscriptionInput é o payload recebido do navegador.
type PushSubscriptionInput struct {
	Endpoint string
	Keys     PushSubscriptionKeys
}

// PushSubscriptionKeys são as chaves geradas pelo navegador.
type PushSubscriptionKeys struct {
	P256DH string
	Auth   string
}

// Validate confere forma e tamanho. A URL pode ser qualquer endpoint HTTPS
// absoluto aceito pelo navegador; em desenvolvimento também aceita HTTP.
func (i PushSubscriptionInput) Validate() error {
	endpoint := strings.TrimSpace(i.Endpoint)
	if endpoint == "" {
		return invalid("endpoint", CodeRequired, "is required")
	}
	if err := validateMaxLength("endpoint", endpoint, MaxPushEndpointLength); err != nil {
		return err
	}
	parsed, err := url.Parse(endpoint)
	if err != nil || parsed.Scheme == "" || parsed.Host == "" {
		return invalid("endpoint", CodeInvalid, "must be an absolute URL")
	}
	if parsed.Scheme != "https" && parsed.Scheme != "http" {
		return invalid("endpoint", CodeInvalid, "must use http or https")
	}
	if strings.TrimSpace(i.Keys.P256DH) == "" {
		return invalid("keys.p256dh", CodeRequired, "is required")
	}
	if err := validateMaxLength("keys.p256dh", i.Keys.P256DH, MaxPushKeyLength); err != nil {
		return err
	}
	if strings.TrimSpace(i.Keys.Auth) == "" {
		return invalid("keys.auth", CodeRequired, "is required")
	}
	if err := validateMaxLength("keys.auth", i.Keys.Auth, MaxPushKeyLength); err != nil {
		return err
	}
	return nil
}

// Normalize devolve uma cópia com campos aparados.
func (i PushSubscriptionInput) Normalize() PushSubscriptionInput {
	return PushSubscriptionInput{
		Endpoint: strings.TrimSpace(i.Endpoint),
		Keys: PushSubscriptionKeys{
			P256DH: strings.TrimSpace(i.Keys.P256DH),
			Auth:   strings.TrimSpace(i.Keys.Auth),
		},
	}
}

// PushMessage é o conteúdo mínimo enviado ao navegador. Sem PII.
type PushMessage struct {
	Title string `json:"title"`
	Body  string `json:"body"`
	URL   string `json:"url"`
	Tag   string `json:"tag"`
}
