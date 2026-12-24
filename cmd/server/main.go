package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/AAAAAAlon/friend-circle/internal/api"
	"github.com/AAAAAAlon/friend-circle/internal/config"
	"github.com/AAAAAAlon/friend-circle/internal/store"
)

func main() {
	// 第一步：读配置（环境变量 → 默认值兜底）
	cfg, err := config.Load()
	if err != nil {
		slog.Error("load config failed", "error", err)
		os.Exit(1)
	}
	if cfg.FriendsURL == "" {
		slog.Warn("未配置 FRIENDS_URL，友链同步功能不可用（POST /v1/friends/sync 将返回 503）")
	}
	// 第二步：开数据库
	db, err := store.Open(cfg.DBPath)
	if err != nil {
		slog.Error("open db failed", "error", err)
		os.Exit(1)
	}
	sqlDB, err := db.DB()
	if err != nil {
		slog.Error("get underlying sql.DB failed", "error", err)
	}
	defer func() {
		_ = sqlDB.Close() // 下划线 = 明确告诉编译器"我知道有返回值，故意不要"
	}()
	// 第三步：装配路由（NewRouter 内部会自己 NewHandler）
	h := api.NewHandler(db, cfg.FriendsURL)
	router := api.NewRouter(h)
	// 第四步：包一层标准库 http.Server（比直接 router.Run 更可控）
	srv := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           router,
		ReadHeaderTimeout: 10 * time.Second,
	}

	// 第五步：注册"收到停机信号时取消 ctx"——这是优雅停机的开关
	// 捕获 SIGINT（Ctrl+C）和 SIGTERM（kill / systemctl stop），任一到来就取消 ctx
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop() // 兜底：main 结束时取消信号订阅，防 goroutine 泄漏
	// 第六步：在单独的 goroutine（协程）里启动监听
	go func() {
		slog.Info("start http server", "addr", cfg.HTTPAddr)

		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			// http.ErrServerClosed 是我们主动 Shutdown 时返回的"错误"——属于正常路径，不算故障
			// errors.Is 走错误链匹配：%w 包装过的错误也能识别
			slog.Error("server error", "error", err)
			os.Exit(1)
		}
	}()
	// 第七步：阻塞在这里等停机信号
	<-ctx.Done()

	slog.Info("shutdown signal received, draining...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		// 5 秒内没处理完：强制关闭（可能丢少量请求，但保证进程一定退出）
		slog.Error("graceful shutdown failed", "error", err)
		os.Exit(1)
	}

	slog.Info("server stopped gracefully")
}
