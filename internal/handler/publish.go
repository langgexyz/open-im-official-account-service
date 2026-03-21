package handler

import (
	"context"
	"io"
	"mime/multipart"
	"net/http"

	"github.com/gin-gonic/gin"
)

type OpenIMClient interface {
	UploadFile(ctx context.Context, filename string, data []byte, contentType string) (string, error)
	SendGroupMessage(ctx context.Context, groupID string, content map[string]any) (string, error)
}

type PublishHandler struct {
	openim OpenIMClient
}

func NewPublishHandler(client OpenIMClient) *PublishHandler {
	return &PublishHandler{openim: client}
}

func (h *PublishHandler) Publish(c *gin.Context) {
	title := c.PostForm("title")
	summary := c.PostForm("summary")
	if title == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "title is required"})
		return
	}

	// 上传封面图
	coverFile, err := c.FormFile("cover")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "cover file is required"})
		return
	}
	coverData, err := readFormFile(coverFile)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to read cover"})
		return
	}
	coverURL, err := h.openim.UploadFile(c.Request.Context(), coverFile.Filename, coverData, coverFile.Header.Get("Content-Type"))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to upload cover"})
		return
	}

	// 上传正文
	contentFile, err := c.FormFile("content")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "content file is required"})
		return
	}
	contentData, err := readFormFile(contentFile)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to read content"})
		return
	}
	contentURL, err := h.openim.UploadFile(c.Request.Context(), contentFile.Filename, contentData, "text/html")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to upload content"})
		return
	}

	// 发送 Custom Message 到订阅群 group_id="0"
	msgID, err := h.openim.SendGroupMessage(c.Request.Context(), "0", map[string]any{
		"content_type": "article",
		"title":        title,
		"cover_url":    coverURL,
		"summary":      summary,
		"content_url":  contentURL,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to send message"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"msg_id": msgID})
}

func readFormFile(fh *multipart.FileHeader) ([]byte, error) {
	f, err := fh.Open()
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return io.ReadAll(f)
}
