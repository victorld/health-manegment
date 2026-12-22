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

	"github.com/gin-gonic/gin"

	"health-manegment/internal/config"
	"health-manegment/internal/database"
	"health-manegment/internal/router"
)

func main() {
	cfg := config.Load()

	if err := cfg.EnsureDirs(); err != nil {
		slog.Error("初始化数据目录失败", "error", err)
		os.Exit(1)
	}
	db, err := database.Init(cfg.DBPath, cfg.InitAccountUsername, cfg.InitAccountPassword)
	if err != nil {
		slog.Error("初始化数据库失败", "error", err)
		os.Exit(1)
	}

	gin.SetMode(gin.ReleaseMode)
	engine := router.New(cfg, db)

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           engine,
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		slog.Info("家庭健康档案服务已启动", "addr", srv.Addr, "db", cfg.DBPath, "upload_dir", cfg.UploadDir)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("服务启动失败", "error", err)
			os.Exit(1)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	slog.Info("正在关闭服务...")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		slog.Error("服务关闭异常", "error", err)
	}
}
