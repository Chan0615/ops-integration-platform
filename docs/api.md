# CHANOPS 底层鉴权/权限中心 · 接口文档

## 待办跟进

下列接口使用现有登录会话，响应数据位于 `data`。

| 方法 | 路径 | 用途 |
|---|---|---|
| GET | `/api/v1/todos` | 分页列表 |
| POST | `/api/v1/todos` | 新建待办 |
| PUT | `/api/v1/todos/{id}` | 更新待办字段 |
| PATCH | `/api/v1/todos/{id}/done` | 使用 `{"is_done": true}` 更新完成状态 |
| DELETE | `/api/v1/todos/{id}` | 软删除 |
| GET | `/api/v1/todos/stats` | 总数、状态统计、完成率和执行人分布 |

列表支持 `status`（`pending` / `done` / `overdue`）、`assignee`（登录名）、`priority`（0–3）、`due_from`、`due_to`、`keyword`、`group_by`（`status` / `assignee` / `priority`）、`sort`（`due_date` / `created_at` / `priority`）、`page` 和 `page_size`。日期参数采用 `YYYY-MM-DD`，边界均包含。

列表返回 `{items, total, page, page_size}`。指定分组时附带 `groups`，每项包含分组键 `assignee`（状态、登录名或优先级）和筛选后的全量计数 `count`。新建和更新接收 `title`、`content`、`user_id`、`priority`、`due_date`，可用 `null` 清空执行人和截止日期。`status` 和 `overdue_days` 由查询派生，无截止日期时 `overdue_days` 为 `null`。统计返回 `total`、`pending`、`done`、`overdue`、`done_rate`（百分数）、`by_assignee`。

- 后端地址（默认）：`http://localhost:8082`（生产按实际域名/端口）
- 统一响应：`{ "code": 0, "message": "ok", "data": ... }`，`code` 非 0 为错误（HTTP 状态码与之对应）
- 鉴权方式：
  - **会话 Token**：`POST /api/v1/auth/login` 登录后返回；请求头 `Authorization: Bearer <会话token>`
  - **平台 Token**：在「系统设置 → Token 管理」里生成；仅用于 `POST /api/v1/auth/check`（外部平台）和 MCP `/mcp`
- 除 `login / health / mcp` 外，`/api/v1/*` 都需要会话 Token

---

## 1. 认证

### 登录
`POST /api/v1/auth/login`
```json
{ "username": "admin", "password": "admin123" }
```
响应 `data`：
```json
{ "token": "...", "user": { "id":1, "username":"admin", ... }, "permissions": ["*"] }
```
本地账号优先；本地不存在/无密码时走 LDAP（`config.yaml` 的 `ldap`，`POST {ldap}/login-new`）。

### 当前用户
`GET /api/v1/auth/me` → `data: { "user": {...}, "permissions": [...] }`

### 登出
`POST /api/v1/auth/logout`

### 外部平台鉴权（查用户角色/权限）
`POST /api/v1/auth/check`（用**平台 Token**）
```json
{ "username": "xxx" }
```
响应 `data`：
```json
{ "username":"xxx", "real_name":"...", "roles":["角色A"], "permissions":["weekly-report:add","system:user:edit"] }
```
其他平台据此做按钮级显隐。

---

## 2. 菜单（导航 / 按钮权限码来源）

| 方法 | 路径 | 说明 |
|---|---|---|
| GET | `/api/v1/system/menus?project_id=` | 菜单列表（`project_id` 省略=全部，`0`=平台内置） |
| POST | `/api/v1/system/menus` | 新增（`type`: dir/menu/button） |
| PUT | `/api/v1/system/menus/{id}` | 编辑 |
| DELETE | `/api/v1/system/menus/{id}` | 删除（级联删子级） |

菜单字段：`project_id`、`parent_id`、`name`、`type`、`path`、`icon`、`permission`、`sort`、`status`。

## 3. 角色

| 方法 | 路径 | 说明 |
|---|---|---|
| GET | `/api/v1/system/roles?project_id=` | 角色列表 |
| POST | `/api/v1/system/roles` | 新增 |
| PUT | `/api/v1/system/roles/{id}` | 编辑 |
| DELETE | `/api/v1/system/roles/{id}` | 删除 |
| GET | `/api/v1/system/roles/{id}/permissions` | 角色权限 |
| PUT | `/api/v1/system/roles/{id}/permissions` | 分配权限 `{"permissions":["system:user:add","*"]}` |

## 4. 用户

