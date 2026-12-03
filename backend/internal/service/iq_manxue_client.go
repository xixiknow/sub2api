package service

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// manxue.ai 降智检测 API 客户端（fork 扩展，分组测智使用）。
//
// 文档：https://manxue.ai/api
//   - POST   /api/v1/tests       提交异步检测，返回 202 + 任务 id
//   - GET    /api/v1/tests/{id}  查询进度与结果（建议 2–5 秒一次）
//   - DELETE /api/v1/tests/{id}  取消未完成任务
//
// 任务最长执行 10 分钟、保留 1 小时，存在 manxue 内存中；结果字段没有完整的
// 公开样例，这里统一用宽松解析（map 取值），并把整份响应（去掉 html）留作排查。

const (
	iqManxueHTTPTimeout   = 30 * time.Second
	iqManxueMaxBodyBytes  = 8 << 20 // 响应体读取上限
	iqManxueMaxHTMLBytes  = 4 << 20 // 落库的作品源码上限
	iqManxueMaxErrorBytes = 2048
)

// IQManxueSubmitRequest 是提交检测的请求体。
type IQManxueSubmitRequest struct {
	Benchmark       string `json:"benchmark"`
	BaseURL         string `json:"base_url"`
	APIKey          string `json:"api_key"`
	Model           string `json:"model,omitempty"`
	ReasoningEffort string `json:"reasoning_effort,omitempty"`
	ServiceTier     string `json:"service_tier,omitempty"`
}

// IQManxueAssessment 是 manxue 分类器的判定。
type IQManxueAssessment struct {
	Quality string
	Label   string
	Reason  string
	Source  string
}

// IQManxueTask 是解析后的任务状态。
type IQManxueTask struct {
	ID           string
	Benchmark    string
	Status       string
	Phase        string
	ExpiresAt    *time.Time
	Error        string
	Assessment   IQManxueAssessment
	HTML         string
	HTMLTooLarge bool
	Prompt       string
	InputTokens  int64
	OutputTokens int64
	DurationMs   int64
	// Raw 是去掉 html 后的完整响应，便于排查字段变化。
	Raw json.RawMessage
}

// Terminal 表示任务已结束（成功 / 失败 / 取消）。
func (t *IQManxueTask) Terminal() bool {
	switch t.Status {
	case IQGroupStatusSucceeded, IQGroupStatusFailed, IQGroupStatusCancelled:
		return true
	}
	return false
}

// IQManxueAPIError 是 manxue 返回的非 2xx 响应。
type IQManxueAPIError struct {
	StatusCode int
	RetryAfter time.Duration
	Message    string
}

func (e *IQManxueAPIError) Error() string {
	msg := strings.TrimSpace(e.Message)
	if msg == "" {
		msg = http.StatusText(e.StatusCode)
	}
	return fmt.Sprintf("manxue HTTP %d: %s", e.StatusCode, msg)
}

// Retryable 表示限流、繁忙或服务端错误，可以退避后重试。
func (e *IQManxueAPIError) Retryable() bool {
	return e.StatusCode == http.StatusTooManyRequests || e.StatusCode >= 500
}

type iqManxueClient struct {
	baseURL string
	http    *http.Client
}

func newIQManxueClient(baseURL string, httpClient *http.Client) *iqManxueClient {
	if httpClient == nil {
		httpClient = &http.Client{Timeout: iqManxueHTTPTimeout}
	}
	return &iqManxueClient{baseURL: strings.TrimRight(baseURL, "/"), http: httpClient}
}

// Submit 提交检测；idempotencyKey 让崩溃后的重试复用同一个远端任务。
func (c *iqManxueClient) Submit(ctx context.Context, req IQManxueSubmitRequest, idempotencyKey string) (*IQManxueTask, error) {
	body, err := json.Marshal(req)
	if err != nil {
		return nil, err
	}
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/api/v1/tests", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Accept", "application/json")
	if idempotencyKey != "" {
		httpReq.Header.Set("Idempotency-Key", idempotencyKey)
	}
	return c.do(httpReq)
}

// Get 查询任务进度与结果。
func (c *iqManxueClient) Get(ctx context.Context, id string) (*IQManxueTask, error) {
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"/api/v1/tests/"+url.PathEscape(id), nil)
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Accept", "application/json")
	return c.do(httpReq)
}

// Cancel 取消未完成的任务。
func (c *iqManxueClient) Cancel(ctx context.Context, id string) error {
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodDelete, c.baseURL+"/api/v1/tests/"+url.PathEscape(id), nil)
	if err != nil {
		return err
	}
	httpReq.Header.Set("Accept", "application/json")
	_, err = c.do(httpReq)
	return err
}

func (c *iqManxueClient) do(req *http.Request) (*IQManxueTask, error) {
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, iqManxueMaxBodyBytes))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, &IQManxueAPIError{
			StatusCode: resp.StatusCode,
			RetryAfter: parseIQRetryAfter(resp.Header.Get("Retry-After"), time.Now()),
			Message:    extractIQManxueError(raw),
		}
	}
	if len(bytes.TrimSpace(raw)) == 0 {
		return &IQManxueTask{}, nil
	}
	return parseIQManxueTask(raw)
}

