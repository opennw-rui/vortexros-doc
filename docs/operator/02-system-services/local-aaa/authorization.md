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

在 AAA 视图用 `local-user NAME privilege level N` 设置操作等级，用 `local-user NAME service-type terminal ssh` 设置允许的接入方式。`terminal` 对应 Console，`ssh` 允许通过 SSH 接入。远程 CLI 或 SCP 还需要配置同名 `ssh user` 的认证方式与对应服务，并启用该服务。

SSH 认证、STelnet/VTY、SCP 的配置参见 [OpenSSH](../../topics/management-access.md)。修改权限后重新登录，分别执行应允许和应拒绝的操作。
