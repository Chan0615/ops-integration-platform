package repository

import (
	"context"
	"database/sql"
	"fmt"

	"chanops/internal/model"
)

// SysRepo 系统管理（用户/角色/菜单/Token）的数据访问。
type SysRepo struct {
	db *sql.DB
}

func NewSysRepo(db *sql.DB) *SysRepo {
	return &SysRepo{db: db}
}

// ---------- 用户 ----------

func (r *SysRepo) ListUsers(ctx context.Context) ([]model.SysUser, error) {
	rows, err := r.db.QueryContext(ctx,
		"SELECT id, username, real_name, email, manager_id, status, remark, created_at, updated_at FROM sys_users ORDER BY id DESC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := []model.SysUser{}
	for rows.Next() {
		var u model.SysUser
		var status int
		if err := rows.Scan(&u.ID, &u.Username, &u.RealName, &u.Email, &u.ManagerID, &status, &u.Remark, &u.CreatedAt, &u.UpdatedAt); err != nil {
			return nil, err
		}
		u.Status = status != 0
		list = append(list, u)
	}
	return list, rows.Err()
}

func (r *SysRepo) GetUser(ctx context.Context, id int64) (*model.SysUser, error) {
	u := &model.SysUser{}
	var status int
	err := r.db.QueryRowContext(ctx,
		"SELECT id, username, real_name, email, manager_id, status, remark, created_at, updated_at FROM sys_users WHERE id = ?", id,
	).Scan(&u.ID, &u.Username, &u.RealName, &u.Email, &u.ManagerID, &status, &u.Remark, &u.CreatedAt, &u.UpdatedAt)
	u.Status = status != 0
	return u, err
}

// GetUserByUsername 按用户名查询（含密码哈希，登录用）。
func (r *SysRepo) GetUserByUsername(ctx context.Context, username string) (*model.SysUser, error) {
	u := &model.SysUser{}
	var status int
	err := r.db.QueryRowContext(ctx,
		"SELECT id, username, real_name, email, manager_id, status, remark, password, created_at, updated_at FROM sys_users WHERE username = ?", username,
	).Scan(&u.ID, &u.Username, &u.RealName, &u.Email, &u.ManagerID, &status, &u.Remark, &u.Password, &u.CreatedAt, &u.UpdatedAt)
	u.Status = status != 0
	return u, err
}

// FindUserByName 按用户名或姓名查找启用用户（MCP 默认作者解析用）。
func (r *SysRepo) FindUserByName(ctx context.Context, name string) (*model.SysUser, error) {
	u := &model.SysUser{}
	var status int
	err := r.db.QueryRowContext(ctx,
		"SELECT id, username, real_name, email, manager_id, status, remark, created_at, updated_at FROM sys_users WHERE username = ? OR real_name = ? ORDER BY (username = ?) DESC LIMIT 1",
		name, name, name,
	).Scan(&u.ID, &u.Username, &u.RealName, &u.Email, &u.ManagerID, &status, &u.Remark, &u.CreatedAt, &u.UpdatedAt)
	if err != nil {
		return nil, err
	}
	u.Status = status != 0
	return u, nil
}

func (r *SysRepo) CreateUser(ctx context.Context, u *model.SysUser) (int64, error) {
	res, err := r.db.ExecContext(ctx,
		"INSERT INTO sys_users (username, real_name, email, manager_id, password, status, remark) VALUES (?, ?, ?, ?, ?, ?, ?)",
		u.Username, u.RealName, u.Email, u.ManagerID, u.Password, u.Status, u.Remark)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

// SetUserPassword 更新用户密码哈希。
func (r *SysRepo) SetUserPassword(ctx context.Context, id int64, passwordHash string) error {
	_, err := r.db.ExecContext(ctx, "UPDATE sys_users SET password = ? WHERE id = ?", passwordHash, id)
	return err
}

func (r *SysRepo) UpdateUser(ctx context.Context, u *model.SysUser) error {
	_, err := r.db.ExecContext(ctx,
		"UPDATE sys_users SET username = ?, real_name = ?, email = ?, manager_id = ?, status = ?, remark = ? WHERE id = ?",
		u.Username, u.RealName, u.Email, u.ManagerID, u.Status, u.Remark, u.ID)
	return err
}

func (r *SysRepo) DeleteUser(ctx context.Context, id int64) error {
	_, err := r.db.ExecContext(ctx, "DELETE FROM sys_users WHERE id = ?", id)
	return err
}

func (r *SysRepo) CountUserByUsername(ctx context.Context, username string, excludeID int64) (int, error) {
	var n int
	err := r.db.QueryRowContext(ctx,
		"SELECT COUNT(*) FROM sys_users WHERE username = ? AND id <> ?", username, excludeID).Scan(&n)
	return n, err
}

// ---------- 角色 ----------

func (r *SysRepo) ListRoles(ctx context.Context, projectID *int64) ([]model.SysRole, error) {
	query := "SELECT id, project_id, name, code, description, status, created_at, updated_at FROM sys_roles"
	args := []any{}
	if projectID != nil {
		query += " WHERE project_id = ?"
		args = append(args, *projectID)
	}
	query += " ORDER BY project_id ASC, id ASC"

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := []model.SysRole{}
	for rows.Next() {
		var v model.SysRole
		var status int
		if err := rows.Scan(&v.ID, &v.ProjectID, &v.Name, &v.Code, &v.Description, &status, &v.CreatedAt, &v.UpdatedAt); err != nil {
			return nil, err
		}
		v.Status = status != 0
		list = append(list, v)
	}
	return list, rows.Err()
}

func (r *SysRepo) GetRole(ctx context.Context, id int64) (*model.SysRole, error) {
	v := &model.SysRole{}
	var status int
	err := r.db.QueryRowContext(ctx,
		"SELECT id, project_id, name, code, description, status, created_at, updated_at FROM sys_roles WHERE id = ?", id,
	).Scan(&v.ID, &v.ProjectID, &v.Name, &v.Code, &v.Description, &status, &v.CreatedAt, &v.UpdatedAt)
	v.Status = status != 0
	return v, err
}

func (r *SysRepo) CreateRole(ctx context.Context, v *model.SysRole) (int64, error) {
	res, err := r.db.ExecContext(ctx,
		"INSERT INTO sys_roles (project_id, name, code, description, status) VALUES (?, ?, ?, ?, ?)",
		v.ProjectID, v.Name, v.Code, v.Description, v.Status)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (r *SysRepo) UpdateRole(ctx context.Context, v *model.SysRole) error {
	_, err := r.db.ExecContext(ctx,
		"UPDATE sys_roles SET project_id = ?, name = ?, code = ?, description = ?, status = ? WHERE id = ?",
		v.ProjectID, v.Name, v.Code, v.Description, v.Status, v.ID)
	return err
}

func (r *SysRepo) DeleteRole(ctx context.Context, id int64) error {
	_, err := r.db.ExecContext(ctx, "DELETE FROM sys_roles WHERE id = ?", id)
	return err
}

func (r *SysRepo) CountRoleByCode(ctx context.Context, projectID int64, code string, excludeID int64) (int, error) {
	var n int
	err := r.db.QueryRowContext(ctx,
		"SELECT COUNT(*) FROM sys_roles WHERE project_id = ? AND code = ? AND id <> ?", projectID, code, excludeID).Scan(&n)
	return n, err
}

// ---------- 菜单 ----------

func (r *SysRepo) ListMenus(ctx context.Context, projectID *int64) ([]model.SysMenu, error) {
	query := "SELECT id, project_id, parent_id, name, type, path, icon, permission, sort, status, created_at, updated_at FROM sys_menus"
	args := []any{}
	if projectID != nil {
		query += " WHERE project_id = ?"
		args = append(args, *projectID)
	}
	query += " ORDER BY project_id ASC, sort ASC, id ASC"

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := []model.SysMenu{}
	for rows.Next() {
		var v model.SysMenu
		var status int
		if err := rows.Scan(&v.ID, &v.ProjectID, &v.ParentID, &v.Name, &v.Type, &v.Path, &v.Icon, &v.Permission, &v.Sort, &status, &v.CreatedAt, &v.UpdatedAt); err != nil {
			return nil, err
		}
		v.Status = status != 0
		list = append(list, v)
	}
	return list, rows.Err()
}

func (r *SysRepo) GetMenu(ctx context.Context, id int64) (*model.SysMenu, error) {
	v := &model.SysMenu{}
	var status int
	err := r.db.QueryRowContext(ctx,
		"SELECT id, project_id, parent_id, name, type, path, icon, permission, sort, status, created_at, updated_at FROM sys_menus WHERE id = ?", id,
	).Scan(&v.ID, &v.ProjectID, &v.ParentID, &v.Name, &v.Type, &v.Path, &v.Icon, &v.Permission, &v.Sort, &status, &v.CreatedAt, &v.UpdatedAt)
	v.Status = status != 0
	return v, err
}

func (r *SysRepo) CreateMenu(ctx context.Context, v *model.SysMenu) (int64, error) {
	res, err := r.db.ExecContext(ctx,
		"INSERT INTO sys_menus (project_id, parent_id, name, type, path, icon, permission, sort, status) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)",
		v.ProjectID, v.ParentID, v.Name, v.Type, v.Path, v.Icon, v.Permission, v.Sort, v.Status)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (r *SysRepo) UpdateMenu(ctx context.Context, v *model.SysMenu) error {
	_, err := r.db.ExecContext(ctx,
		"UPDATE sys_menus SET project_id = ?, parent_id = ?, name = ?, type = ?, path = ?, icon = ?, permission = ?, sort = ?, status = ? WHERE id = ?",
		v.ProjectID, v.ParentID, v.Name, v.Type, v.Path, v.Icon, v.Permission, v.Sort, v.Status, v.ID)
	return err
}

func (r *SysRepo) DeleteMenu(ctx context.Context, id int64) error {
	_, err := r.db.ExecContext(ctx, "DELETE FROM sys_menus WHERE id = ? OR parent_id = ?", id, id)
	return err
}

// ---------- Token ----------

func (r *SysRepo) ListTokens(ctx context.Context, userID *int64) ([]model.SysToken, error) {
	query := "SELECT id, user_id, name, token, status, permissions, COALESCE(expires_at, ''), remark, created_at, updated_at FROM sys_tokens"
	args := []any{}
	if userID != nil {
		query += " WHERE user_id = ?"
		args = append(args, *userID)
	}
	query += " ORDER BY id DESC"

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := []model.SysToken{}
	for rows.Next() {
		var v model.SysToken
		var status int
		if err := rows.Scan(&v.ID, &v.UserID, &v.Name, &v.Token, &status, &v.Permissions, &v.ExpiresAt, &v.Remark, &v.CreatedAt, &v.UpdatedAt); err != nil {
			return nil, err
		}
		v.Status = status != 0
		list = append(list, v)
	}
	return list, rows.Err()
}

func (r *SysRepo) GetToken(ctx context.Context, id int64) (*model.SysToken, error) {
	v := &model.SysToken{}
	var status int
	err := r.db.QueryRowContext(ctx,
		"SELECT id, user_id, name, token, status, permissions, COALESCE(expires_at, ''), remark, created_at, updated_at FROM sys_tokens WHERE id = ?", id,
	).Scan(&v.ID, &v.UserID, &v.Name, &v.Token, &status, &v.Permissions, &v.ExpiresAt, &v.Remark, &v.CreatedAt, &v.UpdatedAt)
	v.Status = status != 0
	return v, err
}

// FindActiveTokenByValue 按 token 值查询启用且未过期的 token（用于 MCP / 外部平台鉴权）。
func (r *SysRepo) FindActiveTokenByValue(ctx context.Context, value string) (*model.SysToken, error) {
	v := &model.SysToken{}
	var status int
	err := r.db.QueryRowContext(ctx,
		"SELECT id, user_id, name, token, status, permissions, COALESCE(expires_at, ''), remark, created_at, updated_at FROM sys_tokens WHERE token = ? AND status = 1 AND (expires_at IS NULL OR expires_at > NOW()) LIMIT 1", value,
	).Scan(&v.ID, &v.UserID, &v.Name, &v.Token, &status, &v.Permissions, &v.ExpiresAt, &v.Remark, &v.CreatedAt, &v.UpdatedAt)
	if err != nil {
		return nil, err
	}
	v.Status = status != 0
	return v, nil
}

func (r *SysRepo) CreateToken(ctx context.Context, v *model.SysToken) (int64, error) {
	var expires any
	if v.ExpiresAt != "" {
		expires = v.ExpiresAt
	}
	res, err := r.db.ExecContext(ctx,
		"INSERT INTO sys_tokens (user_id, name, token, status, permissions, expires_at, remark) VALUES (?, ?, ?, ?, ?, ?, ?)",
		v.UserID, v.Name, v.Token, v.Status, v.Permissions, expires, v.Remark)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (r *SysRepo) UpdateToken(ctx context.Context, v *model.SysToken) error {
	var expires any
	if v.ExpiresAt != "" {
		expires = v.ExpiresAt
	}
	_, err := r.db.ExecContext(ctx,
		"UPDATE sys_tokens SET name = ?, status = ?, permissions = ?, expires_at = ?, remark = ? WHERE id = ?",
		v.Name, v.Status, v.Permissions, expires, v.Remark, v.ID)
	return err
}

func (r *SysRepo) DeleteToken(ctx context.Context, id int64) error {
	_, err := r.db.ExecContext(ctx, "DELETE FROM sys_tokens WHERE id = ?", id)
	return err
}

// ---------- 会话 ----------

// CreateSession 创建登录会话。
func (r *SysRepo) CreateSession(ctx context.Context, userID int64, token, expiresAt string) error {
	_, err := r.db.ExecContext(ctx,
		"INSERT INTO sys_sessions (user_id, token, expires_at) VALUES (?, ?, ?)",
		userID, token, expiresAt)
	return err
}

// DeleteSession 删除会话（登出）。
func (r *SysRepo) DeleteSession(ctx context.Context, token string) error {
	_, err := r.db.ExecContext(ctx, "DELETE FROM sys_sessions WHERE token = ?", token)
	return err
}

// FindUserBySessionToken 按会话 token 查询未过期会话对应的用户。
func (r *SysRepo) FindUserBySessionToken(ctx context.Context, token string) (*model.SysUser, error) {
	u := &model.SysUser{}
	var status int
	err := r.db.QueryRowContext(ctx,
		`SELECT u.id, u.username, u.real_name, u.email, u.manager_id, u.status, u.remark, u.created_at, u.updated_at
		 FROM sys_sessions s JOIN sys_users u ON u.id = s.user_id
		 WHERE s.token = ? AND s.expires_at > NOW()`, token,
	).Scan(&u.ID, &u.Username, &u.RealName, &u.Email, &u.ManagerID, &status, &u.Remark, &u.CreatedAt, &u.UpdatedAt)
	if err != nil {
		return nil, err
	}
	u.Status = status != 0
	return u, nil
}

// ---------- 用户-角色 ----------

// SetUserRoles 覆盖式设置用户角色。
func (r *SysRepo) SetUserRoles(ctx context.Context, userID int64, roleIDs []int64) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if _, err := tx.ExecContext(ctx, "DELETE FROM sys_user_roles WHERE user_id = ?", userID); err != nil {
		return err
	}
	for _, rid := range roleIDs {
		if _, err := tx.ExecContext(ctx, "INSERT IGNORE INTO sys_user_roles (user_id, role_id) VALUES (?, ?)", userID, rid); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// GetUserRoleIDs 查询用户的角色 ID 列表。
func (r *SysRepo) GetUserRoleIDs(ctx context.Context, userID int64) ([]int64, error) {
	rows, err := r.db.QueryContext(ctx, "SELECT role_id FROM sys_user_roles WHERE user_id = ?", userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	ids := []int64{}
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

// ListUserRolesAll 返回全部用户的角色（map[userID]roles）。
func (r *SysRepo) ListUserRolesAll(ctx context.Context) (map[int64][]model.SysRole, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT ur.user_id, r.id, r.name, r.code, r.description, r.status
		 FROM sys_user_roles ur JOIN sys_roles r ON r.id = ur.role_id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	m := map[int64][]model.SysRole{}
	for rows.Next() {
		var userID, roleID int64
		var name, code, desc string
		var status int
		if err := rows.Scan(&userID, &roleID, &name, &code, &desc, &status); err != nil {
			return nil, err
		}
		m[userID] = append(m[userID], model.SysRole{ID: roleID, Name: name, Code: code, Description: desc, Status: status != 0})
	}
	return m, rows.Err()
}

// GetUserRoles 查询单个用户的角色。
func (r *SysRepo) GetUserRoles(ctx context.Context, userID int64) ([]model.SysRole, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT r.id, r.name, r.code, r.description, r.status
		 FROM sys_user_roles ur JOIN sys_roles r ON r.id = ur.role_id
		 WHERE ur.user_id = ?`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := []model.SysRole{}
	for rows.Next() {
		var id int64
		var name, code, desc string
		var status int
		if err := rows.Scan(&id, &name, &code, &desc, &status); err != nil {
			return nil, err
		}
		list = append(list, model.SysRole{ID: id, Name: name, Code: code, Description: desc, Status: status != 0})
	}
	return list, rows.Err()
}

// ---------- 角色-权限 ----------

// SetRolePermissions 覆盖式设置角色权限。
func (r *SysRepo) SetRolePermissions(ctx context.Context, roleID int64, permissions []string) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if _, err := tx.ExecContext(ctx, "DELETE FROM sys_role_permissions WHERE role_id = ?", roleID); err != nil {
		return err
	}
	for _, p := range permissions {
		if _, err := tx.ExecContext(ctx, "INSERT IGNORE INTO sys_role_permissions (role_id, permission) VALUES (?, ?)", roleID, p); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// GetRolePermissions 查询角色权限列表。
func (r *SysRepo) GetRolePermissions(ctx context.Context, roleID int64) ([]string, error) {
	rows, err := r.db.QueryContext(ctx, "SELECT permission FROM sys_role_permissions WHERE role_id = ?", roleID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	perms := []string{}
	for rows.Next() {
		var p string
		if err := rows.Scan(&p); err != nil {
			return nil, err
		}
		perms = append(perms, p)
	}
	return perms, rows.Err()
}

// GetUserPermissions 聚合用户全部角色权限（去重）。
func (r *SysRepo) GetUserPermissions(ctx context.Context, userID int64) ([]string, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT DISTINCT p.permission
		 FROM sys_user_roles ur JOIN sys_role_permissions p ON p.role_id = ur.role_id
		 WHERE ur.user_id = ? ORDER BY p.permission`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	perms := []string{}
	for rows.Next() {
		var p string
		if err := rows.Scan(&p); err != nil {
			return nil, err
		}
		perms = append(perms, p)
	}
	return perms, rows.Err()
}

// ---------- 项目管理 ----------

func scanProject(row interface{ Scan(dest ...any) error }) (*model.SysProject, error) {
	p := &model.SysProject{}
	var status int
	if err := row.Scan(&p.ID, &p.Name, &p.Code, &p.Description, &status, &p.CreatedAt, &p.UpdatedAt); err != nil {
		return nil, err
	}
	p.Status = status != 0
	return p, nil
}

func (r *SysRepo) ListProjects(ctx context.Context) ([]model.SysProject, error) {
	rows, err := r.db.QueryContext(ctx,
		"SELECT id, name, code, description, status, created_at, updated_at FROM sys_projects ORDER BY id ASC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []model.SysProject{}
	for rows.Next() {
		p, err := scanProject(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, *p)
	}
	return list, rows.Err()
}

func (r *SysRepo) GetProject(ctx context.Context, id int64) (*model.SysProject, error) {
	row := r.db.QueryRowContext(ctx,
		"SELECT id, name, code, description, status, created_at, updated_at FROM sys_projects WHERE id = ?", id)
	return scanProject(row)
}

func (r *SysRepo) CountProjectByCode(ctx context.Context, code string, excludeID int64) (int, error) {
	var n int
	err := r.db.QueryRowContext(ctx,
		"SELECT COUNT(*) FROM sys_projects WHERE code = ? AND id <> ?", code, excludeID).Scan(&n)
	return n, err
}

func (r *SysRepo) CreateProject(ctx context.Context, p *model.SysProject) (int64, error) {
	res, err := r.db.ExecContext(ctx,
		"INSERT INTO sys_projects (name, code, description, status) VALUES (?, ?, ?, ?)",
		p.Name, p.Code, p.Description, p.Status)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (r *SysRepo) UpdateProject(ctx context.Context, p *model.SysProject) error {
	_, err := r.db.ExecContext(ctx,
		"UPDATE sys_projects SET name = ?, code = ?, description = ?, status = ? WHERE id = ?",
		p.Name, p.Code, p.Description, p.Status, p.ID)
	return err
}

func (r *SysRepo) DeleteProject(ctx context.Context, id int64) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if _, err := tx.ExecContext(ctx,
		"DELETE FROM sys_role_permissions WHERE role_id IN (SELECT id FROM sys_roles WHERE project_id = ?)", id); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, "DELETE FROM sys_roles WHERE project_id = ?", id); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, "DELETE FROM sys_menus WHERE project_id = ?", id); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, "DELETE FROM sys_projects WHERE id = ?", id); err != nil {
		return err
	}
	return tx.Commit()
}

// CopyDefaultRoles 把平台(project_id=0)角色复制到目标项目（含角色权限）。
func (r *SysRepo) CopyDefaultRoles(ctx context.Context, targetProjectID int64) error {
	rows, err := r.db.QueryContext(ctx,
		"SELECT id, name, code, description, status FROM sys_roles WHERE project_id = 0 ORDER BY id ASC")
	if err != nil {
		return err
	}
	type srcRole struct {
		id   int64
		name string
		code string
		st   bool
	}
	list := []srcRole{}
	for rows.Next() {
		var id int64
		var name, code, desc string
		var status int
		if err := rows.Scan(&id, &name, &code, &desc, &status); err != nil {
			rows.Close()
			return err
		}
		list = append(list, srcRole{id: id, name: name, code: code, st: status != 0})
	}
	rows.Close()

	for _, s := range list {
		newCode := fmt.Sprintf("%s_p%d", s.code, targetProjectID)
		res, err := r.db.ExecContext(ctx,
			"INSERT INTO sys_roles (project_id, name, code, description, status) VALUES (?, ?, ?, '', ?)",
			targetProjectID, s.name, newCode, s.st)
		if err != nil {
			return err
		}
		newID, _ := res.LastInsertId()
		if _, err := r.db.ExecContext(ctx,
			"INSERT INTO sys_role_permissions (role_id, permission) SELECT ?, permission FROM sys_role_permissions WHERE role_id = ?",
			newID, s.id); err != nil {
			return err
		}
	}
	return nil
}

// CopyDefaultMenus 把平台(project_id=0)菜单树复制到目标项目。
func (r *SysRepo) CopyDefaultMenus(ctx context.Context, targetProjectID int64) error {
	rows, err := r.db.QueryContext(ctx,
		"SELECT id, parent_id, name, type, path, icon, permission, sort, status FROM sys_menus WHERE project_id = 0 ORDER BY id ASC")
	if err != nil {
		return err
	}
	type srcMenu struct {
		id         int64
		parentID   int64
		name       string
		menuType   string
		path       string
		icon       string
		permission string
		sort       int
		status     bool
	}
	list := []srcMenu{}
	for rows.Next() {
		var v srcMenu
		var status int
		if err := rows.Scan(&v.id, &v.parentID, &v.name, &v.menuType, &v.path, &v.icon, &v.permission, &v.sort, &status); err != nil {
			rows.Close()
			return err
		}
		v.status = status != 0
		list = append(list, v)
	}
	rows.Close()

	idMap := map[int64]int64{}
	for _, m := range list {
		newParent := idMap[m.parentID] // 父级若未复制则为 0
		res, err := r.db.ExecContext(ctx,
			"INSERT INTO sys_menus (project_id, parent_id, name, type, path, icon, permission, sort, status) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)",
			targetProjectID, newParent, m.name, m.menuType, m.path, m.icon, m.permission, m.sort, m.status)
		if err != nil {
			return err
		}
		newID, _ := res.LastInsertId()
		idMap[m.id] = newID
	}
	return nil
}