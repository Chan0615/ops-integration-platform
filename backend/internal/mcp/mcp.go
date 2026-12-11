package mcp

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"chanops/internal/httpx"
	"chanops/internal/model"
	"chanops/internal/repository"
	"chanops/internal/service"
)

const protocolVersion = "2024-11-05"

// 权限分组（与 Token 管理的 permissions 对应）。
const (
	permWeeklyReport = "weekly-report"
	permAI           = "ai"
)

// Server 是一个最小可用的 MCP（Streamable HTTP）服务端。
// 鉴权使用「Token 管理」里的启用 Token，并按该 Token 的权限分配可调用的工具。
type Server struct {
	weekly       *service.WeeklyReportService
	daily        *service.DailyService
	ai           *service.AIService
	settingsRepo *repository.SettingsRepo
	sysRepo      *repository.SysRepo
}

func NewServer(weekly *service.WeeklyReportService, daily *service.DailyService, ai *service.AIService, settingsRepo *repository.SettingsRepo, sysRepo *repository.SysRepo) *Server {
	return &Server{weekly: weekly, daily: daily, ai: ai, settingsRepo: settingsRepo, sysRepo: sysRepo}
}

// ---------- JSON-RPC 结构 ----------

type rpcRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      any             `json:"id"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

type rpcResponse struct {
	JSONRPC string    `json:"jsonrpc"`
	ID      any       `json:"id,omitempty"`
	Result  any       `json:"result,omitempty"`
	Error   *rpcError `json:"error,omitempty"`
}

type rpcResult struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// ---------- HTTP ----------

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		httpx.WriteJSON(w, http.StatusOK, 0, "ok", map[string]string{
			"endpoint": "/mcp",
			"service":  "ywops_mcp",
		})
		return
	}
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	var req rpcRequest
	body, err := io.ReadAll(io.LimitReader(r.Body, 4<<20))
	if err != nil {
		s.writeRPCError(w, r, nil, -32700, "读取请求失败")
		return
	}
	if err := json.Unmarshal(body, &req); err != nil {
		s.writeRPCError(w, r, nil, -32700, "无效的 JSON-RPC 请求")
		return
	}

	// 1) MCP 开关
	cfg, err := s.settingsRepo.GetMCP(r.Context())
	if err != nil {
		s.writeRPCError(w, r, req.ID, -32603, "读取 MCP 配置失败")
		return
	}
	if !cfg.Enabled {
		s.writeRPCError(w, r, req.ID, -32001, "MCP 未启用")
		return
	}

	// 2) Token 鉴权（来自「Token 管理」）
	token, ok := bearerToken(r.Header.Get("Authorization"))
	if !ok || token == "" {
		s.writeRPCError(w, r, req.ID, -32001, "缺少 Authorization: Bearer <token>")
		return
	}
	tok, err := s.sysRepo.FindActiveTokenByValue(r.Context(), token)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			s.writeRPCError(w, r, req.ID, -32001, "Token 无效、已停用或已过期")
			return
		}
		s.writeRPCError(w, r, req.ID, -32603, "校验 Token 失败")
		return
	}

	s.handle(w, r, &req, cfg.DefaultAuthor, tok.Permissions, tok.UserID)
}

func bearerToken(header string) (string, bool) {
	parts := strings.SplitN(header, " ", 2)
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
		return "", false
	}
	return strings.TrimSpace(parts[1]), true
}

func (s *Server) handle(w http.ResponseWriter, r *http.Request, req *rpcRequest, defaultAuthor string, perms model.StringList, ownerID int64) {
	switch req.Method {
	case "initialize":
		s.writeResult(w, r, req.ID, map[string]any{
			"protocolVersion": protocolVersion,
			"capabilities":    map[string]any{"tools": map[string]any{}},
			"serverInfo":      map[string]any{"name": "ywops_mcp", "version": "0.1.0"},
		})
	case "notifications/initialized":
		w.WriteHeader(http.StatusAccepted)
	case "ping":
		s.writeResult(w, r, req.ID, map[string]any{})
	case "tools/list":
		s.writeResult(w, r, req.ID, map[string]any{"tools": s.toolDefs(perms)})
	case "tools/call":
		s.callTool(w, r, req.ID, req.Params, defaultAuthor, perms, ownerID)
	default:
		s.writeRPCError(w, r, req.ID, -32601, "未知方法："+req.Method)
	}
}

func (s *Server) writeResult(w http.ResponseWriter, r *http.Request, id any, result any) {
	s.writeRPC(w, r, rpcResponse{JSONRPC: "2.0", ID: id, Result: result})
}

func (s *Server) writeRPCError(w http.ResponseWriter, r *http.Request, id any, code int, msg string) {
	httpStatus := http.StatusOK
	if code == -32700 {
		httpStatus = http.StatusBadRequest
	}
	if code == -32001 {
		httpStatus = http.StatusUnauthorized
	}
	s.writeRPC(w, r, rpcResponse{JSONRPC: "2.0", ID: id, Error: &rpcError{Code: code, Message: msg}}, httpStatus)
}

func (s *Server) writeRPC(w http.ResponseWriter, r *http.Request, resp rpcResponse, statuses ...int) {
	status := http.StatusOK
	if len(statuses) > 0 {
		status = statuses[0]
	}
	b, err := json.Marshal(resp)
	if err != nil {
		status = http.StatusInternalServerError
		b = []byte(`{"jsonrpc":"2.0","error":{"code":-32603,"message":"序列化失败"}}`)
	}
	if strings.Contains(r.Header.Get("Accept"), "text/event-stream") {
		w.Header().Set("Content-Type", "text/event-stream; charset=utf-8")
		w.WriteHeader(status)
		_, _ = fmt.Fprintf(w, "data: %s\n\n", b)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_, _ = w.Write(b)
}

func hasPerm(perms model.StringList, perm string) bool {
	for _, p := range perms {
		if p == "*" || p == perm {
			return true
		}
	}
	return false
}

// ---------- 工具 ----------

type mcpTool struct {
	name        string
	description string
	permission  string
	schema      map[string]any
}

func (s *Server) allTools() []mcpTool {
	return []mcpTool{
		{
			name:        "list_weekly_reports",
			description: "按作者/状态/周范围查询周报列表。",
			permission:  permWeeklyReport,
			schema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"author":          map[string]any{"type": "string", "description": "作者，可选"},
					"status":          map[string]any{"type": "string", "description": "draft / submitted，可选"},
					"week_start_from": map[string]any{"type": "string", "description": "周范围起（YYYY-MM-DD），可选"},
					"week_start_to":   map[string]any{"type": "string", "description": "周范围止（YYYY-MM-DD），可选"},
					"page":            map[string]any{"type": "integer", "description": "页码，默认 1"},
					"page_size":       map[string]any{"type": "integer", "description": "每页条数，默认 20"},
				},
				"required": []string{},
			},
		},
		{
			name:        "record_daily_work",
			description: "把一段与 AI 的对话或工作记录，总结成日报条目并写入当前用户的日报。未提供 items/entries 时会先用 AI 结构化总结 conversation。写入后在平台「今日」可见，可用 generate_weekly_report 汇总成周报。",
			permission:  permWeeklyReport,
			schema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"author":       map[string]any{"type": "string", "description": "作者姓名；不填则使用 Token 归属用户或平台 MCP 设置的默认作者"},
					"date":         map[string]any{"type": "string", "description": "日期 YYYY-MM-DD；不填为今天"},
					"conversation": map[string]any{"type": "string", "description": "与 AI 的对话原文或工作记录，待结构化疗总结"},
					"items":        map[string]any{"type": "array", "items": map[string]any{"type": "string"}, "description": "已总结好的字符串条目，提供后不再调用 AI"},
					"entries":      map[string]any{"type": "array", "items": map[string]any{"type": "object", "properties": map[string]any{"date": map[string]any{"type": "string"}, "project": map[string]any{"type": "string"}, "type": map[string]any{"type": "string"}, "text": map[string]any{"type": "string"}, "assignee": map[string]any{"type": "string"}, "status": map[string]any{"type": "string"}}}, "description": "带日期、项目、类型、内容、执行人、状态的条目"},
				},
				"required": []string{},
			},
		},
		{
			name:        "record_today_work",
			description: "record_daily_work 的旧名，行为一致：把对话或工作记录总结成日报条目并写入日报。",
			permission:  permWeeklyReport,
			schema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"author":       map[string]any{"type": "string", "description": "作者姓名；不填则使用 Token 归属用户或平台 MCP 设置的默认作者"},
					"date":         map[string]any{"type": "string", "description": "日期 YYYY-MM-DD；不填为今天"},
					"conversation": map[string]any{"type": "string", "description": "与 AI 的对话原文或工作记录，待结构化疗总结"},
					"items":        map[string]any{"type": "array", "items": map[string]any{"type": "string"}, "description": "已总结好的字符串条目"},
					"entries":      map[string]any{"type": "array", "items": map[string]any{"type": "object", "properties": map[string]any{"date": map[string]any{"type": "string"}, "project": map[string]any{"type": "string"}, "type": map[string]any{"type": "string"}, "text": map[string]any{"type": "string"}, "assignee": map[string]any{"type": "string"}, "status": map[string]any{"type": "string"}}}, "description": "带日期、项目、类型、内容、执行人、状态的条目"},
				},
				"required": []string{},
			},
		},
		{
			name:        "list_daily_entries",
			description: "读取当前用户某日期范围内的日报条目（供 Agent 回看已记录内容）。",
			permission:  permWeeklyReport,
			schema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"from": map[string]any{"type": "string", "description": "起 YYYY-MM-DD，可选"},
					"to":   map[string]any{"type": "string", "description": "止 YYYY-MM-DD，可选"},
				},
				"required": []string{},
			},
		},
		{
			name:        "generate_weekly_report",
			description: "把当前用户某周的日报汇总生成该周周报草稿（已提交的周报不会被覆盖，需先在平台撤回）。",
			permission:  permWeeklyReport,
			schema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"week_start": map[string]any{"type": "string", "description": "周内任意一天 YYYY-MM-DD；不填为本周"},
				},
				"required": []string{},
			},
		},
		{
			name:        "summarize_work",
			description: "把一段与 AI 的对话或工作记录总结成简洁的工作条目列表（JSON 字符串数组），不写入平台。",
			permission:  permAI,
			schema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"conversation": map[string]any{"type": "string", "description": "与 AI 的对话原文或工作记录"},
				},
				"required": []string{"conversation"},
			},
		},
	}
}

func (s *Server) toolDefs(perms model.StringList) []map[string]any {
	out := []map[string]any{}
	for _, t := range s.allTools() {
		if !hasPerm(perms, t.permission) {
			continue
		}
		out = append(out, map[string]any{
			"name":        t.name,
			"description": t.description,
			"inputSchema": t.schema,
		})
	}
	return out
}

type toolArgs struct {
	Author       string           `json:"author"`
	Date         string           `json:"date"`
	Conversation string           `json:"conversation"`
	Items        []string         `json:"items"`
	Entries      []model.WorkItem `json:"entries"`
	WeekStart    string           `json:"week_start"`
	From         string           `json:"from"`
	To           string           `json:"to"`
}

type listArgs struct {
	Author        string `json:"author"`
	Status        string `json:"status"`
	WeekStartFrom string `json:"week_start_from"`
	WeekStartTo   string `json:"week_start_to"`
	Page          int    `json:"page"`
	PageSize      int    `json:"page_size"`
}

func (s *Server) callTool(w http.ResponseWriter, r *http.Request, id any, params json.RawMessage, defaultAuthor string, perms model.StringList, ownerID int64) {
	var p struct {
		Name      string          `json:"name"`
		Arguments json.RawMessage `json:"arguments"`
	}
	if err := json.Unmarshal(params, &p); err != nil {
		s.writeToolError(w, r, id, "参数格式错误")
		return
	}

	// 查找工具并校验权限
	var tool *mcpTool
	for _, t := range s.allTools() {
		if t.name == p.Name {
			tool = &t
			break
		}
	}
	if tool == nil {
		s.writeToolError(w, r, id, "未知工具："+p.Name)
		return
	}
	if !hasPerm(perms, tool.permission) {
		s.writeToolError(w, r, id, "该 Token 无权限调用工具 "+p.Name+"（需要权限 "+tool.permission+"）")
		return
	}

	var args toolArgs
	if len(p.Arguments) > 0 {
		if err := json.Unmarshal(p.Arguments, &args); err != nil {
			s.writeToolError(w, r, id, "工具参数格式错误")
			return
		}
	}

	switch p.Name {
	case "summarize_work":
		s.summarizeWork(w, r, id, args)
	case "record_daily_work", "record_today_work":
		s.recordDailyWork(w, r, id, args, defaultAuthor, ownerID)
	case "list_daily_entries":
		s.listDailyEntries(w, r, id, args, defaultAuthor, ownerID)
	case "generate_weekly_report":
		s.generateWeeklyReport(w, r, id, args, defaultAuthor, ownerID)
	default: // list_weekly_reports
		s.listWeeklyReports(w, r, id, p.Arguments)
	}
}

// resolveOwner 确定日报归属用户：优先 Token 归属用户，其次按 author 查找系统用户。
func (s *Server) resolveOwner(r *http.Request, author, defaultAuthor string, ownerID int64) (int64, string, error) {
	if ownerID > 0 {
		u, err := s.sysRepo.GetUser(r.Context(), ownerID)
		if err != nil {
			return 0, "", fmt.Errorf("Token 归属用户不存在（id=%d）", ownerID)
		}
		return u.ID, u.Username, nil
	}
	name := strings.TrimSpace(author)
	if name == "" {
		name = strings.TrimSpace(defaultAuthor)
	}
	if name == "" {
		return 0, "", fmt.Errorf("未提供 author，且 MCP 设置里未配置默认作者")
	}
	u, err := s.sysRepo.FindUserByName(r.Context(), name)
	if err != nil {
		return 0, "", fmt.Errorf("找不到系统用户 %q，请让默认作者与系统用户名/姓名一致", name)
	}
	return u.ID, u.Username, nil
}

func (s *Server) summarizeWork(w http.ResponseWriter, r *http.Request, id any, args toolArgs) {
	items, err := s.ai.Summarize(r.Context(), args.Conversation)
	if err != nil {
		s.writeToolError(w, r, id, err.Error())
		return
	}
	b, _ := json.Marshal(map[string]any{"items": items})
	s.writeToolResult(w, r, id, string(b))
}

func (s *Server) recordDailyWork(w http.ResponseWriter, r *http.Request, id any, args toolArgs, defaultAuthor string, ownerID int64) {
	userID, username, err := s.resolveOwner(r, args.Author, defaultAuthor, ownerID)
	if err != nil {
		s.writeToolError(w, r, id, err.Error())
		return
	}

	entries := make([]model.WorkItem, 0, len(args.Entries))
	entries = append(entries, args.Entries...)
	if len(entries) == 0 && len(args.Items) > 0 {
		for _, item := range args.Items {
			entries = append(entries, model.WorkItem{Date: args.Date, Text: item, Status: "完成"})
		}
	}
	source := "mcp"
	if len(entries) == 0 {
		if strings.TrimSpace(args.Conversation) == "" {
			s.writeToolError(w, r, id, "请提供 conversation（对话待总结）或 items/entries（已总结条目）")
			return
		}
		items, err := s.ai.SummarizeStructured(r.Context(), args.Conversation)
		if err != nil {
			s.writeToolError(w, r, id, err.Error())
			return
		}
		for _, item := range items {
			entries = append(entries, item)
		}
		source = "ai"
	}

	dailyEntries := make([]model.DailyEntry, 0, len(entries))
	for _, e := range entries {
		dailyEntries = append(dailyEntries, model.DailyEntry{
			EntryDate: e.Date, Project: e.Project, Type: e.Type,
			Text: e.Text, Assignee: e.Assignee, Status: e.Status,
		})
	}

	saved, err := s.daily.Append(r.Context(), userID, args.Date, source, dailyEntries)
	if err != nil {
		s.writeToolError(w, r, id, err.Error())
		return
	}

	sb := strings.Builder{}
	fmt.Fprintf(&sb, "已写入 %s 的日报 %d 条：\n", username, len(saved))
	for _, it := range saved {
		fmt.Fprintf(&sb, "- [%s] %s%s%s（%s）\n", it.EntryDate, maybeTag(it.Project), maybeTag(it.Type), it.Text, it.Status)
	}
	sb.WriteString("\n提示：在平台「今日」可查看/修改；生成周报请调用 generate_weekly_report。")
	s.writeToolResult(w, r, id, sb.String())
}

func maybeTag(v string) string {
	if v == "" {
		return ""
	}
	return "[" + v + "] "
}

func (s *Server) listDailyEntries(w http.ResponseWriter, r *http.Request, id any, args toolArgs, defaultAuthor string, ownerID int64) {
	userID, _, err := s.resolveOwner(r, args.Author, defaultAuthor, ownerID)
	if err != nil {
		s.writeToolError(w, r, id, err.Error())
		return
	}
	list, err := s.daily.List(r.Context(), userID, args.From, args.To)
	if err != nil {
		s.writeToolError(w, r, id, err.Error())
		return
	}
	type row struct {
		ID        int64  `json:"id"`
		Date      string `json:"date"`
		Project   string `json:"project"`
		Type      string `json:"type"`
		Text      string `json:"text"`
		Assignee  string `json:"assignee"`
		Status    string `json:"status"`
		Source    string `json:"source"`
		UpdatedAt string `json:"updated_at"`
	}
	rows := make([]row, 0, len(list))
	for _, it := range list {
		rows = append(rows, row{ID: it.ID, Date: it.EntryDate, Project: it.Project, Type: it.Type, Text: it.Text, Assignee: it.Assignee, Status: it.Status, Source: it.Source, UpdatedAt: it.UpdatedAt})
	}
	b, _ := json.Marshal(map[string]any{"total": len(rows), "list": rows})
	s.writeToolResult(w, r, id, string(b))
}

func (s *Server) generateWeeklyReport(w http.ResponseWriter, r *http.Request, id any, args toolArgs, defaultAuthor string, ownerID int64) {
	userID, username, err := s.resolveOwner(r, args.Author, defaultAuthor, ownerID)
	if err != nil {
		s.writeToolError(w, r, id, err.Error())
		return
	}
	weekStart := strings.TrimSpace(args.WeekStart)
	if weekStart == "" {
		weekStart = time.Now().Format("2006-01-02")
	}
	report, err := s.weekly.Generate(r.Context(), userID, username, weekStart, false)
	if err != nil {
		s.writeToolError(w, r, id, err.Error())
		return
	}
	b, _ := json.Marshal(map[string]any{"id": report.ID, "title": report.Title, "author": report.Author, "week_start": report.WeekStart, "week_end": report.WeekEnd, "status": report.Status})
	s.writeToolResult(w, r, id, string(b))
}

func (s *Server) listWeeklyReports(w http.ResponseWriter, r *http.Request, id any, raw json.RawMessage) {
	var args listArgs
	if len(raw) > 0 {
		if err := json.Unmarshal(raw, &args); err != nil {
			s.writeToolError(w, r, id, "工具参数格式错误")
			return
		}
	}
	if args.Page < 1 {
		args.Page = 1
	}
	if args.PageSize < 1 {
		args.PageSize = 20
	}
	filter := repository.ListFilter{
		Page:          args.Page,
		PageSize:      args.PageSize,
		Author:        strings.TrimSpace(args.Author),
		Status:        strings.TrimSpace(args.Status),
		WeekStartFrom: strings.TrimSpace(args.WeekStartFrom),
		WeekStartTo:   strings.TrimSpace(args.WeekStartTo),
	}
	list, total, err := s.weekly.List(r.Context(), filter)
	if err != nil {
		s.writeToolError(w, r, id, err.Error())
		return
	}

	type row struct {
		ID        int64  `json:"id"`
		Title     string `json:"title"`
		Author    string `json:"author"`
		WeekStart string `json:"week_start"`
		WeekEnd   string `json:"week_end"`
		Status    string `json:"status"`
		UpdatedAt string `json:"updated_at"`
	}
	rows := make([]row, 0, len(list))
	for _, it := range list {
		rows = append(rows, row{ID: it.ID, Title: it.Title, Author: it.Author, WeekStart: it.WeekStart, WeekEnd: it.WeekEnd, Status: it.Status, UpdatedAt: it.UpdatedAt})
	}
	b, _ := json.Marshal(map[string]any{"total": total, "page": args.Page, "page_size": args.PageSize, "list": rows})
	s.writeToolResult(w, r, id, string(b))
}

func (s *Server) writeToolResult(w http.ResponseWriter, r *http.Request, id any, text string) {
	s.writeResult(w, r, id, map[string]any{
		"content": []rpcResult{{Type: "text", Text: text}},
		"isError": false,
	})
}

func (s *Server) writeToolError(w http.ResponseWriter, r *http.Request, id any, msg string) {
	s.writeResult(w, r, id, map[string]any{
		"content": []rpcResult{{Type: "text", Text: "错误：" + msg}},
		"isError": true,
	})
}
