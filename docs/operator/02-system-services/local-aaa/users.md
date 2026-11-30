---
nav_title: 本地用户与口令
nav_feature: true
---

# 本地用户与口令

在 AAA 视图创建本地用户，设置口令、状态与接入方式。密码配置在用户可见 CFG 中保存不可逆校验值，不在手册中放真实凭据。

| 配置 | 作用 |
| --- | --- |
| `local-user NAME` | 创建本地用户；已有用户仍在 AAA 视图中配置。 |
| `local-user NAME password irreversible-cipher` | 按实际交互提示录入口令。 |
| `local-user NAME state active` / `block` | 启用或阻止账户的新接入。 |
| `local-user NAME service-type terminal ssh` | 授予允许的接入服务。 |

用户创建、修改密码和删除后都使用独立连接核对。口令提示与公钥录入是交互流程，不把敏感输入过程改写成可以原样加载的 CFG。默认用户、首次改密与重置行为见 [配置恢复](../../09-operations/factory-reset.md)。

配置完成后先查询目标用户，再分别验证锁定、恢复及删除后的新登录。不要从仍保持在线的旧会话推断新用户状态已经生效。

[本地权限与状态完整案例](/operator/02-system-services/local-aaa/cases/levels-and-state.md)。
