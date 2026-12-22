---
nav_title: 查询与维护
nav_feature: true
---

# 查询与维护

## 功能介绍

MQC 验证分成四步：配置是否存在、引用和方向是否正确、实际路由是否可用，以及业务是否按预期处理。

## 工作原理

先查询分类器、行为和策略绑定，再发送目标业务并在对端检查接收结果。重定向计数用于观察该动作的匹配情况。普通允许、CAR 和重标记分别用对应业务结果、速率或报文字段核对。

## 配置与验证

```vortexros-cli
display traffic classifier
display traffic behavior
display traffic policy
display traffic classifier user-defined WEB-CLASS
display traffic behavior user-defined WEB-BEHAVIOR
display traffic policy user-defined WEB-POLICY
display traffic-policy applied-record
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

在 `display traffic-policy applied-record` 中，`Applied To` 和 `Direction` 给出接口和方向。`Applied` 表示策略已挂载，`Not applied` 表示尚未挂载，`Unsupported` 表示该位置不支持。`Matched Packets` 为 `Unknown` 时，设备未读到可靠计数，不能据此判断流量未命中。
