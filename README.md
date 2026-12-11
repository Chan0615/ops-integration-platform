# CHANOPS 平台

CHANOPS 平台用于集中管理多个独立运维能力，通过统一门户、统一身份、统一权限与统一审计提供一致的运维入口。

## 当前进度

| 模块 | 状态 |
|------|------|
| 周报管理 | ✅ 已完成 |
| AI 总结（AI 提供商配置 + 周报内 AI 总结插入 / 手动插入） | ✅ 已完成 |
| MCP 接入（本地 Agent 总结对话写入今日周报） | ✅ 已完成 |
| 工单管理 | ⬜ 规划中 |
| CDN 刷新和预热 | ⬜ 规划中 |
| Kubernetes 集群管理 | ⬜ 规划中 |
| 定时任务管理 | ⬜ 规划中 |
| 系统管理（用户 / 角色 / 菜单 / Token） | ✅ 已完成（菜单分 目录/菜单/按钮，权限到按钮级；审计待接入） |

## 技术结构

```text
backend/       Go API（标准库 net/http + go-sql-driver/mysql）
frontend/      Vue 3 + Vite + TypeScript + Ant Design Vue 4（Collage Art 拼贴风格）
backend/migrations/  MySQL 初始化与迁移 SQL
docs/          架构与模块规划
deploy/        部署文件
```

## 快速开始

### 1. 初始化数据库（一次性）

平台使用独立数据库 `ops_integration`（MySQL 8，地址 `192.168.234.129:3306`）。
初始化脚本只负责：创建数据库 + 建表 + 内置 AI 提供商，全部幂等，可重复执行（数据库账号按部署环境自行配置）。

方式 A —— 在 master01 上用 root 执行：

```bash
mysql -uroot -p -P3306 < backend/migrations/001_init.sql
```

方式 B —— 用内置工具执行（任意能连到 MySQL 的机器）：

```bash
cd backend
go run ./cmd/migrate -host 192.168.234.129 -port 3306 -user root -password '<root密码>'
```

> 后端启动时也会自动建表（`database.Migrate`），所以即使跳过本步骤，只要库存在也能跑。

### 2. 配置（在 backend 目录）

```bash
cd backend
cp config.example.yaml config.yaml   # 按需修改 database 与 ai 段
```

### 3. 启动后端

```bash
cd backend
go run ./cmd/server       # 自动读取 ./config.yaml；也可 -config 指定路径
# 监听 0.0.0.0:8082
```

### 4. 启动前端

```bash
cd frontend
npm install
npm run dev
# 访问 http://localhost:5174（/api 已代理到 127.0.0.1:8082）
```

### 生产部署（可选）

```bash
cd frontend && npm run build        # 产物在 frontend/dist，交给 Nginx 托管并反代 /api
```

后端 systemd 单元见 `deploy/chanops.service`。

## 周报管理 API

```text
GET    /api/v1/weekly-report                 列表（分页 + author/status/keyword/week_start_from~to 筛选）
GET    /api/v1/weekly-report/authors         已有作者列表
GET    /api/v1/weekly-report/{id}            详情
POST   /api/v1/weekly-report                 创建草稿
PUT    /api/v1/weekly-report/{id}            编辑草稿
POST   /api/v1/weekly-report/{id}/submit     提交（提交后不可编辑/删除）
DELETE /api/v1/weekly-report/{id}            删除草稿
GET    /health                               健康检查

POST   /api/v1/ai/summarize                  AI 总结为条目（不落库，供前端插入）
GET    /api/v1/settings/ai/providers         列出 AI 提供商（内置 + 自建，Key 脱敏）
POST   /api/v1/settings/ai/providers         添加自建 AI 提供商
PUT    /api/v1/settings/ai/providers/{id}    编辑 AI 提供商
DELETE /api/v1/settings/ai/providers/{id}    删除自建 AI（内置不可删）
POST   /api/v1/settings/ai/providers/{id}/activate  设为「当前使用」
GET    /api/v1/settings/mcp                  读取 MCP 配置
PUT    /api/v1/settings/mcp                  保存 MCP 配置（启用 / 默认作者）
POST   /mcp                                  MCP 服务（JSON-RPC over HTTP，Bearer Token 鉴权）

POST   /api/v1/auth/login                    登录（返回会话 token + 权限）
POST   /api/v1/auth/logout                   登出
GET    /api/v1/auth/me                       当前登录用户 + 权限
POST   /api/v1/auth/check                    外部平台鉴权（平台 Token → 查用户角色/权限）

GET    /api/v1/system/users/{id}/roles       用户角色
PUT    /api/v1/system/users/{id}/roles       分配用户角色
GET    /api/v1/system/users/{id}/permissions 用户有效权限
GET    /api/v1/system/roles/{id}/permissions 角色权限
PUT    /api/v1/system/roles/{id}/permissions 分配角色权限

GET    /api/v1/system/users                  用户列表
POST   /api/v1/system/users                  新增用户
PUT    /api/v1/system/users/{id}             编辑用户
DELETE /api/v1/system/users/{id}             删除用户
GET    /api/v1/system/roles                  角色列表
POST   /api/v1/system/roles                  新增角色
PUT    /api/v1/system/roles/{id}             编辑角色
DELETE /api/v1/system/roles/{id}             删除角色
GET    /api/v1/system/menus                  菜单列表
POST   /api/v1/system/menus                  新增菜单
PUT    /api/v1/system/menus/{id}             编辑菜单
DELETE /api/v1/system/menus/{id}             删除菜单（含子菜单）
GET    /api/v1/system/tokens                 访问 Token 列表（含权限，兼作 MCP 鉴权）
POST   /api/v1/system/tokens                 生成 Token（配置权限：* / weekly-report / ai）
PUT    /api/v1/system/tokens/{id}            编辑权限 / 停启用 Token
DELETE /api/v1/system/tokens/{id}            删除 Token（立即失效）
```

