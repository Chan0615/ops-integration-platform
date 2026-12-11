package daily

import (
	"database/sql"
	"errors"
	"net/http"
	"strconv"

	"chanops/internal/httpx"
	"chanops/internal/model"
	"chanops/internal/service"
)

// Handler 日报条目 HTTP 处理器。
type Handler struct {
	svc    *service.DailyService
	weekly *service.WeeklyReportService
}

func NewHandler(svc *service.DailyService, weekly *service.WeeklyReportService) *Handler {
	return &Handler{svc: svc, weekly: weekly}
}

func result(w http.ResponseWriter, data any, err error) {
	if errors.Is(err, sql.ErrNoRows) {
		err = httpx.ErrNotFound("日报条目不存在")
	}
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	httpx.WriteOK(w, data)
}

// List GET /api/v1/daily-entries?from=&to=
func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	u := httpx.CurrentUser(r)
	if u == nil {
		httpx.WriteJSON(w, http.StatusUnauthorized, http.StatusUnauthorized, "未登录", nil)
		return
	}
	q := r.URL.Query()
	list, err := h.svc.List(r.Context(), u.ID, q.Get("from"), q.Get("to"))
	result(w, list, err)
}

// ReplaceWeek POST /api/v1/daily-entries  body: { from, to, entries: [...] }
func (h *Handler) ReplaceWeek(w http.ResponseWriter, r *http.Request) {
	u := httpx.CurrentUser(r)
	if u == nil {
		httpx.WriteJSON(w, http.StatusUnauthorized, http.StatusUnauthorized, "未登录", nil)
		return
	}
	var in struct {
		From    string             `json:"from"`
		To      string             `json:"to"`
		Entries []model.DailyEntry `json:"entries"`
	}
	if err := httpx.DecodeJSON(r, &in); err != nil {
		httpx.WriteError(w, err)
		return
	}
	list, err := h.svc.ReplaceWeek(r.Context(), u.ID, in.From, in.To, in.Entries)
	if err != nil {
		httpx.WriteError(w, err)
		return
	}

	// 日报保存成功后，把本周日报汇总进本周周报草稿（无则新建，草稿则刷新；已提交则报冲突自动跳过）。
	weeklyRefreshed := false
	if _, werr := h.weekly.Generate(r.Context(), u.ID, u.Username, in.From, false); werr == nil {
		weeklyRefreshed = true
	}

	httpx.WriteOK(w, map[string]any{"items": list, "weekly_refreshed": weeklyRefreshed})
}

// Delete DELETE /api/v1/daily-entries/{id}
func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	u := httpx.CurrentUser(r)
	if u == nil {
		httpx.WriteJSON(w, http.StatusUnauthorized, http.StatusUnauthorized, "未登录", nil)
		return
	}
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		result(w, nil, httpx.ErrBadRequest("无效的 id"))
		return
	}
	if err := h.svc.Delete(r.Context(), id, u.ID); err != nil {
		result(w, nil, err)
		return
	}
	httpx.WriteOK(w, map[string]bool{"deleted": true})
}