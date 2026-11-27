// サーバアプリケーションのエントリポイントを提供する。
package main

import (
	"log"

	"github.com/re-kousei-s/e-sharp-backend/internal/platform/health"
	"github.com/re-kousei-s/e-sharp-backend/internal/platform/router"
)

func main() {
	if err := run(); err != nil {
		log.Fatalf("server run error: %v", err)
	}
}

func run() error {
	// TODO: 以下次やる
	e := router.Register(router.Handlers{Health: health.NewHandler()}) // TODO: 一時的に手動DI

	if err := e.Start(":1323"); err != nil {
		e.Logger.Error("failed to start server", "error", err)
	}

	return nil
}
