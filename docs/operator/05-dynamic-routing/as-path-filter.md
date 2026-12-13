---
nav_title: AS_Path 过滤器
nav_feature: true
---

# AS_Path 过滤器

## 功能介绍

AS_Path 过滤器按 BGP 路由经过的 AS 路径选择路由，可用于 route-policy 的匹配条件，也可只用于筛选路由查询。它不检查报文源地址或目的地址，不是接口 ACL。

## 工作原理与功能特性

| 项目 | 行为 |
| --- | --- |
| index | 规则按编号从小到大检查；不指定时按步长 5 选择下一个编号。 |
| permit / deny | 首条命中决定该过滤器是否匹配，未命中任何规则则不匹配。 |
| 正则 | `^`、`$` 限定起止；下划线 `_` 用于 AS 边界。不要使用普通字符串包含来推断路径匹配。 |
| 策略引用 | `if-match as-path-filter NAME` 只定义当前节点的条件；节点自己的 permit/deny 决定后续路由处置。 |
| 查询 | 在普通 IPv4/IPv6、VPNv4/VPNv6 及 VPN 实例对应路由表后使用 `as-path-filter NAME`，不改变配置或会话。 |

例如 `^65023$` 只匹配包含一个 AS 65023 的路径；`_65023$` 用于匹配以 65023 作为起源 AS 的路径。请根据实际路径形式编写表达式，避免把 `65023` 误匹配到更长的 AS 数字。

## 配置与验证

```vortexros-config
ip as-path-filter EDGE index 10 deny ^65099$
ip as-path-filter EDGE index 20 permit ^65023$
#
route-policy IMPORT permit node 10
 if-match as-path-filter EDGE
 apply local-preference 200
```

提交后通过以下命令分别查看列表和实际路由：

```vortexros-cli
display ip as-path-filter EDGE
display bgp routing-table as-path-filter EDGE
display bgp ipv6 routing-table as-path-filter EDGE
```

也可以直接查询正则，无须创建列表：

```vortexros-cli
display bgp routing-table regular-expression ^65023$
display bgp ipv6 routing-table regular-expression "(^65023$|^65099$)"
```

包含空格或独立管道符号的表达式应使用引号，区分正则内容与输出筛选。

## 配置案例

[双栈 BGP 路由属性筛选与策略热改](route-policy/cases/bgp-filter-lifecycle.md)：网络拓扑、两端完整配置、实际 display 和撤销恢复结果。

[VPNv4/VPNv6 查询案例](route-policy/cases/vpn-route-filters.md)说明如何区分全局 VPN RIB、每实例表、命中和空结果。

## 注意事项

- 当前每个策略节点引用一个 AS_Path 过滤器；若要组合多个路径条件，可在同一列表内增加规则或使用不同策略节点。
- 删除规则使用 `undo ip as-path-filter EDGE index 10`；删除整个列表使用 `undo ip as-path-filter EDGE`。删除被引用的列表前，先撤销对应 `if-match` 或协议策略引用。
- 相同动作和表达式不应在不同 index 重复定义；系统会明确拒绝无法独立保留的重复规则。
- 全局 VPN RIB 与指定 VPN 实例的路由表是不同范围，查询时应选择正确入口。
