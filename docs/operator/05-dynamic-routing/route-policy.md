---
nav_title: 前缀列表与路由策略
nav_overview: 介绍
nav_feature: true
---


(section-operator-05-dynamic-routing-route-policy-1)=
# 前缀列表与路由策略

<span id="overview"></span>

用前缀列表筛选路由，用路由策略决定接收、发布或调整属性。策略可复用于多个邻居。

<span id="principles"></span>

(section-operator-05-dynamic-routing-route-policy-2)=
## 工作原理

前缀列表先按地址与掩码长度匹配。路由策略可在匹配后接受、拒绝或设置属性，使用时必须绑定到相应协议、方向和地址族。配置完成后核对收到和最终采用的路由。

前缀列表按地址和长度匹配路由，路由策略可以拒绝路由或修改属性。IPv4、IPv6 的匹配方式分别配置。

### 列表、策略节点与引用方向

| 对象或阶段 | 含义 | 注意事项 |
| --- | --- | --- |
| 前缀地址 | 选择地址范围。 | `10.0.0.0/8` 与该范围内的 /24 路由不同，需同时检查长度条件。 |
| greater-equal / less-equal | 限定被匹配路由的掩码长度范围。 | 无长度扩展时不要把精确前缀误认为整个子树。 |
| 节点编号 | 决定策略的检查次序。 | 先核对较小编号，避免宽泛节点提前接受或拒绝。 |
| if-match | 决定路由是否进入该节点的处理。 | 前缀列表的 deny 表示不满足该列表匹配，不能直接等同于整个路由策略的 deny 节点。 |
| permit / deny | 对命中节点的路由决定接受或拒绝。 | permit 节点上的 apply 用来修改属性，不会自动创建源路由。 |
| 协议引用 | 在导入、导出或重分发入口实际使用策略。 | 必须同时说明协议、地址族、邻居及方向；只创建对象不会改变路由。 |

策略没有匹配的路由不会被该策略许可。要保留未专门匹配的其他路由时，应根据业务规划明确的后续 permit 节点。修改已引用的策略后，查询被允许和被拒绝的目标前缀，并核对对端的接收/撤销及实际业务，不只观察本地配置是否变化。

### 支持的 if-match 条件

在 `route-policy NAME permit node NUMBER` 或 `route-policy NAME deny node NUMBER` 视图配置。一个节点同时指定不同类型的条件时，路由必须满足所有条件。未配置匹配条件的节点匹配到达该节点的所有路由。

| 命令 | 匹配对象与条件 |
| --- | --- |
| `if-match ip-prefix NAME` | 用 IPv4 前缀列表匹配路由的目的前缀。 |
| `if-match ipv6 address prefix-list NAME` | 用 IPv6 前缀列表匹配路由的目的前缀。 |
| `if-match acl ACL-NUMBER` 或 `if-match acl name ACL-NAME` | 用 IPv4 ACL 的源前缀条件匹配路由目的前缀。 |
| `if-match ipv6 acl ACL-NUMBER` 或 `if-match ipv6 acl name ACL-NAME` | 用 IPv6 ACL 的源前缀条件匹配路由目的前缀。 |
| `if-match ip next-hop ip-prefix NAME` | 用 IPv4 前缀列表匹配 BGP 下一跳。 |
| `if-match ipv6 next-hop prefix-list NAME` | 用 IPv6 前缀列表匹配 BGP 下一跳。有全局与链路本地下一跳时，任一个命中即可。 |
| `if-match as-path-filter NAME` | 用 AS_Path 过滤器匹配 BGP 路径。 |
| `if-match community-filter NAME [whole-match]` | 匹配 BGP 标准团体。基本列表支持 `whole-match`，要求属性集合完全匹配。 |
| `if-match extcommunity-filter NAME` | 匹配 BGP 扩展团体，使用对应的 Route Target 列表。 |
| `if-match large-community-filter NAME [whole-match]` | 匹配 BGP 大团体。基本列表支持 `whole-match`。 |
| `if-match cost INTEGER<0-4294967295>` | 匹配路由的开销值。 |
| `if-match tag INTEGER<1-4294967295>` | 匹配路由标记。 |
| `if-match protocol PROTOCOL` | 匹配来源协议。可选 `direct`、`static`、`ospf`、`ospfv3`、`isis`、`rip`、`ripng`、`bgp`。 |
| `if-match interface INTERFACE` | 匹配 IPv4 OSPF 重分发输入路由的出接口。 |
| `if-match route-type TYPE` | 匹配 EVPN 路由类型。可选 `evpn-ad`、`evpn-mac`、`evpn-inclusive`、`evpn-es`、`evpn-prefix`，依次对应 Type 1 至 Type 5。 |

