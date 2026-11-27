package health

import (
	"net/http"

	"github.com/labstack/echo/v5"
)

type Handler struct{}

func NewHandler() *Handler {
	return &Handler{}
}

// 応答（200）を返せていること自体が生存証明
func (h *Handler) Live(c *echo.Context) error {
	return c.JSON(http.StatusOK, map[string]string{"status": "ok"})
}

// サーバの応答だけでなく、サーバが利用している各種機能・ツール・サービスなどの疎通も見る
func (h *Handler) Ready(c *echo.Context) error {
	return c.JSON(http.StatusOK, map[string]string{"status": "ok"})
}

// TODO: Checkerインターフェースを定義、拡張の余地のある形でHandlerに持たせ、Newしたときに可変長引数で受け取る。
// TODO: Readyではchekrsを全て実行し、結果を返す（成功->200, 失敗->500, そもそもサーバが死んでる->レスポンスなし）
// TODO: 注意点として、checkerの検証には期限をつける、こけた時点で終わらず全部試行すること、レスポンスに情報を入れすぎないこと。