| 方法 | 路径 | 说明 |
|---|---|---|
| GET | `/api/v1/system/users` | 用户列表（含 roles / role_ids） |
| POST | `/api/v1/system/users` | 新增（`password` 可选） |
| PUT | `/api/v1/system/users/{id}` | 编辑 |
| DELETE | `/api/v1/system/users/{id}` | 删除 |
| GET | `/api/v1/system/users/{id}/roles` | 用户角色 |
| PUT | `/api/v1/system/users/{id}/roles` | 分配角色 `{"role_ids":[1,2]}` |
| GET | `/api/v1/system/users/{id}/permissions` | 用户有效权限（角色权限并集） |

## 5. 项目

| 方法 | 路径 | 说明 |
|---|---|---|
| GET | `/api/v1/system/projects` | 项目列表 |
| POST | `/api/v1/system/projects` | 新建项目（自动复制默认角色 + 默认菜单） |
| PUT | `/api/v1/system/projects/{id}` | 编辑 |
| DELETE | `/api/v1/system/projects/{id}` | 删除（级联删该项目角色/菜单） |

## 6. Token（平台 Token / MCP 鉴权）

| 方法 | 路径 | 说明 |
|---|---|---|
| GET | `/api/v1/system/tokens` | Token 列表 |
| POST | `/api/v1/system/tokens` | 生成 Token（`permissions`: `*` / `weekly-report` / `ai`）|
| PUT | `/api/v1/system/tokens/{id}` | 编辑权限 / 停启用 |
| DELETE | `/api/v1/system/tokens/{id}` | 删除 |

## 7. AI 配置 / MCP

| 方法 | 路径 | 说明 |
|---|---|---|
| GET | `/api/v1/settings/ai/providers` | AI 提供商列表 |
| POST | `/api/v1/settings/ai/providers` | 新增 |
| PUT | `/api/v1/settings/ai/providers/{id}` | 编辑 |
| DELETE | `/api/v1/settings/ai/providers/{id}` | 删除（内置不可删） |
| POST | `/api/v1/settings/ai/providers/{id}/activate` | 设为当前 |
| GET/PUT | `/api/v1/settings/mcp` | MCP 开关 + 默认作者 |
| POST | `/api/v1/ai/summarize` | AI 总结为条目 `{"text":"..."}` |
| POST | `/api/v1/ai/summarize-structured` | AI 结构化总结（date/project/type/text/assignee/status） |
| POST | `/mcp` | MCP（JSON-RPC，Bearer 平台 Token） |

MCP 工具（按 Token 权限开放）：`list_weekly_reports`、`record_daily_work`（旧名 `record_today_work`）、`list_daily_entries`、`generate_weekly_report`（`weekly-report`）、`summarize_work`（`ai`）。

## 8. 日报条目（周报的素材）

| 方法 | 路径 | 说明 |
|---|---|---|
| GET | `/api/v1/daily-entries?from=&to=` | 当前用户某日期范围的日报 |
| POST | `/api/v1/daily-entries` | 覆盖某日期范围日报 `{"from","to","entries":[{entry_date,project,type,text,assignee,status}]}` |
| DELETE | `/api/v1/daily-entries/{id}` | 删除一条日报 |

## 9. 周报

| 方法 | 路径 | 说明 |
|---|---|---|
| GET | `/api/v1/weekly-report?author=&status=&week_start_from=&week_start_to=&keyword=&page=&page_size=` | 列表 |
| POST | `/api/v1/weekly-report` | 创建（author 由服务端按当前登录用户强制） |
| POST | `/api/v1/weekly-report/generate` | 汇总当前用户某周日报生成草稿 `{"week_start","force"}` |
| PUT | `/api/v1/weekly-report/{id}` | 编辑草稿 |
| POST | `/api/v1/weekly-report/{id}/submit` | 提交（幂等，已提交直接返回） |
| POST | `/api/v1/weekly-report/{id}/withdraw` | 撤回：submitted → draft |
| DELETE | `/api/v1/weekly-report/{id}` | 删除草稿 |
| GET | `/api/v1/weekly-report/{id}` | 详情 |
| GET | `/api/v1/weekly-report/authors` | 作者列表 |

---

## 权限码约定

格式 `模块:资源:操作`，如 `weekly-report:add`、`system:user:edit`、`system:project:delete`。
通配：`*`（全部）、`模块:*`（如 `system:user:*`）。权限码来源 = 菜单管理里 `button` 类型（或带 `permission` 的菜单）的 `permission` 字段。

## 默认数据

- 平台内置管理员：`admin / admin123`（自动授予「超级管理员」角色，权限 `*`）
- 默认角色：超级管理员（`*`）、游客（只读，无权限）
- 新建项目自动复制平台默认角色（超级管理员/游客）与默认菜单（周报管理 + 系统设置全部）
