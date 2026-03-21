package openim_test

import (
	"context"
	"os"
	"testing"

	"github.com/langgexyz/open-im-go-extension/msgext"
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
	path, err := client.UploadFile(context.Background(), "integration-test/article.html", data, "text/html")
	if err != nil {
		t.Fatalf("UploadFile failed: %v", err)
	}
	if path == "" {
		t.Fatal("expected non-empty object path")
	}
	t.Logf("uploaded object path: %s", path)
}

func TestIntegrationSendGroupMessage(t *testing.T) {
	cli := integrationClient(t)
	envelope, err := msgext.NewArticle("集成测试文章", "", "摘要", "articles/test.html").Marshal()
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	msgID, err := cli.SendGroupMessage(context.Background(), "0", string(envelope))
	if err != nil {
		t.Fatalf("SendGroupMessage: %v", err)
	}
	t.Logf("sent message ID: %s", msgID)
}
