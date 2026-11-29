---
nav_title: MQC 查询、业务验证与撤销
nav_feature: true
---

# MQC 查询、业务验证与撤销

## 功能介绍

MQC 验证分成四步：配置是否存在、引用和方向是否正确、实际路由是否可用，以及业务是否按预期处理。

## 工作原理

分类器、行为、策略的查询各自回答不同问题。配置存在不等于业务命中，重定向计数增加不等于对端收到报文。普通允许、CAR 和重标记也不能借用重定向计数作为通用逐包统计。

## 配置与验证

```vortexros-cli
display traffic classifier
display traffic behavior
display traffic policy
display traffic classifier user-defined WEB-CLASS
display traffic behavior user-defined WEB-BEHAVIOR
display traffic policy user-defined WEB-POLICY
display current-configuration configuration interface
```

| 验证对象 | 实际业务检查 |
| --- | --- |
| 分类 | 同时发送命中和未命中的地址、协议或端口。 |
| CAR | 以固定发送速率持续发流，比较接收速率与丢弃；撤销后复测。 |
| 重标记 | 在出口抓包读取 DSCP，并保留未命中流对照。 |
| 重定向 | 检查目标 VPN 的路由和回程，再观察实际出口、接收端、Redirect hits 与 FIB misses。 |
| 恢复 | 保存后重启，重新核对配置、绑定和实际业务。 |

三组完整案例分别展示[分类与 CAR](cases/example-1.md)、[跨 VPN 查路](cases/example-2.md)和[DSCP 热修改](cases/example-3.md)。每个案例的查询结果与其拓扑及对象名称对应。

## 注意事项

当前公开 CLI 没有独立的通用 `display traffic statistics` 命令。VPN 重定向的部分运行计数随行为查询显示，不要引用 VPP 内部命令作为产品 CLI。计数与业务状态以实际读取为准。
