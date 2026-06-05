package backup

import (
	"context"
	"fmt"
	"reflect"
)

type Service struct {
	engine Engine
}

func NewService(engine Engine) (Contract, error) {
	if engine == nil || (reflect.ValueOf(engine).Kind() == reflect.Ptr && reflect.ValueOf(engine).IsNil()) {
		return nil, fmt.Errorf("backup service requires engine")
	}
	return &Service{engine: engine}, nil
}

func (s *Service) Info(ctx context.Context) (*DatabaseInfo, error) {
	return s.engine.Info(ctx)
}

func (s *Service) Snapshot(ctx context.Context, targetPath string) error {
	return s.engine.Snapshot(ctx, targetPath)
}
