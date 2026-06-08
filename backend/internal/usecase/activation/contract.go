package activation

import (
	"context"
	"time"
)

type Config struct {
	Enabled           bool
	ServerURL         string
	LicenseKey        string
	PublicKeyPEM      string
	ProjectSlug       string
	ComponentSlug     string
	AllowSystemTrust  bool
	PinnedSPKIHashes  []string
	ActivationTimeout time.Duration
	HeartbeatInterval time.Duration
}

type Status struct {
	Enabled          bool      `json:"enabled"`
	Configured       bool      `json:"configured"`
	Activated        bool      `json:"activated"`
	Verifiable       bool      `json:"verifiable"`
	ServerURL        string    `json:"server_url"`
	ProjectSlug      string    `json:"project_slug"`
	ComponentSlug    string    `json:"component_slug"`
	PublicKeyPEM     string    `json:"public_key_pem"`
	AllowSystemTrust bool      `json:"allow_system_trust"`
	PinnedSPKIHashes []string  `json:"pinned_spki_hashes"`
	LicenseKeySuffix string    `json:"license_key_suffix"`
	State            string    `json:"state"`
	ExpiresAt        string    `json:"expires_at"`
	LastCheckedAt    time.Time `json:"last_checked_at"`
	ErrorCode        string    `json:"error_code"`
	ErrorMessage     string    `json:"error_message"`
	UpdatedBy        string    `json:"updated_by"`
	UpdatedByName    string    `json:"updated_by_name,omitempty"`
	UpdatedAt        time.Time `json:"updated_at"`
}

type ConfigSettings struct {
	Enabled          bool     `json:"enabled"`
	ServerURL        string   `json:"server_url"`
	PublicKeyPEM     string   `json:"public_key_pem"`
	ProjectSlug      string   `json:"project_slug"`
	ComponentSlug    string   `json:"component_slug"`
	AllowSystemTrust bool     `json:"allow_system_trust"`
	PinnedSPKIHashes []string `json:"pinned_spki_hashes"`
	UpdatedBy        string   `json:"updated_by"`
}

type ActivateParams struct {
	Code         string
	Organization string
	Email        string
	UpdatedBy    string
}

type Contract interface {
	Status(ctx context.Context) (*Status, error)
	UpdateSettings(ctx context.Context, settings ConfigSettings) (*Status, error)
	Activate(ctx context.Context, params ActivateParams) (*Status, error)
	Check(ctx context.Context, updatedBy string) (*Status, error)
}

type Client interface {
	Activate(ctx context.Context, req ActivateRequest) (*ActivationResult, error)
	Verify(ctx context.Context, req VerifyRequest) (string, error)
}

type ActivateRequest struct {
	ServerURL        string
	Code             string
	Organization     string
	Email            string
	Timeout          time.Duration
	AllowSystemTrust bool
	PinnedSPKIHashes []string
}

type ActivationResult struct {
	LicenseKey  string
	ProjectSlug string
	ExpiresAt   string
}

type VerifyRequest struct {
	ServerURL         string
	LicenseKey        string
	PublicKeyPEM      string
	ProjectSlug       string
	ComponentSlug     string
	HeartbeatInterval time.Duration
	AllowSystemTrust  bool
	PinnedSPKIHashes  []string
}