### 支持的 apply 动作

在许可节点配置。团体、AS_PATH、Origin、本地优先级和 BGP 下一跳动作应在适用地址族的 BGP 策略中使用。在其他协议中引用策略时，按对应协议的属性及引用位置配置。

| 命令 | 动作与条件 |
| --- | --- |
| `apply cost VALUE` | 设置路由开销。在 BGP 中设置 MED。RIP 和 RIPng 引入策略使用 1 至 16，16 表示不可达。 |
| `apply tag INTEGER<0-4294967295>` | 设置路由标记。 |
| `apply local-preference VALUE` | 设置 BGP 本地优先级。 |
| `apply origin igp`、`apply origin egp` 或 `apply origin incomplete` | 设置 BGP Origin。 |
| `apply ip-address next-hop X.X.X.X` | 设置 IPv4 下一跳。 |
| `apply ipv6 next-hop X:X::X` | 设置 IPv6 下一跳。 |
| `apply as-path ASNUM [ASNUM ...] [additive]` 或 `apply as-path exclude ASNUM [ASNUM ...]` | 依序前置 AS，或删除 eBGP 学到的路径中的指定 AS。 |
| `apply community VALUE [VALUE ...] [additive]` 或 `apply community none` | 替换、追加或清除标准团体。 |
| `apply large-community VALUE [VALUE ...] [additive]` 或 `apply large-community none` | 替换、追加或清除大团体。 |
| `apply extcommunity rt RT [rt RT ...] additive` | 追加 1 至 16 个 Route Target。 |
| `apply comm-filter NAME delete` | 删除过滤器许可的标准团体值。 |
| `apply extcommunity-filter NAME delete` | 删除过滤器许可的扩展团体值。 |
| `apply large-community-filter NAME delete` | 删除过滤器许可的大团体值。 |
| `apply route-policy NAME` | 执行当前节点的属性动作后，调用另一份策略。 |

提交后用 `display route-policy NAME` 检查节点配置，并从实际引用策略的协议或邻居查询命中结果。撤销单项条件或动作时，在同一节点使用对应的 `undo` 命令。

[OSPF/OSPFv3 重分发策略热改、撤销与恢复案例](route-policy/cases/ospf-redistribution-lifecycle.md)给出三台设备的完整配置及每阶段的双栈路由和业务结果。

每个策略节点可配置 `description TEXT<1-80>`；列表通过 `ip ip-prefix NAME description TEXT<1-80>` 或 `ip ipv6-prefix NAME description TEXT<1-80>` 配置独立描述。描述只用于说明用途，不参与匹配或选路。撤销节点描述使用 `undo description`，撤销列表描述使用对应命令的 `undo ... description`，保留原规则。

[节点和前缀列表描述案例](route-policy/cases/descriptions-and-static-preference.md)包含完整配置、实际查询，以及保存和恢复注意事项。

按路径与属性筛选路由，参见 [AS_Path 过滤器](as-path-filter.md)与[团体属性过滤器](community-filter.md)。它们可分别作为节点条件，也可在同一节点组合；不同类型条件同时满足才匹配。当前每节点每类一个列表。完整实测见[双栈 BGP 策略热改案例](route-policy/cases/bgp-filter-lifecycle.md)。

在许可节点使用 `apply route-policy NAME` 可复用另一份策略。这是 VortexROS 扩展。先执行当前节点的属性设置，再求值被调用策略。被调用策略拒绝时，处理结束并拒绝该路由。被调用策略许可时，按当前节点的跳转或结束规则继续。先创建目标策略再引用，删除前先撤销引用。调用链最多十层，不能循环。参见[使用独立策略筛选 BGP 入方向路由](route-policy/cases/independent-policy-call.md)。

