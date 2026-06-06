package activation

import (
	"context"
	"path/filepath"
	"testing"

	"cloudpsi-backend/internal/domain/repositories"
	sqlitepersist "cloudpsi-backend/internal/infrastructure/gateways/persistence/sqlite"
	"gorm.io/gorm"
)

func TestActivateSavesLicenseAndChecksState(t *testing.T) {
	t.Parallel()

	db, q := openActivationTestDB(t)
	defer closeActivationTestDB(t, db)

	client := &fakeClient{
		activateResult: &ActivationResult{
			LicenseKey:  "LIC-CLOUDPSI-123456",
			ProjectSlug: "cloudpsi",
			ExpiresAt:   "2027-01-01T00:00:00Z",
		},
		verifyState: "ACTIVE",
	}
	service := NewWithClient(q, Config{
		Enabled:          true,
		ServerURL:        "https://guard.example.com",
		ProjectSlug:      "cloudpsi",
		ComponentSlug:    "backend",
		PublicKeyPEM:     "-----BEGIN PUBLIC KEY-----\nabc\n-----END PUBLIC KEY-----",
		AllowSystemTrust: true,
	}, client)

	status, err := service.Activate(context.Background(), ActivateParams{
		Code:         "CDK-001",
		Organization: "CloudPSI Test",
		Email:        "admin@example.com",
		UpdatedBy:    "owner-1",
	})
	if err != nil {
		t.Fatalf("activate: %v", err)
	}

	if !status.Enabled || !status.Activated || !status.Verifiable {
		t.Fatalf("expected enabled activated verifiable status, got %#v", status)
	}
	if status.State != "ACTIVE" {
		t.Fatalf("expected ACTIVE state, got %q", status.State)
	}
	if status.LicenseKeySuffix != "123456" {
		t.Fatalf("unexpected license suffix: %q", status.LicenseKeySuffix)
	}
	if status.ExpiresAt != "2027-01-01T00:00:00Z" {
		t.Fatalf("unexpected expires_at: %q", status.ExpiresAt)
	}
	if status.UpdatedBy != "owner-1" {
		t.Fatalf("unexpected updated_by: %q", status.UpdatedBy)
	}
	if client.activateCalls != 1 || client.verifyCalls != 1 {
		t.Fatalf("expected one activate and one verify, got %d/%d", client.activateCalls, client.verifyCalls)
	}

	loaded, err := service.Status(context.Background())
	if err != nil {
		t.Fatalf("status: %v", err)
	}
	if loaded.State != "ACTIVE" || loaded.LicenseKeySuffix != "123456" {
		t.Fatalf("expected persisted active state, got %#v", loaded)
	}
}

func TestActivateWithoutPublicKeyKeepsLicenseButMarksVerificationUnavailable(t *testing.T) {
	t.Parallel()

	db, q := openActivationTestDB(t)
	defer closeActivationTestDB(t, db)

	client := &fakeClient{
		activateResult: &ActivationResult{
			LicenseKey: "LIC-CLOUDPSI-999999",
			ExpiresAt:  "2027-01-01T00:00:00Z",
		},
	}
	service := NewWithClient(q, Config{
		Enabled:          true,
		ServerURL:        "https://guard.example.com",
		ProjectSlug:      "cloudpsi",
		ComponentSlug:    "backend",
		AllowSystemTrust: true,
	}, client)

	status, err := service.Activate(context.Background(), ActivateParams{
		Code:         "CDK-002",
		Organization: "CloudPSI Test",
	})
	if err != nil {
		t.Fatalf("activate: %v", err)
	}

	if !status.Activated || status.Verifiable {
		t.Fatalf("expected activated but not verifiable, got %#v", status)
	}
	if status.ErrorCode != "NEXUS_PUBLIC_KEY_MISSING" {
		t.Fatalf("expected missing public key marker, got %#v", status)
	}
	if client.verifyCalls != 0 {
		t.Fatalf("verification should not run without public key")
	}
}

type fakeClient struct {
	activateResult *ActivationResult
	activateErr    error
	verifyState    string
	verifyErr      error
	activateCalls  int
	verifyCalls    int
}

func (f *fakeClient) Activate(context.Context, ActivateRequest) (*ActivationResult, error) {
	f.activateCalls++
	if f.activateErr != nil {
		return nil, f.activateErr
	}
	return f.activateResult, nil
}

func (f *fakeClient) Verify(context.Context, VerifyRequest) (string, error) {
	f.verifyCalls++
	return f.verifyState, f.verifyErr
}

func openActivationTestDB(t *testing.T) (*gorm.DB, repositories.Querier) {
	t.Helper()
	db, err := sqlitepersist.OpenDB(filepath.Join(t.TempDir(), "activation.db"))
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	if err := sqlitepersist.InitSchema(db); err != nil {
		_ = closeActivationDB(db)
		t.Fatalf("init schema: %v", err)
	}
	return db, sqlitepersist.NewGormQuerier(db)
}

func closeActivationTestDB(t *testing.T, db *gorm.DB) {
	t.Helper()
	if err := closeActivationDB(db); err != nil {
		t.Fatalf("close db: %v", err)
	}
}

func closeActivationDB(db *gorm.DB) error {
	if db == nil {
		return nil
	}
	sqlDB, err := db.DB()
	if err != nil {
		return err
	}
	return sqlDB.Close()
}
