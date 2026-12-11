package httpx

import (
	"context"
	"net/http"

	"chanops/internal/model"
)

type userCtxKey struct{}

// WithUser 把当前登录用户写入请求上下文。
func WithUser(r *http.Request, u *model.SysUser) *http.Request {
	return r.WithContext(context.WithValue(r.Context(), userCtxKey{}, u))
}

// CurrentUser 从请求上下文读取当前登录用户（未登录返回 nil）。
func CurrentUser(r *http.Request) *model.SysUser {
	u, _ := r.Context().Value(userCtxKey{}).(*model.SysUser)
	return u
}