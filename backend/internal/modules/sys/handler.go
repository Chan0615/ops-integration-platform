package sys

import (
	"net/http"
	"strconv"

	"chanops/internal/httpx"
	"chanops/internal/service"
)

// Handler 系统管理 HTTP 处理器。
type Handler struct {
	svc *service.SysService
}

func NewHandler(svc *service.SysService) *Handler {
	return &Handler{svc: svc}
}

// ---------- 用户 ----------

func (h *Handler) ListUsers(w http.ResponseWriter, r *http.Request) {
	list, err := h.svc.ListUsers(r.Context())
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	httpx.WriteOK(w, list)
}

func (h *Handler) CreateUser(w http.ResponseWriter, r *http.Request) {
	var in service.UserInput
	if err := httpx.DecodeJSON(r, &in); err != nil {
		httpx.WriteError(w, err)
		return
	}
	item, err := h.svc.CreateUser(r.Context(), in)
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	httpx.WriteOK(w, item)
}

func (h *Handler) UpdateUser(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	var in service.UserInput
	if err := httpx.DecodeJSON(r, &in); err != nil {
		httpx.WriteError(w, err)
		return
	}
	item, err := h.svc.UpdateUser(r.Context(), id, in)
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	httpx.WriteOK(w, item)
}

func (h *Handler) DeleteUser(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	if err := h.svc.DeleteUser(r.Context(), id); err != nil {
		httpx.WriteError(w, err)
		return
	}
	httpx.WriteOK(w, map[string]bool{"deleted": true})
}

// GetUserRoles GET /api/v1/system/users/{id}/roles
func (h *Handler) GetUserRoles(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	ids, err := h.svc.GetUserRoleIDs(r.Context(), id)
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	httpx.WriteOK(w, map[string]any{"user_id": id, "role_ids": ids})
}

type userRolesReq struct {
	RoleIDs []int64 `json:"role_ids"`
}

// SetUserRoles PUT /api/v1/system/users/{id}/roles
func (h *Handler) SetUserRoles(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	var in userRolesReq
	if err := httpx.DecodeJSON(r, &in); err != nil {
		httpx.WriteError(w, err)
		return
	}
	if err := h.svc.SetUserRoles(r.Context(), id, in.RoleIDs); err != nil {
		httpx.WriteError(w, err)
		return
	}
	httpx.WriteOK(w, map[string]bool{"saved": true})
}

// GetUserPermissions GET /api/v1/system/users/{id}/permissions
func (h *Handler) GetUserPermissions(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	perms, err := h.svc.GetUserPermissions(r.Context(), id)
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	httpx.WriteOK(w, map[string]any{"user_id": id, "permissions": perms})
}

// ---------- 角色 ----------

func (h *Handler) ListRoles(w http.ResponseWriter, r *http.Request) {
	list, err := h.svc.ListRoles(r.Context(), projectIDParam(r))
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	httpx.WriteOK(w, list)
}

func (h *Handler) CreateRole(w http.ResponseWriter, r *http.Request) {
	var in service.RoleInput
	if err := httpx.DecodeJSON(r, &in); err != nil {
		httpx.WriteError(w, err)
		return
	}
	item, err := h.svc.CreateRole(r.Context(), in)
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	httpx.WriteOK(w, item)
}

func (h *Handler) UpdateRole(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	var in service.RoleInput
	if err := httpx.DecodeJSON(r, &in); err != nil {
		httpx.WriteError(w, err)
		return
	}
	item, err := h.svc.UpdateRole(r.Context(), id, in)
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	httpx.WriteOK(w, item)
}

func (h *Handler) DeleteRole(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	if err := h.svc.DeleteRole(r.Context(), id); err != nil {
		httpx.WriteError(w, err)
		return
	}
	httpx.WriteOK(w, map[string]bool{"deleted": true})
}

// GetRolePermissions GET /api/v1/system/roles/{id}/permissions
func (h *Handler) GetRolePermissions(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	perms, err := h.svc.GetRolePermissions(r.Context(), id)
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	httpx.WriteOK(w, map[string]any{"role_id": id, "permissions": perms})
}

type rolePermsReq struct {
	Permissions []string `json:"permissions"`
}

