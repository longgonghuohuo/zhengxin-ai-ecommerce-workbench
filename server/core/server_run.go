package core

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type server interface {
	ListenAndServe() error
	Shutdown(context.Context) error
}

// initServer 启动服务并实现优雅关闭
func initServer(address string, router *gin.Engine, readTimeout, writeTimeout time.Duration) {
	// 基础 context：所有进入请求的 ctx 都从它派生。关停时先 cancel 它，
	// 让长连接处理器（SSE 流 / 反向 WebSocket 的 Run 循环，均 select ctx.Done()）立即收尾，
	// 使 srv.Shutdown 能在超时前正常排空——否则长连接永不空闲，每次关停都会
	// "context deadline exceeded" 并打 fatal。
	baseCtx, cancelBase := context.WithCancel(context.Background())
	defer cancelBase()

	// 创建服务
	srv := &http.Server{
		Addr:           address,
		Handler:        router,
		ReadTimeout:    readTimeout,
		WriteTimeout:   writeTimeout,
		MaxHeaderBytes: 1 << 20,
		BaseContext:    func(net.Listener) context.Context { return baseCtx },
	}

	// 在goroutine中启动服务
	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			fmt.Printf("listen: %s\n", err)
			zap.L().Error("server启动失败", zap.Error(err))
			os.Exit(1)
		}
	}()

	// 等待中断信号以优雅地关闭服务器
	quit := make(chan os.Signal, 1)
	// kill (无参数) 默认发送 syscall.SIGTERM
	// kill -2 发送 syscall.SIGINT
	// kill -9 发送 syscall.SIGKILL，但是无法被捕获，所以不需要添加
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	zap.L().Info("关闭WEB服务...")

	// 先取消基础 context：通知所有长连接处理器（SSE / 反向 WS）尽快退出，
	// 它们退出后下面的 Shutdown 才能快速排空连接。
	cancelBase()

	// 设置 10 秒超时（给在飞请求一点收尾时间；正常情况下取消 baseCtx 后会立即排空）
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		// 超时不再视为 fatal：降级为 error 并强制关闭剩余连接，让进程正常退出。
		zap.L().Error("WEB服务优雅关闭超时，强制关闭剩余连接", zap.Error(err))
		_ = srv.Close()
		return
	}

	zap.L().Info("WEB服务已关闭")
}
