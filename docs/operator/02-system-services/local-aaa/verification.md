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

分别核对用户配置、当前会话和认证历史。用 `display users` 查看已建立的会话，再查询该用户的权限等级、服务列表和状态。

把命令中的 `audit` 替换为目标用户名。查询配置核对等级、状态和服务列表，再用新连接分别检查登录和允许的操作。查看认证失败记录时，对照发生时间、账户与接入服务。

[本地权限与状态完整案例](/operator/02-system-services/local-aaa/cases/levels-and-state.md)。

[账户删除与系统清理](cases/delete-user.md)验证删除后的产品查询和系统账户；[出厂与空配置首次改密](../../09-operations/factory-reset/cases/initial-password.md)说明默认管理员的恢复。
