package activation

import (
	"context"
	"path/filepath"
	"reflect"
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

func TestPageSettingsDriveActivationRequests(t *testing.T) {
	t.Parallel()

	db, q := openActivationTestDB(t)
	defer closeActivationTestDB(t, db)

	client := &fakeClient{
		activateResult: &ActivationResult{
			LicenseKey: "LIC-CLOUDPSI-PAGE",
			ExpiresAt:  "2027-01-01T00:00:00Z",
		},
		verifyState: "ACTIVE",
	}
	service := NewWithClient(q, Config{}, client)

	status, err := service.UpdateSettings(context.Background(), ConfigSettings{
		Enabled:          true,
		ServerURL:        "https://page-guard.example.com/",
		PublicKeyPEM:     "-----BEGIN PUBLIC KEY-----\npage\n-----END PUBLIC KEY-----",
		ProjectSlug:      "page-project",
		ComponentSlug:    "page-component",
		AllowSystemTrust: false,
		PinnedSPKIHashes: []string{"pin-a", "pin-b"},
		UpdatedBy:        "owner-1",
	})
	if err != nil {
		t.Fatalf("update settings: %v", err)
	}
	if !status.Enabled || !status.Configured {
		t.Fatalf("expected enabled configured status, got %#v", status)
	}
	if status.ServerURL != "https://page-guard.example.com" || status.ProjectSlug != "page-project" || status.ComponentSlug != "page-component" {
		t.Fatalf("unexpected status config: %#v", status)
	}

	if _, err := service.Activate(context.Background(), ActivateParams{
		Code:         "CDK-PAGE",
		Organization: "CloudPSI Test",
		UpdatedBy:    "owner-1",
	}); err != nil {
		t.Fatalf("activate: %v", err)
	}

	if client.lastActivate.ServerURL != "https://page-guard.example.com" {
		t.Fatalf("activation did not use page server url: %#v", client.lastActivate)
	}
	if client.lastActivate.AllowSystemTrust {
		t.Fatalf("activation did not use page trust setting: %#v", client.lastActivate)
	}
	if !reflect.DeepEqual(client.lastActivate.PinnedSPKIHashes, []string{"pin-a", "pin-b"}) {
		t.Fatalf("activation did not use page pins: %#v", client.lastActivate.PinnedSPKIHashes)
	}
	if client.lastVerify.ProjectSlug != "page-project" || client.lastVerify.ComponentSlug != "page-component" {
		t.Fatalf("verification did not use page project config: %#v", client.lastVerify)
	}
}

type fakeClient struct {
	activateResult *ActivationResult
	activateErr    error
	verifyState    string
	verifyErr      error
	activateCalls  int
	verifyCalls    int
	lastActivate   ActivateRequest
	lastVerify     VerifyRequest
}

func (f *fakeClient) Activate(_ context.Context, req ActivateRequest) (*ActivationResult, error) {
	f.activateCalls++
	f.lastActivate = req
	if f.activateErr != nil {
		return nil, f.activateErr
	}
	return f.activateResult, nil
}

func (f *fakeClient) Verify(_ context.Context, req VerifyRequest) (string, error) {
	f.verifyCalls++
	f.lastVerify = req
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