使用 `if-match acl` 或 `if-match ipv6 acl` 可以用相同地址族的 ACL 选择目的路由。ACL 需要至少一条规则，每条规则只指定源前缀，协议设为任意。此处用 ACL 的源前缀字段匹配路由目的前缀。传输端口、报文目的地址和 TCP 标志只适用于报文过滤。一个节点中，同地址族的目的前缀列表和 ACL 只能选一种。参见[使用 ACL 筛选双栈 BGP 路由](route-policy/cases/route-acl-match.md)。

IPv4 OSPF 重分发策略可用 `if-match interface INTERFACE` 按来源路由的出接口筛选。配置引用的是来源路由的实际出接口。策略应用于 OSPF 进程的 `import-route`，用另一台路由器的路由表核对哪些路由被发布。参见[按出接口引入 OSPF 路由](route-policy/cases/ospf-egress-match.md)。

EVPN 邻居策略可使用 `if-match route-type` 筛选通告类型。每个节点匹配一种类型，多个节点可以为不同类型设置独立动作。该条件应用于 EVPN 地址族的邻居或邻居组策略。参见[按类型筛选 EVPN 路由](route-policy/cases/evpn-route-types.md)。

`apply as-path 65090 65091 additive` 在原路径前加上两个 AS 号。作用于 EBGP 出策略时，后续正常的 EBGP 发送还会前置发送端自己的 AS。实测接收端通过 `display bgp routing-table` 读到 `65201 65090 65091`，执行 `undo apply as-path` 后恢复为 `65201`。

在 BGP 策略节点使用 `apply origin igp`、`apply origin egp` 或 `apply origin incomplete` 更改路径的 Origin。使用 `undo apply origin` 恢复路径原有 Origin。EGP 取值无需 AS 号，路径中的 AS 号可通过独立的 AS_PATH 动作配置。

以下是入策略把 Origin 调整为 EGP、本地优先级设为 123、MED 设为 31 后的实测节选。末尾的 `e` 表示 EGP，原有 AS_PATH 仍为 `65202`。

```text
<R1> display bgp routing-table 192.0.2.242
     Network            NextHop             MED     LocPrf Path/Ogn
 *>  192.0.2.242/32     198.18.242.2         31        123 65202 e

 Total Number of Routes: 1
```

<span id="examples"></span>

(section-operator-05-dynamic-routing-route-policy-3)=
## 配置与验证

(section-operator-05-dynamic-routing-route-policy-4)=
### 操作流程

![R1、R2、R3 的设备互联](route-policy/cases.svg)

(case-conditions-05-dynamic-routing-route-policy)=
### 配置条件

先规划允许的地址范围和协议引用点。名称区分大小写。

(section-operator-05-dynamic-routing-route-policy-5)=
### 配置步骤

前缀列表负责匹配路由，路由策略决定允许、拒绝或修改匹配的路由。下面的策略只允许 `10.0.0.0/8` 中掩码长度为16至24的前缀，并把BGP本地优先级设为200：

```text
ip ip-prefix PL-IN index 10 permit 10.0.0.0 8 greater-equal 16 less-equal 24
route-policy RP-IN permit node 10
 if-match ip-prefix PL-IN
 apply local-preference 200
```

在 BGP、OSPF 或 OSPFv3 中引用路由策略时，`route-policy ?` 和 Tab 提示本会话候选配置中的策略名。查询已提交的策略配置时，使用 `display current-configuration configuration route-policy NAME`。尚未提交的增删不会改变查询结果。

以下为 `display current-configuration configuration route-policy import-direct` 的实测回显。加上 `| include node` 可只看这个策略的节点行。

```text
#
route-policy import-direct permit node 10
 if-match ip-prefix import-direct
#
route-policy import-direct deny node 100
#
return
```

命令关键字不区分大小写；用户定义的对象名按输入原样保存并区分大小写。例如`RP-IN`和`rp-in`是两个不同策略，引用时必须使用定义时的大小写。同一个route-policy节点只能有一个IPv4前缀列表条件和一个IPv6前缀列表条件；再次输入同地址族的`if-match`会替换原条件。需要匹配多个前缀时，应在同一个前缀列表中增加多条规则，或者使用不同的策略节点。

IPv6前缀列表和策略条件使用独立命令：

```text
ip ipv6-prefix V6-IN index 10 permit 2001:db8:: 32 greater-equal 48 less-equal 64
route-policy V6-POLICY permit node 10
 if-match ipv6 address prefix-list V6-IN
```

