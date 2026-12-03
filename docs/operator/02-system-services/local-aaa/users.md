---
nav_title: 本地用户与口令
nav_feature: true
---

# 本地用户与口令

在 AAA 视图创建本地用户，配置口令、状态和接入方式。已保存的口令在 CFG 中显示为不可逆校验值。

| 配置 | 作用 |
| --- | --- |
| `local-user NAME` | 创建本地用户；已有用户仍在 AAA 视图中配置。 |
| `local-user NAME password irreversible-cipher` | 按实际交互提示录入口令。 |
| `local-user NAME state active` / `block` | 启用或阻止账户的新接入。 |
| `local-user NAME service-type terminal ssh` | 授予允许的接入服务。 |

创建用户、修改口令或删除用户后，通过新连接检查登录结果。按 CLI 提示输入口令或公钥。默认用户、首次改密与恢复出厂后的行为见 [配置恢复](../../09-operations/factory-reset.md)。

配置完成后先查询目标用户，再分别验证锁定、恢复及删除后的新登录。不要从仍保持在线的旧会话推断新用户状态已经生效。

[本地权限与状态完整案例](/operator/02-system-services/local-aaa/cases/levels-and-state.md)。
