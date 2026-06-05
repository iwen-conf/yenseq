package storage

import "fmt"

type Service struct {
	engine Engine
}

func NewService(engine Engine) (Contract, error) {
	if engine == nil {
		return nil, fmt.Errorf("storage service requires engine")
	}
	return &Service{engine: engine}, nil
}
