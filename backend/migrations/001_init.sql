-- CHANOPS 平台数据库初始化脚本（幂等，可重复执行）
-- 使用 root 执行：mysql -uroot -p -P3306 < 001_init.sql
-- 或使用 backend/cmd/migrate 工具执行。

CREATE DATABASE IF NOT EXISTS ops_integration
  DEFAULT CHARACTER SET utf8mb4
  DEFAULT COLLATE utf8mb4_unicode_ci;

USE ops_integration;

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
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='周报表';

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
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='AI 提供商表';

CREATE TABLE IF NOT EXISTS mcp_settings (
  id             TINYINT UNSIGNED NOT NULL COMMENT '主键（恒为 1，单例配置）',
  enabled        TINYINT(1)  NOT NULL DEFAULT 0 COMMENT '是否启用 MCP：1=启用，0=停用',
  token          VARCHAR(64) NOT NULL DEFAULT '' COMMENT 'MCP 访问 Token',
  default_author VARCHAR(64) NOT NULL DEFAULT '' COMMENT '默认作者（Agent 未指定 author 时使用）',
  updated_at     DATETIME    NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  PRIMARY KEY (id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='MCP 配置表';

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
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='系统用户表';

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
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='登录会话表';

CREATE TABLE IF NOT EXISTS sys_user_roles (
  user_id BIGINT UNSIGNED NOT NULL COMMENT '用户 ID',
  role_id BIGINT UNSIGNED NOT NULL COMMENT '角色 ID',
  PRIMARY KEY (user_id, role_id),
  KEY idx_role_id (role_id) COMMENT '角色索引'
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='用户-角色关联表';

CREATE TABLE IF NOT EXISTS sys_role_permissions (
  role_id    BIGINT UNSIGNED NOT NULL COMMENT '角色 ID',
  permission VARCHAR(128) NOT NULL COMMENT '权限标识（如 system:user:add；* 表示全部）',
  PRIMARY KEY (role_id, permission)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='角色-权限关联表';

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
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='系统角色表';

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
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='系统菜单表';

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
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='接入项目表';

CREATE TABLE IF NOT EXISTS sys_tokens (
  id          BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键 ID',
  name        VARCHAR(64)  NOT NULL COMMENT 'Token 名称',
  token       VARCHAR(64)  NOT NULL COMMENT 'Token 值（唯一）',
  status      TINYINT(1)   NOT NULL DEFAULT 1 COMMENT '状态：1=启用，0=停用',
  permissions JSON         NULL COMMENT '权限列表（JSON 数组，如 ["weekly-report","ai"]；含 * 表示全部）',
  expires_at  DATETIME     NULL COMMENT '过期时间（空=永不过期）',
  remark      VARCHAR(255) NOT NULL DEFAULT '' COMMENT '备注',
  created_at  DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  updated_at  DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  PRIMARY KEY (id),
  UNIQUE KEY uk_token (token) COMMENT 'Token 值唯一'
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='访问 Token 表（也用于 MCP 鉴权）';
