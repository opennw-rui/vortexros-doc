---
nav_title: 账户与登录核查
nav_feature: true
---

# 账户与登录核查

```vortexros-cli
display aaa user audit
display current-configuration configuration aaa
display users
display ssh user audit login-info succeeded
display ssh user audit login-info failed
```

分别核对用户配置、当前会话和认证历史。`display users` 仅证明已建立的会话，不代替密码校验值、权限等级、服务列表或用户状态的查询。

概览中的实际节选显示 qa-role1 的本地会话，不能作为 audit 用户全部设置的对应回显。按自己的用户名核对配置、状态及新登录结果，分别检查允许和拒绝的操作。

[本地权限与状态完整案例](/operator/02-system-services/local-aaa/cases/levels-and-state.md)。

[账户删除与系统清理](cases/delete-user.md)验证删除后的产品查询和系统账户；[出厂与空配置首次改密](../../09-operations/factory-reset/cases/initial-password.md)说明默认管理员的恢复。
