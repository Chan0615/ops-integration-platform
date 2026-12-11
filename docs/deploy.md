# 部署文档

> 目标环境：内网服务器 `10.225.138.24`（Linux，amd64）。本地开发环境：Windows，`localhost:5174`（前端）+ `127.0.0.1:8082`（后端）。

## 1. 架构与地址约定

- 前端为单页应用（Vue + Vite），构建产物是纯静态文件（`frontend/dist`）。
- 前端所有接口请求都走**相对路径**（`/api/v1`、`/mcp`、`/health`），不写死域名/IP，因此部署到任意地址都无需改前端。
- 生产推荐「后端同域托管前端」：后端同时对外提供静态页面和 API/MCP，一个进程即可跑起来；也可以在前面挂 Nginx 监听 80 端口。
- MCP 端点展示在「系统设置 → MCP 配置」，按当前浏览器地址自动生成（`window.location.origin + /mcp`），本地显示 `http://localhost:5174/mcp`，生产显示 `http://10.225.138.24:8082/mcp`。

## 2. 多环境配置

后端启动时通过 `-config` 指定配置文件：

| 文件 | 用途 | `server.host` |
|---|---|---|
| `backend/config.example.yaml` | 配置模板（提交到 git，不含密钥） | 参考 |
| `backend/config.yaml` | 本地开发（**不提交**，已在 .gitignore） | `127.0.0.1`（避免 Windows 防火墙弹窗） |
| `backend/config.prod.yaml` | 内网部署（**不提交**，已在 .gitignore） | `0.0.0.0`（对所有网卡监听，供 `10.225.138.24` 访问） |

> 部署时复制模板：`cp backend/config.example.yaml backend/config.prod.yaml`，再改 host 与密码。

部署前请检查 `config.prod.yaml` 里三项是否与现网一致：

- `database`：MySQL 地址/账号/密码/库名（`192.168.234.129:3306`）。
- `ai`：AI 的 `base_url` / `api_key` / `model`（`10.225.252.81:8090`）。
- `ldap`：域账号接口地址（为空则只用本地账号登录）。

## 3. 构建

### 3.1 前端

```bash
cd frontend
npm install          # 首次
npm run build        # 产出 frontend/dist
```

### 3.2 后端（Linux amd64）

```bash
cd backend
GOOS=linux GOARCH=amd64 go build -o chanops ./cmd/server
```

> 服务器是 Windows 时，去掉交叉编译参数：`go build -o chanops.exe ./cmd/server`。

## 4. 上传与目录结构

把二进制、生产配置、前端产物上传到服务器，目录结构：

```
/opt/ops/
├── chanops              # 后端可执行文件
├── config.prod.yaml     # 生产配置
└── static/              # frontend/dist 里的全部内容
```

## 5. 启动

### 5.1 前台启动（验证用）

```bash
cd /opt/ops
OPS_STATIC_DIR=./static ./chanops -config config.prod.yaml
```

- `OPS_STATIC_DIR`：指向前端构建产物目录；设置后后端会顺带托管前端（含 Vue Router 的 SPA fallback）。
- 验证：浏览器访问 `http://10.225.138.24:8082`，页面正常且可登录、可调接口。

### 5.2 systemd 常驻（推荐）

创建 `/etc/systemd/system/ops.service`：

```ini
[Unit]
Description=Ops Integration Platform
After=network-online.target
Wants=network-online.target

[Service]
Type=simple
WorkingDirectory=/opt/ops
Environment=OPS_STATIC_DIR=./static
ExecStart=/opt/ops/chanops -config /opt/ops/config.prod.yaml
Restart=always
RestartSec=3
LimitNOFILE=65536

[Install]
WantedBy=multi-user.target
```

启用并启动：

```bash
sudo systemctl daemon-reload
sudo systemctl enable --now ops
sudo systemctl status ops
```

日志查看：

```bash
journalctl -u ops -f
```

## 6. 端口与防火墙

后端监听 `8082`。不挂 Nginx 时，放行该端口：

```bash
# firewalld
sudo firewall-cmd --permanent --add-port=8082/tcp && sudo firewall-cmd --reload
# 或用 iptables / 云安全组 放行 8082
```

同时确认服务器能访问内网依赖：数据库 `192.168.234.129:3306`、AI 服务 `10.225.252.81:8090`。

## 7. Nginx 反向代理（可选：用 80 端口 / 域名）

```nginx
server {
    listen 80;
    server_name 10.225.138.24;   # 或你的内网域名

    # 前端静态（也可以用后端 OPS_STATIC_DIR 托管，二选一）
    root /opt/ops/static;
    index index.html;
    location / {
        try_files $uri $uri/ /index.html;
    }

    # 接口与 MCP 反代到后端
    location /api/ { proxy_pass http://127.0.0.1:8082; }
    location /health { proxy_pass http://127.0.0.1:8082; }
    location /mcp {
        proxy_pass http://127.0.0.1:8082;
        proxy_http_version 1.1;
        proxy_set_header Host $host;
        proxy_set_header Connection "";
        proxy_read_timeout 600s;   # MCP 工具调用可能较久（AI 总结）
    }
}
```

> 用 Nginx 托管前端时，后端可不设 `OPS_STATIC_DIR`。

## 8. MCP 接入（部署后）

1. 打开 `http://10.225.138.24:8082`（或反代后的地址）→ 「系统设置 → MCP 配置」确认「启用 MCP」为开。
2. 「系统设置 → Token 管理」生成一个 Token（权限勾选「周报」+「AI 总结」，或 `*`）。
3. 把「客户端配置示例」复制进你的 Agent 配置；远程地址会自动是 `http://10.225.138.24:8082/mcp`。

可用的 MCP 工具：`record_daily_work` / `record_today_work`、`list_daily_entries`、`list_weekly_reports`、`generate_weekly_report`、`summarize_work`。

## 9. 常见问题

| 现象 | 排查 |
|---|---|
| 页面打不开 | 检查 8082 端口是否放行；`systemctl status ops`；`curl http://127.0.0.1:8082/health` |
| 登录后接口 401 | Token/会话正常即可；确认是同一台机器、同一库 |
| AI 结构化总结超时 | 检查服务器到 `10.225.252.81:8090` 连通性、key 与 model 是否对上 |
| MCP 连不上 | 地址要用部署地址 `/mcp`；确认 MCP 开关开启、Token 状态为启用 |
| 日报/周报功能报错 | 后端首次启动会自动迁移建表（`daily_entries`、`todo_fields` 等），确认启动日志无迁移报错 |

## 10. 本地开发（开发机）

```bash
# 终端 1：后端
cd backend && go run ./cmd/server          # 读 config.yaml，监听 127.0.0.1:8082

# 终端 2：前端
cd frontend && npm run dev                 # 监听 localhost:5174，/api、/mcp 代理到 8082
```

本地与生产共用同一份代码与相对路径，只差 `-config` 和前端托管方式。