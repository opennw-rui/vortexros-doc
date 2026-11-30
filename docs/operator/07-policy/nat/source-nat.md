---
nav_title: 源 NAT 与 PAT
nav_feature: true
---

# 源 NAT 与 PAT

| 配置动作 | 作用 |
| --- | --- |
| `action snat pat interface` | 使用出口主 IPv4 进行动态 PAT。 |
| `action snat pat address-pool NAME` | 使用指定地址池和可用端口进行 PAT。 |
| `action snat no-pat interface` | 使用接口地址转换源地址，不改端口。 |
| `action snat no-pat address-pool NAME` | 使用地址池，不进行端口复用。 |

先建立源匹配、转换地址和接口绑定。地址池的地址需要有正确回程；不能仅配置一个未被上游路由到设备的地址就期望返回流可达。接口地址变动后按实际情况核对 PAT 地址。

## 完整案例与实测

- [接口地址 PAT](cases/example-1.md)：实际五元组、命中统计、接收端抓包及撤销对照。
- [地址池 PAT](cases/outbound-pat.md)：含外侧到转换地址的回程路由与真实会话。

两个完整案例展示 PAT。使用 no-pat 时另核对原端口是否保留、转换地址是否冲突及实际返回流，不能用端口复用的 PAT 结果代替这些检查。

[地址池 No-PAT 案例](cases/source-no-pat.md)提供完整配置、真实会话和接收端抓包，可对照源端口保留行为。
