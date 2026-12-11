package service

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"chanops/internal/httpx"
	"chanops/internal/model"
	"chanops/internal/repository"
)

// SysService 系统管理（用户/角色/菜单/Token）业务逻辑。
type SysService struct {
	repo *repository.SysRepo
}

func NewSysService(repo *repository.SysRepo) *SysService {
	return &SysService{repo: repo}
}

// ---------- 用户 ----------

type UserInput struct {
	Username  string `json:"username"`
	RealName  string `json:"real_name"`
	Email     string `json:"email"`
	ManagerID int64  `json:"manager_id"` // 直接上级
	Password  string `json:"password"`   // 可选；留空则不修改密码
	Status    bool   `json:"status"`
	Remark    string `json:"remark"`
}

func (s *SysService) ListUsers(ctx context.Context) ([]model.SysUser, error) {
	users, err := s.repo.ListUsers(ctx)
	if err != nil {
		return nil, err
	}
	return s.attachRoles(ctx, users)
}

func (s *SysService) attachRoles(ctx context.Context, users []model.SysUser) ([]model.SysUser, error) {
	roleMap, err := s.repo.ListUserRolesAll(ctx)
	if err != nil {
		return nil, err
	}
	for i := range users {
		roles := roleMap[users[i].ID]
		users[i].Roles = make([]string, 0, len(roles))
		users[i].RoleIDs = make([]int64, 0, len(roles))
		for _, r := range roles {
			users[i].RoleIDs = append(users[i].RoleIDs, r.ID)
			users[i].Roles = append(users[i].Roles, r.Name)
		}
	}
	return users, nil
}

func (s *SysService) CreateUser(ctx context.Context, in UserInput) (*model.SysUser, error) {
	username := strings.TrimSpace(in.Username)
	if username == "" || len(username) > 64 {
		return nil, httpx.ErrBadRequest("用户名不能为空且不超过 64 字符")
	}
	if n, err := s.repo.CountUserByUsername(ctx, username, 0); err != nil {
		return nil, err
	} else if n > 0 {
		return nil, httpx.ErrConflict("用户名已存在：" + username)
	}
	u := &model.SysUser{
		Username:  username,
		RealName:  strings.TrimSpace(in.RealName),
		Email:     strings.TrimSpace(in.Email),
		ManagerID: in.ManagerID,
		Status:    in.Status,
		Remark:    strings.TrimSpace(in.Remark),
	}
	if p := in.Password; p != "" {
		hash, err := HashPassword(p)
		if err != nil {
			return nil, err
		}
		u.Password = hash
	}
	id, err := s.repo.CreateUser(ctx, u)
	if err != nil {
		return nil, err
	}
	return s.repo.GetUser(ctx, id)
}

func (s *SysService) UpdateUser(ctx context.Context, id int64, in UserInput) (*model.SysUser, error) {
	if _, err := s.repo.GetUser(ctx, id); err != nil {
		return nil, mapNoRows(err, "用户不存在")
	}
	username := strings.TrimSpace(in.Username)
	if username == "" || len(username) > 64 {
		return nil, httpx.ErrBadRequest("用户名不能为空且不超过 64 字符")
	}
	if n, err := s.repo.CountUserByUsername(ctx, username, id); err != nil {
		return nil, err
	} else if n > 0 {
		return nil, httpx.ErrConflict("用户名已存在：" + username)
	}
	u := &model.SysUser{
		ID:        id,
		Username:  username,
		RealName:  strings.TrimSpace(in.RealName),
		Email:     strings.TrimSpace(in.Email),
		ManagerID: in.ManagerID,
		Status:    in.Status,
		Remark:    strings.TrimSpace(in.Remark),
	}
	if err := s.repo.UpdateUser(ctx, u); err != nil {
		return nil, err
	}
	if p := in.Password; p != "" {
		hash, err := HashPassword(p)
		if err != nil {
			return nil, err
		}
		if err := s.repo.SetUserPassword(ctx, id, hash); err != nil {
			return nil, err
		}
	}
	return s.repo.GetUser(ctx, id)
}

func (s *SysService) DeleteUser(ctx context.Context, id int64) error {
	if _, err := s.repo.GetUser(ctx, id); err != nil {
		return mapNoRows(err, "用户不存在")
	}
	return s.repo.DeleteUser(ctx, id)
}

