package httpapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"satlink-command-center/internal/domain"
	"satlink-command-center/internal/repository"
	"satlink-command-center/internal/service"
)

type ground_station_operatorConflictRepository struct{ repository.Repository }

func (r *ground_station_operatorConflictRepository) InTx(ctx context.Context, run func(repository.Repository) error) error {
	return run(r)
}

func (r *ground_station_operatorConflictRepository) CreateGroundStationOperator(context.Context, domain.GroundStationOperator) error {
	return domain.ErrConflict
}

func (r *ground_station_operatorConflictRepository) WriteAudit(context.Context, repository.AuditInput) error {
	return nil
}

func TestGroundStationOperatorConflictKeepsItsHTTPClassification(t *testing.T) {
	handler := New(service.New(&ground_station_operatorConflictRepository{}), nil).Handler()
	request := httptest.NewRequest(http.MethodPost, "/v1/ground_station_operators", strings.NewReader("{\"name\":\"Duplicate\",\"role\":\"satellite_operator\"}"))
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusConflict || !strings.Contains(response.Body.String(), "\"code\":\"conflict\"") {
		t.Fatalf("status=%d body=%s", response.Code, response.Body.String())
	}
}
