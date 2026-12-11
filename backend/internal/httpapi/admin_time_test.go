package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
	"time"

	"github.com/brocados-lanches/api/internal/domain"
)

func TestParseAdminTimeFilter(t *testing.T) {
	startOfDay := time.Date(2026, 11, 22, 3, 0, 0, 0, time.UTC)
	endOfDay := time.Date(2026, 11, 24, 2, 59, 59, 999999999, time.UTC)

	tests := []struct {
		name     string
		raw      string
		endOfDay bool
		want     *time.Time
		wantErr  bool
	}{
		{name: "vazio", raw: ""},
		{name: "data vira início do dia local", raw: "2026-11-22", want: &startOfDay},
		{name: "data final vira último instante do dia local", raw: "2026-11-23", endOfDay: true, want: &endOfDay},
		{name: "RFC 3339 é preservado em UTC", raw: "2026-11-22T00:00:00Z", want: timePtr(time.Date(2026, 11, 22, 0, 0, 0, 0, time.UTC))},
		{name: "RFC 3339 com fuso é convertido", raw: "2026-11-22T00:00:00-03:00", want: &startOfDay},
		{name: "data inexistente", raw: "2026-02-30", wantErr: true},
		{name: "texto livre", raw: "ontem", wantErr: true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := parseAdminTimeFilter(test.raw, "from", test.endOfDay)
			if test.wantErr {
				var validation *domain.ValidationError
				if err == nil || !errors.As(err, &validation) || validation.Field != "from" {
					t.Fatalf("err = %v, want validation error em from", err)
				}
				return
			}
			if err != nil {
				t.Fatalf("parseAdminTimeFilter() error = %v", err)
			}
			if test.want == nil {
				if got != nil {
					t.Fatalf("got = %v, want nil", got)
				}
				return
			}
			if got == nil || !got.Equal(*test.want) {
				t.Fatalf("got = %v, want %v", got, test.want)
			}
		})
	}
}

func TestAdminListOrdersFiltersByLocalDay(t *testing.T) {
	orders := &fakeAdminOrdersHandlerService{item: domain.NewAdminOrderListItem(adminOrderDetailFixture())}
	router := newAdminOrdersTestRouter(newAdminOperatorAuth(), orders)

	response := httptest.NewRecorder()
	router.ServeHTTP(response, newAdminRequest(http.MethodGet,
		"/api/v1/admin/orders?from=2026-11-22&to=2026-11-23", ""))

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body = %s", response.Code, response.Body.String())
	}
	wantFrom := time.Date(2026, 11, 22, 3, 0, 0, 0, time.UTC)
	wantTo := time.Date(2026, 11, 24, 2, 59, 59, 999999999, time.UTC)
	if orders.query.From == nil || !orders.query.From.Equal(wantFrom) {
		t.Errorf("from = %v, want %v", orders.query.From, wantFrom)
	}
	if orders.query.To == nil || !orders.query.To.Equal(wantTo) {
		t.Errorf("to = %v, want %v", orders.query.To, wantTo)
	}
}

func TestAdminOrderSummaryFiltersByLocalDay(t *testing.T) {
	orders := &fakeAdminOrdersHandlerService{}
	router := newAdminOrdersTestRouter(newAdminOperatorAuth(), orders)

	response := httptest.NewRecorder()
	router.ServeHTTP(response, newAdminRequest(http.MethodGet,
		"/api/v1/admin/orders/summary?from=2026-11-22&to=2026-11-23", ""))

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body = %s", response.Code, response.Body.String())
	}
	wantFrom := time.Date(2026, 11, 22, 3, 0, 0, 0, time.UTC)
	wantTo := time.Date(2026, 11, 24, 2, 59, 59, 999999999, time.UTC)
	if orders.query.From == nil || !orders.query.From.Equal(wantFrom) {
		t.Errorf("from = %v, want %v", orders.query.From, wantFrom)
	}
	if orders.query.To == nil || !orders.query.To.Equal(wantTo) {
		t.Errorf("to = %v, want %v", orders.query.To, wantTo)
	}
}

func TestAdminListAuditLogsFiltersByLocalDay(t *testing.T) {
	users := &fakeAdminUsersHandlerService{}
	router := newAdminUsersTestRouter(newAdminOwnerAuth(), users)

	response := httptest.NewRecorder()
	router.ServeHTTP(response, newAdminRequest(http.MethodGet,
		"/api/v1/admin/audit-logs?from=2026-11-01&to=2026-11-02", ""))

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body = %s", response.Code, response.Body.String())
	}
	wantFrom := time.Date(2026, 11, 1, 3, 0, 0, 0, time.UTC)
	wantTo := time.Date(2026, 11, 3, 2, 59, 59, 999999999, time.UTC)
	if users.auditQuery.From == nil || !users.auditQuery.From.Equal(wantFrom) {
		t.Errorf("from = %v, want %v", users.auditQuery.From, wantFrom)
	}
	if users.auditQuery.To == nil || !users.auditQuery.To.Equal(wantTo) {
		t.Errorf("to = %v, want %v", users.auditQuery.To, wantTo)
	}
}

