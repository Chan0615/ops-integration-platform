package database

import (
	"database/sql"
	"fmt"
	"time"

	_ "github.com/go-sql-driver/mysql"
	"golang.org/x/crypto/bcrypt"

	"chanops/internal/config"
	"chanops/migrations"
)

const weeklyReportDDL = `
CREATE TABLE IF NOT EXISTS weekly_reports (
  id           BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键 ID',
  author       VARCHAR(64)     NOT NULL COMMENT '作者姓名',
  week_start   DATE            NOT NULL COMMENT '周起始日（周一）',
  week_end     DATE            NOT NULL COMMENT '周结束日（周日）',
  title        VARCHAR(255)    NOT NULL DEFAULT '' COMMENT '周报标题',
  status       VARCHAR(16)     NOT NULL DEFAULT 'draft' COMMENT '状态：draft=草稿, submitted=已提交',
  summary      TEXT            NULL COMMENT '摘要',
  content      JSON            NULL COMMENT '周报内容（JSON 数组，板块 title + 条目 items）',
  submitted_at DATETIME        NULL COMMENT '提交时间',
  created_at   DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  updated_at   DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  PRIMARY KEY (id),
  UNIQUE KEY uk_author_week (author, week_start) COMMENT '同一作者同一周唯一',
  KEY idx_status (status) COMMENT '状态索引',
  KEY idx_week_start (week_start) COMMENT '周起始索引'
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='周报表'`

const dailyEntriesDDL = `
CREATE TABLE IF NOT EXISTS daily_entries (
  id         BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键 ID',
  user_id    BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '归属用户 ID',
  entry_date DATE            NOT NULL COMMENT '日报日期',
  project    VARCHAR(64)     NOT NULL DEFAULT '' COMMENT '项目',
  type       VARCHAR(16)     NOT NULL DEFAULT '其他' COMMENT '类型：开发/优化/修复/配置/调研/部署/沟通/其他',
  text       VARCHAR(500)    NOT NULL COMMENT '工作内容',
  assignee   VARCHAR(64)     NOT NULL DEFAULT '' COMMENT '执行人（默认自己）',
  status     VARCHAR(16)     NOT NULL DEFAULT '完成' COMMENT '状态：完成/进行中/阻塞/计划',
  source     VARCHAR(16)     NOT NULL DEFAULT 'manual' COMMENT '来源：manual/ai/mcp',
  created_at DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  updated_at DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  deleted_at DATETIME        NULL COMMENT '软删除时间',
  PRIMARY KEY (id),
  KEY idx_user_date (user_id, entry_date) COMMENT '用户-日期索引',
  KEY idx_user (user_id) COMMENT '用户索引',
  KEY idx_deleted (deleted_at) COMMENT '软删除索引'
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='日报条目表'`

const aiProvidersDDL = `
CREATE TABLE IF NOT EXISTS ai_providers (
  id         BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键 ID',
  name       VARCHAR(64)  NOT NULL COMMENT 'AI 提供商名称',
  base_url   VARCHAR(255) NOT NULL DEFAULT '' COMMENT 'AI 接口地址（OpenAI 兼容）',
  api_key    VARCHAR(255) NOT NULL DEFAULT '' COMMENT 'API Key',
  model      VARCHAR(128) NOT NULL DEFAULT '' COMMENT '模型名称',
  builtin    TINYINT(1)   NOT NULL DEFAULT 0 COMMENT '是否内置：1=项目预置(不可删除)，0=用户自建',
  active     TINYINT(1)   NOT NULL DEFAULT 0 COMMENT '是否当前使用：1=当前使用，0=否',
  created_at DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  updated_at DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  PRIMARY KEY (id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='AI 提供商表'`

const todoFieldsDDL = `
CREATE TABLE IF NOT EXISTS todo_fields (
  id         BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键 ID',
  name       VARCHAR(64)     NOT NULL COMMENT '字段名称',
  type       VARCHAR(16)     NOT NULL DEFAULT 'text' COMMENT '类型：text/url/image/select',
  options    VARCHAR(512)    NOT NULL DEFAULT '' COMMENT 'select 类型的选项（逗号分隔）',
  sort       INT             NOT NULL DEFAULT 0 COMMENT '排序值',
  created_at DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  updated_at DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  PRIMARY KEY (id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='待办自定义字段表'`

