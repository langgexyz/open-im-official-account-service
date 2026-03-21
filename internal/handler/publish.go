package handler

import (
	"context"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/langgexyz/open-im-go-extension/msgext"
)

type OpenIMClient interface {
	UploadFile(ctx context.Context, filename string, data []byte, contentType string) (string, error)
	SendGroupMessage(ctx context.Context, groupID string, data string) (string, error)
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

	ts := time.Now().UnixNano()

	// 上传封面图（可选）
	var coverPath string
	if coverFile, err := c.FormFile("cover"); err == nil {
		coverData, err := readFormFile(coverFile)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to read cover"})
			return
		}
		objectPath := fmt.Sprintf("covers/%d-%s", ts, coverFile.Filename)
		coverPath, err = h.openim.UploadFile(c.Request.Context(), objectPath, coverData, coverFile.Header.Get("Content-Type"))
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to upload cover"})
			return
		}
	}

	// 上传正文（必填）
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
	contentPath, err := h.openim.UploadFile(
		c.Request.Context(),
		fmt.Sprintf("articles/%d-%s", ts, contentFile.Filename),
		contentData,
		"text/html",
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to upload content"})
		return
	}

	// 用 msgext 编码 Article envelope
	envelope, err := msgext.NewArticle(title, coverPath, summary, contentPath).Marshal()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to encode message"})
		return
	}

	// 发送到订阅群 group_id="0"
	msgID, err := h.openim.SendGroupMessage(c.Request.Context(), "0", string(envelope))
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
