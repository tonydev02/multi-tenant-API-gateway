package gatewayhttp

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestVersionEndpointReturnsOnlyBuildCommit(t *testing.T) {
	for _, test := range []struct {
		name       string
		buildCommit string
		wantCommit string
	}{
		{name: "build metadata", buildCommit: "0123456789abcdef", wantCommit: "0123456789abcdef"},
		{name: "local build fallback", wantCommit: "unknown"},
	} {
		t.Run(test.name, func(t *testing.T) {
			handler := NewRouter(Dependencies{BuildCommit: test.buildCommit})
			request := httptest.NewRequest(http.MethodGet, "/version", nil)
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, request)

			if response.Code != http.StatusOK {
				t.Fatalf("status = %d, want %d", response.Code, http.StatusOK)
			}
			if got := response.Header().Get("Content-Type"); got != "application/json" {
				t.Fatalf("Content-Type = %q, want application/json", got)
			}

			var payload map[string]string
			if err := json.Unmarshal(response.Body.Bytes(), &payload); err != nil {
				t.Fatalf("decode response: %v", err)
			}
			if len(payload) != 1 || payload["commit"] != test.wantCommit {
				t.Fatalf("response = %#v, want only commit %q", payload, test.wantCommit)
			}
		})
	}
}