可使用`display ipv6 prefix V6-IN`验证IPv6列表。IPv4与IPv6列表可以同名，但引用命令明确区分地址族；旧入口`display ip ipv6-prefix`仍保留，便于已有运维脚本继续使用。

```vortexros-cli
display ip ip-prefix PL-IN
display route-policy RP-IN
display current-configuration | include PL-IN
```

删除前应先解除协议中的引用：

```text
undo route-policy RP-IN permit node 10
undo ip ip-prefix PL-IN
```

(case-verification-05-dynamic-routing-route-policy)=
### 验证方法

```vortexros-cli
display ip ip-prefix PL-IN
display route-policy RP-IN
display ipv6 prefix V6-IN
```

确认前缀长度条件和策略动作正确，再查看引用该策略的协议，核对被允许和被拒绝的前缀。

<span id="observed"></span>

(section-operator-05-dynamic-routing-route-policy-6)=
### 运行查询实测节选

使用以下输出核对条目顺序、描述和前缀长度范围。两张表属于不同地址族，可以同名。

```text
<VortexROS> display ip ip-prefix RC2-SHARED
Prefix-list RC2-SHARED
Description rc2-ip
Permitted 1
Denied 1
        index: 10            permit  198.51.100.0/24            ge 32  le 32
        index: 20            deny    203.0.113.12/32
```

```text
<VortexROS> display ip ipv6-prefix RC2-SHARED
Prefix-list6 RC2-SHARED
Description rc2-ipv6
Permitted 1
Denied 1
        index: 10            permit  2001:db8:241::/48                            ge 128 le 128
        index: 20            deny    2001:db8:242::12/128
```

Permitted 和 Denied 分别累计实际命中 permit 和 deny 条目的次数。未匹配任何条目的拒绝没有计数。策略重算或路由刷新可能再次求值，因此同一前缀可以计入多次。未使用的列表显示 0；查看单条规则的次数可用 `display ip ip-prefix NAME verbose`，IPv6 使用 `display ip ipv6-prefix NAME verbose`。 用前缀列表筛选 BGP 路由时，查询本身不增加命中次数。使用 `| include` 或 `| exclude` 筛选列表行时保留标题、描述和统计。

### 对应案例的当前版本回显

以下节选取自 [路由描述与静态路由默认优先级](route-policy/cases/descriptions-and-static-preference.md) 的实际查询，地址、接口及运行状态均对应链接中的案例。

```text
<VortexROS> display route-policy META
Route-policy : META
  permit : 10
    Description : Changed customer import
    Match clauses :
      if-match ip-prefix META4
    Apply clauses :
      apply local-preference 140
  deny : 20
    Description : Reject the remaining routes
```

<span id="precautions"></span>

(section-operator-05-dynamic-routing-route-policy-7)=
### 按 BGP 下一跳匹配

在策略节点引用同地址族的前缀列表，按 BGP 路径的下一跳地址筛选路由。下一跳按主机地址匹配，IPv4 使用 `/32`，IPv6 使用 `/128`。IPv6 路径同时携带全局和链路本地下一跳时，任一个地址命中即可。

以下是接收设备的策略片段。接收设备 GE0/0/1、GE0/0/2 分别连接两台发送设备的 GE0/0/1。两台对端分别用 `198.18.242.2`、`198.18.243.2` 和 `2001:db8:242::2`、`2001:db8:243::2` 通告 IPv4、IPv6 路由。在对应 BGP 邻居的单播地址族引用本策略作为入策略。

```text
ip ip-prefix QA-NH index 10 permit 198.18.242.2 32
ip ipv6-prefix QA-NH index 10 permit 2001:db8:242::2 128
#
route-policy NEXTHOP4 deny node 10
 if-match ip next-hop ip-prefix QA-NH
#
route-policy NEXTHOP4 permit node 20
#
route-policy NEXTHOP6 deny node 10
 if-match ipv6 next-hop prefix-list QA-NH
#
route-policy NEXTHOP6 permit node 20
#
```

提交后用 `display bgp routing-table` 和 `display bgp ipv6 routing-table` 核对两族接收的前缀。实测中，以 `198.18.242.2` 为下一跳的 `192.0.2.242/32` 被拒绝，另一条前缀仍安装在 GE0/0/2。IPv6 对应的两条路由得到相同的筛选结果，保留的双栈路由各通过 3 次探测。

