package cache

import (
	"fmt"
	"strings"
	"time"
)

type Service struct {
	engine     Engine
	namespace  string
	defaultTTL time.Duration
}

func NewService(engine Engine, namespace string, defaultTTL time.Duration) (Contract, error) {
	if engine == nil {
		return nil, fmt.Errorf("cache service requires engine")
	}
	return &Service{
		engine:     engine,
		namespace:  strings.TrimSpace(namespace),
		defaultTTL: defaultTTL,
	}, nil
}