统一响应：`{ "code": 0, "message": "ok", "data": ... }`，`code` 非 0 为错误。

### 周报数据结构

```json
{
  "author": "姓名",
  "week_start": "2026-12-07",
  "title": "2026 年第 50 周工作周报",
  "summary": "一句话总结",
  "content": [
    { "key": "done", "title": "本周工作", "items": ["..."] },
    { "key": "plan", "title": "下周计划", "items": ["..."] },
    { "key": "risk", "title": "风险与问题", "items": ["..."] },
    { "key": "help", "title": "需要协助", "items": ["..."] }
  ]
}
```

`week_start` 可传周内任意一天，后端自动归一化到周一；同一作者同一周唯一。

## AI 与 MCP

### AI 配置

「系统设置 → AI 配置」以列表管理 AI 提供商：

- **添加**：点「+ 添加我的 AI」填名称、地址、模型与 Key（可编辑、可删除）；
- **当前使用**：把某个提供商「设为当前」，AI 总结与 MCP 总结都会用它的 url / key / model；
- **兜底**：未设置「当前使用」时，使用 `config.yaml` 的 `ai:` 段；
- `builtin` 字段标记是否内置（项目预置不可删除），当前版本不预置任何 AI，用户自建的均为可管理记录。

### AI 总结（周报页面）

写周报时，把与 AI 的对话或工作记录粘贴到「AI 总结助手」→ 选择目标板块 →「AI 总结」→ 勾选条目 →
「插入所选到板块」。同时每个板块都支持手动逐条添加 / 删除，两条路并存。

### MCP（本地 Agent 接入）

1. 「系统设置 → Token 管理」生成一个 Token，按需勾选权限（`*` 全部 / `weekly-report` 周报 / `ai` AI 总结）。
2. 「系统设置 → MCP 配置」开启 MCP、填默认作者，复制端点 URL。
3. 在本地 Agent（Claude / Codex / Cursor / OpenCode 等）注册该 MCP（Streamable HTTP）：

```json
{
  "mcpServers": {
    "chanops": {
      "type": "http",
      "url": "http://<后端host>:8082/mcp",
      "headers": { "Authorization": "Bearer <Token 管理里生成的 token>" }
    }
  }
}
```

4. MCP 按 Token 权限开放工具（`tools/list` 只列出有权限的工具）：
   - `list_weekly_reports(author?, status?, week_start_from?, week_start_to?, page?, page_size?)`：查询周报（权限 `weekly-report`）；
   - `record_today_work(author?, date?, section?, conversation? | items?)`：总结并写入当日周报（权限 `weekly-report`）；
   - `summarize_work(conversation)`：仅 AI 总结为条目（权限 `ai`）。

## 认证与权限说明

本平台作为**底层鉴权 / 权限中心**：

- **登录**：本地账号（bcrypt）+ LDAP 域账号（`config.yaml` 的 `ldap`，空则禁用）；会话 7 天有效。
- **角色 → 权限**：`sys_role_permissions`，角色绑定权限码（来自菜单管理里的按钮/菜单权限标识，`*` 表示全部）。
- **用户 → 角色**：`sys_user_roles`，可多角色；用户有效权限 = 其角色权限并集。
- **内置**：默认管理员 `admin / admin123`，自动建「超级管理员」角色并授予 `*`。
- **前端**：按钮 `v-permission` 用当前用户有效权限集合显隐（支持 `*` 与 `模块:*` 通配）。
- **外部平台对接**：在「Token 管理」发一个平台 Token，然后用它调 `POST /api/v1/auth/check`（body `{"username":"xxx"}`），
  返回该用户的 `roles` 与 `permissions`；其他平台据此做自己的按钮级显隐。MCP 亦然（按 Token 权限开放工具）。
