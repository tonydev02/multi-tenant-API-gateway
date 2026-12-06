package proxy

import (
	"errors"
	"testing"
)

func TestServiceResolvesUpstreamsPerTenant(t *testing.T) {
	store, err := NewMemoryStoreFromConfig("11:billing=http://tenant-a.example.test/base,22:billing=http://tenant-b.example.test/base")
	if err != nil {
		t.Fatalf("parse upstream mappings: %v", err)
	}
	service := NewService(store)

	for _, test := range []struct {
		name     string
		tenantID int64
		wantHost string
	}{
		{name: "tenant A", tenantID: 11, wantHost: "tenant-a.example.test"},
		{name: "tenant B", tenantID: 22, wantHost: "tenant-b.example.test"},
	} {
		t.Run(test.name, func(t *testing.T) {
			got, err := service.Resolve(test.tenantID, "billing")
			if err != nil {
				t.Fatalf("resolve: %v", err)
			}
			if got.Host != test.wantHost {
				t.Fatalf("upstream host = %q, want %q", got.Host, test.wantHost)
			}
		})
	}

	if _, err := service.Resolve(33, "billing"); !errors.Is(err, ErrUpstreamNotFound) {
		t.Fatalf("unknown tenant error = %v, want ErrUpstreamNotFound", err)
	}
}
