// DIコンテナ
// 各層の依存を一箇所で注入する。
// ハンドラが増えた場合、それをContainerに追加し、ハンドラが依存するものをNewで渡す。
package container

import (
	"errors"

	"github.com/re-kousei-s/e-sharp-backend/internal/config"
	"github.com/re-kousei-s/e-sharp-backend/internal/health"
)

// 各ハンドラを持たせる。
type Container struct {
	Health *health.Handler

	closers []func() error
}

// TODO: 将来的に共通インフラ生成時に使うcfgは、現状使っていないのでブランク識別子で一時的に捨てる
func New(_ *config.Config) (*Container, error) {
	c := &Container{}

	// 共通インフラ
	// TODO: 作成して、close登録（DBとか）

	// 各種BCやそのハンドラごとのDI

	// 全体（health）
	c.Health = health.NewHandler() // 確認すべき依存が増えたら、ここで疎通処理（target）を渡す // TODO: 直近だと、DBが増えたらここ更新

	// TODO: ここに各種BCごとのハンドラとそのDIを追加

	return c, nil
}

func (c *Container) Close() error {
	var errs []error
	for i := len(c.closers) - 1; i >= 0; i-- { // 依存してる側から破棄
		errs = append(errs, c.closers[i]())
	}

	return errors.Join(errs...)
}
