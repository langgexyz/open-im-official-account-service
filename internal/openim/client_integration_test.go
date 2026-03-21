package openim_test

import (
	"context"
	"os"
	"testing"

	"github.com/langgexyz/open-im-official-account-service/internal/openim"
)

// 集成测试：需要设置环境变量
//
//	OPENIM_API_ADDR=http://localhost:10002
//	OPENIM_ADMIN_TOKEN=<admin token>
//	MINIO_INTERNAL_ADDR=localhost:10005   （MinIO 内网地址）
//
// 运行：go test ./internal/openim/... -run Integration -v
func integrationClient(t *testing.T) *openim.Client {
	t.Helper()
	apiAddr := os.Getenv("OPENIM_API_ADDR")
	token := os.Getenv("OPENIM_ADMIN_TOKEN")
	minio := os.Getenv("MINIO_INTERNAL_ADDR")
	if apiAddr == "" || token == "" {
		t.Skip("OPENIM_API_ADDR / OPENIM_ADMIN_TOKEN not set, skipping integration test")
	}
	return openim.NewClient(apiAddr, token, minio)
}

func TestIntegrationUploadFile(t *testing.T) {
	client := integrationClient(t)

	data := []byte("<html><body>Hello OpenIM Article</body></html>")
	url, err := client.UploadFile(context.Background(), "integration-test/article.html", data, "text/html")
	if err != nil {
		t.Fatalf("UploadFile failed: %v", err)
	}
	if url == "" {
		t.Fatal("expected non-empty URL")
	}
	t.Logf("uploaded URL: %s", url)
}

func TestIntegrationSendGroupMessage(t *testing.T) {
	client := integrationClient(t)

	msgID, err := client.SendGroupMessage(context.Background(), "0", map[string]any{
		"content_type": "article",
		"title":        "集成测试文章",
		"cover_url":    "http://localhost:10002/object/test/cover.jpg",
		"summary":      "这是一篇集成测试文章",
		"content_url":  "http://localhost:10002/object/test/article.html",
	})
	if err != nil {
		t.Fatalf("SendGroupMessage failed: %v", err)
	}
	if msgID == "" {
		t.Fatal("expected non-empty serverMsgID")
	}
	t.Logf("sent message ID: %s", msgID)
}