const mcpSettingsDDL = `
CREATE TABLE IF NOT EXISTS mcp_settings (
  id             TINYINT UNSIGNED NOT NULL COMMENT '主键（恒为 1，单例配置）',
  enabled        TINYINT(1)  NOT NULL DEFAULT 0 COMMENT '是否启用 MCP：1=启用，0=停用',
  token          VARCHAR(64) NOT NULL DEFAULT '' COMMENT 'MCP 访问 Token',
  default_author VARCHAR(64) NOT NULL DEFAULT '' COMMENT '默认作者（Agent 未指定 author 时使用）',
  updated_at     DATETIME    NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  PRIMARY KEY (id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='MCP 配置表'`

const sysUsersDDL = `
CREATE TABLE IF NOT EXISTS sys_users (
  id         BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键 ID',
  username   VARCHAR(64)  NOT NULL COMMENT '用户名（唯一）',
  real_name  VARCHAR(64)  NOT NULL DEFAULT '' COMMENT '姓名',
  email      VARCHAR(128) NOT NULL DEFAULT '' COMMENT '邮箱',
  manager_id BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '直接上级用户 ID，0=无',
  password   VARCHAR(255) NOT NULL DEFAULT '' COMMENT '登录密码（bcrypt 哈希）',
  status     TINYINT(1)   NOT NULL DEFAULT 1 COMMENT '状态：1=启用，0=禁用',
  remark     VARCHAR(255) NOT NULL DEFAULT '' COMMENT '备注',
  created_at DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  updated_at DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  PRIMARY KEY (id),
  UNIQUE KEY uk_username (username) COMMENT '用户名唯一'
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='系统用户表'`

const sysSessionsDDL = `
CREATE TABLE IF NOT EXISTS sys_sessions (
  id         BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键 ID',
  user_id    BIGINT UNSIGNED NOT NULL COMMENT '用户 ID',
  token      VARCHAR(64)  NOT NULL COMMENT '会话 Token（唯一）',
  expires_at DATETIME     NOT NULL COMMENT '过期时间',
  created_at DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  PRIMARY KEY (id),
  UNIQUE KEY uk_token (token) COMMENT 'Token 唯一',
  KEY idx_user_id (user_id) COMMENT '用户索引',
  KEY idx_expires_at (expires_at) COMMENT '过期索引'
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='登录会话表'`

const sysUserRolesDDL = `
CREATE TABLE IF NOT EXISTS sys_user_roles (
  user_id BIGINT UNSIGNED NOT NULL COMMENT '用户 ID',
  role_id BIGINT UNSIGNED NOT NULL COMMENT '角色 ID',
  PRIMARY KEY (user_id, role_id),
  KEY idx_role_id (role_id) COMMENT '角色索引'
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='用户-角色关联表'`

const sysRolePermissionsDDL = `
CREATE TABLE IF NOT EXISTS sys_role_permissions (
  role_id    BIGINT UNSIGNED NOT NULL COMMENT '角色 ID',
  permission VARCHAR(128) NOT NULL COMMENT '权限标识（如 system:user:add；* 表示全部）',
  PRIMARY KEY (role_id, permission)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='角色-权限关联表'`

const sysRolesDDL = `
CREATE TABLE IF NOT EXISTS sys_roles (
  id          BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键 ID',
  project_id  BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '所属项目 ID，0=平台内置',
  name        VARCHAR(64)  NOT NULL COMMENT '角色名称',
  code        VARCHAR(64)  NOT NULL COMMENT '角色编码（项目内唯一）',
  description VARCHAR(255) NOT NULL DEFAULT '' COMMENT '角色描述',
  status      TINYINT(1)   NOT NULL DEFAULT 1 COMMENT '状态：1=启用，0=禁用',
  created_at  DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  updated_at  DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  PRIMARY KEY (id),
  KEY idx_project_id (project_id) COMMENT '项目索引',
  KEY idx_code (code) COMMENT '编码索引'
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='系统角色表'`

