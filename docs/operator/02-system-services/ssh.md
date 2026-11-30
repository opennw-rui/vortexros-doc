---
nav_title: SSH
nav_feature: true
---

# SSH

## 功能介绍

SSH 为 STelnet 和 SCP 提供加密连接及用户认证。先配置本地 AAA 账户、SSH 用户的认证方式和服务类型，再开启所需服务。仅创建用户或导入公钥不会自动打开服务器。

## 功能特性

| 配置项 | 用途与要求 |
| --- | --- |
| `ssh server port 2222` | 设置共享监听端口；客户端与管理访问策略同步调整。 |
| `authentication-type password` | 使用本地用户密码。 |
| `authentication-type rsa` / `ed25519` | 使用绑定的相应类型公钥。 |
| `authentication-type all` | 密码或已绑定公钥任一种验证成功即可。 |
| `authentication-type password-rsa` | 同一次连接必须完成 RSA 公钥与密码两项验证。 |
| `service-type stelnet` / `scp` / `all` | 分别授权远程 CLI、文件传输或两者；仍需开启对应服务器。 |

## 配置与验证

完整账户、端口及远程登录配置见 [STelnet](stelnet.md)；公钥导入、命名绑定和撤销按以下步骤操作。

```{toctree}
:maxdepth: 1

ssh-public-key
```

```vortexros-cli
display ssh server status
display ssh user-information vortexros
display ssh user vortexros login-info succeeded
display ssh user vortexros login-info failed
```

查询用于核对端口、服务和用户认证方式；实际登录回显见 {ref}`STelnet 的实测记录 <query-result-02-system-services-stelnet>`。使用新 SSH 会话分别验证允许与拒绝；`password-rsa` 不能用两条各自成功的单因素会话代替同一次双因素登录。

## 注意事项

先保留 Console，再变更认证方式或撤销密钥。AAA 的权限与允许服务、SSH 用户的服务类型、服务器开关分别控制不同条件，缺少任何所需条件都会拒绝新会话。不要把客户端私钥导入设备。

[任选认证与双因素完整案例](/operator/02-system-services/ssh/cases/authentication-methods.md)。
