# 内部 API 契约（初稿）

- `GET /healthz`：返回 `{ "status": "ok" }`。
- `GET /api/v1/projects`：列出当前操作者可见 project（TODO）。
- `POST /api/v1/projects`：创建 project（TODO，需审计）。
- `GET /api/v1/projects/{projectId}/sso-clients`：列出客户端，响应不得包含 client_secret（TODO）。
- `POST /api/v1/projects/{projectId}/sso-clients`：创建客户端及多条 redirect URI（TODO）。
- `GET /api/v1/audit-logs`：分页查询审计记录（TODO）。

错误格式规划为 `{ "code": "...", "message": "...", "request_id": "..." }`。认证头和权限范围由网关/chan-ops-sso 注入，具体实现待定。
