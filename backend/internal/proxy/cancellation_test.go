package proxy

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"github.com/namta/multi-tenant-api-gateway/backend/internal/auth"
)

func TestProxyHandlerPropagatesRequestCancellation(t *testing.T) {
	upstreamStarted := make(chan struct{})
	upstreamCanceled := make(chan struct{})
	upstream := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		close(upstreamStarted)
		<-r.Context().Done()
		close(upstreamCanceled)
	}))
	defer upstream.Close()

	target, err := url.Parse(upstream.URL)
	if err != nil {
		t.Fatalf("parse upstream: %v", err)
	}
	requestContext, cancel := context.WithCancel(context.Background())
	defer cancel()
	request := httptest.NewRequest(http.MethodGet, "/api/consumer/proxy/billing", nil)
	request = request.WithContext(auth.WithClaims(requestContext, auth.Claims{TenantID: 1}))
	response := httptest.NewRecorder()
	handlerFinished := make(chan struct{})
	go func() {
		NewHandler(&fakeResolver{url: *target}, time.Second).ServeHTTP(response, request)
		close(handlerFinished)
	}()

	select {
	case <-upstreamStarted:
	case <-time.After(time.Second):
		t.Fatal("proxy did not reach upstream")
	}
	cancel()
	select {
	case <-upstreamCanceled:
	case <-time.After(time.Second):
		t.Fatal("downstream cancellation did not reach upstream")
	}
	select {
	case <-handlerFinished:
	case <-time.After(time.Second):
		t.Fatal("proxy handler did not finish after cancellation")
	}
}
