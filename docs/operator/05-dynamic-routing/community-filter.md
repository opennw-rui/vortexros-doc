---
nav_title: 团体属性过滤器
nav_feature: true
---

# 团体属性过滤器

## 功能介绍

团体属性过滤器按 BGP Community 选择路由，适合标记客户、出口或业务类型后统一控制路由。列表可作为 route-policy 条件，也可用于实际路由表查询。标准 Community、扩展团体与 Large Community 是不同属性，不能混用命令或数值长度。

## 工作原理与功能特性

| 类型或选项 | 行为 |
| --- | --- |
| 编号 | 1～99 为标准列表，100～199 为高级列表；直接在 community-filter 后写编号。 |
| basic | 按标准 Community 的 32 位属性值匹配。支持十进制、`AA:NN` 和已支持的知名值；规范配置按数值输出。 |
| advanced | 按团体属性字符串的正则表达式匹配，例如 `65023:1[0-9]`。 |
| index | 按从小到大顺序检查，首条命中决定结果；未命中为不匹配。 |
| whole-match | 标准列表要求完整属性集合相同，而不只是包含列表中的值。 |
| 引用关系 | 基本和高级列表共用名称空间；同一名称不能同时表示两种类型。 |

标准属性是集合，输入顺序不改变含义，重复属性也不形成多个独立值。一个路由可以同时带有标准和扩展团体；标准属性的 whole-match 不把路由的 VPN Target 当成标准 Community 比较。

### 扩展团体和大团体

| 过滤器 | 作用 |
| --- | --- |
| `ip extcommunity-filter basic` | 按 Route Target 匹配。列表一条规则中的多个 RT 匹配任意一个即可。 |
| `ip extcommunity-filter advanced` | 对实际扩展团体字符串执行正则匹配。 |
| `ip large-community-filter basic` | 按三段 32 位数值组成的 Large Community 匹配，默认允许路由包含其他大团体。 |
| `ip large-community-filter advanced` | 对实际大团体字符串执行正则匹配。 |
| 大团体 `whole-match` | 仅用于 basic 列表，要求完整的大团体集合相同。 |

标准、扩展、大团体分别管理对象名称。三个类别可以使用相同名称，引用时由命令指定类别；同一类别的 basic 与 advanced 仍共用名称空间。当前扩展基本列表只接受 RT，不将其解释为 SOO 过滤器。

```cfg
ip extcommunity-filter basic TENANT index 10 permit rt 65000:1
ip large-community-filter basic SERVICE index 10 permit 65023:10:1
#
route-policy TENANT-SERVICE permit node 10
 if-match extcommunity-filter TENANT
 if-match large-community-filter SERVICE
#
return
```

同一策略节点中，RT 与大团体属于不同条件，必须同时匹配。列表定义完成后，还需按相应协议、地址族和方向引用 route-policy 才影响路由。先解除引用再删除列表；删除单条规则时追加 `index`。

```vortexros-cli
display ip extcommunity-filter TENANT
display ip large-community-filter SERVICE
```

## 配置与验证

```vortexros-config
ip community-filter basic CUST index 10 permit 65023:10
ip community-filter advanced REG index 10 permit 65023:1[0-9]
ip community-filter 10 index 10 permit 65023:10
ip community-filter 100 index 10 permit ^65023:1[0-9]$
#
route-policy IMPORT permit node 10
 if-match community-filter CUST
 apply local-preference 200
```

```vortexros-cli
display ip community-filter CUST
display ip community-filter REG
display bgp routing-table community-filter CUST
display bgp ipv6 routing-table community-filter REG
display bgp routing-table community 65023:10 whole-match
```

直接 `community` 查询一次匹配一个值；需要多个值或有序允许/拒绝规则时使用列表。只创建列表不会改变路由，需在相应协议、方向与地址族引用策略。

## 配置案例

[双栈 BGP 团体筛选、AS_Path 组合及策略热改](route-policy/cases/bgp-filter-lifecycle.md)包含两端配置和实际命中、排除、撤销与恢复结果。

[VPNv4 与 VPNv6 路由属性筛选](route-policy/cases/vpn-route-filters.md)包含全局 VPN 表和每实例表的完整配置与实测结果。

[VPN 路由的 RT 与大团体组合筛选](route-policy/cases/extended-large-filters.md)包含对象名称隔离、子集与完整集合、热改、组合和撤销的实测结果。

## 注意事项

- 每个策略节点当前引用一个团体列表；不同种类的 `if-match` 条件为 AND。
- 不应把 `internet` 当作数值 0:0。当前不提供该关键字的任意路由匹配；要保留其余路由，在 route-policy 中明确添加后续 permit 节点。
- 规则的 deny 表示该列表不匹配，不能直接等同于整个策略最终拒绝该路由。
- 撤一条规则使用 `undo ip community-filter CUST index 10`，撤整个列表使用 `undo ip community-filter CUST`。先解除引用，再删除对象。
- whole-match 只用于标准列表；高级正则列表后不会提示该选项，输入时明确拒绝，不把字符串正则冒充完整属性集合比较。