const sysMenusDDL = `
CREATE TABLE IF NOT EXISTS sys_menus (
  id         BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键 ID',
  project_id BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '所属项目 ID，0=平台内置',
  parent_id  BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '父级菜单 ID，0 为顶级',
  name       VARCHAR(64)  NOT NULL COMMENT '菜单名称',
  type       VARCHAR(16)  NOT NULL DEFAULT 'menu' COMMENT '类型：dir=目录，menu=菜单，button=按钮',
  path       VARCHAR(255) NOT NULL DEFAULT '' COMMENT '路由路径',
  icon       VARCHAR(64)  NOT NULL DEFAULT '' COMMENT '图标',
  permission VARCHAR(128) NOT NULL DEFAULT '' COMMENT '权限标识（如 system:user:add）',
  sort       INT          NOT NULL DEFAULT 0 COMMENT '排序值（越小越靠前）',
  status     TINYINT(1)   NOT NULL DEFAULT 1 COMMENT '状态：1=启用，0=禁用',
  created_at DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  updated_at DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  PRIMARY KEY (id),
  KEY idx_project_id (project_id) COMMENT '项目索引',
  KEY idx_parent_id (parent_id) COMMENT '父级索引',
  KEY idx_sort (sort) COMMENT '排序索引'
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='系统菜单表'`

const sysProjectsDDL = `
CREATE TABLE IF NOT EXISTS sys_projects (
  id          BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键 ID',
  name        VARCHAR(64)  NOT NULL COMMENT '项目名称',
  code        VARCHAR(64)  NOT NULL COMMENT '项目编码（唯一）',
  description VARCHAR(255) NOT NULL DEFAULT '' COMMENT '项目描述',
  status      TINYINT(1)   NOT NULL DEFAULT 1 COMMENT '状态：1=启用，0=停用',
  created_at  DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  updated_at  DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  PRIMARY KEY (id),
  UNIQUE KEY uk_code (code) COMMENT '项目编码唯一'
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='接入项目表'`

const sysTokensDDL = `
CREATE TABLE IF NOT EXISTS sys_tokens (
  id          BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键 ID',
  user_id     BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '归属用户 ID，0=平台/未归属',
  name        VARCHAR(64)  NOT NULL COMMENT 'Token 名称',
  token       VARCHAR(64)  NOT NULL COMMENT 'Token 值（唯一）',
  status      TINYINT(1)   NOT NULL DEFAULT 1 COMMENT '状态：1=启用，0=停用',
  permissions JSON         NULL COMMENT '权限列表（JSON 数组，如 ["weekly-report","ai"]；含 * 表示全部）',
  expires_at  DATETIME     NULL COMMENT '过期时间（空=永不过期）',
  remark      VARCHAR(255) NOT NULL DEFAULT '' COMMENT '备注',
  created_at  DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  updated_at  DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  PRIMARY KEY (id),
  UNIQUE KEY uk_token (token) COMMENT 'Token 值唯一',
  KEY idx_user_id (user_id) COMMENT '归属用户索引'
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='访问 Token 表（也用于 MCP 鉴权）'`

func collationFor(charset string) string {
	switch charset {
	case "utf8mb4":
		return "utf8mb4_unicode_ci"
	case "utf8":
		return "utf8_unicode_ci"
	case "latin1":
		return "latin1_swedish_ci"
	default:
		return "utf8mb4_unicode_ci"
	}
}

func dsn(cfg config.Database, withSchema bool) string {
	schema := ""
	if withSchema {
		schema = cfg.Name
	}
	return fmt.Sprintf(
		"%s:%s@tcp(%s:%d)/%s?charset=%s&loc=Local&timeout=5s&readTimeout=15s&writeTimeout=15s",
		cfg.User, cfg.Password, cfg.Host, cfg.Port, schema, cfg.Charset,
	)
}

// EnsureDatabase 连接 MySQL 并确保目标数据库存在（幂等）。
func EnsureDatabase(cfg config.Database) error {
	db, err := sql.Open("mysql", dsn(cfg, false))
	if err != nil {
		return fmt.Errorf("打开数据库连接失败: %w", err)
	}
	defer db.Close()

	stmt := fmt.Sprintf(
		"CREATE DATABASE IF NOT EXISTS `%s` DEFAULT CHARACTER SET %s COLLATE %s",
		cfg.Name, cfg.Charset, collationFor(cfg.Charset),
	)
	if _, err := db.Exec(stmt); err != nil {
		return fmt.Errorf("创建数据库失败: %w", err)
	}
	return nil
}