// SetRolePermissions PUT /api/v1/system/roles/{id}/permissions
func (h *Handler) SetRolePermissions(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	var in rolePermsReq
	if err := httpx.DecodeJSON(r, &in); err != nil {
		httpx.WriteError(w, err)
		return
	}
	if err := h.svc.SetRolePermissions(r.Context(), id, in.Permissions); err != nil {
		httpx.WriteError(w, err)
		return
	}
	httpx.WriteOK(w, map[string]bool{"saved": true})
}

// ---------- 菜单 ----------

func (h *Handler) ListMenus(w http.ResponseWriter, r *http.Request) {
	list, err := h.svc.ListMenus(r.Context(), projectIDParam(r))
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	httpx.WriteOK(w, list)
}

func (h *Handler) CreateMenu(w http.ResponseWriter, r *http.Request) {
	var in service.MenuInput
	if err := httpx.DecodeJSON(r, &in); err != nil {
		httpx.WriteError(w, err)
		return
	}
	item, err := h.svc.CreateMenu(r.Context(), in)
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	httpx.WriteOK(w, item)
}

func (h *Handler) UpdateMenu(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	var in service.MenuInput
	if err := httpx.DecodeJSON(r, &in); err != nil {
		httpx.WriteError(w, err)
		return
	}
	item, err := h.svc.UpdateMenu(r.Context(), id, in)
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	httpx.WriteOK(w, item)
}

func (h *Handler) DeleteMenu(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	if err := h.svc.DeleteMenu(r.Context(), id); err != nil {
		httpx.WriteError(w, err)
		return
	}
	httpx.WriteOK(w, map[string]bool{"deleted": true})
}

// ---------- Token ----------

func (h *Handler) ListTokens(w http.ResponseWriter, r *http.Request) {
	var userID *int64
	if r.URL.Query().Get("mine") == "1" {
		if u := httpx.CurrentUser(r); u != nil {
			userID = &u.ID
		} else {
			userID = new(int64)
		}
	}
	list, err := h.svc.ListTokens(r.Context(), userID)
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	httpx.WriteOK(w, list)
}

func (h *Handler) CreateToken(w http.ResponseWriter, r *http.Request) {
	var in service.TokenInput
	if err := httpx.DecodeJSON(r, &in); err != nil {
		httpx.WriteError(w, err)
		return
	}
	var ownerID int64
	if u := httpx.CurrentUser(r); u != nil {
		ownerID = u.ID
	}
	item, err := h.svc.CreateToken(r.Context(), ownerID, in)
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	httpx.WriteOK(w, item)
}

func (h *Handler) UpdateToken(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	var body struct {
		service.TokenInput
		Status *bool `json:"status"`
	}
	if err := httpx.DecodeJSON(r, &body); err != nil {
		httpx.WriteError(w, err)
		return
	}
	item, err := h.svc.UpdateToken(r.Context(), id, body.TokenInput, body.Status)
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	httpx.WriteOK(w, item)
}

func (h *Handler) DeleteToken(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	if err := h.svc.DeleteToken(r.Context(), id); err != nil {
		httpx.WriteError(w, err)
		return
	}
	httpx.WriteOK(w, map[string]bool{"deleted": true})
}

// ---------- 项目管理 ----------

func (h *Handler) ListProjects(w http.ResponseWriter, r *http.Request) {
	list, err := h.svc.ListProjects(r.Context())
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	httpx.WriteOK(w, list)
}

func (h *Handler) CreateProject(w http.ResponseWriter, r *http.Request) {
	var in service.ProjectInput
	if err := httpx.DecodeJSON(r, &in); err != nil {
		httpx.WriteError(w, err)
		return
	}
	item, err := h.svc.CreateProject(r.Context(), in)
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	httpx.WriteOK(w, item)
}

func (h *Handler) UpdateProject(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	var in service.ProjectInput
	if err := httpx.DecodeJSON(r, &in); err != nil {
		httpx.WriteError(w, err)
		return
	}
	item, err := h.svc.UpdateProject(r.Context(), id, in)
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	httpx.WriteOK(w, item)
}

func (h *Handler) DeleteProject(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	if err := h.svc.DeleteProject(r.Context(), id); err != nil {
		httpx.WriteError(w, err)
		return
	}
	httpx.WriteOK(w, map[string]bool{"deleted": true})
}

func projectIDParam(r *http.Request) *int64 {
	s := r.URL.Query().Get("project_id")
	if s == "" {
		return nil
	}
	v, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return nil
	}
	return &v
}

func pathID(r *http.Request) (int64, error) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		return 0, httpx.ErrBadRequest("无效的 id")
	}
	return id, nil
}