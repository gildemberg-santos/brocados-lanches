package domain

import "testing"

func TestValidateIntegrationToken(t *testing.T) {
	tests := []struct {
		name    string
		token   string
		wantErr bool
	}{
		{name: "vazio é opcional", token: ""},
		{name: "somente espaços equivale a vazio", token: "   "},
		{name: "token simples", token: "segredo-local"},
		{name: "token com pontuação segura", token: "abc.DEF_123-+/="},
		{name: "espaço no meio", token: "abc def", wantErr: true},
		{name: "quebra de linha", token: "abc\ndef", wantErr: true},
		{name: "caractere de controle", token: "abc\x00def", wantErr: true},
		{name: "longo demais", token: string(make([]byte, MaxIntegrationTokenLength+1)), wantErr: true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := validateIntegrationToken(test.token)
			if !test.wantErr {
				if err != nil {
					t.Fatalf("erro inesperado: %v", err)
				}
				return
			}
			var validation *ValidationError
			if !asValidationError(err, &validation) || validation.Field != "token" {
				t.Fatalf("erro = %v, esperado ValidationError no campo token", err)
			}
		})
	}
}

func TestApplyIntegrationToken(t *testing.T) {
	token := "  novo-token  "
	empty := "   "
	clear := true
	keep := false

	if got := applyIntegrationToken("atual", nil, nil); got != "atual" {
		t.Fatalf("token = %q, esperado manter o atual", got)
	}
	if got := applyIntegrationToken("atual", &token, nil); got != "novo-token" {
		t.Fatalf("token = %q, esperado valor normalizado", got)
	}
	if got := applyIntegrationToken("atual", &empty, nil); got != "atual" {
		t.Fatalf("token = %q, campo vazio deveria preservar o atual", got)
	}
	if got := applyIntegrationToken("atual", nil, &keep); got != "atual" {
		t.Fatalf("token = %q, clear=false deveria preservar o atual", got)
	}
	if got := applyIntegrationToken("atual", &token, &clear); got != "" {
		t.Fatalf("token = %q, clear=true deveria remover mesmo com campo preenchido", got)
	}
}
