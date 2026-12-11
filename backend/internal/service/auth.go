package service

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"

	"chanops/internal/httpx"
	"chanops/internal/model"
	"chanops/internal/repository"
)

// AuthService 登录 / 登出 / 会话。
type AuthService struct {
	repo     *repository.SysRepo
	ldapURL  string
	client   *http.Client
	sessionTTL time.Duration
}

func NewAuthService(repo *repository.SysRepo, ldapURL string) *AuthService {
	return &AuthService{
		repo:       repo,
		ldapURL:    strings.TrimRight(strings.TrimSpace(ldapURL), "/"),
		client:     &http.Client{Timeout: 10 * time.Second},
		sessionTTL: 7 * 24 * time.Hour,
	}
}

// HashPassword 生成 bcrypt 哈希。
func HashPassword(plain string) (string, error) {
	b, err := bcrypt.GenerateFromPassword([]byte(plain), bcrypt.DefaultCost)
	return string(b), err
}

// Login 登录：优先本地账号，本地不存在或无密码时走 LDAP（域账号）。
func (s *AuthService) Login(ctx context.Context, username, password string) (*model.SysUser, string, []string, error) {
	username = strings.TrimSpace(username)

	u, err := s.repo.GetUserByUsername(ctx, username)
	if err == nil {
		if !u.Status {
			return nil, "", nil, httpx.ErrBadRequest("账号已禁用")
		}
		if u.Password != "" {
			if bcrypt.CompareHashAndPassword([]byte(u.Password), []byte(password)) != nil {
				return nil, "", nil, httpx.ErrBadRequest("用户名或密码错误")
			}
			return s.createSession(ctx, u)
		}
		// 本地账号存在但未设置密码：走 LDAP
	} else if !errors.Is(err, sql.ErrNoRows) {
		return nil, "", nil, err
	}

	// LDAP 域账号
	ldapUsername, displayName, email, err := s.ldapAuth(ctx, username, password)
	if err != nil {
		return nil, "", nil, err
	}
	if ldapUsername == "" {
		ldapUsername = username
	}
	u, err = s.ensureLocalUser(ctx, ldapUsername, displayName, email)
	if err != nil {
		return nil, "", nil, err
	}
	if !u.Status {
		return nil, "", nil, httpx.ErrBadRequest("账号已禁用")
	}
	return s.createSession(ctx, u)
}

func (s *AuthService) createSession(ctx context.Context, u *model.SysUser) (*model.SysUser, string, []string, error) {
	token, err := generateToken()
	if err != nil {
		return nil, "", nil, err
	}
	expires := time.Now().Add(s.sessionTTL).Format("2006-01-02 15:04:05")
	if err := s.repo.CreateSession(ctx, u.ID, token, expires); err != nil {
		return nil, "", nil, err
	}
	perms, err := s.repo.GetUserPermissions(ctx, u.ID)
	if err != nil {
		return nil, "", nil, err
	}
	return u, token, perms, nil
}

// ensureLocalUser 域账号首次登录时落库（无本地密码）。
func (s *AuthService) ensureLocalUser(ctx context.Context, username, displayName, email string) (*model.SysUser, error) {
	u, err := s.repo.GetUserByUsername(ctx, username)
	if err == nil {
		return u, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}
	nu := &model.SysUser{
		Username: username,
		RealName: displayName,
		Email:    email,
		Status:   true,
		Remark:   "LDAP 域账号",
	}
	if _, err := s.repo.CreateUser(ctx, nu); err != nil {
		return nil, err
	}
	return s.repo.GetUserByUsername(ctx, username)
}

