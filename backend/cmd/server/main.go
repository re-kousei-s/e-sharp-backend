// サーバアプリケーションのエントリポイントを提供する。
package main

import (
	"github.com/re-kousei-s/e-sharp-backend/internal/router"
)

func main() {
	e := router.New()

	if err := e.Start(":1323"); err != nil {
		e.Logger.Error("failed to start server", "error", err)
	}
}
