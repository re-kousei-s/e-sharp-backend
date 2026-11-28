// サーバアプリケーションのエントリポイントを提供する。
package main

import (
	"fmt"
	"log"

	"github.com/re-kousei-s/e-sharp-backend/internal/config"
	"github.com/re-kousei-s/e-sharp-backend/internal/container"
	"github.com/re-kousei-s/e-sharp-backend/internal/router"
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
		return fmt.Errorf("failed to load config: %w", err)
	}

	// DIコンテナ
	c, err := container.New(cfg)
	if err != nil {
		return fmt.Errorf("failed to build container: %w", err)
	}
	defer func() {
		if err := c.Close(); err != nil {
			log.Printf("failed to close di container: %v", err)
		}
	}()

	// ルーティング
	e := router.Register(c.Handlers)

	// 起動
	if err := e.Start(cfg.Addr); err != nil {
		return fmt.Errorf("failed to start server: %w", err)
	}

	return nil
}
