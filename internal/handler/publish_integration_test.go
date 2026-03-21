package handler_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/langgexyz/open-im-official-account-service/internal/handler"
	"github.com/langgexyz/open-im-official-account-service/internal/openim"
)

// 集成测试：需要真实 OpenIM
// 运行：go test ./internal/handler/... -run Integration -v
func TestIntegrationPublish(t *testing.T) {
	apiAddr := os.Getenv("OPENIM_API_ADDR")
	token := os.Getenv("OPENIM_ADMIN_TOKEN")
	minio := os.Getenv("MINIO_INTERNAL_ADDR")
	if apiAddr == "" || token == "" {
		t.Skip("OPENIM_API_ADDR / OPENIM_ADMIN_TOKEN not set")
	}

	gin.SetMode(gin.TestMode)
	r := gin.New()
	client := openim.NewClient(apiAddr, token, minio)
	h := handler.NewPublishHandler(client)
	r.POST("/biz/articles/publish", h.Publish)

	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	w.WriteField("title", "集成测试：Hello OpenIM")
	w.WriteField("summary", "这是通过集成测试发布的文章")

	// 封面（小图）
	coverWriter, _ := w.CreateFormFile("cover", "cover.jpg")
	fmt.Fprint(coverWriter, "fake-cover-bytes") // 实际场景用真实图片

	// 正文
	contentWriter, _ := w.CreateFormFile("content", "article.html")
	fmt.Fprint(contentWriter, "<html><body><h1>Hello OpenIM!</h1></body></html>")
	w.Close()

	rec := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/biz/articles/publish", &buf)
	req.Header.Set("Content-Type", w.FormDataContentType())
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d body=%s", rec.Code, rec.Body.String())
	}
	var resp map[string]string
	json.NewDecoder(rec.Body).Decode(&resp)
	if resp["msg_id"] == "" {
		t.Fatal("expected non-empty msg_id")
	}
	t.Logf("publish response msg_id: %s", resp["msg_id"])
}
