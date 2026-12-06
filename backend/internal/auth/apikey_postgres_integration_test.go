package auth

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/namta/multi-tenant-api-gateway/backend/internal/db"
	"github.com/namta/multi-tenant-api-gateway/backend/internal/tenant"
)

func TestPostgresAPIKeysRemainTenantScoped(t *testing.T) {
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
	store := NewStore(database)
	suffix := fmt.Sprintf("%d", time.Now().UnixNano())
	tenantA, err := tenantStore.Create(ctx, "Verification A "+suffix, "verification-a-"+suffix)
	if err != nil {
		t.Fatalf("create tenant A: %v", err)
	}
	t.Cleanup(func() {
		if err := tenantStore.Delete(context.Background(), tenantA.ID); err != nil && !errors.Is(err, sql.ErrNoRows) {
			t.Errorf("delete tenant A: %v", err)
		}
	})
	tenantB, err := tenantStore.Create(ctx, "Verification B "+suffix, "verification-b-"+suffix)
	if err != nil {
		t.Fatalf("create tenant B: %v", err)
	}
	t.Cleanup(func() {
		if err := tenantStore.Delete(context.Background(), tenantB.ID); err != nil && !errors.Is(err, sql.ErrNoRows) {
			t.Errorf("delete tenant B: %v", err)
		}
	})

	keyA, err := createVerificationAPIKey(ctx, store, tenantA.ID, "tenant-a")
	if err != nil {
		t.Fatalf("create tenant A key: %v", err)
	}
	keyB, err := createVerificationAPIKey(ctx, store, tenantB.ID, "tenant-b")
	if err != nil {
		t.Fatalf("create tenant B key: %v", err)
	}
	authenticator := NewAPIKeyAuthenticator(store)

	for _, test := range []struct {
		name       string
		rawKey     string
		wantTenant int64
	}{
		{name: "tenant A credential", rawKey: keyA.raw, wantTenant: tenantA.ID},
		{name: "tenant B credential", rawKey: keyB.raw, wantTenant: tenantB.ID},
	} {
		t.Run(test.name, func(t *testing.T) {
			record, err := authenticator.Authenticate(ctx, test.rawKey)
			if err != nil {
				t.Fatalf("authenticate: %v", err)
			}
			if record.TenantID != test.wantTenant {
				t.Fatalf("tenant_id = %d, want %d", record.TenantID, test.wantTenant)
			}
		})
	}

	keysA, err := store.ListAPIKeysByTenant(ctx, tenantA.ID)
	if err != nil {
		t.Fatalf("list tenant A keys: %v", err)
	}
	if len(keysA) != 1 || keysA[0].ID != keyA.id || keysA[0].TenantID != tenantA.ID {
		t.Fatalf("tenant A key list = %+v, want only key %d for tenant %d", keysA, keyA.id, tenantA.ID)
	}

	if err := store.RevokeAPIKey(ctx, tenantA.ID, keyB.id); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("cross-tenant revoke error = %v, want sql.ErrNoRows", err)
	}
	if _, err := authenticator.Authenticate(ctx, keyB.raw); err != nil {
		t.Fatalf("tenant B key stopped working after cross-tenant revoke attempt: %v", err)
	}

	if err := store.RevokeAPIKey(ctx, tenantA.ID, keyA.id); err != nil {
		t.Fatalf("revoke tenant A key: %v", err)
	}
	if _, err := authenticator.Authenticate(ctx, keyA.raw); !errors.Is(err, ErrInvalidAPIKey) {
		t.Fatalf("revoked tenant A key error = %v, want ErrInvalidAPIKey", err)
	}
	if _, err := authenticator.Authenticate(ctx, keyB.raw); err != nil {
		t.Fatalf("tenant B key invalidated with tenant A revocation: %v", err)
	}
}

type verificationAPIKey struct {
	raw string
	id  int64
}

func createVerificationAPIKey(ctx context.Context, store *Store, tenantID int64, name string) (verificationAPIKey, error) {
	raw, prefix, hash, err := GenerateAPIKey()
	if err != nil {
		return verificationAPIKey{}, err
	}
	record, err := store.CreateAPIKey(ctx, tenantID, name, prefix, hash)
	if err != nil {
		return verificationAPIKey{}, err
	}
	return verificationAPIKey{raw: raw, id: record.ID}, nil
}
