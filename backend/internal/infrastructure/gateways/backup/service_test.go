package backup

import (
	"context"
	"errors"
	"testing"
)

type typedNilEngine struct{}

func (e *typedNilEngine) Info(context.Context) (*DatabaseInfo, error) {
	return nil, errors.New("unused")
}

func (e *typedNilEngine) Snapshot(context.Context, string) error {
	return errors.New("unused")
}

func TestNewServiceRejectsTypedNilEngine(t *testing.T) {
	t.Parallel()

	var engine *typedNilEngine
	if _, err := NewService(engine); err == nil {
		t.Fatal("expected typed nil engine to be rejected")
	}
}