func TestAdminListOrdersRejectsInvalidLocalDay(t *testing.T) {
	orders := &fakeAdminOrdersHandlerService{}
	router := newAdminOrdersTestRouter(newAdminOperatorAuth(), orders)

	response := httptest.NewRecorder()
	router.ServeHTTP(response, newAdminRequest(http.MethodGet, "/api/v1/admin/orders?to=2026-02-30", ""))

	if response.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status = %d, want 422; body = %s", response.Code, response.Body.String())
	}
	var envelope errorEnvelope
	if err := json.Unmarshal(response.Body.Bytes(), &envelope); err != nil {
		t.Fatalf("decode error: %v", err)
	}
	if len(envelope.Error.Details) != 1 || envelope.Error.Details[0].Field != "to" {
		t.Errorf("details = %+v", envelope.Error.Details)
	}
}

func timePtr(value time.Time) *time.Time { return &value }

// fixtureOrders reproduz apenas número e instante de 26 pedidos do ambiente de
// desenvolvimento, sem nome, telefone, endereço ou qualquer outro dado pessoal.
// A distribuição cobre a virada do dia local: 21 pedidos em 10/12 e 5 em 11/12.
var fixtureOrders = []struct {
	number int
	at     string
}{
	{69, "2026-12-10T22:05:00.109Z"},
	{70, "2026-12-10T22:07:39.079Z"},
	{71, "2026-12-10T22:24:51.058Z"},
	{72, "2026-12-10T22:34:30.460Z"},
	{73, "2026-12-10T22:48:01.244Z"},
	{74, "2026-12-10T23:20:59.723Z"},
	{75, "2026-12-10T23:52:34.771Z"},
	{77, "2026-12-11T00:00:37.203Z"}, // 10/12 21:00 em America/Fortaleza
	{78, "2026-12-11T00:14:04.072Z"},
	{79, "2026-12-11T00:15:35.492Z"},
	{80, "2026-12-11T00:48:26.648Z"},
	{81, "2026-12-11T00:52:13.355Z"},
	{82, "2026-12-11T00:56:13.016Z"},
	{83, "2026-12-11T01:06:40.297Z"},
	{84, "2026-12-11T01:08:10.462Z"},
	{85, "2026-12-11T01:11:33.974Z"},
	{86, "2026-12-11T01:42:00.838Z"},
	{87, "2026-12-11T01:44:28.721Z"},
	{88, "2026-12-11T01:46:31.677Z"},
	{89, "2026-12-11T01:55:05.610Z"},
	{90, "2026-12-11T02:05:26.607Z"}, // 10/12 23:05 em America/Fortaleza
	{91, "2026-12-11T20:56:42.898Z"},
	{92, "2026-12-11T21:41:33.438Z"},
	{93, "2026-12-11T22:12:12.930Z"},
	{94, "2026-12-11T22:37:17.683Z"},
	{95, "2026-12-11T23:16:51.344Z"},
}

// TestAdminDateFilterIsolatesLocalDay aplica os mesmos limites enviados ao
// repositório ($gte from / $lte to) sobre a distribuição real de pedidos. Num
// filtro pelo dia 11/12 no horário de Brasília entram apenas os 5 pedidos da
// noite local; os 14 pedidos de 10/12 entre 21h e 23h59 não podem aparecer.
func TestAdminDateFilterIsolatesLocalDay(t *testing.T) {
	type fixtureOrder struct {
		number int
		at     time.Time
	}
	orders := make([]fixtureOrder, 0, len(fixtureOrders))
	for _, item := range fixtureOrders {
		at, err := time.Parse(time.RFC3339, item.at)
		if err != nil {
			t.Fatalf("fixture %d: %v", item.number, err)
		}
		orders = append(orders, fixtureOrder{number: item.number, at: at})
	}

	inRange := func(fromRaw, toRaw string) []int {
		from, err := parseAdminTimeFilter(fromRaw, "from", false)
		if err != nil {
			t.Fatalf("from %q: %v", fromRaw, err)
		}
		to, err := parseAdminTimeFilter(toRaw, "to", true)
		if err != nil {
			t.Fatalf("to %q: %v", toRaw, err)
		}
		if from == nil || to == nil {
			t.Fatalf("limites vazios para %q..%q", fromRaw, toRaw)
		}
		var numbers []int
		for _, order := range orders {
			if !order.at.Before(*from) && !order.at.After(*to) {
				numbers = append(numbers, order.number)
			}
		}
		return numbers
	}

	tests := []struct {
		name     string
		from, to string
		want     []int
	}{
		{
			name: "dia 10/12 local inclui a noite que já é 11/12 em UTC",
			from: "2026-12-10", to: "2026-12-10",
			want: []int{69, 70, 71, 72, 73, 74, 75, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90},
		},
		{
			name: "dia 11/12 local exclui a madrugada UTC",
			from: "2026-12-11", to: "2026-12-11",
			want: []int{91, 92, 93, 94, 95},
		},
		{
			name: "intervalo de dois dias locais",
			from: "2026-12-10", to: "2026-12-11",
			want: []int{69, 70, 71, 72, 73, 74, 75, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94, 95},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := inRange(test.from, test.to); !slices.Equal(got, test.want) {
				t.Fatalf("pedidos do filtro = %v, want %v", got, test.want)
			}
		})
	}
}
