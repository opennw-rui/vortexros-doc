---
nav_title: 认证与授权原理
nav_feature: true
---

# 认证与授权原理

AAA 将用户身份验证、可使用的接入服务和可执行的操作分开管理。当前仅使用本地认证，默认认证域为 default；不据此推导 RADIUS、TACACS+ 等外部认证已经提供。

| 层次 | 决定内容 |
| --- | --- |
| 本地账户与密码 | 账户存在、状态允许及本地凭据。 |
| AAA service-type | terminal 允许 Console，ssh 允许 SSH 传输接入；省略时只允许 Console。 |
| SSH 用户设置 | 具体认证方式和 STelnet/SCP 服务类型。 |
| 服务器开关 | 对应的 STelnet 或 SCP 服务是否启用。 |
| privilege level | 登录后允许执行的 CLI 操作范围。 |

AAA 与 Linux 账户权限对接，但不能用 Linux 登录成功替代产品服务授权。实际新连接要同时满足这些条件。
