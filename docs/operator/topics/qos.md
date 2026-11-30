# QOS

按整接口或选定业务分别限速。两者使用不同的配置对象，不自动合并；同一方向叠加时可能再次丢弃已经经过第一层限速的报文。

| 需求 | 功能 | 作用范围 |
| --- | --- | --- |
| 限制整条链路或 VLAN 的方向速率 | 接口限速 | `qos lr`，不需要先建立流分类器。 |
| 只限制命中特定地址、协议或端口的业务 | MQC 限速 | 分类器 → CAR 流行为 → 流策略 → 接口方向。 |

```{toctree}
:maxdepth: 1

/operator/07-policy/interface-qos
/operator/07-policy/mqc/car
```

通用流分类、重标记和重定向见 [MQC](../07-policy/mqc.md)，与 ACL、NAT、MSS 组合时的处理顺序见 [接口功能特性](../interfaces/features.md)。
