package gatewayhttp

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/namta/multi-tenant-api-gateway/backend/internal/metrics"
)

func TestUnauthenticatedRequestCannotSpoofTenantMetrics(t *testing.T) {
	service := metrics.NewService()
	handler := NewRouter(Dependencies{Metrics: service})

	request := httptest.NewRequest(http.MethodGet, "/api/consumer/whoami", nil)
	request.Header.Set(gatewayTenantIDHeader, "42")
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusUnauthorized)
	}
	if got := service.Summary(42).TotalRequests; got != 0 {
		t.Fatalf("spoofed tenant request count = %d, want 0", got)
	}
}