// Open 连接业务库并校验连通性。
func Open(cfg config.Database) (*sql.DB, error) {
	db, err := sql.Open("mysql", dsn(cfg, true))
	if err != nil {
		return nil, fmt.Errorf("打开数据库连接失败: %w", err)
	}
	db.SetMaxOpenConns(20)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(time.Hour)
	if err := db.Ping(); err != nil {
		db.Close()
		return nil, fmt.Errorf("数据库连接失败: %w", err)
	}
	return db, nil
}

// Migrate 执行幂等的表结构迁移。
func Migrate(db *sql.DB) error {
	for _, ddl := range []string{dailyEntriesDDL, weeklyReportDDL, aiProvidersDDL, mcpSettingsDDL, sysUsersDDL, sysSessionsDDL, sysRolesDDL, sysMenusDDL, sysTokensDDL, sysUserRolesDDL, sysRolePermissionsDDL, sysProjectsDDL, todoFieldsDDL} {
		if _, err := db.Exec(ddl); err != nil {
			return fmt.Errorf("执行表结构迁移失败: %w", err)
		}
	}

	// 兼容已存在的旧表：补充新增列。
	columns := []struct{ table, column, ddl string }{
		{"sys_users", "password", "`password` VARCHAR(255) NOT NULL DEFAULT '' COMMENT '登录密码（bcrypt 哈希）'"},
		{"sys_users", "manager_id", "`manager_id` BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '直接上级用户 ID，0=无'"},
		{"sys_roles", "project_id", "`project_id` BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '所属项目 ID，0=平台内置'"},
		{"sys_menus", "project_id", "`project_id` BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '所属项目 ID，0=平台内置'"},
		{"sys_menus", "type", "`type` VARCHAR(16) NOT NULL DEFAULT 'menu' COMMENT '类型：dir=目录，menu=菜单，button=按钮'"},
		{"sys_menus", "permission", "`permission` VARCHAR(128) NOT NULL DEFAULT '' COMMENT '权限标识（如 system:user:add）'"},
		{"sys_tokens", "permissions", "`permissions` JSON NULL COMMENT '权限列表（JSON 数组，如 [\"weekly-report\",\"ai\"]；含 * 表示全部）'"},
		{"sys_tokens", "user_id", "`user_id` BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '归属用户 ID，0=平台/未归属'"},
		{"todo_items", "extra_json", "`extra_json` JSON NULL COMMENT '自定义字段值（JSON 对象）'"},
	}
	for _, c := range columns {
		if err := ensureColumn(db, c.table, c.column, c.ddl); err != nil {
			return fmt.Errorf("补充列 %s.%s 失败: %w", c.table, c.column, err)
		}
	}

	if err := seedMenusIfEmpty(db); err != nil {
		return fmt.Errorf("初始化默认菜单失败: %w", err)
	}
	if _, err := db.Exec(migrations.TodoItems); err != nil {
		return fmt.Errorf("初始化待办表失败: %w", err)
	}
	if _, err := db.Exec("DROP TABLE IF EXISTS work_kanban_cards, work_logs, work_projects"); err != nil {
		return fmt.Errorf("清理旧工作日志表失败: %w", err)
	}
	// 清理 weekly_reports 旧版本遗留列（已不再使用的 source / log_refs）。
	for _, col := range []string{"source", "log_refs"} {
		if err := dropColumnIfExists(db, "weekly_reports", col); err != nil {
			return fmt.Errorf("清理旧周报字段 %s 失败: %w", col, err)
		}
	}
	// AI 提供商名称允许重复（同一服务多个模型都用同一个 name），移除旧版唯一索引。
	if err := dropIndexIfExists(db, "ai_providers", "uk_name"); err != nil {
		return fmt.Errorf("清理 AI 提供商旧唯一索引失败: %w", err)
	}
	if _, err := db.Exec(`INSERT INTO sys_menus (project_id, parent_id, name, type, path, icon, sort)
		SELECT 0, parent_id, '待办跟进', 'menu', '/todos', 'ProfileOutlined', sort + 1
		FROM sys_menus WHERE project_id = 0 AND type = 'menu' AND path = '/weekly-report'
		AND NOT EXISTS (SELECT 1 FROM sys_menus WHERE project_id = 0 AND path = '/todos')
		ORDER BY id LIMIT 1`); err != nil {
		return fmt.Errorf("初始化待办菜单失败: %w", err)
	}
	if err := seedButtonsIfMissing(db); err != nil {
		return fmt.Errorf("初始化按钮级菜单失败: %w", err)
	}
	if err := seedProjectMenusIfMissing(db); err != nil {
		return fmt.Errorf("初始化项目管理菜单失败: %w", err)
	}
	if err := ensureTokenMenuPermission(db); err != nil {
		return fmt.Errorf("设置 Token 管理菜单权限失败: %w", err)
	}
	if err := seedAdminIfEmpty(db); err != nil {
		return fmt.Errorf("初始化内置管理员失败: %w", err)
	}
	if err := seedDefaultRolesIfEmpty(db); err != nil {
		return fmt.Errorf("初始化默认角色失败: %w", err)
	}
	return nil
}

