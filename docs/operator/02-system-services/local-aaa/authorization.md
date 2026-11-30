---
nav_title: 权限等级与服务授权
nav_feature: true
---

# 权限等级与服务授权

| Level | 权限 | 配置目的 |
| --- | --- | --- |
| 1 | 只读 | 查看状态，不授予网络配置管理能力。 |
| 2 | network-admin | 管理网络配置，系统管理操作按权限限制。 |
| 3 | system-admin | 管理系统与网络配置。 |

权限等级通过 `local-user NAME privilege level N` 配置，允许的服务另外通过 `service-type` 授予。用户可以有查询权限但不具备远程服务权限；也不能因允许 SSH 就自动得到 STelnet 与 SCP 两项服务。

SSH 认证、STelnet/VTY、SCP 的功能分别位于 [OpenSSH](../../topics/management-access.md)。修改权限后用新会话分别执行允许与拒绝的操作；原有管理员会话继续在线不能证明新授权有效。