// ---------- 用户-角色 / 角色-权限 ----------

func (s *SysService) GetUserRoleIDs(ctx context.Context, userID int64) ([]int64, error) {
	if _, err := s.repo.GetUser(ctx, userID); err != nil {
		return nil, mapNoRows(err, "用户不存在")
	}
	return s.repo.GetUserRoleIDs(ctx, userID)
}

func (s *SysService) SetUserRoles(ctx context.Context, userID int64, roleIDs []int64) error {
	if _, err := s.repo.GetUser(ctx, userID); err != nil {
		return mapNoRows(err, "用户不存在")
	}
	return s.repo.SetUserRoles(ctx, userID, roleIDs)
}

func (s *SysService) GetUserPermissions(ctx context.Context, userID int64) ([]string, error) {
	if _, err := s.repo.GetUser(ctx, userID); err != nil {
		return nil, mapNoRows(err, "用户不存在")
	}
	return s.repo.GetUserPermissions(ctx, userID)
}

func (s *SysService) GetRolePermissions(ctx context.Context, roleID int64) ([]string, error) {
	if _, err := s.repo.GetRole(ctx, roleID); err != nil {
		return nil, mapNoRows(err, "角色不存在")
	}
	return s.repo.GetRolePermissions(ctx, roleID)
}

func (s *SysService) SetRolePermissions(ctx context.Context, roleID int64, permissions []string) error {
	if _, err := s.repo.GetRole(ctx, roleID); err != nil {
		return mapNoRows(err, "角色不存在")
	}
	return s.repo.SetRolePermissions(ctx, roleID, cleanItems(permissions))
}

// ---------- 项目管理 ----------

type ProjectInput struct {
	Name        string `json:"name"`
	Code        string `json:"code"`
	Description string `json:"description"`
	Status      bool   `json:"status"`
}

func (s *SysService) ListProjects(ctx context.Context) ([]model.SysProject, error) {
	return s.repo.ListProjects(ctx)
}

// CreateProject 新建项目，并自动复制平台默认角色（超级管理员/游客）和默认菜单。
func (s *SysService) CreateProject(ctx context.Context, in ProjectInput) (*model.SysProject, error) {
	name, code := strings.TrimSpace(in.Name), strings.TrimSpace(in.Code)
	if name == "" || code == "" {
		return nil, httpx.ErrBadRequest("项目名称和编码不能为空")
	}
	if n, err := s.repo.CountProjectByCode(ctx, code, 0); err != nil {
		return nil, err
	} else if n > 0 {
		return nil, httpx.ErrConflict("项目编码已存在：" + code)
	}
	p := &model.SysProject{Name: name, Code: code, Description: strings.TrimSpace(in.Description), Status: in.Status}
	id, err := s.repo.CreateProject(ctx, p)
	if err != nil {
		return nil, err
	}
	if err := s.repo.CopyDefaultRoles(ctx, id); err != nil {
		return nil, err
	}
	if err := s.repo.CopyDefaultMenus(ctx, id); err != nil {
		return nil, err
	}
	return s.repo.GetProject(ctx, id)
}

func (s *SysService) UpdateProject(ctx context.Context, id int64, in ProjectInput) (*model.SysProject, error) {
	if _, err := s.repo.GetProject(ctx, id); err != nil {
		return nil, mapNoRows(err, "项目不存在")
	}
	name, code := strings.TrimSpace(in.Name), strings.TrimSpace(in.Code)
	if name == "" || code == "" {
		return nil, httpx.ErrBadRequest("项目名称和编码不能为空")
	}
	if n, err := s.repo.CountProjectByCode(ctx, code, id); err != nil {
		return nil, err
	} else if n > 0 {
		return nil, httpx.ErrConflict("项目编码已存在：" + code)
	}
	p := &model.SysProject{ID: id, Name: name, Code: code, Description: strings.TrimSpace(in.Description), Status: in.Status}
	if err := s.repo.UpdateProject(ctx, p); err != nil {
		return nil, err
	}
	return s.repo.GetProject(ctx, id)
}

func (s *SysService) DeleteProject(ctx context.Context, id int64) error {
	if _, err := s.repo.GetProject(ctx, id); err != nil {
		return mapNoRows(err, "项目不存在")
	}
	return s.repo.DeleteProject(ctx, id)
}