// seedButtonsIfMissing 菜单表没有按钮级数据时，内置各页面的按钮权限码。
func seedButtonsIfMissing(db *sql.DB) error {
	var n int
	if err := db.QueryRow("SELECT COUNT(*) FROM sys_menus WHERE type = 'button'").Scan(&n); err != nil {
		return err
	}
	if n > 0 {
		return nil
	}

	type btnSeed struct {
		parentPath, name, permission string
		sort                         int
	}
	buttons := []btnSeed{
		{"/weekly-report", "写周报", "weekly-report:add", 1},
		{"/weekly-report", "编辑周报", "weekly-report:edit", 2},
		{"/weekly-report", "提交周报", "weekly-report:submit", 3},
		{"/weekly-report", "删除周报", "weekly-report:delete", 4},
		{"/system/users", "新增用户", "system:user:add", 1},
		{"/system/users", "编辑用户", "system:user:edit", 2},
		{"/system/users", "删除用户", "system:user:delete", 3},
		{"/system/users", "分配角色", "system:user:role", 4},
		{"/system/roles", "新增角色", "system:role:add", 1},
		{"/system/roles", "编辑角色", "system:role:edit", 2},
		{"/system/roles", "删除角色", "system:role:delete", 3},
		{"/system/roles", "分配权限", "system:role:perm", 4},
		{"/system/menus", "新增菜单", "system:menu:add", 1},
		{"/system/menus", "编辑菜单", "system:menu:edit", 2},
		{"/system/menus", "删除菜单", "system:menu:delete", 3},
		{"/system/tokens", "生成 Token", "system:token:add", 1},
		{"/system/tokens", "启用/停用 Token", "system:token:update", 2},
		{"/system/tokens", "删除 Token", "system:token:delete", 3},
		{"/weekly-report", "生成周报", "weeklyreport:generate", 99},
	}

	for _, b := range buttons {
		var parentID int64
		if err := db.QueryRow("SELECT id FROM sys_menus WHERE path = ? AND type = 'menu'", b.parentPath).Scan(&parentID); err != nil {
			continue
		}
		if _, err := db.Exec(
			"INSERT INTO sys_menus (parent_id, name, type, path, icon, permission, sort, status) VALUES (?, ?, 'button', '', '', ?, ?, 1)",
			parentID, b.name, b.permission, b.sort,
		); err != nil {
			return err
		}
	}
	return nil
}

// ensureTokenMenuPermission 保证「Token 管理」菜单带权限码（只有管理员/有权限的角色可见）。
func ensureTokenMenuPermission(db *sql.DB) error {
	_, err := db.Exec(
		"UPDATE sys_menus SET permission = 'system:token:manage' WHERE project_id = 0 AND type = 'menu' AND path = '/system/tokens'")
	return err
}

