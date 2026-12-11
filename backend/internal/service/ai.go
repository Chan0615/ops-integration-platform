package service

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"chanops/internal/config"
	"chanops/internal/httpx"
	"chanops/internal/model"
	"chanops/internal/repository"
)

const summarizeSystemPrompt = `你是一名研发/运维工程师的周报助手。请把用户提供的工作记录或对话内容，提炼成简洁、可写入周报的工作条目。
要求：
1. 每条保留发生日期，无法判断时使用用户输入中的日期，仍无法判断时使用今天；
2. 尽量识别项目、工作类型、执行人和完成状态；
3. 只输出 JSON 对象数组，不要输出任何其他文字；
4. 字段必须是 date、project、type、text、assignee、status，其中 text 是具体工作内容；
5. type 使用“开发/优化/修复/配置/调研/部署/沟通/其他”，status 使用“完成/进行中/阻塞/计划”；
示例输出：[{"date":"2026-12-11","project":"运维平台","type":"优化","text":"完成待办查询性能优化","assignee":"","status":"完成"}]`

// AIService 调用 OpenAI 兼容接口完成总结。
type AIService struct {
	repo     *repository.SettingsRepo
	fallback config.AI
	client   *http.Client
}

func NewAIService(repo *repository.SettingsRepo, fallback config.AI) *AIService {
	return &AIService{
		repo:     repo,
		fallback: fallback,
		client:   &http.Client{Timeout: 60 * time.Second},
	}
}

// resolveAI 解析要使用的 AI 配置：当前使用的提供商优先，config.yaml 兜底。
func (s *AIService) resolveAI(ctx context.Context) (baseURL, apiKey, model string, err error) {
	p, err := s.repo.FindActiveAIProvider(ctx)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return "", "", "", err
	}
	if err == nil {
		baseURL, apiKey, model = p.BaseURL, p.APIKey, p.Model
	}

	if baseURL == "" {
		baseURL = s.fallback.BaseURL
	}
	if apiKey == "" {
		apiKey = s.fallback.APIKey
	}
	if model == "" {
		model = s.fallback.Model
	}
	if model == "" {
		model = "gpt-4o-mini"
	}
	if baseURL == "" || apiKey == "" {
		return "", "", "", httpx.ErrBadRequest("请先配置 AI：在「系统设置 → AI 配置」选择一个 AI 并填写 Key，或在 config.yaml 的 ai 段填写")
	}
	return baseURL, apiKey, model, nil
}

// Summarize 把一段原始内容总结为工作条目列表。
func (s *AIService) Summarize(ctx context.Context, text string) ([]string, error) {
	text = strings.TrimSpace(text)
	if text == "" {
		return nil, httpx.ErrBadRequest("请输入需要总结的内容")
	}

	baseURL, apiKey, model, err := s.resolveAI(ctx)
	if err != nil {
		return nil, err
	}

	endpoint := chatEndpoint(baseURL)
	payload := map[string]any{
		"model": model,
		"messages": []map[string]string{
			{"role": "system", "content": summarizeSystemPrompt},
			{"role": "user", "content": text},
		},
		"temperature": 0.3,
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+apiKey)

	resp, err := s.client.Do(req)
	if err != nil {
		return nil, httpx.NewAppError(502, "AI 服务请求失败："+err.Error())
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, httpx.NewAppError(502, "读取 AI 响应失败："+err.Error())
	}
	if resp.StatusCode != http.StatusOK {
		return nil, httpx.NewAppError(502, fmt.Sprintf("AI 服务返回 %d：%s", resp.StatusCode, truncateStr(string(data), 300)))
	}

	var cr struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(data, &cr); err != nil {
		return nil, httpx.NewAppError(502, "解析 AI 响应失败")
	}
	if len(cr.Choices) == 0 {
		return nil, httpx.NewAppError(502, "AI 未返回内容")
	}

	items := cleanItems(parseItems(cr.Choices[0].Message.Content))
	if len(items) == 0 {
		return nil, httpx.NewAppError(502, "未能从 AI 回复中提取工作条目")
	}
	return items, nil
}

// SummarizeStructured 返回带日期和业务字段的工作条目。
func (s *AIService) SummarizeStructured(ctx context.Context, text string) ([]model.WorkItem, error) {
	items, err := s.callStructured(ctx, text)
	if err != nil {
		return nil, err
	}
	return items, nil
}