// ---------- 角色 ----------

type RoleInput struct {
	ProjectID   int64  `json:"project_id"`
	Name        string `json:"name"`
	Code        string `json:"code"`
	Description string `json:"description"`
	Status      bool   `json:"status"`
}

func (s *SysService) ListRoles(ctx context.Context, projectID *int64) ([]model.SysRole, error) {
	return s.repo.ListRoles(ctx, projectID)
}

func (s *SysService) CreateRole(ctx context.Context, in RoleInput) (*model.SysRole, error) {
	name, code := strings.TrimSpace(in.Name), strings.TrimSpace(in.Code)
	if name == "" || code == "" {
		return nil, httpx.ErrBadRequest("角色名称和编码不能为空")
	}
	if n, err := s.repo.CountRoleByCode(ctx, in.ProjectID, code, 0); err != nil {
		return nil, err
	} else if n > 0 {
		return nil, httpx.ErrConflict("角色编码已存在：" + code)
	}
	v := &model.SysRole{ProjectID: in.ProjectID, Name: name, Code: code, Description: strings.TrimSpace(in.Description), Status: in.Status}
	id, err := s.repo.CreateRole(ctx, v)
	if err != nil {
		return nil, err
	}
	return s.repo.GetRole(ctx, id)
}

func (s *SysService) UpdateRole(ctx context.Context, id int64, in RoleInput) (*model.SysRole, error) {
	if _, err := s.repo.GetRole(ctx, id); err != nil {
		return nil, mapNoRows(err, "角色不存在")
	}
	name, code := strings.TrimSpace(in.Name), strings.TrimSpace(in.Code)
	if name == "" || code == "" {
		return nil, httpx.ErrBadRequest("角色名称和编码不能为空")
	}
	if n, err := s.repo.CountRoleByCode(ctx, in.ProjectID, code, id); err != nil {
		return nil, err
	} else if n > 0 {
		return nil, httpx.ErrConflict("角色编码已存在：" + code)
	}
	v := &model.SysRole{ID: id, ProjectID: in.ProjectID, Name: name, Code: code, Description: strings.TrimSpace(in.Description), Status: in.Status}
	if err := s.repo.UpdateRole(ctx, v); err != nil {
		return nil, err
	}
	return s.repo.GetRole(ctx, id)
}

func (s *SysService) DeleteRole(ctx context.Context, id int64) error {
	if _, err := s.repo.GetRole(ctx, id); err != nil {
		return mapNoRows(err, "角色不存在")
	}
	return s.repo.DeleteRole(ctx, id)
}

// ---------- 菜单 ----------

type MenuInput struct {
	ProjectID  int64  `json:"project_id"`
	ParentID   int64  `json:"parent_id"`
	Name       string `json:"name"`
	Type       string `json:"type"`
	Path       string `json:"path"`
	Icon       string `json:"icon"`
	Permission string `json:"permission"`
	Sort       int    `json:"sort"`
	Status     bool   `json:"status"`
}

func normalizeMenuType(t string) string {
	t = strings.TrimSpace(t)
	switch t {
	case "dir", "menu", "button":
		return t
	default:
		return "menu"
	}
}

func (s *SysService) ListMenus(ctx context.Context, projectID *int64) ([]model.SysMenu, error) {
	return s.repo.ListMenus(ctx, projectID)
}

func (s *SysService) CreateMenu(ctx context.Context, in MenuInput) (*model.SysMenu, error) {
	name := strings.TrimSpace(in.Name)
	if name == "" {
		return nil, httpx.ErrBadRequest("菜单名称不能为空")
	}
	if in.ParentID != 0 {
		if _, err := s.repo.GetMenu(ctx, in.ParentID); err != nil {
			return nil, mapNoRows(err, "父级菜单不存在")
		}
	}
	v := &model.SysMenu{
		ProjectID:  in.ProjectID,
		ParentID:   in.ParentID,
		Name:       name,
		Type:       normalizeMenuType(in.Type),
		Path:       strings.TrimSpace(in.Path),
		Icon:       strings.TrimSpace(in.Icon),
		Permission: strings.TrimSpace(in.Permission),
		Sort:       in.Sort,
		Status:     in.Status,
	}
	id, err := s.repo.CreateMenu(ctx, v)
	if err != nil {
		return nil, err
	}
	return s.repo.GetMenu(ctx, id)
}

