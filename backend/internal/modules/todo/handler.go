package todo

import (
	"database/sql"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"chanops/internal/httpx"
	"chanops/internal/model"
	"chanops/internal/repository"
	"chanops/internal/service"
)

type Handler struct{ svc *service.TodoService }

func NewHandler(svc *service.TodoService) *Handler { return &Handler{svc: svc} }

func result(w http.ResponseWriter, data any, err error) {
	if errors.Is(err, sql.ErrNoRows) {
		err = httpx.ErrNotFound("待办不存在")
	}
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	httpx.WriteOK(w, data)
}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	page, _ := strconv.Atoi(q.Get("page"))
	size, _ := strconv.Atoi(q.Get("page_size"))
	f := repository.TodoFilter{
		Status: q.Get("status"), Assignee: q.Get("assignee"), Priority: q.Get("priority"),
		DueFrom: q.Get("due_from"), DueTo: q.Get("due_to"), Keyword: strings.TrimSpace(q.Get("keyword")),
		GroupBy: q.Get("group_by"), Sort: q.Get("sort"), Page: min(max(page, 1), 1000000), PageSize: 20,
	}
	if size > 0 {
		f.PageSize = min(size, 100)
	}
	if !repository.TodoStatusValid(f.Status) || !repository.TodoSortValid(f.Sort) || !repository.TodoGroupValid(f.GroupBy) {
		result(w, nil, httpx.ErrBadRequest("状态、排序或分组参数无效"))
		return
	}
	if f.Priority != "" {
		p, err := strconv.Atoi(f.Priority)
		if err != nil || !repository.TodoPriorityValid(p) {
			result(w, nil, httpx.ErrBadRequest("优先级无效"))
			return
		}
	}
	if (f.DueFrom != "" && !service.ValidTodoDate(f.DueFrom)) ||
		(f.DueTo != "" && !service.ValidTodoDate(f.DueTo)) ||
		(f.DueFrom != "" && f.DueTo != "" && f.DueFrom > f.DueTo) {
		result(w, nil, httpx.ErrBadRequest("截止日期范围无效"))
		return
	}
	items, total, groups, err := h.svc.Repo.List(r.Context(), f)
	if err != nil {
		result(w, nil, err)
		return
	}
	data := map[string]any{"items": items, "total": total, "page": f.Page, "page_size": f.PageSize}
	if f.GroupBy != "" {
		data["groups"] = groups
	}
	result(w, data, nil)
}

func pathID(w http.ResponseWriter, r *http.Request) int64 {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		result(w, nil, httpx.ErrBadRequest("无效的 id"))
		return 0
	}
	return id
}

func (h *Handler) save(w http.ResponseWriter, r *http.Request, id int64) {
	var item = model.TodoItem{Priority: 2}
	if err := httpx.DecodeJSON(r, &item); err != nil {
		result(w, nil, err)
		return
	}
	item.ID = id
	saved, err := h.svc.Save(r.Context(), &item)
	result(w, saved, err)
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) { h.save(w, r, 0) }

func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	if id := pathID(w, r); id != 0 {
		h.save(w, r, id)
	}
}

func (h *Handler) Done(w http.ResponseWriter, r *http.Request) {
	id := pathID(w, r)
	if id == 0 {
		return
	}
	var input struct {
		IsDone *bool `json:"is_done"`
	}
	if err := httpx.DecodeJSON(r, &input); err != nil {
		result(w, nil, err)
		return
	}
	if input.IsDone == nil {
		result(w, nil, httpx.ErrBadRequest("请提供 is_done"))
		return
	}
	if err := h.svc.Repo.SetDone(r.Context(), id, *input.IsDone); err != nil {
		result(w, nil, err)
		return
	}
	item, err := h.svc.Repo.Get(r.Context(), id)
	result(w, item, err)
}

func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	if id := pathID(w, r); id != 0 {
		result(w, map[string]bool{"deleted": true}, h.svc.Repo.Delete(r.Context(), id))
	}
}

func (h *Handler) Stats(w http.ResponseWriter, r *http.Request) {
	total, pending, done, overdue, people, err := h.svc.Repo.Stats(r.Context())
	rate := float64(0)
	if total > 0 {
		rate = float64(done) * 100 / float64(total)
	}
	result(w, map[string]any{"total": total, "pending": pending, "done": done, "overdue": overdue,
		"done_rate": rate, "by_assignee": people}, err)
}

// ---------- 自定义字段 ----------

// ListFields GET /api/v1/todos/fields
func (h *Handler) ListFields(w http.ResponseWriter, r *http.Request) {
	fields, err := h.svc.Repo.ListFields(r.Context())
	result(w, fields, err)
}

// SaveField POST /api/v1/todos/fields / PUT /api/v1/todos/fields/{id}
func (h *Handler) saveField(w http.ResponseWriter, r *http.Request, id int64) {
	var f model.TodoField
	if err := httpx.DecodeJSON(r, &f); err != nil {
		result(w, nil, err)
		return
	}
	f.ID = id
	saved, err := h.svc.SaveField(r.Context(), &f)
	result(w, saved, err)
}

func (h *Handler) CreateField(w http.ResponseWriter, r *http.Request) { h.saveField(w, r, 0) }

func (h *Handler) UpdateField(w http.ResponseWriter, r *http.Request) {
	if id := pathID(w, r); id != 0 {
		h.saveField(w, r, id)
	}
}

// DeleteField DELETE /api/v1/todos/fields/{id}
func (h *Handler) DeleteField(w http.ResponseWriter, r *http.Request) {
	id := pathID(w, r)
	if id == 0 {
		return
	}
	result(w, map[string]bool{"deleted": true}, h.svc.DeleteField(r.Context(), id))
}
