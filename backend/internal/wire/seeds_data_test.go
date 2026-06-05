package wire

import (
	"context"
	"errors"
	"testing"

	"cloudpsi-backend/configs"
	"cloudpsi-backend/internal/bootstrap"
)

func TestSeedRuntimeDataWrapsSupplyChainSeedErrors(t *testing.T) {
	expected := errors.New("seed failed")
	deps := testApplicationDeps(&configs.Config{})
	deps.seedSupplyChain = func(context.Context, bootstrap.SupplyChainSeedRepos) error {
		return expected
	}

	err := seedRuntimeData(context.Background(), deps, repositorySet{})
	if !errors.Is(err, expected) {
		t.Fatalf("expected wrapped seed error, got %v", err)
	}
	if err.Error() != "seed supply chain data failed: seed failed" {
		t.Fatalf("unexpected seed error: %v", err)
	}
}
