---
nav_title: 命中统计与结果验证
nav_feature: true
---

# 命中统计与结果验证

`statistic enable` 在规则视图开启计数；`undo statistic enable` 关闭。没有命中且统计已启用时显示零，统计关闭时显示 Disabled。

| 查询 | 要核对的字段 |
| --- | --- |
| `display control-plane policy` | 地址族、链、Active/Inactive、默认动作、规则与统计数量。 |
| `display control-plane policy ip statistics chain input rule 10` | 目标规则的动作、Statistics、Packets 和 Bytes。 |
| `display control-plane policy ipv6 statistics chain input rule 10` | 查看 IPv6 链中指定规则的计数。 |

查看限速规则的额度内和超额报文计数。验证 SSH 登录时，另从客户端发起认证并检查登录结果。

## 已有实测结果

[双栈本机过滤案例](cases/dual-stack-input.md)保留 ICMP 与 ICMPv6 拒绝规则各命中 3 包的原始查询，并展示本机被拒、过境仍通以及撤销后恢复。[连接状态案例](cases/conntrack-established-related.md)另有 forward 的 established/related 统计及链首优先级结果；两个案例分别对应不同的规则与流量。

| 更新或命中范围 | 计数口径 |
| --- | --- |
| 增量修改其他规则，当前规则未变 | 保留当前规则的计数。 |
| 删除并重建当前规则 | 新规则重新计数。 |
| 整体策略丢失后自动重建 | 重建的规则重新计数。 |
| NAT 规则 | 新连接首包计数，不是该连接的总转发量。 |
| conntrack permit 编号规则 | 原条件与状态都匹配后计数。 |
| 链首状态放行 | 不自动生成计数器，已放行报文不计入后续规则。 |

比较两个时间点前，先确认规则是否被替换或整体重建。过滤计数和 NAT 首包计数不能直接作为同一口径比较。