func (s *AIService) callStructured(ctx context.Context, text string) ([]model.WorkItem, error) {
	baseURL, apiKey, modelName, err := s.resolveAI(ctx)
	if err != nil {
		return nil, err
	}
	payload := map[string]any{
		"model": modelName,
		"messages": []map[string]string{
			{"role": "system", "content": summarizeSystemPrompt},
			{"role": "user", "content": text},
		},
		"temperature": 0.2,
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, chatEndpoint(baseURL), bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+apiKey)
	resp, err := s.client.Do(req)
	if err != nil {
		return nil, httpx.NewAppError(502, "AI 服务请求失败："+err.Error())
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode != http.StatusOK {
		return nil, httpx.NewAppError(502, fmt.Sprintf("AI 服务返回 %d：%s", resp.StatusCode, truncateStr(string(data), 300)))
	}
	var response struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(data, &response); err != nil || len(response.Choices) == 0 {
		return nil, httpx.NewAppError(502, "AI 响应格式错误")
	}
	content := response.Choices[0].Message.Content
	if i := strings.Index(content, "["); i >= 0 {
		if j := strings.LastIndex(content, "]"); j > i {
			content = content[i : j+1]
		}
	}
	var items []model.WorkItem
	if err := json.Unmarshal([]byte(content), &items); err != nil {
		return nil, httpx.NewAppError(502, "AI 未返回可解析的结构化条目")
	}
	today := time.Now().Format("2006-01-02")
	clean := make([]model.WorkItem, 0, len(items))
	for _, item := range items {
		item.Text = strings.TrimSpace(item.Text)
		if item.Text == "" {
			continue
		}
		if item.Date == "" {
			item.Date = today
		}
		if item.Status == "" {
			item.Status = "完成"
		}
		if item.Type == "" {
			item.Type = "其他"
		}
		clean = append(clean, item)
	}
	if len(clean) == 0 {
		return nil, httpx.NewAppError(502, "AI 未生成有效工作条目")
	}
	return clean, nil
}

// chatEndpoint 计算 OpenAI 兼容的 chat/completions 完整地址（自动补 /v1）。
func chatEndpoint(baseURL string) string {
	b := strings.TrimRight(strings.TrimSpace(baseURL), "/")
	if b == "" {
		return b
	}
	if strings.HasSuffix(b, "/chat/completions") {
		return b
	}
	if strings.HasSuffix(b, "/v1") {
		return b + "/chat/completions"
	}
	return b + "/v1/chat/completions"
}

// parseItems 从模型输出中提取字符串数组，兼容 ```json 代码块、行式列表等。
func parseItems(content string) []string {
	s := strings.TrimSpace(content)

	// 去掉 Markdown 代码围栏
	if i := strings.Index(s, "```"); i >= 0 {
		s = s[i+3:]
		if j := strings.LastIndex(s, "```"); j >= 0 {
			s = s[:j]
		}
		s = strings.TrimSpace(s)
		s = strings.TrimPrefix(s, "json")
		s = strings.TrimSpace(s)
	}

	// 优先尝试整体解析 JSON 数组
	if strings.HasPrefix(s, "[") {
		var arr []string
		if err := json.Unmarshal([]byte(s), &arr); err == nil {
			return arr
		}
	}

	// 提取第一个 [ 到最后一个 ] 之间的内容再试
	if i := strings.Index(s, "["); i >= 0 {
		if j := strings.LastIndex(s, "]"); j > i {
			var arr []string
			if err := json.Unmarshal([]byte(s[i:j+1]), &arr); err == nil {
				return arr
			}
		}
	}

	// 兜底：按行拆分
	lines := strings.Split(s, "\n")
	out := []string{}
	for _, line := range lines {
		line = strings.TrimSpace(line)
		line = strings.TrimPrefix(line, "-")
		line = strings.TrimPrefix(line, "*")
		line = strings.TrimPrefix(line, "·")
		line = strings.TrimSpace(line)
		if line != "" {
			out = append(out, line)
		}
	}
	return out
}

func cleanItems(items []string) []string {
	seen := map[string]bool{}
	out := make([]string, 0, len(items))
	for _, it := range items {
		s := strings.TrimSpace(it)
		if s == "" || seen[s] {
			continue
		}
		seen[s] = true
		out = append(out, s)
	}
	return out
}

func truncateStr(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "..."
}
