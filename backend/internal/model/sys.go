package model

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
)

// StringList 以 JSON 数组形式存储的字符串列表（用于权限列表等）。
type StringList []string

// Scan 实现 sql.Scanner。
func (s *StringList) Scan(value any) error {
	if value == nil {
		*s = StringList{}
		return nil
	}
	var raw []byte
	switch v := value.(type) {
	case []byte:
		raw = v
	case string:
		raw = []byte(v)
	default:
		return fmt.Errorf("无法解析字符串列表类型 %T", value)
	}
	if len(raw) == 0 {
		*s = StringList{}
		return nil
	}
	return json.Unmarshal(raw, s)
}

// Value 实现 driver.Valuer。
func (s StringList) Value() (driver.Value, error) {
	if s == nil {
		s = StringList{}
	}
	return json.Marshal(s)
}

// SysUser 系统用户。
type SysUser struct {
	ID        int64    `json:"id"`
	Username  string   `json:"username"`
	RealName  string   `json:"real_name"`
	Email     string   `json:"email"`
	ManagerID int64    `json:"manager_id"` // 直接上级（sys_users.id）
	Status    bool     `json:"status"`
	Remark    string   `json:"remark"`
	Password  string   `json:"-"` // bcrypt 哈希，不对外返回
	Roles     []string `json:"roles"`     // 角色名（聚合）
	RoleIDs   []int64  `json:"role_ids"`  // 角色 ID（聚合）
	CreatedAt string   `json:"created_at"`
	UpdatedAt string   `json:"updated_at"`
}

// SysSession 登录会话。
type SysSession struct {
	ID        int64  `json:"id"`
	UserID    int64  `json:"user_id"`
	Token     string `json:"token"`
	ExpiresAt string `json:"expires_at"`
	CreatedAt string `json:"created_at"`
}

// SysRole 系统角色。
type SysRole struct {
	ID          int64  `json:"id"`
	ProjectID   int64  `json:"project_id"` // 0=平台内置
	Name        string `json:"name"`
	Code        string `json:"code"`
	Description string `json:"description"`
	Status      bool   `json:"status"`
	CreatedAt   string `json:"created_at"`
	UpdatedAt   string `json:"updated_at"`
}

// SysMenu 系统菜单。
type SysMenu struct {
	ID         int64  `json:"id"`
	ProjectID  int64  `json:"project_id"` // 0=平台内置
	ParentID   int64  `json:"parent_id"`
	Name       string `json:"name"`
	Type       string `json:"type"` // dir=目录, menu=菜单, button=按钮
	Path       string `json:"path"`
	Icon       string `json:"icon"`
	Permission string `json:"permission"` // 权限标识，如 system:user:add
	Sort       int    `json:"sort"`
	Status     bool   `json:"status"`
	CreatedAt  string `json:"created_at"`
	UpdatedAt  string `json:"updated_at"`
}

// SysProject 接入项目（其他平台调用本底层权限中心时用于区分）。
type SysProject struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	Code        string `json:"code"`
	Description string `json:"description"`
	Status      bool   `json:"status"`
	CreatedAt   string `json:"created_at"`
	UpdatedAt   string `json:"updated_at"`
}

// SysToken 访问 Token（同时用于 MCP 鉴权）。
type SysToken struct {
	ID          int64      `json:"id"`
	UserID      int64      `json:"user_id"` // 归属用户，0=平台/未归属
	Name        string     `json:"name"`
	Token       string     `json:"token"`
	Status      bool       `json:"status"`
	Permissions StringList `json:"permissions"` // ["weekly-report","ai"]；含 "*" 表示全部
	ExpiresAt   string     `json:"expires_at"`  // 空=永不过期
	Remark      string     `json:"remark"`
	CreatedAt   string     `json:"created_at"`
	UpdatedAt   string     `json:"updated_at"`
}