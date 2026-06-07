package main

import (
	"testing"
	"time"
)

func TestStartupTimeoutDefault(t *testing.T) {
	t.Setenv(startupTimeoutEnv, "")

	if got := startupTimeout(); got != defaultStartupTimeout {
		t.Fatalf("expected default startup timeout %s, got %s", defaultStartupTimeout, got)
	}
}

func TestStartupTimeoutFromEnv(t *testing.T) {
	t.Setenv(startupTimeoutEnv, "20m")

	if got := startupTimeout(); got != 20*time.Minute {
		t.Fatalf("expected env startup timeout 20m, got %s", got)
	}
}

func TestStartupTimeoutInvalidEnvFallsBackToDefault(t *testing.T) {
	t.Setenv(startupTimeoutEnv, "0s")

	if got := startupTimeout(); got != defaultStartupTimeout {
		t.Fatalf("expected invalid env to fall back to %s, got %s", defaultStartupTimeout, got)
	}
}
