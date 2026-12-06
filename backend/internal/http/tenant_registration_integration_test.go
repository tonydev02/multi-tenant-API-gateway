package gatewayhttp

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/namta/multi-tenant-api-gateway/backend/internal/auth"
	"github.com/namta/multi-tenant-api-gateway/backend/internal/db"
	"github.com/namta/multi-tenant-api-gateway/backend/internal/tenant"
)

func TestRegisterTenantRollsBackWhenAdminEmailAlreadyExists(t *testing.T) {
	dsn := os.Getenv("GATEWAY_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("set GATEWAY_TEST_DATABASE_URL to a disposable PostgreSQL database")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	database, err := db.Open(ctx, dsn, 2, 1)
	if err != nil {
		t.Fatalf("open test database: %v", err)
	}
	t.Cleanup(func() { _ = database.Close() })
	if err := db.Migrate(ctx, database); err != nil {
		t.Fatalf("migrate test database: %v", err)
	}

	tenantStore := tenant.NewStore(database)
	authStore := auth.NewStore(database)
	suffix := fmt.Sprintf("%d", time.Now().UnixNano())
	adminEmail := "verification-existing-" + suffix + "@example.test"
	existingTenant, err := tenantStore.Create(ctx, "Verification Existing "+suffix, "verification-existing-"+suffix)
	if err != nil {
		t.Fatalf("create existing tenant: %v", err)
	}
	t.Cleanup(func() {
		if err := tenantStore.Delete(context.Background(), existingTenant.ID); err != nil && !errors.Is(err, sql.ErrNoRows) {
			t.Errorf("delete existing tenant: %v", err)
		}
	})
	if _, err := authStore.CreateAdminUser(ctx, existingTenant.ID, adminEmail, "synthetic-test-hash"); err != nil {
		t.Fatalf("create existing admin: %v", err)
	}

	attemptSlug := "verification-attempt-" + suffix
	t.Cleanup(func() {
		attempt, err := tenantStore.GetBySlug(context.Background(), attemptSlug)
		if errors.Is(err, sql.ErrNoRows) {
			return
		}
		if err != nil {
			t.Errorf("lookup attempted tenant for cleanup: %v", err)
			return
		}
		if err := tenantStore.Delete(context.Background(), attempt.ID); err != nil {
			t.Errorf("delete attempted tenant: %v", err)
		}
	})

	body := fmt.Sprintf(`{"tenant_name":"Attempt %s","tenant_slug":%q,"email":%q,"password":"synthetic-verification-password"}`, suffix, attemptSlug, adminEmail)
	request := httptest.NewRequest(http.MethodPost, "/api/admin/tenants/register", strings.NewReader(body))
	response := httptest.NewRecorder()
	registerTenantHandler(authStore).ServeHTTP(response, request)
	if response.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d; body=%s", response.Code, http.StatusBadRequest, response.Body.String())
	}

	if _, err := tenantStore.GetBySlug(ctx, attemptSlug); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("registration left a tenant after admin insert failed: lookup error=%v", err)
	}
}
