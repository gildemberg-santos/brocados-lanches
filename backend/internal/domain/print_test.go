package domain

import "testing"

func TestPrintSettingsValidate(t *testing.T) {
	tests := []struct {
		name    string
		config  PrintSettings
		wantErr bool
		field   string
	}{
		{
			name:   "inativa sem url",
			config: PrintSettings{Active: false},
		},
		{
			name:    "ativa sem url",
			config:  PrintSettings{Active: true},
			wantErr: true,
			field:   "url",
		},
		{
			name:   "url http local",
			config: PrintSettings{URL: "http://127.0.0.1:9100/print", Active: true},
		},
		{
			name:   "url https",
			config: PrintSettings{URL: "https://impressora.exemplo.invalid/print", Active: true},
		},
		{
			name:    "url sem esquema",
			config:  PrintSettings{URL: "somente/caminho", Active: true},
			wantErr: true,
			field:   "url",
		},
		{
			name:    "url longa demais",
			config:  PrintSettings{URL: "http://host/" + string(make([]byte, MaxPrintURLLength)), Active: true},
			wantErr: true,
			field:   "url",
		},
		{
			name:    "token inválido",
			config:  PrintSettings{URL: "http://127.0.0.1:9100/print", Active: true, Token: "token com espaço"},
			wantErr: true,
			field:   "token",
		},
		{
			name:   "token válido",
			config: PrintSettings{URL: "http://127.0.0.1:9100/print", Active: true, Token: "segredo-local"},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := test.config.Validate()
			if test.wantErr {
				if err == nil {
					t.Fatal("esperava erro de validação")
				}
				var validation *ValidationError
				if !asValidationError(err, &validation) || validation.Field != test.field {
					t.Fatalf("erro = %v, campo = %q", err, test.field)
				}
				return
			}
			if err != nil {
				t.Fatalf("erro inesperado: %v", err)
			}
		})
	}
}

func TestPrintSettingsPatchApply(t *testing.T) {
	current := PrintSettings{URL: "http://antiga/print", Active: true, Token: "token-atual"}

	inactive := false
	url := "  http://nova:9100/print  "
	token := "  token-novo  "
	updated := PrintSettingsPatch{URL: &url, Active: &inactive, Token: &token}.Apply(current)
	if updated.URL != "http://nova:9100/print" || updated.Active || updated.Token != "token-novo" {
		t.Fatalf("configuração inesperada: %+v", updated)
	}
	if current.URL != "http://antiga/print" || !current.Active || current.Token != "token-atual" {
		t.Fatal("patch não pode alterar a configuração atual")
	}

	if !(PrintSettingsPatch{}).Empty() {
		t.Fatal("patch vazio deveria ser reconhecido")
	}
	if (PrintSettingsPatch{Active: &inactive}).Empty() {
		t.Fatal("patch com active não é vazio")
	}
	clear := true
	if (PrintSettingsPatch{ClearToken: &clear}).Empty() {
		t.Fatal("patch só com clearToken não é vazio")
	}
	if cleared := (PrintSettingsPatch{ClearToken: &clear}).Apply(current); cleared.Token != "" {
		t.Fatalf("token = %q, clearToken deveria remover o segredo", cleared.Token)
	}
}
