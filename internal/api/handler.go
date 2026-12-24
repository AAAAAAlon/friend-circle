package api

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/AAAAAAlon/friend-circle/internal/store"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type Handler struct {
	db        *gorm.DB
	friends   *store.FriendStore
	friendURL string
}

func NewHandler(db *gorm.DB, friendURL string) *Handler {
	return &Handler{
		db:        db,
		friends:   store.NewFriendStore(db),
		friendURL: friendURL,
	}
}

// healthz 处理 GET /healthz。
// 【首次出现的语法】(h *Handler) 叫“方法接收者”：表示这个函数挂在 *Handler 类型上，
// 函数体里可以用 h 访问 Handler 的字段（类似 PHP 的 $this，但 h 只是普通参数名，叫别的也行）。
// 接收者用指针 *Handler：方法要读取共享的数据库句柄，且避免大结构体被拷贝一份。
func (h *Handler) healthz(c *gin.Context) {
	// c.Request.Context() 取出当前 HTTP 请求自带的上下文（客户端断连时它会自动取消）
	// context.WithTimeout 基于它再叠一个 2 秒超时：探测数据库最多等 2 秒，不无限期卡住请求
	ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
	defer cancel() // defer：延迟执行——本函数返回前（无论正常返回还是出错）都会调用 cancel() 释放定时器资源

	// GORM 自己没有 Ping 方法，要从它底层取出 *sql.DB 连接池句柄再探测
	sqlDB, err := h.db.DB()
	if err != nil || sqlDB.PingContext(ctx) != nil {
		// 内部日志记录详细原因（error 细节可以进日志，方便排查）
		slog.Warn("health check database ping failed", "error", err)
		// 对外响应只给笼统状态，绝不把数据库内部错误原文吐给浏览器（安全原则）
		c.JSON(http.StatusServiceUnavailable, gin.H{"status": "unavailable"}) // 503
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "ok"}) // 200
}

func (h *Handler) listArticles(c *gin.Context) {
	articles := make([]Article, 0)
	c.JSON(http.StatusOK, ArticleListResponse{
		Articles:   articles,
		NextCursor: "",
	})
}
