package registry

import (
	"context"
	"log"

	clientv3 "go.etcd.io/etcd/client/v3"
	"go.uber.org/zap"
)

const (
	etcdKey  = "/open-im/biz/articles"
	leaseTTL = 30 // 秒
)

// Register 向 etcd 注册服务地址，保持租约续约直到 ctx 取消
func Register(ctx context.Context, etcdAddr, serviceAddr string) error {
	client, err := clientv3.New(clientv3.Config{
		Endpoints: []string{etcdAddr},
		Logger:    zap.NewNop(),
	})
	if err != nil {
		return err
	}
	defer client.Close()

	lease, err := client.Grant(ctx, leaseTTL)
	if err != nil {
		return err
	}

	if _, err = client.Put(ctx, etcdKey, serviceAddr, clientv3.WithLease(lease.ID)); err != nil {
		return err
	}
	log.Printf("registered service at etcd key %s → %s", etcdKey, serviceAddr)

	ch, err := client.KeepAlive(ctx, lease.ID)
	if err != nil {
		return err
	}
	for range ch {
		// 消费续约响应，避免 channel 阻塞
	}
	return nil
}
