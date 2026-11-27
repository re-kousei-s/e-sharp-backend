// サーバアプリケーションのエントリポイントを提供する。
package main

import (
	"fmt"
	"log"

	"github.com/re-kousei-s/e-sharp-backend/internal/config"
	"github.com/re-kousei-s/e-sharp-backend/internal/platform/health"
	"github.com/re-kousei-s/e-sharp-backend/internal/platform/router"
)

func main() {
	if err := run(); err != nil {
		log.Fatalf("server run error: %v", err) // 内部でExit(1)呼ばれる
	}
}

func run() error {
	// 設定読み込み
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	// TODO: 以下次やる
	e := router.Register(router.Handlers{Health: health.NewHandler()}) // TODO: 一時的に手動DI

	if err := e.Start(cfg.Addr); err != nil {
		e.Logger.Error("failed to start server", "error", err)
	}

	return nil
}
