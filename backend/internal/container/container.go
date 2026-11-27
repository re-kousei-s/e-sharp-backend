package container

import (
	"github.com/re-kousei-s/e-sharp-backend/internal/config"
	"github.com/re-kousei-s/e-sharp-backend/internal/platform/health"
	"github.com/re-kousei-s/e-sharp-backend/internal/platform/router"
)

type Container struct {
	Handlers router.Handlers

	closers []func() error
}

func New(cfg *config.Config) (*Container, error) {
	return &Container{
		Handlers: router.Handlers{
			Health: health.NewHandler(),
		},
	}, nil

}

func (c *Container) Close() {
	for i := len(c.closers) - 1; i >= 0; i-- { // 依存してる側から破棄
		_ = c.closers[i]()
	}
}
