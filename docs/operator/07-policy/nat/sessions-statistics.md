---
nav_title: 会话、统计与维护
nav_feature: true
---

# 会话、统计与维护

| 查询 | 作用 |
| --- | --- |
| `display nat-policy configuration` | 核对完整配置意图。 |
| `display nat-policy interfaces` | 核对接口和绑定方向。 |
| `display nat-policy sessions` | 查看有状态转换的原始及转换后五元组。 |
| `display nat-policy statistics name INTERNET` | 按策略/规则核对命中。 |
| `display nat-policy workers` | 检查处理线程与回流等运行指标。 |

会话筛选按原始五元组解释，多个筛选条件同时满足。No-NAT 和静态 NAT 为无状态处理，不列入活动会话。规则统计、会话统计及接口流量是不同口径，某一处统计关闭时显示缺省占位不能当成零。

清理操作包括 `clear nat-policy sessions`、`clear nat-policy counters`。它们与撤销规则是不同动作：清会话会影响活动业务，清计数只重置统计；修改规则后仍应使用新连接验证。策略的 `session-limit` 与每 worker 容量分别规划；核对限额和超时时，应同时观察新建连接、已有连接和回收后的容量。

[接口 PAT 案例](cases/example-1.md)包含实际会话和规则统计，[地址池 PAT 案例](cases/outbound-pat.md)包含真实回程与转换结果。它们不覆盖所有 NAT 动作和运维边界。

[完整配置与当前版本实测](cases/session-quota-expiry.md)：含允许、限制、撤销与对应的真实结果。
