package ai

import (
	"net/http"

	"chanops/internal/httpx"
	"chanops/internal/service"
)

// Handler AI 相关 HTTP 处理器。
type Handler struct {
	svc *service.AIService
}

func NewHandler(svc *service.AIService) *Handler {
	return &Handler{svc: svc}
}

type summarizeReq struct {
	Text string `json:"text"`
}

type summarizeResp struct {
	Items []string `json:"items"`
}

// Summarize POST /api/v1/ai/summarize
func (h *Handler) Summarize(w http.ResponseWriter, r *http.Request) {
	var in summarizeReq
	if err := httpx.DecodeJSON(r, &in); err != nil {
		httpx.WriteError(w, err)
		return
	}
	items, err := h.svc.Summarize(r.Context(), in.Text)
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	httpx.WriteOK(w, summarizeResp{Items: items})
}

// SummarizeStructured POST /api/v1/ai/summarize-structured
func (h *Handler) SummarizeStructured(w http.ResponseWriter, r *http.Request) {
	var in summarizeReq
	if err := httpx.DecodeJSON(r, &in); err != nil { httpx.WriteError(w, err); return }
	items, err := h.svc.SummarizeStructured(r.Context(), in.Text)
	if err != nil { httpx.WriteError(w, err); return }
	httpx.WriteOK(w, map[string]any{"items": items})
}
