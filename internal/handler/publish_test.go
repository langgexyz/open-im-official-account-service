package handler_test

import (
	"bytes"
	"context"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/langgexyz/open-im-official-account-service/internal/handler"
)

type mockOpenIM struct{ called bool }

func (m *mockOpenIM) UploadFile(ctx context.Context, _ string, _ []byte, _ string) (string, error) {
	m.called = true
	return "https://oss.example.com/file.jpg", nil
}
func (m *mockOpenIM) SendGroupMessage(ctx context.Context, _ string, _ map[string]any) (string, error) {
	return "msg-id-123", nil
}

func TestPublishMissingTitle(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	mock := &mockOpenIM{}
	h := handler.NewPublishHandler(mock)
	r.POST("/biz/articles/publish", h.Publish)

	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	w.WriteField("summary", "some summary")
	// title 故意缺失
	w.Close()

	rec := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/biz/articles/publish", &buf)
	req.Header.Set("Content-Type", w.FormDataContentType())
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}
