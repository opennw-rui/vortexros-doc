---
nav_title: 查询、统计与故障定位
nav_feature: true
---

# 查询、统计与故障定位

以下以静态会话 `TO-R2` 为例。查询其他会话时换成相应名称。

```vortexros-cli
display bfd configuration
display bfd session all
display bfd session TO-R2
display bfd statistics
```

| 查询 | 查看内容 |
| --- | --- |
| `display bfd configuration` | 已提交的 BFD 配置 |
| `display bfd session all` | 按 `Peer`、`VPN` 和 `Interface` 找到会话，核对 `Mode` 和 `State`。`Local` 和 `Remote` 是本端和远端判别符。`Tx(ms)`、`Rx(ms)` 和 `Detect(ms)` 分别表示发送间隔、接收间隔和检测超时 |
| `display bfd session TO-R2` | 查看名为 TO-R2 的静态会话。对比 `Configured Tx/Rx/Multiplier` 与 `Effective Tx/Rx/Multiplier`，检查实际检测超时和两端诊断信息 |
| `display bfd statistics` | 查看控制报文发送数 `Control Tx` 和接收数 `Control Rx`。`Source` 是本端源地址 |

静态会话的查询回显见[双端案例](cases/example-3.md)。核对故障联动时，按顺序查看会话状态、路由变化和业务恢复。
