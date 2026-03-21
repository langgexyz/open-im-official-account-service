package config

import "os"

type Config struct {
	OpenIMAPIAddr     string // OPENIM_API_ADDR
	OpenIMAdminToken  string // OPENIM_ADMIN_TOKEN
	MinIOInternalAddr string // MINIO_INTERNAL_ADDR，MinIO 内网地址（如 localhost:10005），用于内网上传
	ETCDAddr          string // ETCD_ADDR
	NodeID            string // NODE_ID（本节点 node_id）
	ListenAddr        string // LISTEN_ADDR，默认 127.0.0.1:8081
}

func Load() *Config {
	return &Config{
		OpenIMAPIAddr:     mustEnv("OPENIM_API_ADDR"),
		OpenIMAdminToken:  mustEnv("OPENIM_ADMIN_TOKEN"),
		MinIOInternalAddr: getEnv("MINIO_INTERNAL_ADDR", ""),
		ETCDAddr:          mustEnv("ETCD_ADDR"),
		NodeID:            mustEnv("NODE_ID"),
		ListenAddr:        getEnv("LISTEN_ADDR", "127.0.0.1:8081"),
	}
}

func mustEnv(key string) string {
	v := os.Getenv(key)
	if v == "" {
		panic("missing required env: " + key)
	}
	return v
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
