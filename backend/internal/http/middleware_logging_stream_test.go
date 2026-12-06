package gatewayhttp

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"sync"
	"testing"
	"time"

	"github.com/namta/multi-tenant-api-gateway/backend/internal/auth"
	"github.com/namta/multi-tenant-api-gateway/backend/internal/proxy"
)

type streamingTestResolver struct {
	target url.URL
}

func (r streamingTestResolver) Resolve(int64, string) (url.URL, error) {
	return r.target, nil
}

type flushObservingWriter struct {
	header  http.Header
	status  int
	flushed chan struct{}
}

func (w *flushObservingWriter) Header() http.Header {
	if w.header == nil {
		w.header = make(http.Header)
	}
	return w.header
}

func (w *flushObservingWriter) WriteHeader(status int) {
	if w.status == 0 {
		w.status = status
	}
}

func (w *flushObservingWriter) Write(body []byte) (int, error) {
	if w.status == 0 {
		w.status = http.StatusOK
	}
	return len(body), nil
}

func (w *flushObservingWriter) Flush() {
	select {
	case w.flushed <- struct{}{}:
	default:
	}
}

func TestRequestLoggingPreservesProxyStreamingFlush(t *testing.T) {
	upstreamChunkWritten := make(chan struct{})
	releaseUpstream := make(chan struct{})
	var releaseOnce sync.Once
	unblockUpstream := func() { releaseOnce.Do(func() { close(releaseUpstream) }) }

	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = io.WriteString(w, "first event\n")
		w.(http.Flusher).Flush()
		close(upstreamChunkWritten)
		<-releaseUpstream
	}))
	defer upstream.Close()
	defer unblockUpstream()

	target, err := url.Parse(upstream.URL)
	if err != nil {
		t.Fatalf("parse upstream: %v", err)
	}
	proxyHandler := proxy.NewHandler(streamingTestResolver{target: *target}, time.Second)
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	handler := withRequestLogging(logger, nil)(proxyHandler)
	request := httptest.NewRequest(http.MethodGet, "/api/consumer/proxy/events/stream", nil)
	request = request.WithContext(auth.WithClaims(context.Background(), auth.Claims{TenantID: 1}))
	writer := &flushObservingWriter{flushed: make(chan struct{}, 1)}
	finished := make(chan struct{})
	go func() {
		handler.ServeHTTP(writer, request)
		close(finished)
	}()

	select {
	case <-upstreamChunkWritten:
	case <-time.After(time.Second):
		t.Fatal("upstream did not send its first event")
	}
	select {
	case <-writer.flushed:
	case <-time.After(time.Second):
		t.Fatal("gateway did not flush the upstream event to the downstream writer")
	}

	unblockUpstream()
	select {
	case <-finished:
	case <-time.After(time.Second):
		t.Fatal("proxy handler did not finish after upstream release")
	}
}
