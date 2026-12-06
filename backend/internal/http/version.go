package gatewayhttp

import "net/http"

func versionHandler(buildCommit string) http.HandlerFunc {
	if buildCommit == "" {
		buildCommit = "unknown"
	}

	return func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"commit": buildCommit})
	}
}
