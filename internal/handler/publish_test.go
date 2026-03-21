package handler_test

import (
	"bytes"
	"context"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/langgexyz/open-im-go-extension/msgext"
	"github.com/langgexyz/open-im-official-account-service/internal/handler"
)

type mockOpenIM struct {
	uploadPaths []string
	sentData    string
}

func (m *mockOpenIM) UploadFile(_ context.Context, filename string, _ []byte, _ string) (string, error) {
	m.uploadPaths = append(m.uploadPaths, filename)
	return filename, nil // 返回路径
}

func (m *mockOpenIM) SendGroupMessage(_ context.Context, _ string, data string) (string, error) {
	m.sentData = data
	return "mock-msg-id", nil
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
	w.Close()

	rec := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/biz/articles/publish", &buf)
	req.Header.Set("Content-Type", w.FormDataContentType())
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

func TestPublish_EncodesArticleEnvelope(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	mock := &mockOpenIM{}
	h := handler.NewPublishHandler(mock)
	r.POST("/biz/articles/publish", h.Publish)

	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	w.WriteField("title", "测试文章")
	w.WriteField("summary", "摘要")
	fw, _ := w.CreateFormFile("content", "article.html")
	fw.Write([]byte("<html>content</html>"))
	w.Close()

	rec := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/biz/articles/publish", &buf)
	req.Header.Set("Content-Type", w.FormDataContentType())
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status %d: %s", rec.Code, rec.Body.String())
	}

	// 验证响应包含 msg_id
	var resp map[string]string
	json.NewDecoder(rec.Body).Decode(&resp)
	if resp["msg_id"] == "" {
		t.Fatal("expected non-empty msg_id in response")
	}

	// 验证发出的 data 是合法的 msgext envelope
	env, err := msgext.Unmarshal([]byte(mock.sentData))
	if err != nil {
		t.Fatalf("envelope unmarshal: %v", err)
	}
	if env.Type != msgext.TypeArticle {
		t.Fatalf("unexpected type: %v", env.Type)
	}
	article := env.Article()
	if article.Title != "测试文章" {
		t.Errorf("title: got %q", article.Title)
	}
	if article.ContentPath == "" {
		t.Error("content_path should not be empty")
	}
	// cover_path 无封面时应为空
	if article.CoverPath != "" {
		t.Errorf("cover_path should be empty when no cover uploaded, got %q", article.CoverPath)
	}
}
