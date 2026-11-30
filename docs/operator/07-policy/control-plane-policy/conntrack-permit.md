---
nav_title: 连接状态放行
nav_feature: true
---

# 连接状态放行

本页需要设备提供 `action conntrack permit` 和 `default-action conntrack permit`，使用前需确认设备已安装包含这两条命令的软件包。它们用于 IPv4/IPv6 的 input、forward、output，不用于 Link 或只处理连接首包的 NAT 链。

## 功能介绍与原理

连接状态由 Linux conntrack 识别。established 表示报文属于已识别的双向连接；related 表示报文与已有连接相关联，例如 ICMP/ICMPv6 错误反馈。本功能复用 Linux 状态判断，不另建会话表或应用层协议识别。

| 配置位置 | 命令 | 处理顺序 |
| --- | --- | --- |
| 编号规则内 | `action conntrack permit` | 原匹配条件 AND established/related；符合才放行，否则继续下一条规则 |
| 过滤链内 | `default-action conntrack permit` | 在编号规则之前先放行 established/related；其他报文继续按编号匹配 |

规则动作不会额外生成普通 permit，因此不能借此放行 NEW、INVALID 或 UNTRACKED。后续规则和链尾动作仍可能放行它们，应按实际策略检查。

## 链首放行与链尾动作独立

| 命令 | 链首状态放行 | 原 permit/drop 链尾 |
| --- | --- | --- |
| `default-action conntrack permit` | 开启 | 保留 |
| `undo default-action conntrack permit` | 关闭 | 保留 |
| `default-action permit` | 保留 | 改为 permit |
| `default-action drop` | 保留 | 改为 drop |
| `undo default-action` | 关闭 | 恢复 permit |

默认链尾仍是 permit。只启用链首状态放行并不会把未匹配的新连接改为丢弃；需要链尾丢弃时，另配 `default-action drop`。

```vortexros-config
control-plane policy ip
 chain forward
  rule 10 name SERVICE
   protocol tcp
   destination-port 19090
   action permit
   statistic enable
  #
  default-action drop
  default-action conntrack permit
 #
#
return
```

上例允许客户端建立 TCP/19090 连接，回包先由链首状态放行处理。若在 rule 10 中改为 `action conntrack permit`，新连接不能再由这条规则发起放行；已有连接仍可匹配。

## 优先级、统计与撤销

链首放行优先于所有用户编号规则，所以已经建立的连接会先放行，即使后面配置了对应 drop。它不占用用户规则编号，也不自动增加 counter。需要按条件记录 established/related 命中时，使用编号规则的 `action conntrack permit` 与 `statistic enable`。

规则统计在连接状态和其他条件都满足时才累加。未命中的 NEW 报文不会因为先满足地址或端口条件就计入该条规则。链首已放行的报文不再累计后面的规则计数。

```vortexros-cli
display control-plane policy
display control-plane policy ip chain forward
display control-plane policy ip statistics chain forward rule 10
display control-plane policy ipv6 statistics chain forward
```

概览的 Conntrack 列显示链首开关；规则动作显示 conntrack permit。关闭链首放行后，报文重新按用户编号规则处理。规则内 `undo action` 会使规则缺少动作，提交前应配置替代动作或删除该规则。

## 注意事项

连接存在不代表应用已经完成认证；原有 SSH、AAA 等服务仍执行自己的认证。修改策略后，用已有连接与新连接分别核对。连接到期、服务端关闭连接或退出地址转换阶段会改变后续行为，不能用已经到期的连接判断状态放行是否有效。

[完整配置、拓扑与实测结果](cases/conntrack-established-related.md)
