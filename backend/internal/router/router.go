// エンドポイントとして公開するものをここで登録
// 公開したいハンドラを作成した場合、それをHandlersに追加し、routing()で登録する。
package router

import (
	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
	"github.com/re-kousei-s/e-sharp-backend/internal/health"
)

type Handlers struct {
	Health *health.Handler
}

func Register(e *echo.Echo, h Handlers) {
	e.Use(middleware.RequestLogger())
	e.Use(middleware.Recover())

	routing(e, h)
}

func routing(e *echo.Echo, h Handlers) {
	hg := e.Group("/health")
	hg.GET("/live", h.Health.Live)
	hg.GET("/ready", h.Health.Ready)
}
