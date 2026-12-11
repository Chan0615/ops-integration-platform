package auth

import (
	"net/http"
	"strings"

	"chanops/internal/httpx"
	"chanops/internal/service"
)

// Handler 认证 HTTP 处理器。
type Handler struct {
	svc *service.AuthService
}

func NewHandler(svc *service.AuthService) *Handler {
	return &Handler{svc: svc}
}

type loginReq struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type loginResp struct {
	Token       string   `json:"token"`
	User        any      `json:"user"`
	Permissions []string `json:"permissions"`
}

// Login POST /api/v1/auth/login
func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var in loginReq
	if err := httpx.DecodeJSON(r, &in); err != nil {
		httpx.WriteError(w, err)
		return
	}
	user, token, perms, err := h.svc.Login(r.Context(), in.Username, in.Password)
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	httpx.WriteOK(w, loginResp{Token: token, User: user, Permissions: perms})
}

// Logout POST /api/v1/auth/logout
func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) {
	token, ok := BearerToken(r.Header.Get("Authorization"))
	if ok && token != "" {
		_ = h.svc.Logout(r.Context(), token)
	}
	httpx.WriteOK(w, map[string]bool{"logged_out": true})
}

// Me GET /api/v1/auth/me
func (h *Handler) Me(w http.ResponseWriter, r *http.Request) {
	token, ok := BearerToken(r.Header.Get("Authorization"))
	if !ok || token == "" {
		httpx.WriteError(w, httpx.NewAppError(http.StatusUnauthorized, "未登录"))
		return
	}
	user, perms, err := h.svc.Me(r.Context(), token)
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	httpx.WriteOK(w, map[string]any{"user": user, "permissions": perms})
}

type checkReq struct {
	Username string `json:"username"`
}

// Check POST /api/v1/auth/check（外部平台凭平台 Token 调用，返回用户角色与权限）
func (h *Handler) CheckUser(w http.ResponseWriter, r *http.Request) {
	token, ok := BearerToken(r.Header.Get("Authorization"))
	if !ok || token == "" {
		httpx.WriteError(w, httpx.NewAppError(http.StatusUnauthorized, "缺少平台 Token"))
		return
	}
	if err := h.svc.ValidatePlatformToken(r.Context(), token); err != nil {
		httpx.WriteError(w, err)
		return
	}
	var in checkReq
	if err := httpx.DecodeJSON(r, &in); err != nil {
		httpx.WriteError(w, err)
		return
	}
	user, roles, perms, err := h.svc.CheckUser(r.Context(), in.Username)
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	httpx.WriteOK(w, map[string]any{
		"username":    user.Username,
		"real_name":   user.RealName,
		"roles":       roles,
		"permissions": perms,
	})
}

// BearerToken 解析 Authorization: Bearer <token>。
func BearerToken(header string) (string, bool) {
	parts := strings.SplitN(header, " ", 2)
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
		return "", false
	}
	return strings.TrimSpace(parts[1]), true
}