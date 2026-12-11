package settings

import (
	"net/http"
	"strconv"

	"chanops/internal/httpx"
	"chanops/internal/service"
)

// Handler 系统设置 HTTP 处理器。
type Handler struct {
	svc *service.SettingsService
}

func NewHandler(svc *service.SettingsService) *Handler {
	return &Handler{svc: svc}
}

// ---------- AI 提供商 ----------

// ListProviders GET /api/v1/settings/ai/providers
func (h *Handler) ListProviders(w http.ResponseWriter, r *http.Request) {
	list, err := h.svc.ListAIProviders(r.Context())
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	httpx.WriteOK(w, list)
}

// CreateProvider POST /api/v1/settings/ai/providers
func (h *Handler) CreateProvider(w http.ResponseWriter, r *http.Request) {
	var in service.AIProviderInput
	if err := httpx.DecodeJSON(r, &in); err != nil {
		httpx.WriteError(w, err)
		return
	}
	if in.Name == "" || in.BaseURL == "" {
		httpx.WriteError(w, httpx.ErrBadRequest("名称和 AI 地址不能为空"))
		return
	}
	item, err := h.svc.CreateAIProvider(r.Context(), in)
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	httpx.WriteOK(w, item)
}

// UpdateProvider PUT /api/v1/settings/ai/providers/{id}
func (h *Handler) UpdateProvider(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	var in service.AIProviderInput
	if err := httpx.DecodeJSON(r, &in); err != nil {
		httpx.WriteError(w, err)
		return
	}
	if in.Name == "" || in.BaseURL == "" {
		httpx.WriteError(w, httpx.ErrBadRequest("名称和 AI 地址不能为空"))
		return
	}
	item, err := h.svc.UpdateAIProvider(r.Context(), id, in)
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	httpx.WriteOK(w, item)
}

// DeleteProvider DELETE /api/v1/settings/ai/providers/{id}
func (h *Handler) DeleteProvider(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	if err := h.svc.DeleteAIProvider(r.Context(), id); err != nil {
		httpx.WriteError(w, err)
		return
	}
	httpx.WriteOK(w, map[string]bool{"deleted": true})
}

// ActivateProvider POST /api/v1/settings/ai/providers/{id}/activate
func (h *Handler) ActivateProvider(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	item, err := h.svc.ActivateAIProvider(r.Context(), id)
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	httpx.WriteOK(w, item)
}

// ---------- MCP ----------

// GetMCP GET /api/v1/settings/mcp
func (h *Handler) GetMCP(w http.ResponseWriter, r *http.Request) {
	cfg, err := h.svc.GetMCP(r.Context())
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	httpx.WriteOK(w, cfg)
}

// SaveMCP PUT /api/v1/settings/mcp
func (h *Handler) SaveMCP(w http.ResponseWriter, r *http.Request) {
	var in service.SaveMCPInput
	if err := httpx.DecodeJSON(r, &in); err != nil {
		httpx.WriteError(w, err)
		return
	}
	cfg, err := h.svc.SaveMCP(r.Context(), in)
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	httpx.WriteOK(w, cfg)
}

func pathID(r *http.Request) (int64, error) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		return 0, httpx.ErrBadRequest("无效的 id")
	}
	return id, nil
}