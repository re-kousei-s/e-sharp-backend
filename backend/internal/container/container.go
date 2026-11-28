package container

import (
	"errors"

	"github.com/re-kousei-s/e-sharp-backend/internal/config"
	"github.com/re-kousei-s/e-sharp-backend/internal/health"
	"github.com/re-kousei-s/e-sharp-backend/internal/router"
)

type Container struct {
	Handlers router.Handlers

	closers []func() error
}

func New(cfg *config.Config) (*Container, error) {
	c := &Container{}

	// 共通インフラ
	// TODO: 作成して、close登録（DBとか）

	// DI
	c.Handlers = router.Handlers{
		Health: health.NewHandler(), // TODO: DBが増えたら、ここで疎通処理を渡す
	}

	return c, nil
}

func (c *Container) Close() error {
	var errs []error
	for i := len(c.closers) - 1; i >= 0; i-- { // 依存してる側から破棄
		errs = append(errs, c.closers[i]())
	}

	return errors.Join(errs...)
}