func (s *SysService) UpdateMenu(ctx context.Context, id int64, in MenuInput) (*model.SysMenu, error) {
	if _, err := s.repo.GetMenu(ctx, id); err != nil {
		return nil, mapNoRows(err, "菜单不存在")
	}
	name := strings.TrimSpace(in.Name)
	if name == "" {
		return nil, httpx.ErrBadRequest("菜单名称不能为空")
	}
	if in.ParentID == id {
		return nil, httpx.ErrBadRequest("父级菜单不能是自身")
	}
	if in.ParentID != 0 {
		if _, err := s.repo.GetMenu(ctx, in.ParentID); err != nil {
			return nil, mapNoRows(err, "父级菜单不存在")
		}
	}
	v := &model.SysMenu{
		ID:         id,
		ProjectID:  in.ProjectID,
		ParentID:   in.ParentID,
		Name:       name,
		Type:       normalizeMenuType(in.Type),
		Path:       strings.TrimSpace(in.Path),
		Icon:       strings.TrimSpace(in.Icon),
		Permission: strings.TrimSpace(in.Permission),
		Sort:       in.Sort,
		Status:     in.Status,
	}
	if err := s.repo.UpdateMenu(ctx, v); err != nil {
		return nil, err
	}
	return s.repo.GetMenu(ctx, id)
}

func (s *SysService) DeleteMenu(ctx context.Context, id int64) error {
	if _, err := s.repo.GetMenu(ctx, id); err != nil {
		return mapNoRows(err, "菜单不存在")
	}
	return s.repo.DeleteMenu(ctx, id)
}

// ---------- Token ----------

type TokenInput struct {
	Name        string   `json:"name"`
	Permissions []string `json:"permissions"`
	ExpiresAt   string   `json:"expires_at"`
	Remark      string   `json:"remark"`
}

func (s *SysService) ListTokens(ctx context.Context, userID *int64) ([]model.SysToken, error) {
	return s.repo.ListTokens(ctx, userID)
}

func (s *SysService) CreateToken(ctx context.Context, userID int64, in TokenInput) (*model.SysToken, error) {
	name := strings.TrimSpace(in.Name)
	if name == "" {
		return nil, httpx.ErrBadRequest("Token 名称不能为空")
	}
	token, err := generateToken()
	if err != nil {
		return nil, err
	}
	v := &model.SysToken{
		UserID:      userID,
		Name:        name,
		Token:       token,
		Status:      true,
		Permissions: model.StringList(in.Permissions),
		ExpiresAt:   strings.TrimSpace(in.ExpiresAt),
		Remark:      strings.TrimSpace(in.Remark),
	}
	id, err := s.repo.CreateToken(ctx, v)
	if err != nil {
		return nil, err
	}
	return s.repo.GetToken(ctx, id)
}

func (s *SysService) UpdateToken(ctx context.Context, id int64, in TokenInput, status *bool) (*model.SysToken, error) {
	existing, err := s.repo.GetToken(ctx, id)
	if err != nil {
		return nil, mapNoRows(err, "Token 不存在")
	}
	name := strings.TrimSpace(in.Name)
	if name == "" {
		name = existing.Name
	}
	st := existing.Status
	if status != nil {
		st = *status
	}
	permissions := existing.Permissions
	if in.Permissions != nil {
		permissions = model.StringList(in.Permissions)
	}
	v := &model.SysToken{
		ID:          id,
		Name:        name,
		Token:       existing.Token,
		Status:      st,
		Permissions: permissions,
		ExpiresAt:   strings.TrimSpace(in.ExpiresAt),
		Remark:      strings.TrimSpace(in.Remark),
	}
	if err := s.repo.UpdateToken(ctx, v); err != nil {
		return nil, err
	}
	return s.repo.GetToken(ctx, id)
}

func (s *SysService) DeleteToken(ctx context.Context, id int64) error {
	if _, err := s.repo.GetToken(ctx, id); err != nil {
		return mapNoRows(err, "Token 不存在")
	}
	return s.repo.DeleteToken(ctx, id)
}

// ---------- helper ----------

func mapNoRows(err error, msg string) error {
	if errors.Is(err, sql.ErrNoRows) {
		return httpx.ErrNotFound(msg)
	}
	return err
}