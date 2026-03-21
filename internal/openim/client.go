package openim

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"strings"
	"time"
)

type Client struct {
	baseURL      string
	adminToken   string
	minioIntAddr string // MinIO 内网地址，用于替换 initiate_form_data 返回的 upload URL（如 localhost:10005）
	http         *http.Client
}

// NewClient 创建 OpenIM API 客户端。
// minioInternalAddr 为可选的 MinIO 内网地址（如 "localhost:10005"），
// 用于将 initiate_form_data 返回的 upload URL 中的外网地址替换为内网可访问地址。
func NewClient(baseURL, adminToken string, minioInternalAddr ...string) *Client {
	addr := ""
	if len(minioInternalAddr) > 0 {
		addr = minioInternalAddr[0]
	}
	return &Client{
		baseURL:      baseURL,
		adminToken:   adminToken,
		minioIntAddr: addr,
		http:         &http.Client{Timeout: 30 * time.Second},
	}
}

type apiResp struct {
	ErrCode int             `json:"errCode"`
	ErrMsg  string          `json:"errMsg"`
	Data    json.RawMessage `json:"data"`
}

func (c *Client) post(ctx context.Context, path string, bodyBytes []byte) (*apiResp, error) {
	req, err := http.NewRequestWithContext(ctx, "POST", c.baseURL+path, bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("token", c.adminToken)
	req.Header.Set("operationID", fmt.Sprintf("%d", time.Now().UnixNano()))

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result apiResp
	return &result, json.NewDecoder(resp.Body).Decode(&result)
}

// UploadFile 通过 OpenIM form_data 上传接口上传文件，返回对象路径（即传入的 filename 参数）。
// 路径相对于节点 OSS base URL，客户端拼接 base URL 得到完整访问地址。
// 流程：initiate_form_data → POST 文件到 MinIO → complete_form_data
func (c *Client) UploadFile(ctx context.Context, filename string, data []byte, contentType string) (string, error) {
	// Step 1: initiate
	initBody, _ := json.Marshal(map[string]any{
		"name":        filename,
		"size":        len(data),
		"contentType": contentType,
	})
	initResp, err := c.post(ctx, "/object/initiate_form_data", initBody)
	if err != nil {
		return "", fmt.Errorf("initiate_form_data: %w", err)
	}
	if initResp.ErrCode != 0 {
		return "", fmt.Errorf("initiate_form_data error %d: %s", initResp.ErrCode, initResp.ErrMsg)
	}

	var initData struct {
		ID       string            `json:"id"`
		URL      string            `json:"url"`
		File     string            `json:"file"`
		FormData map[string]string `json:"formData"`
	}
	if err := json.Unmarshal(initResp.Data, &initData); err != nil {
		return "", fmt.Errorf("decode initiate response: %w", err)
	}

	// Step 2: POST 文件到 MinIO（替换外网地址为内网地址）
	uploadURL := initData.URL
	if c.minioIntAddr != "" {
		// URL 形如 http://external_ip:port/bucket，替换 host 部分
		if idx := strings.Index(uploadURL, "://"); idx >= 0 {
			rest := uploadURL[idx+3:]
			if slashIdx := strings.Index(rest, "/"); slashIdx >= 0 {
				uploadURL = uploadURL[:idx+3] + c.minioIntAddr + rest[slashIdx:]
			}
		}
	}

	var formBuf bytes.Buffer
	mw := multipart.NewWriter(&formBuf)
	for k, v := range initData.FormData {
		mw.WriteField(k, v) //nolint:errcheck // formData 已含 success_action_status，不重复添加
	}
	fw, err := mw.CreateFormFile(initData.File, filename)
	if err != nil {
		return "", fmt.Errorf("create form file: %w", err)
	}
	if _, err = fw.Write(data); err != nil {
		return "", fmt.Errorf("write file data: %w", err)
	}
	mw.Close()

	minioReq, err := http.NewRequestWithContext(ctx, "POST", uploadURL, &formBuf)
	if err != nil {
		return "", fmt.Errorf("build minio request: %w", err)
	}
	minioReq.Header.Set("Content-Type", mw.FormDataContentType())
	minioResp, err := c.http.Do(minioReq)
	if err != nil {
		return "", fmt.Errorf("upload to minio: %w", err)
	}
	defer minioResp.Body.Close()
	if minioResp.StatusCode != 200 {
		body, _ := io.ReadAll(minioResp.Body)
		return "", fmt.Errorf("minio upload failed %d: %s", minioResp.StatusCode, string(body))
	}

	// Step 3: complete
	completeBody, _ := json.Marshal(map[string]any{"id": initData.ID})
	completeResp, err := c.post(ctx, "/object/complete_form_data", completeBody)
	if err != nil {
		return "", fmt.Errorf("complete_form_data: %w", err)
	}
	if completeResp.ErrCode != 0 {
		return "", fmt.Errorf("complete_form_data error %d: %s", completeResp.ErrCode, completeResp.ErrMsg)
	}

	var completeData struct {
		URL string `json:"url"`
	}
	if err := json.Unmarshal(completeResp.Data, &completeData); err != nil {
		return "", fmt.Errorf("decode complete response: %w", err)
	}
	return filename, nil
}

// SendGroupMessage 向群组发送 msgext Custom Message。
// data 为 msgext.Envelope 序列化后的 JSON 字符串（即 ArticlePayload.Marshal() 的输出）。
func (c *Client) SendGroupMessage(ctx context.Context, groupID string, data string) (string, error) {
	bodyBytes, err := json.Marshal(map[string]any{
		"sendID":         "imAdmin",
		"groupID":        groupID,
		"senderName":     "",
		"recvID":         "",
		"content":        map[string]any{"data": data},
		"contentType":    ContentTypeCustom,
		"sessionType":    SessionTypeGroup,
		"isOnlineOnly":   false,
		"notOfflinePush": false,
	})
	if err != nil {
		return "", err
	}

	resp, err := c.post(ctx, "/msg/send_msg", bodyBytes)
	if err != nil {
		return "", fmt.Errorf("send_msg: %w", err)
	}
	if resp.ErrCode != 0 {
		return "", fmt.Errorf("openim send error %d: %s", resp.ErrCode, resp.ErrMsg)
	}

	var respData struct {
		ServerMsgID string `json:"serverMsgID"`
	}
	if err := json.Unmarshal(resp.Data, &respData); err != nil {
		return "", fmt.Errorf("decode send response: %w", err)
	}
	return respData.ServerMsgID, nil
}
