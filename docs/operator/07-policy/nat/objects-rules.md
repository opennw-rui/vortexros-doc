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

## 多项匹配和精确撤销

同一规则可以重复配置直接源地址、目的地址和端口。源地址命中任意一项即可，目的地址等其他条件也必须分别满足。`undo source address 192.0.2.0/24` 只撤销指定前缀，`undo source address` 清除全部直接源地址。清空后该条件不再限制流量。静态前缀映射和单一目的主机转换仍受原有条件限制。

例如，以下规则匹配两个源网段中访问指定主机 TCP 443 或 8443 端口的流量。

```text
nat-policy name edge
 rule 10
  protocol tcp
  source address 192.0.2.0/24
  source address 198.51.100.0/24
  destination address 203.0.113.4
  destination port 443
  destination port 8443
  action snat pat interface
```

提交上述规则后，在规则 10 下执行 `undo source address 192.0.2.0/24` 和 `undo destination port 443`。再次提交前，用 `display configuration candidate` 核对差异。

```text
nat-policy name edge
 rule 10
  undo source address 192.0.2.0/24
  undo destination port 443
```

用 `display configuration candidate merge` 检查完整规则。源网段应只剩 `198.51.100.0/24`，目的地址保持不变，目的端口应只剩 `8443`。

提交后用新连接验证。已有会话可以继续沿用原映射。某一类条件从多项缩减到一项时，规则计数可能重新累计。
