# 数据模型初稿

核心实体为 `user`、`role`、`menu`、`project`、`sso_client` 和 `audit_log`。一个 project 可有多个 SSO client；每个 client 通过 `sso_client_redirect_uris` 配置多条回调地址。`client_secret_ref` 只保存秘密管理系统中的引用，秘密本身由服务端读取。

SSO 会话、授权码、access token、refresh token 均由 chan-ops-sso 管理，不进入本库。
