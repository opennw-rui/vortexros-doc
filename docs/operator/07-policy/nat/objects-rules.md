---
nav_title: 地址池、匹配对象与策略规则
nav_feature: true
---

# 地址池、匹配对象与策略规则

## 对象关系

| 配置对象 | 用途 |
| --- | --- |
| address-set | 可复用的匹配地址集合。 |
| port-set | 可复用的 TCP/UDP 端口或范围。 |
| address-pool | SNAT 使用的转换地址与 PAT 端口范围。 |
| rule | 选择匹配条件、priority、动作和统计。 |
| policy | 组织规则，再绑定到实际接口的 inbound 或 outbound。 |

规则 ID 为 0–9998；9999 保留给隐式 no-nat。没有显式 priority 时按规则 ID 确定优先级，较小值先匹配。源和目的可匹配 IPv4 地址、端口、集合与 VPN；同一字段的直接值与集合引用是不同配置形式，不在一项中混合。

端口条件与端口转换配合 TCP 或 UDP。动作引用的集合、地址池必须存在，删除对象前先解除规则和接口引用。

完整对象配置可参照 [地址池 PAT 案例](cases/outbound-pat.md)。
