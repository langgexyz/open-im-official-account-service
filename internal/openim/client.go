package openim

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
)

type Client struct {
	baseURL    string
	adminToken string
	http       *http.Client
}

func NewClient(baseURL, adminToken string) *Client {
	return &Client{baseURL: baseURL, adminToken: adminToken, http: &http.Client{}}
}

// UploadFile 上传文件到 OpenIM OSS，返回可访问的 URL
func (c *Client) UploadFile(ctx context.Context, filename string, data []byte, contentType string) (string, error) {
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	fw, err := w.CreateFormFile("file", filename)
	if err != nil {
		return "", err
	}
	if _, err = fw.Write(data); err != nil {
		return "", err
	}
	w.Close()

	req, err := http.NewRequestWithContext(ctx, "POST", c.baseURL+"/object/put_object", &buf)
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", w.FormDataContentType())
	req.Header.Set("token", c.adminToken)

	resp, err := c.http.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	var result struct {
		ErrCode int    `json:"errCode"`
		ErrMsg  string `json:"errMsg"`
		Data    struct {
			URL string `json:"url"`
		} `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", err
	}
	if result.ErrCode != 0 {
		return "", fmt.Errorf("openim upload error %d: %s", result.ErrCode, result.ErrMsg)
	}
	return result.Data.URL, nil
}

// SendGroupMessage 向群组发送 Custom Message，返回 serverMsgID
func (c *Client) SendGroupMessage(ctx context.Context, groupID string, content map[string]any) (string, error) {
	contentBytes, err := json.Marshal(content)
	if err != nil {
		return "", err
	}

	body := map[string]any{
		"sendID":         "admin",
		"groupID":        groupID,
		"senderName":     "",
		"recvID":         "",
		"content":        map[string]any{"data": string(contentBytes)},
		"contentType":    1501, // Custom message type
		"sessionType":    3,    // 群组
		"isOnlineOnly":   false,
		"notOfflinePush": false,
	}
	bodyBytes, err := json.Marshal(body)
	if err != nil {
		return "", err
	}

	req, err := http.NewRequestWithContext(ctx, "POST",
		c.baseURL+"/msg/send_msg", bytes.NewReader(bodyBytes))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("token", c.adminToken)

	resp, err := c.http.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	body2, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	var result struct {
		ErrCode int    `json:"errCode"`
		ErrMsg  string `json:"errMsg"`
		Data    struct {
			ServerMsgID string `json:"serverMsgID"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body2, &result); err != nil {
		return "", err
	}
	if result.ErrCode != 0 {
		return "", fmt.Errorf("openim send error %d: %s", result.ErrCode, result.ErrMsg)
	}
	return result.Data.ServerMsgID, nil
}
