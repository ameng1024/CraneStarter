// Package ai 封装模型服务调用。当前只对接 DeepSeek 的 OpenAI 兼容协议，
// 密钥只从环境变量读取，避免写进配置文件里被提交。
package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"strings"
	"time"
)

const (
	// DefaultBaseURL DeepSeek 开放平台地址
	DefaultBaseURL = "https://api.deepseek.com"
	// DefaultModel 默认使用非推理模型，响应更快、成本更低
	DefaultModel = "deepseek-chat"
)

// Message 对话消息（OpenAI 协议字段）
type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// Client 指向一个 OpenAI 兼容的对话服务
type Client struct {
	apiKey  string
	baseURL string
	model   string
	http    *http.Client
}

// NewFromEnv 从环境变量构造客户端：
// DEEPSEEK_API_KEY（必填）、DEEPSEEK_BASE_URL、DEEPSEEK_MODEL（可选）
func NewFromEnv() *Client {
	baseURL := strings.TrimSpace(os.Getenv("DEEPSEEK_BASE_URL"))
	if baseURL == "" {
		baseURL = DefaultBaseURL
	}
	model := strings.TrimSpace(os.Getenv("DEEPSEEK_MODEL"))
	if model == "" {
		model = DefaultModel
	}
	return &Client{
		apiKey:  strings.TrimSpace(os.Getenv("DEEPSEEK_API_KEY")),
		baseURL: strings.TrimRight(baseURL, "/"),
		model:   model,
		http: &http.Client{
			// 流式响应不设整体超时，只限制建连与响应头，避免长回答被截断
			Transport: &http.Transport{
				Proxy: http.ProxyFromEnvironment,
				DialContext: (&net.Dialer{
					Timeout:   10 * time.Second,
					KeepAlive: 30 * time.Second,
				}).DialContext,
				TLSHandshakeTimeout:   10 * time.Second,
				ResponseHeaderTimeout: 45 * time.Second,
			},
		},
	}
}

// Configured 是否已经配置密钥
func (c *Client) Configured() bool {
	return c != nil && c.apiKey != ""
}

// Model 当前使用的模型名
func (c *Client) Model() string {
	if c == nil {
		return ""
	}
	return c.model
}

type chatRequest struct {
	Model       string    `json:"model"`
	Messages    []Message `json:"messages"`
	Stream      bool      `json:"stream"`
	Temperature float64   `json:"temperature"`
}

// Stream 发起一次流式对话，返回原始响应体（SSE），调用方负责关闭。
func (c *Client) Stream(ctx context.Context, messages []Message) (io.ReadCloser, int, error) {
	payload, err := json.Marshal(chatRequest{
		Model:       c.model,
		Messages:    messages,
		Stream:      true,
		Temperature: 0.2,
	})
	if err != nil {
		return nil, 0, err
	}

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		c.baseURL+"/chat/completions",
		bytes.NewReader(payload),
	)
	if err != nil {
		return nil, 0, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "text/event-stream")
	req.Header.Set("Authorization", "Bearer "+c.apiKey)

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, 0, fmt.Errorf("请求模型失败: %w", err)
	}
	return resp.Body, resp.StatusCode, nil
}
