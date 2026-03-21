package main

import (
	"context"
	"log"

	"github.com/langgexyz/open-im-official-account-service/internal/config"
	"github.com/langgexyz/open-im-official-account-service/internal/registry"
	"github.com/langgexyz/open-im-official-account-service/internal/server"
)

func main() {
	cfg := config.Load()

	// 向 etcd 注册（后台运行）
	go func() {
		if err := registry.Register(context.Background(), cfg.ETCDAddr, cfg.ListenAddr); err != nil {
			log.Printf("warn: etcd registration failed: %v", err)
		}
	}()

	s := server.New(cfg)
	log.Printf("official account service listening on %s", cfg.ListenAddr)
	if err := s.Run(); err != nil {
		log.Fatal(err)
	}
}