// seedProjectMenusIfMissing 确保平台存在「项目管理」菜单及其按钮权限码。
func seedProjectMenusIfMissing(db *sql.DB) error {
	// 系统设置目录
	var sysDirID int64
	if err := db.QueryRow("SELECT id FROM sys_menus WHERE project_id = 0 AND type = 'dir' AND name = '系统设置'").Scan(&sysDirID); err != nil {
		return nil // 无系统设置目录则跳过
	}

	// 项目管理菜单
	menuID, err := ensureMenuRow(db, sysDirID, "项目管理", "menu", "/system/projects", "AppstoreOutlined", 6)
	if err != nil {
		return err
	}

	buttons := []struct{ name, permission string }{
		{"新增项目", "system:project:add"},
		{"编辑项目", "system:project:edit"},
		{"删除项目", "system:project:delete"},
	}
	for i, b := range buttons {
		if _, err := ensureMenuRowWithPerm(db, menuID, b.name, b.permission, i+1); err != nil {
			return err
		}
	}
	return nil
}

func ensureMenuRow(db *sql.DB, parentID int64, name, mtype, path, icon string, sort int) (int64, error) {
	var id int64
	err := db.QueryRow("SELECT id FROM sys_menus WHERE project_id = 0 AND name = ? AND type = ?", name, mtype).Scan(&id)
	if err == nil {
		return id, nil
	}
	res, err := db.Exec(
		"INSERT INTO sys_menus (project_id, parent_id, name, type, path, icon, permission, sort, status) VALUES (0, ?, ?, ?, ?, ?, '', ?, 1)",
		parentID, name, mtype, path, icon, sort)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func ensureMenuRowWithPerm(db *sql.DB, parentID int64, name, permission string, sort int) (int64, error) {
	var id int64
	err := db.QueryRow("SELECT id FROM sys_menus WHERE name = ? AND type = 'button' AND permission = ?", name, permission).Scan(&id)
	if err == nil {
		return id, nil
	}
	res, err := db.Exec(
		"INSERT INTO sys_menus (project_id, parent_id, name, type, path, icon, permission, sort, status) VALUES (0, ?, ?, 'button', '', '', ?, ?, 1)",
		parentID, name, permission, sort)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

// seedDefaultRolesIfEmpty 保证存在默认角色：超级管理员(*) 与 游客，并把超级管理员赋给 admin。
func seedDefaultRolesIfEmpty(db *sql.DB) error {
	if err := ensureRole(db, "超级管理员", "super_admin", "内置超级管理员"); err != nil {
		return err
	}
	if err := ensureRole(db, "游客", "guest", "内置游客（只读）"); err != nil {
		return err
	}

	// 超级管理员永远拥有 * 权限
	if _, err := db.Exec(
		"INSERT IGNORE INTO sys_role_permissions (role_id, permission) SELECT id, '*' FROM sys_roles WHERE code = 'super_admin' AND project_id = 0"); err != nil {
		return err
	}

	// 把 admin 绑到超级管理员
	if _, err := db.Exec(
		"INSERT IGNORE INTO sys_user_roles (user_id, role_id) SELECT u.id, r.id FROM sys_users u JOIN sys_roles r ON r.code = 'super_admin' AND r.project_id = 0 WHERE u.username = 'admin'"); err != nil {
		return err
	}
	return nil
}

// ensureRole 按 code + project_id=0 确保角色存在。
func ensureRole(db *sql.DB, name, code, desc string) error {
	var n int
	if err := db.QueryRow("SELECT COUNT(*) FROM sys_roles WHERE code = ? AND project_id = 0", code).Scan(&n); err != nil {
		return err
	}
	if n > 0 {
		return nil
	}
	_, err := db.Exec(
		"INSERT INTO sys_roles (project_id, name, code, description, status) VALUES (0, ?, ?, ?, 1)", name, code, desc)
	return err
}

// seedAdminIfEmpty 用户表为空时，内置默认管理员 admin / admin123。
func seedAdminIfEmpty(db *sql.DB) error {
	var n int
	if err := db.QueryRow("SELECT COUNT(*) FROM sys_users").Scan(&n); err != nil {
		return err
	}
	if n > 0 {
		return nil
	}
	hash, err := bcrypt.GenerateFromPassword([]byte("admin123"), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	_, err = db.Exec(
		"INSERT INTO sys_users (username, real_name, email, password, status, remark) VALUES ('admin', '管理员', '', ?, 1, '内置管理员')",
		string(hash),
	)
	return err
}

// seedMenusIfEmpty 当菜单表为空时，内置平台默认菜单树（目录 + 菜单）。
func seedMenusIfEmpty(db *sql.DB) error {
	var n int
	if err := db.QueryRow("SELECT COUNT(*) FROM sys_menus").Scan(&n); err != nil {
		return err
	}
	if n > 0 {
		return nil
	}

	type seedItem struct {
		key, name, mtype, path, icon, permission, parent string
		sort                                             int
	}
	items := []seedItem{
		{key: "wk", name: "周报管理", mtype: "dir", icon: "FileTextOutlined", sort: 1},
		{key: "sys", name: "系统设置", mtype: "dir", icon: "SettingOutlined", sort: 2},
		{key: "wk-list", name: "周报列表", mtype: "menu", path: "/weekly-report", icon: "FileTextOutlined", parent: "wk", sort: 1},
		{key: "sys-users", name: "用户管理", mtype: "menu", path: "/system/users", icon: "UserOutlined", parent: "sys", sort: 1},
		{key: "sys-roles", name: "角色管理", mtype: "menu", path: "/system/roles", icon: "TeamOutlined", parent: "sys", sort: 2},
		{key: "sys-menus", name: "菜单管理", mtype: "menu", path: "/system/menus", icon: "MenuOutlined", parent: "sys", sort: 3},
		{key: "sys-tokens", name: "Token 管理", mtype: "menu", path: "/system/tokens", icon: "KeyOutlined", permission: "system:token:manage", parent: "sys", sort: 4},
		{key: "sys-ai", name: "AI / MCP 配置", mtype: "menu", path: "/settings", icon: "ApiOutlined", parent: "sys", sort: 5},
		{key: "sys-projects", name: "项目管理", mtype: "menu", path: "/system/projects", icon: "AppstoreOutlined", parent: "sys", sort: 6},
	}

	ids := map[string]int64{}
	for _, it := range items {
		var parentID int64
		if it.parent != "" {
			parentID = ids[it.parent]
		}
		res, err := db.Exec(
			"INSERT INTO sys_menus (parent_id, name, type, path, icon, permission, sort, status) VALUES (?, ?, ?, ?, ?, ?, ?, 1)",
			parentID, it.name, it.mtype, it.path, it.icon, it.permission, it.sort,
		)
		if err != nil {
			return err
		}
		id, err := res.LastInsertId()
		if err != nil {
			return err
		}
		ids[it.key] = id
	}
	return nil
}

// ensureColumn 若列不存在则通过 ALTER 补充（幂等）。
func ensureColumn(db *sql.DB, table, column, ddl string) error {
	var n int
	err := db.QueryRow(
		`SELECT COUNT(*) FROM information_schema.COLUMNS
		 WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = ? AND COLUMN_NAME = ?`,
		table, column,
	).Scan(&n)
	if err != nil {
		return err
	}
	if n == 0 {
		if _, err := db.Exec(fmt.Sprintf("ALTER TABLE `%s` ADD COLUMN %s", table, ddl)); err != nil {
			return err
		}
	}
	return nil
}

// dropColumnIfExists 兼容 MySQL 8，先检查列是否存在再删除。
func dropColumnIfExists(db *sql.DB, table, column string) error {
	var count int
	if err := db.QueryRow(
		`SELECT COUNT(*) FROM information_schema.COLUMNS
		 WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = ? AND COLUMN_NAME = ?`,
		table, column,
	).Scan(&count); err != nil {
		return err
	}
	if count == 0 {
		return nil
	}
	_, err := db.Exec(fmt.Sprintf("ALTER TABLE `%s` DROP COLUMN `%s`", table, column))
	return err
}

// dropIndexIfExists 幂等地删除指定表上的索引（索引不存在则跳过）。
func dropIndexIfExists(db *sql.DB, table, index string) error {
	var count int
	if err := db.QueryRow(
		`SELECT COUNT(*) FROM information_schema.STATISTICS
		 WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = ? AND INDEX_NAME = ?`,
		table, index,
	).Scan(&count); err != nil {
		return err
	}
	if count == 0 {
		return nil
	}
	_, err := db.Exec(fmt.Sprintf("ALTER TABLE `%s` DROP INDEX `%s`", table, index))
	return err
}