本页实测节选保留旧版端口名。

```text
<VortexROS> display ip routing-table 192.0.2.243
Destination/Mask   Proto   Pre  Cost    Flags  NextHop          Interface       VPN-Instance
  192.0.2.243/32   BGP     254  0         D    198.18.243.2     Ethernet1       default
```

在对应节点执行 `undo if-match ip next-hop ip-prefix NAME` 或 `undo if-match ipv6 next-hop prefix-list NAME` 可撤销条件。撤销拒绝节点的唯一条件后，该节点会匹配所有进入该节点的路由。提交前检查剩余条件，提交后重新查询 BGP 表和路由表。

### 为 BGP 路由追加 Route Target

在策略节点使用 `apply extcommunity rt RT [rt RT ...] additive` 为 BGP 路径追加一至十六个 Route Target。这个动作保留路径已经携带的 RT。一个节点再次配置此命令时，会替换该节点配置的追加列表。

实测中，发送设备从 GE0/0/1 向接收设备的 GE0/0/1 通告 IPv4 和 IPv6 路由，两族均带原始 RT `65202:7`。接收设备在 IPv4 邻居入方向使用以下策略片段。

```text
route-policy RT4 permit node 10
 apply extcommunity rt 65201:101 rt 192.0.2.42:13 additive
#
```

提交后查看要应用的节点。参考实测节选。

```text
<VortexROS> display route-policy RT4
Route-policy : RT4
  permit : 10
    Apply clauses :
      apply extcommunity rt 65201:101 rt 192.0.2.42:13 additive
```

该路由同时保留 `65202:7` 并带有两个新目标。IPv6 邻居可引用另外一个策略。实测时两族路由分别通过 3 次探测。要恢复原始 RT，在节点视图执行 `undo apply extcommunity` 并提交，再检查对应地址族路由。撤销 IPv4 策略的动作与 IPv6 独立。

### 删除指定的大团体

先创建大团体过滤器，再在处理该邻居路由的策略节点引用它。基本过滤器每条写一个值。过滤器按编号检查每个大团体值，首条匹配为 `permit` 时删除该值，为 `deny` 时保留。高级过滤器可用正则检查同一个值。

```cfg
ip large-community-filter basic DELETE index 10 deny 65556:20:2
ip large-community-filter basic DELETE index 20 permit 65556:10:1
#
route-policy RP16-IN permit node 10
 apply large-community-filter DELETE delete
#
```

本例将策略绑定到邻居入方向。双栈邻居收到的原始路由含 `65556:10:1`、`65556:20:2` 和 `65556:30:3`。提交后在接收端运行以下查询。第一条实测为 0 条，第二、第三条各保留一条。

```vortexros-cli
display bgp routing-table large-community 65556:10:1
display bgp routing-table large-community 65556:20:2
display bgp ipv6 routing-table large-community 65556:30:3
```

```text
 *>  203.0.113.86/32    198.18.244.2          0            65556 i

 Total Number of Routes: 1
```

执行 `undo apply large-community-filter DELETE delete` 撤销该动作。再次查询被删的值，并探测实际目的地址。实测撤销后该值恢复，标准团体的同名删除动作继续生效。

### 设置 NO_EXPORT_SUBCONFED 团体


在策略节点使用 `apply community no-export-subconfed` 设置该团体。已有配置使用的 `local-as` 含义相同。实测两种配置均产生同一个路由团体值 `65535:65283`。撤销动作后路由保持可达，团体值消失。使用 `undo apply community` 撤销节点中的团体动作。

当前版本的团体赋值接受数值及已支持的团体名称。输入 `apply community internet` 会提示该动作不可用。

### 在许可后继续检查节点

`goto next-node` 从当前许可节点继续顺序检查后续节点。命中后续拒绝节点时，路由会被拒绝。指定编号时从该节点继续，编号必须大于当前节点且已存在。使用 `undo goto next-node` 恢复在当前许可节点结束检查。

两台设备建立 IPv4 eBGP 后，发送端从 `198.18.242.2` 发布 `203.0.113.91/32` 和 `203.0.113.92/32`。接收端将以下策略用于邻居入方向。