func parseIQRetryAfter(v string, now time.Time) time.Duration {
	v = strings.TrimSpace(v)
	if v == "" {
		return 0
	}
	if secs, err := strconv.Atoi(v); err == nil && secs > 0 {
		return time.Duration(secs) * time.Second
	}
	if at, err := http.ParseTime(v); err == nil {
		if d := at.Sub(now); d > 0 {
			return d
		}
	}
	return 0
}

func extractIQManxueError(raw []byte) string {
	var m map[string]any
	if err := json.Unmarshal(raw, &m); err == nil {
		if msg := iqErrorText(m["error"]); msg != "" {
			return iqTruncate(msg, iqManxueMaxErrorBytes)
		}
		if msg := iqString(m, "message"); msg != "" {
			return iqTruncate(msg, iqManxueMaxErrorBytes)
		}
	}
	return iqTruncate(strings.TrimSpace(string(raw)), iqManxueMaxErrorBytes)
}

// parseIQManxueTask 宽松解析任务响应：字段缺失时保持零值。
func parseIQManxueTask(raw []byte) (*IQManxueTask, error) {
	var m map[string]any
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	if err := dec.Decode(&m); err != nil {
		return nil, fmt.Errorf("decode manxue response: %w", err)
	}
	t := &IQManxueTask{
		ID:        iqString(m, "id"),
		Benchmark: iqString(m, "benchmark"),
		Status:    strings.ToLower(iqString(m, "status")),
		Phase:     strings.ToLower(iqString(m, "phase")),
		ExpiresAt: iqTime(m, "expires_at"),
		Error:     iqErrorText(m["error"]),
	}
	result, _ := m["result"].(map[string]any)
	if a, ok := m["assessment"].(map[string]any); ok {
		t.Assessment = IQManxueAssessment{
			Quality: strings.ToLower(iqString(a, "quality")),
			Label:   iqString(a, "label"),
			Reason:  iqString(a, "reason"),
			Source:  iqString(a, "source"),
		}
	}
	if t.Assessment.Quality == "" && result != nil {
		t.Assessment.Quality = strings.ToLower(iqString(result, "quality"))
	}

	html := ""
	if result != nil {
		html = iqString(result, "html")
		t.Prompt = iqString(result, "prompt")
		t.InputTokens = iqInt(result, "input_tokens")
		t.OutputTokens = iqInt(result, "output_tokens")
		t.DurationMs = iqInt(result, "duration_ms")
		if t.Error == "" {
			t.Error = iqErrorText(result["error"])
		}
	}
	if html == "" {
		html = iqString(m, "html")
	}
	if t.Prompt == "" {
		t.Prompt = iqString(m, "prompt")
	}
	if len(html) > iqManxueMaxHTMLBytes {
		t.HTMLTooLarge = true
	} else {
		t.HTML = html
	}

	// 原始响应去掉 html 再存，避免重复占用空间。
	delete(m, "html")
	if result != nil {
		if _, ok := result["html"]; ok {
			result["has_html"] = true
			delete(result, "html")
		}
	}
	if b, err := json.Marshal(m); err == nil {
		t.Raw = b
	}
	return t, nil
}

func iqString(m map[string]any, key string) string {
	if m == nil {
		return ""
	}
	switch v := m[key].(type) {
	case string:
		return strings.TrimSpace(v)
	case json.Number:
		return v.String()
	case bool:
		return strconv.FormatBool(v)
	}
	return ""
}

func iqInt(m map[string]any, key string) int64 {
	if m == nil {
		return 0
	}
	switch v := m[key].(type) {
	case json.Number:
		if n, err := v.Int64(); err == nil {
			return n
		}
		if f, err := v.Float64(); err == nil {
			return int64(f)
		}
	case float64:
		return int64(v)
	case string:
		if n, err := strconv.ParseInt(strings.TrimSpace(v), 10, 64); err == nil {
			return n
		}
	}
	return 0
}

func iqTime(m map[string]any, key string) *time.Time {
	s := iqString(m, key)
	if s == "" {
		return nil
	}
	if t, err := time.Parse(time.RFC3339Nano, s); err == nil {
		return &t
	}
	return nil
}

func iqErrorText(v any) string {
	switch e := v.(type) {
	case string:
		return strings.TrimSpace(e)
	case map[string]any:
		if msg := iqString(e, "message"); msg != "" {
			return msg
		}
		return iqString(e, "code")
	}
	return ""
}

func iqTruncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max]
}

// isIQManxueNotFound 判断远端任务已不存在（manxue 重启或超过保留期）。
func isIQManxueNotFound(err error) bool {
	var apiErr *IQManxueAPIError
	return errors.As(err, &apiErr) && apiErr.StatusCode == http.StatusNotFound
}
