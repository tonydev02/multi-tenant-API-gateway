package gatewayhttp

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestProxyAuthorizationRemovesClientRoutingHints(t *testing.T) {
	handler := requireProxyAuthorization()(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		for _, header := range []string{"X-Tenant-ID", "X-Upstream-ID"} {
			if got := r.Header.Get(header); got != "" {
				t.Errorf("%s = %q, want removed", header, got)
			}
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	request := httptest.NewRequest(http.MethodGet, "/api/consumer/proxy/billing", nil)
	request.Header.Set("X-Tenant-ID", "22")
	request.Header.Set("X-Upstream-ID", "attacker-controlled")
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusNoContent)
	}
}