```cfg
ip ip-prefix NEXT-PERMITTED index 10 permit 203.0.113.91 32
ip ip-prefix NEXT-REJECTED index 10 permit 203.0.113.92 32
#
route-policy NEXT-POLICY permit node 10
 apply local-preference 91
 goto next-node
#
route-policy NEXT-POLICY deny node 20
 if-match ip-prefix NEXT-REJECTED
#
route-policy NEXT-POLICY permit node 30
 if-match ip-prefix NEXT-PERMITTED
 apply cost 31
 goto next-node
#
route-policy NEXT-POLICY permit node 40
#
```

提交后执行 `display bgp routing-table`。下面是顺序跳转的实测节选，保留路由的 MED 为 31，本地优先级为 91。

```text
 *>  203.0.113.91/32    198.18.242.2         31         91 65202 i
 Total Number of Routes: 1
```

在节点 10 改用 `goto next-node 40`，再提交查询。两个前缀都保留，MED 均为 0，本地优先级仍为 91。撤销跳转同样保留两个前缀，处理在节点 10 结束。

### 查看 BGP 策略节点评估次数

`display route-policy NAME verbose` 按节点显示 BGP 策略评估次数。路由重新计算时可能再次计数。执行继续节点后，设备会评估指定节点，即使该路由随后在别的节点通过。

以下是实测节选。该路由由节点 5 跳转到节点 10。节点 10 的条件未命中，最终由节点 20 允许。三行评估次数均为 1。

```text
<VortexROS> display route-policy QACOUNT verbose
Route-policy : QACOUNT
Node  Action  Evaluations
-------------------------------------------------------------------------------
5     permit  1
10    deny    1
20    permit  1
-------------------------------------------------------------------------------
```

## 注意事项

修改节点前先查所有调用者。验证时同时检查命中和未命中的前缀；删除前先解除引用。

<p data-legacy-id="id2" class="manual-previous-section" data-section-moved><a href="#overview">介绍</a></p>
<p data-legacy-id="id3" class="manual-previous-section" data-section-moved><a href="#case-conditions-05-dynamic-routing-route-policy">配置准备</a></p>
<p data-legacy-id="id4" class="manual-previous-section" data-section-moved><a href="#examples">配置案例</a></p>
<p data-legacy-id="id5" class="manual-previous-section" data-section-moved><a href="#case-verification-05-dynamic-routing-route-policy">验证配置</a></p>

## 从 BGP 路径删除指定扩展团体

在已应用到 BGP 邻居的许可节点，使用 `apply extcommunity-filter NAME delete`。基本过滤器每条规则指定一个 Route Target。高级过滤器的正则对各扩展团体值分别匹配，许可的属性会删除。已有其他 RT 可继续保留。

下例在接收 IPv4 路由的设备上删除 RT 65253:999。路由策略 REMOVE4 已绑定至该邻居的入方向。

```vortexros-config
ip extcommunity-filter basic REMOVE index 10 permit rt 65253:999
#
route-policy REMOVE4 permit node 10
 apply extcommunity-filter REMOVE delete
#
return
```

对比相同路径的实测详情。提交前，`display bgp routing-table 192.0.2.254 32 verbose` 显示 `RT:65253:253 RT:65253:999`。提交后，回显节选如下。

```text
<VortexROS> display bgp routing-table 192.0.2.254 32 verbose
 Extended Community        : RT:65253:253
```

用 `display bgp routing-table extcommunity rt 65253:999` 检查选定 RT 在该场景下已无结果，继续测试目的地址可达。使用 `undo apply extcommunity-filter REMOVE delete` 撤销该动作。

## 排除 eBGP 路径中的指定 AS

在 BGP 路由策略节点使用 `apply as-path exclude ASNUM [ASNUM ...]`，可从 eBGP 学到的 AS_PATH 中删除指定编号。iBGP 学到的路径保留原有 AS_PATH。CLI 配置片段如下。

```vortexros-config
route-policy TEST4 permit node 10
 apply as-path exclude 64497
#
return
```

将策略应用到实际接收邻居。以下是已经收到该路径时的精确详情节选，原始路径为 `65240 64496 64497`。

```text
<VortexROS> display bgp routing-table 192.0.2.239 32 verbose
 AS Path                   : 65240 64496
```

确认策略未删除要保留的 AS，再检查目的前缀可达。使用 `undo apply as-path exclude` 撤销排除，节点的前置动作仍可独立配置。
