# CHANOPS平台架构规划

## 总体架构

```text
                    ┌─────────────────────┐
                    │ Vue 3 + Ant Design Vue│
                    │ 统一运维门户          │
                    └──────────┬──────────┘
                               │
                    ┌──────────▼──────────┐
                    │ Go API Gateway       │
                    │ LDAP / RBAC / Audit  │
                    └──────────┬──────────┘
                               │
       ┌──────────────┬────────┼──────────┬──────────────┐
       │              │        │          │              │
   Scheduler      Kubernetes Tickets     CDN       Weekly Report
       │              │        │          │              │
       └──────────────┴────────┴──────────┴──────────────┘
                         MySQL
```

## 模块边界

### 定时任务管理

管理任务定义、Cron 表达式、执行记录、重试策略、暂停和手动执行。

### Kubernetes 集群管理

管理集群连接信息、命名空间、工作负载、Pod 状态、日志查看和受控操作。集群凭据只由后端使用，前端不保存明文凭据。

### 工单管理

管理工单创建、分派、审批、状态流转、评论、附件和操作记录。

### CDN 管理

对接 CDN 厂商适配器，提供刷新、预热、任务进度和历史记录。不同厂商和操作类型通过统一接口抽象。

### 周报管理

已实现。周报以“作者 + 自然周”为粒度，包含本周工作、下周计划、风险与问题、需要协助四类板块，
支持创建、编辑、提交、删除、筛选与分页。数据存储于本平台专用库 `ops_integration` 的 `weekly_reports` 表，
提交后冻结（不可编辑 / 删除）。

## 认证和权限

- 所有模块使用 LDAP 登录，后续再扩展独立认证中心。
- 平台保存本地用户映射、角色和模块权限。
- 权限格式采用 `module:resource:action`。
- 所有写操作写入审计日志。
- 外部系统 Token 和密钥只放在服务端配置或密钥管理系统中。

## 路由规划

```text
/login
/dashboard
/scheduler
/kubernetes
/tickets
/cdn
/weekly-report
/system/users
/system/roles
/system/audit
```

## API 规划

```text
/api/v1/auth/*
/api/v1/dashboard/*
/api/v1/scheduler/*
/api/v1/kubernetes/*
/api/v1/tickets/*
/api/v1/cdn/*
/api/v1/weekly-report/*
/api/v1/system/*
```
