package weekly_report

import (
	"net/http"
	"strconv"

	"chanops/internal/httpx"
	"chanops/internal/model"
	"chanops/internal/repository"
	"chanops/internal/service"
)

// Handler 周报 HTTP 处理器。
type Handler struct {
	svc *service.WeeklyReportService
}

func NewHandler(svc *service.WeeklyReportService) *Handler {
	return &Handler{svc: svc}
}

type listResult struct {
	List     []model.WeeklyReport `json:"list"`
	Total    int64                `json:"total"`
	Page     int                  `json:"page"`
	PageSize int                  `json:"page_size"`
}

// List GET /api/v1/weekly-report
func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	f := repository.ListFilter{
		Author:        q.Get("author"),
		Status:        q.Get("status"),
		Keyword:       q.Get("keyword"),
		WeekStart:     q.Get("week_start"),
		WeekStartFrom: q.Get("week_start_from"),
		WeekStartTo:   q.Get("week_start_to"),
	}
	if f.Author == "" {
		f.Author = q.Get("author_name")
	}
	if v, err := strconv.Atoi(q.Get("page")); err == nil {
		f.Page = v
	}
	if v, err := strconv.Atoi(q.Get("page_size")); err == nil {
		f.PageSize = v
	}
	if f.Page < 1 {
		f.Page = 1
	}
	if f.PageSize < 1 {
		f.PageSize = 20
	}
	if f.PageSize > 100 {
		f.PageSize = 100
	}
	if f.Status != "" && f.Status != model.StatusDraft && f.Status != model.StatusSubmitted {
		httpx.WriteError(w, httpx.ErrBadRequest("status 只支持 draft / submitted"))
		return
	}

	list, total, err := h.svc.List(r.Context(), f)
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	httpx.WriteOK(w, listResult{List: list, Total: total, Page: f.Page, PageSize: f.PageSize})
}

// Get GET /api/v1/weekly-report/{id}
func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	item, err := h.svc.Get(r.Context(), id)
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	httpx.WriteOK(w, item)
}

// Create POST /api/v1/weekly-report
func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	var in service.Input
	if err := httpx.DecodeJSON(r, &in); err != nil {
		httpx.WriteError(w, err)
		return
	}
	if u := httpx.CurrentUser(r); u != nil {
		in.Author = u.Username
	}
	item, err := h.svc.Create(r.Context(), in)
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, 0, "创建成功", item)
}

// Update PUT /api/v1/weekly-report/{id}
func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	var in service.Input
	if err := httpx.DecodeJSON(r, &in); err != nil {
		httpx.WriteError(w, err)
		return
	}
	if u := httpx.CurrentUser(r); u != nil {
		in.Author = u.Username
	}
	item, err := h.svc.Update(r.Context(), id, in)
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	httpx.WriteOK(w, item)
}

// Submit POST /api/v1/weekly-report/{id}/submit
func (h *Handler) Submit(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	item, err := h.svc.Submit(r.Context(), id)
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	httpx.WriteOK(w, item)
}

// Withdraw POST /api/v1/weekly-report/{id}/withdraw
func (h *Handler) Withdraw(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	item, err := h.svc.Withdraw(r.Context(), id)
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	httpx.WriteOK(w, item)
}

// Generate POST /api/v1/weekly-report/generate  body: { week_start, force }
func (h *Handler) Generate(w http.ResponseWriter, r *http.Request) {
	u := httpx.CurrentUser(r)
	if u == nil {
		httpx.WriteJSON(w, http.StatusUnauthorized, http.StatusUnauthorized, "未登录", nil)
		return
	}
	var in struct {
		WeekStart string `json:"week_start"`
		Force     bool   `json:"force"`
	}
	if err := httpx.DecodeJSON(r, &in); err != nil {
		httpx.WriteError(w, err)
		return
	}
	item, err := h.svc.Generate(r.Context(), u.ID, u.Username, in.WeekStart, in.Force)
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	httpx.WriteOK(w, item)
}

// Delete DELETE /api/v1/weekly-report/{id}
func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	if err := h.svc.Delete(r.Context(), id); err != nil {
		httpx.WriteError(w, err)
		return
	}
	httpx.WriteOK(w, map[string]bool{"deleted": true})
}

// Authors GET /api/v1/weekly-report/authors
func (h *Handler) Authors(w http.ResponseWriter, r *http.Request) {
	authors, err := h.svc.Authors(r.Context())
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	httpx.WriteOK(w, authors)
}

// Stats GET /api/v1/weekly-report/stats
func (h *Handler) Stats(w http.ResponseWriter, r *http.Request) {
	stats, err := h.svc.Stats(r.Context())
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	httpx.WriteOK(w, stats)
}

func pathID(r *http.Request) (int64, error) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		return 0, httpx.ErrBadRequest("无效的 id")
	}
	return id, nil
}