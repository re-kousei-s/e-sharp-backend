// サーバアプリケーションのエントリポイントを提供する。
package main

import (
	"fmt"
	"log"

	"github.com/re-kousei-s/e-sharp-backend/internal/config"
	"github.com/re-kousei-s/e-sharp-backend/internal/container"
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
		return fmt.Errorf("faild to load config: %w", err)
	}

	// DIコンテナ
	c, err := container.New(cfg)
	if err != nil {
		return fmt.Errorf("faild to build container: %v", err)
	}
	defer c.Close()

	// ルーティング
	e := router.Register(c.Handlers)

	// 起動
	if err := e.Start(cfg.Addr); err != nil {
		e.Logger.Error("failed to start server", "error", err)
	}

	return nil
}
