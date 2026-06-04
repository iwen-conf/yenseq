package bootstrap

import (
	"fmt"
	"strings"

	"cloudpsi-backend/configs"
)

type Initializer interface {
	Name() string
	Run(*configs.Config) error
}

type InitializerFunc struct {
	name string
	run  func(*configs.Config) error
}

func NewInitializer(name string, run func(*configs.Config) error) Initializer {
	return InitializerFunc{name: strings.TrimSpace(name), run: run}
}

func (i InitializerFunc) Name() string {
	if i.name == "" {
		return "anonymous"
	}
	return i.name
}

func (i InitializerFunc) Run(cfg *configs.Config) error {
	if i.run == nil {
		return nil
	}
	return i.run(cfg)
}

func Run(cfg *configs.Config) error {
	return RunInitializers(cfg)
}

func RunInitializers(cfg *configs.Config, initializers ...Initializer) error {
	for _, initializer := range initializers {
		if initializer == nil {
			continue
		}
		if err := initializer.Run(cfg); err != nil {
			return fmt.Errorf("%s initializer failed: %w", initializer.Name(), err)
		}
	}
	return nil
}