// ldapAuth 调用 LDAP HTTP API（约定与 ops-navigation-center 一致）：
// POST {base}/login-new，body {"username","password","ouname":"dobest"}。
// 成功：HTTP 2xx 且 JSON 里 success 为真；失败：返回 msg。
func (s *AuthService) ldapAuth(ctx context.Context, username, password string) (ldapUsername, displayName, email string, err error) {
	if s.ldapURL == "" {
		return "", "", "", httpx.ErrBadRequest("用户名或密码错误")
	}

	payload, _ := json.Marshal(map[string]string{
		"username": username,
		"password": password,
		"ouname":   ldapOUName,
	})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.ldapURL+"/login-new", bytes.NewReader(payload))
	if err != nil {
		return "", "", "", err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := s.client.Do(req)
	if err != nil {
		return "", "", "", httpx.ErrBadRequest("LDAP 服务连接失败：" + err.Error())
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))

	var m map[string]any
	if err := json.Unmarshal(data, &m); err != nil {
		return "", "", "", httpx.ErrBadRequest("LDAP 服务返回异常，请稍后重试")
	}

	success := resp.StatusCode >= 200 && resp.StatusCode < 300 && ldapSuccess(m)
	if !success {
		msg, _ := m["msg"].(string)
		if strings.TrimSpace(msg) == "" {
			msg = "域账号或密码错误"
		}
		return "", "", "", httpx.ErrBadRequest(strings.TrimSpace(msg))
	}

	ldapUsername = ldapFirst(m, "username")
	if ldapUsername == "" {
		ldapUsername = username
	}
	displayName = ldapFirst(m, "display_name", "name", "real_name", "realName", "cn", "fullname")
	if displayName == "" {
		displayName = ldapUsername
	}
	email = ldapFirst(m, "email", "mail")
	return ldapUsername, displayName, email, nil
}

const ldapOUName = "dobest"

// ldapSuccess 判定 LDAP 响应的 success 字段（兼容 bool / string / float）。
func ldapSuccess(m map[string]any) bool {
	switch v := m["success"].(type) {
	case bool:
		return v
	case string:
		return strings.EqualFold(v, "true") || v == "1"
	case float64:
		return v != 0
	}
	return false
}

// ldapFirst 从响应里取第一个非空字符串值（兼容 string / []any / []string）。
func ldapFirst(m map[string]any, keys ...string) string {
	for _, key := range keys {
		switch v := m[key].(type) {
		case string:
			if s := strings.TrimSpace(v); s != "" {
				return s
			}
		case []any:
			if len(v) > 0 {
				if s, ok := v[0].(string); ok {
					return strings.TrimSpace(s)
				}
			}
		case []string:
			if len(v) > 0 {
				return strings.TrimSpace(v[0])
			}
		}
	}
	return ""
}

// Logout 删除会话。
func (s *AuthService) Logout(ctx context.Context, token string) error {
	return s.repo.DeleteSession(ctx, token)
}

// Me 根据会话 token 返回当前用户及其有效权限。
func (s *AuthService) Me(ctx context.Context, token string) (*model.SysUser, []string, error) {
	u, err := s.repo.FindUserBySessionToken(ctx, token)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil, httpx.NewAppError(401, "会话已失效，请重新登录")
		}
		return nil, nil, err
	}
	perms, err := s.repo.GetUserPermissions(ctx, u.ID)
	if err != nil {
		return nil, nil, err
	}
	roles, err := s.repo.GetUserRoles(ctx, u.ID)
	if err != nil {
		return nil, nil, err
	}
	u.Roles = make([]string, 0, len(roles))
	u.RoleIDs = make([]int64, 0, len(roles))
	for _, role := range roles {
		u.RoleIDs = append(u.RoleIDs, role.ID)
		u.Roles = append(u.Roles, role.Name)
	}
	return u, perms, nil
}

// ValidatePlatformToken 校验平台 Token（Token 管理里发的，供外部平台调用）。
func (s *AuthService) ValidatePlatformToken(ctx context.Context, token string) error {
	if _, err := s.repo.FindActiveTokenByValue(ctx, token); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return httpx.NewAppError(401, "平台 Token 无效、已停用或已过期")
		}
		return err
	}
	return nil
}

// CheckUser 按用户名返回用户、角色、有效权限（供外部平台对接底层鉴权）。
func (s *AuthService) CheckUser(ctx context.Context, username string) (*model.SysUser, []string, []string, error) {
	u, err := s.repo.GetUserByUsername(ctx, username)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil, nil, httpx.ErrNotFound("用户不存在")
		}
		return nil, nil, nil, err
	}
	roles, err := s.repo.GetUserRoles(ctx, u.ID)
	if err != nil {
		return nil, nil, nil, err
	}
	perms, err := s.repo.GetUserPermissions(ctx, u.ID)
	if err != nil {
		return nil, nil, nil, err
	}
	roleNames := make([]string, 0, len(roles))
	for _, r := range roles {
		roleNames = append(roleNames, r.Name)
	}
	return u, roleNames, perms, nil
}