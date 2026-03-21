package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/langgexyz/open-im-official-account-service/internal/config"
	"github.com/langgexyz/open-im-official-account-service/internal/registry"
	"github.com/langgexyz/open-im-official-account-service/internal/server"
)

func main() {
	cfg := config.Load()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// 监听系统信号，优雅关闭
	go func() {
		ch := make(chan os.Signal, 1)
		signal.Notify(ch, syscall.SIGINT, syscall.SIGTERM)
		<-ch
		log.Println("shutting down...")
		cancel()
	}()

	// 向 etcd 注册（后台运行，ctx 取消时自动退出）
	go func() {
		if err := registry.Register(ctx, cfg.ETCDAddr, cfg.ListenAddr); err != nil && ctx.Err() == nil {
			log.Printf("warn: etcd registration failed: %v", err)
		}
	}()

	s := server.New(cfg)
	log.Printf("official account service listening on %s", cfg.ListenAddr)
	if err := s.Run(); err != nil {
		log.Fatal(err)
	}
}
