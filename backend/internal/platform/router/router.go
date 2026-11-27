package router

import (
	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
	"github.com/re-kousei-s/e-sharp-backend/internal/platform/health"
)

type Handlers struct {
	Health *health.Handler
}

func Register(h Handlers) *echo.Echo {
	e := echo.New()

	e.Use(middleware.RequestLogger())
	e.Use(middleware.Recover())

	routing(e, h)

	return e
}

func routing(e *echo.Echo, h Handlers) {
	e.GET("/", h.Health.HelloWorld)
}
