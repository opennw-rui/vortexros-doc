---
nav_title: 权限等级与服务授权
nav_feature: true
---

# 权限等级与服务授权

| 操作 | Level 1 只读运维 | Level 2 网络配置管理员 | Level 3 系统管理员 |
| --- | --- | --- | --- |
| 查询设备、接口、路由、已安装软件和授权状态 | 可查获准的只读状态 | 可查获准的只读状态 | 还可查受保护的管理信息 |
| 编辑、提交和保存接口、路由、策略等网络配置 | 拒绝 | 允许 | 允许 |
| 管理账号、角色、公钥、登录服务、系统时钟和数据面模式 | 拒绝 | 拒绝 | 允许 |
| 导入文件、加载整份 CFG、指定下次启动 CFG | 拒绝 | 拒绝 | 允许 |
| 导出授权申请、从文件或终端安装授权 | 拒绝 | 拒绝 | 允许，设备到期后仍可操作 |
| 校验和管理升级包、切换启动镜像、重置数据面、重启设备 | 拒绝 | 拒绝 | 允许 |
| 进入 Linux shell | 拒绝 | 拒绝 | 取决于账号的 `shell-access` 和设备授权状态 |

SCP 使用登录账号的文件权限。传输授权独立于 CLI 权限，上传后仍需由 Level 3 执行相应导入。

在 AAA 视图用 `local-user NAME privilege level N` 设置操作等级，用 `local-user NAME service-type terminal ssh` 设置允许的接入方式。`terminal` 对应 Console，`ssh` 允许通过 SSH 接入。远程 CLI 或 SCP 还需要配置同名 `ssh user` 的认证方式与对应服务，并启用该服务。

SSH 认证、STelnet/VTY、SCP 的配置参见 [OpenSSH](../../topics/management-access.md)。修改权限后重新登录，分别执行应允许和应拒绝的操作。
