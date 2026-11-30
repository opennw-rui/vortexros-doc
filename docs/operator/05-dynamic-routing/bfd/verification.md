---
nav_title: 查询、统计与故障定位
nav_feature: true
---

# 查询、统计与故障定位

```vortexros-cli
display bfd configuration
display bfd session all
display bfd statistics
```

| 字段 | 核对用途 |
| --- | --- |
| Name、Peer、VPN、Interface | 确定查询对应的是哪一个配置对象和路径。 |
| Local、Remote | 对照实际判别符，不用会话名称猜测。 |
| Mode、State | 区分单跳/多跳和当前协商阶段。 |
| Rx/Tx、Multiplier、Detect | 核对实际协商计时。 |

静态会话的已确认回显见 [双端案例](cases/example-3.md)。故障联动还必须附上同一拓扑的路由变化与业务恢复，单独一行 Up 或协议日志不足以证明完整切换。
