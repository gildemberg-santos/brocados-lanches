package httpapi

import (
	"strings"
	"time"

	"github.com/brocados-lanches/api/internal/domain"
)

// adminLocation é o fuso da operação, usado para interpretar filtros de data
// do painel. Persistência e consulta continuam em UTC.
var adminLocation = loadAdminLocation()

func loadAdminLocation() *time.Location {
	location, err := time.LoadLocation(storeTimezone)
	if err != nil {
		return time.FixedZone(storeTimezone, -3*60*60)
	}
	return location
}

// parseAdminTimeFilter aceita uma data (YYYY-MM-DD), interpretada como o dia
// inteiro em America/Fortaleza, ou um timestamp RFC 3339, preservado como veio.
// O limite superior (`endOfDay`) termina no último instante do dia local para
// incluir o dia inteiro mesmo com milissegundos no banco.
func parseAdminTimeFilter(raw, field string, endOfDay bool) (*time.Time, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, nil
	}

	if len(raw) == len("2006-01-02") {
		if day, err := time.ParseInLocation("2006-01-02", raw, adminLocation); err == nil {
			if endOfDay {
				day = day.AddDate(0, 0, 1).Add(-time.Nanosecond)
			}
			utc := day.UTC()
			return &utc, nil
		}
	}

	parsed, err := time.Parse(time.RFC3339, raw)
	if err != nil {
		return nil, &domain.ValidationError{
			Field:   field,
			Code:    domain.CodeInvalid,
			Message: "must be a date (YYYY-MM-DD) or an RFC 3339 timestamp",
		}
	}
	utc := parsed.UTC()
	return &utc, nil
}
