# Chan Ops Auth Center

认证中心负责用户、角色、菜单、项目、SSO 客户端和审计数据的管理，并为内部服务提供认证配置与授权元数据。

## 启动

```powershell
cd backend
Copy-Item config.example.yaml config.yaml
go build -o chan-ops-auth-center.exe ./cmd/server
.\chan-ops-auth-center.exe
```

后端监听 `:18080`，前端 Vite 开发服务器监听 `:18081`，健康检查为 `GET /healthz`。服务配置从 `backend/config.yaml` 读取。

前端开发：

```powershell
cd frontend
npm install
npm run dev
```

前端地址：`http://localhost:18081`。

打开认证中心时会先查询 SSO 会话；未登录会跳转到 `http://localhost:18083`，登录成功后返回认证中心。当前登录验证由 SSO 通过 LDAP 完成，可使用 `test / Test@12345` 或 `admin / admin123` 登录。

## 目录

- `backend`：Go HTTP 服务，按 cmd/internal 分层。
- `frontend`：Vue 3 + Vite + TypeScript 管理界面骨架。
- `migrations`：认证中心独立数据库初始化 SQL。
- `docs`：数据模型和内部 API 契约初稿。

## 与 chan-ops-sso 的边界

本项目保存身份、授权和 SSO 客户端配置；`chan-ops-sso` 负责协议流程、会话和 token 的签发与校验。本项目不保存 SSO 会话或 token 表，client_secret 只作为服务端秘密使用，禁止下发浏览器。回调地址模型支持一个客户端配置多条地址。

当前仅提供健康检查和配置加载骨架，业务 API、数据库驱动、认证流程和权限校验均为 TODO。

本地依赖配置：LDAP 使用 `192.168.234.138:389`，Redis 使用 `192.168.234.138:6379`。数据库连接使用该主机上的 MySQL root 账号，配置 section 使用 `mysql.auth_center` 和 `mysql.sso`；Redis 预留 `redis.auth_center` 和 `redis.sso` 两个实例配置。
