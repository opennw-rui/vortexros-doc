---
nav_title: BGP 与 MP-BGP
nav_overview: 介绍
nav_feature: true
---


(section-operator-05-dynamic-routing-bgp-1)=
# BGP 与 MP-BGP

<span id="overview"></span>

BGP 用于 AS 间和 AS 内的路由交换。按地址族激活邻居，可处理 IPv4、IPv6 和 VPN 路由。

<span id="principles"></span>

(section-operator-05-dynamic-routing-bgp-2)=
## 工作原理

BGP 建立 TCP 会话后，按已协商的地址族交换路由。会话 Established 只表示对等连接就绪，导入导出策略、下一跳可达性和最优路径选择决定哪些前缀会进入转发表。分别核对邻居、已收到的前缀和转发。

BGP 按地址族建立路由交换，支持邻居组、策略和受支持的 VPN 地址族。

传输邻居和地址族各有作用。一个 IPv6 传输邻居可以同时承载普通 IPv6 和 VPNv6；撤销普通 IPv6 单播族时，仍供 VPNv6 使用的共同邻居定义与该族路由保留。保存并加载配置后，也不会因为传输地址为 IPv6 就重新创建已经撤销的普通单播族。相应地址族的策略、接收副本与其他属性分别配置，不互相替代。

### eBGP 策略与路由聚合

在 BGP 实例视图执行 `ebgp-requires-policy` 后，eBGP 路由的接收和发布需要相应方向的显式策略。先检查各邻居的导入和导出策略，避免启用时撤销现有路由。`undo ebgp-requires-policy` 恢复默认设置。

聚合路由使用 `as-set` 前，先在所属实例中配置 `allow-as-set`。该开关影响实例内的全部邻居和地址族。停用时先移除聚合中的 `as-set`，再执行 `undo allow-as-set`。公网实例在 BGP 视图配置，具名 VPN 在对应 VPN 地址族视图配置。

### 团体属性的通告

团体属性由路由策略赋值，邻居的通告开关决定向对端发送哪些类别。开关按地址族配置，可用于邻居或邻居组；成员可以覆盖所属组的设置。

| 命令 | 作用 |
| --- | --- |
| `peer ADDRESS advertise-community` | 发送标准 Community。 |
| `peer ADDRESS advertise-ext-community` | 在支持该命令的普通单播地址族发送扩展团体。 |
| `peer ADDRESS advertise-large-community` | 发送 Large Community。 |

普通单播默认不发送这三类可选属性。VPNv4、VPNv6 的标准团体和 Large Community 也需要显式开启；VPN 所需的 Route Target 自动携带。标准团体开关不会替代另外两类开关。`undo` 只撤销对应类别的通告，不删除本地路由上的属性，也不单独禁止发送路由前缀。

需要通过标准团体或 Large Community 在对端筛选路由时，在发送端的相应地址族启用通告。只在路由策略中配置 `apply community` 或 `apply large-community` 不足以保证对端能收到属性。

### 按大团体筛选路由

`large-community` 查找携带指定值的 BGP 路径。大团体由冒号连接三个无符号整数。加上 `whole-match` 后，路径的大团体属性必须与指定值完全一致。也可以使用 `large-community-filter NAME` 引用已配置的过滤器。基本过滤器支持 `whole-match`，高级过滤器按正则匹配。

```vortexros-cli
display bgp routing-table large-community 65023:1:10
display bgp ipv6 routing-table large-community-filter LC
```

以下为 IPv4 单播实测。两条路径都带有 `65023:1:10`，其中第二条还有额外的大团体，用 `whole-match` 查询时只显示第一条。

```text
<VortexROS> display bgp routing-table large-community 65023:1:10 whole-match
BGP Local router ID is 192.0.2.22
 Status codes: * - valid, > - best, d - damped, x - best external, a - add path,
               h - history, i - internal, s - suppressed, S - stale
 Origin codes: i - IGP, e - EGP, ? - incomplete

     Network            NextHop             MED     LocPrf Path/Ogn
 *>  198.51.100.1/32    198.18.235.2          0            65023 i

 Total Number of Routes: 1
```

### 从会话到转发的处理层次

| 层次 | 作用 | 核对重点 |
| --- | --- | --- |
| TCP 与 BGP 会话 | 对等地址、AS 和认证满足后建立协议连接 | 邻居地址可达、源地址正确；使用 LoopBack 建邻时两端具备回程。 |
| 地址族 | 决定会话交换 IPv4、IPv6 或 VPN 等哪类路由 | 在需要交换路由的地址族下启用对应邻居。 |
| 路由导入/导出 | 通过 network、import-route 和路由策略控制发布 | 要发布的基础路由存在，并且相应策略允许。 |
| 路径选择 | 在合法且下一跳可达的路径中选择最优路由 | 查询目标前缀的优选路径、下一跳和出接口。 |
| iBGP 与路由反射 | 处理 AS 内路径传播；RR 向其客户端反射路由 | 区分客户端、非客户端和直连会话，避免误以为所有 iBGP 路由都自动转发给其他邻居。 |
| VPN 地址族 | 用 RD 区分前缀，并用 RT 决定导入导出关系 | 结合 VPN 实例、标签或 VNI，以及实际数据面的可达性一起检查。 |
| 故障与撤销 | 会话或策略变化引起路径更新 | 同时观察邻居、路由撤销、替代路径及业务恢复。 |

对等体组用于复用会话和策略设置。成员可在相应地址族覆盖组属性。修改后逐个查询受影响成员的配置和会话状态。邻居 TCP 流量按 BGP 控制报文保护策略检查。

<span id="examples"></span>

(section-operator-05-dynamic-routing-bgp-3)=
## 配置与验证

(case-conditions-05-dynamic-routing-bgp)=
### 配置条件

确保邻居地址可达，规划两端 AS、Router ID 以及要交换的前缀。部署应用策略前检查现有会话。

全系统只允许一个主BGP AS。再次输入相同AS会进入现有视图；输入不同AS会报错且不会修改配置。AS 65535不可使用。

[查看配置案例](/examples/05-dynamic-routing-bgp.md)：拓扑、完整配置、Display 实测结果与撤销步骤。

(case-verification-05-dynamic-routing-bgp)=
### 通用验证

```vortexros-cli
display bgp peer
display ip routing-table protocol bgp
display ipv6 routing-table
```

确认需要的地址族邻居处于 Established，核对接收路由、下一跳及实际转发。

### 保留邻居接收路由

`received-routes` 查询邻居送来的原始路由，包括被导入策略拒绝的路由。需要先在对应地址族启用 `keep-all-routes` 并提交；该设置按邻居或对等体组生效，需要额外内存保存接收记录。普通 BGP 路由表查询与原始接收记录查询的范围不同。

以下片段假设 AS 64512 及邻居 10.0.0.2 已配置：

```cfg
bgp 64512
 ipv4-family unicast
  peer 10.0.0.2 keep-all-routes
 #
#
return
```

```vortexros-cli
commit
display bgp routing-table peer 10.0.0.2 received-routes
```

IPv6 在 `ipv6-family unicast` 下配置对应邻居。启用后用新收到的路由更新检查接收记录。撤销 IPv4 示例时，在原地址族执行 `undo peer 10.0.0.2 keep-all-routes` 并提交。

(section-operator-05-dynamic-routing-bgp-4)=
### 验证与撤销

```vortexros-cli
display bgp peer
display bgp routing-table
display bgp routing-table peer 10.0.0.2 received-routes
display bgp vpnv4 vpn-instance BLUE routing-table
display bgp tcp-protection verbose
```

默认 TCP 保护只允许已配置的邻居源地址接入。用 `display bgp tcp-protection verbose` 检查允许的地址。要查看邻居发来的原始路由，先在对应地址族为该邻居配置 `keep-all-routes`。

<span id="observed"></span>

(recorded-result-05-dynamic-routing-bgp)=
### 运行查询实测节选

IPv4 BGP 会话实测。先看 Established 和已收前缀数；前缀进入路由表后还需验证下一跳与业务报文。

```text
<VortexROS> display bgp peer
BGP local router ID : 2.2.2.2
 Local AS number : 65000
 Total number of peers : 2                 Peers in established state : 2

  Peer            V          AS  MsgRcvd  MsgSent  OutQ  Up/Down       State       PrefRcv
  10.201.12.1     4       65000        6       16     0  00:00:05      Established       1
  10.201.23.3     4       65000        7       12     0  00:00:03      Established       4
```


### 接收路由上限

在 BGP 地址族视图为邻居或组配置 `route-limit`。百分比用于提前告警，缺省为 75。使用 `idle-timeout` 指定超限断开后的重连时间，范围为 1～1200 分钟。上限按通过入向策略的路由计算。

```cfg
bgp 65071
 group LIMIT external
 peer LIMIT as-number 65072
 peer 198.18.226.2 group LIMIT
 ipv4-family unicast
  peer LIMIT route-limit 2 50 idle-timeout 1
#
```

对端发布三条路由触发超限。撤去第三条后，邻居定时重连，前两条恢复。以下是接收端的实际查询结果。

```text
<VortexROS> display bgp routing-table
BGP Local router ID is 226.0.0.1
 Status codes: * - valid, > - best, d - damped, x - best external, a - add path,
               h - history, i - internal, s - suppressed, S - stale
 Origin codes: i - IGP, e - EGP, ? - incomplete

     Network            NextHop             MED     LocPrf Path/Ogn
 *>  192.0.2.211/32     198.18.226.2          0            65072 i
 *>  192.0.2.212/32     198.18.226.2          0            65072 i

 Total Number of Routes: 2
```

使用 `undo peer PEER route-limit` 清除当前地址族的成员设置，恢复组继承。要去掉组上限，在同一地址族撤销组对应的命令。多个地址族共用一条 BGP 连接时，超限断开会影响同一条连接上的全部地址族。

### 按路径更新时间筛选路由

在普通 IPv4 和 IPv6 路由表，以及 VPNv4、VPNv6 的 `all` 和命名实例路由表中，可追加 `time-range MIN-AGE MAX-AGE`。年龄按 `d`、`h`、`m`、`s` 顺序书写，省略不用的单位。两端都计入筛选范围。路径收到更新后，按新的更新时间计算。

在有两个独立 VPN 邻居的拓扑中，先发布一组 VPN 前缀，隔 40 秒从另一个邻居发布另一组。在接收端查询最近 24 秒的 IPv4 VPN 路径，实测如下。

```text
<VortexROS> display bgp vpnv4 vpn-instance BLUE routing-table time-range 0s 24s
 *>  198.51.100.147/32  192.0.2.103           0            65203 i
 Total Number of Routes: 1
```

用 `time-range 25s 10m` 查询较早发布的路径。用 `display bgp vpnv6 vpn-instance BLUE routing-table time-range 0s 24s` 查看 IPv6。同步运行 `ping -vpn-instance BLUE -c 3 198.51.100.147` 核对转发。实测三个报文均有回复。

### 查看 UPDATE 更新组

`display bgp group` 查看配置的邻居组及其成员。`display bgp update-peer-group` 查看 IPv4 单播实际用于发送更新的组，IPv6 使用 `display bgp ipv6 update-peer-group`。配置组与运行更新组索引各自独立。邻居重连、策略变更或组合变化后，运行更新组索引可能变化。

在 IPv4 和 IPv6 各启用一条 eBGP 邻居的拓扑，IPv4 实测节选如下。

```text
<VortexROS> display bgp update-peer-group
VPN instance  Address family  Index  Peers
-------------------------------------------------------------------------------
default       IPv4 unicast    17     198.18.238.2
-------------------------------------------------------------------------------
Total update peer groups: 1
```

可以在同一命令追加 `index 17`，使用该设备刚读到的索引。实测选中索引保留该组，查询不存在的索引显示 0 组。

查看 VPN 运输邻居使用 `display bgp vpnv4 all update-peer-group` 或对应的 `vpnv6`。只查看 PE 与 CE 的会话时，改用 `vpn-instance NAME`。EVPN 使用 `display bgp evpn update-peer-group`。各查询均可按本次回显的组索引筛选。

```text
<VortexROS> display bgp vpnv6 vpn-instance BLUE update-peer-group
BGP Update Peer-group Information
VPN instance  Address family  Index  Peers
-------------------------------------------------------------------------------
BLUE          IPv6 unicast    17     2001:db8:189::2
-------------------------------------------------------------------------------
Total update peer groups: 1
```

### 查询精确前缀及路径属性

在前缀地址和掩码后追加 `verbose` 查看每条路径的属性。普通 IPv4 和 IPv6、全局 VPN 及指定实例都支持此查询。先确认范围，再对照下一跳、AS Path 和实际收到的团体。VPN 路径带标签时同时显示标签栈。

```text
<VortexROS> display bgp vpnv6 all routing-table 2001:db8:195:2::2 128 verbose
BGP Local router ID is 192.0.2.196

 BGP routing table entry   : 2001:db8:195:2::2/128
 Route Distinguisher       : 65242:2
 NextHop                   : ::ffff:192.0.2.197
 Peer                      : 192.0.2.197
 AS Path                   : 65242
 Origin                    : IGP
 MED                       : 42
 Community                 : 65242:195
 Extended Community        : RT:65242:195
 Large Community           : 65242:195:7
 Label Stack               : 144

 Total Number of Routes: 1
```

### 允许入方向路径包含本地 AS

两处网络使用相同 AS，经不同 AS 互通时，可在接收端地址族视图对指定 eBGP 邻居用 `peer PEER allow-as-loop COUNT`。只在确有该拓扑需求时启用，并设置所需的最小次数。

实测接收端 AS 为 65201，对端 AS 为 65202，出方向策略在路径中加入两次 65201。按以下方式配置接收端 IPv4 地址族。

先在 BGP 65201 创建对端 198.18.239.2 并配置对端 AS，再进入 IPv4 单播地址族应用以下增量。

```cfg
bgp 65201
 #
 ipv4-family unicast
  peer 198.18.239.2 allow-as-loop 2
 #
#
```

实际使用 `display bgp routing-table` 看到该路径。次数为 1 时同一前缀不出现在表中。探测 `203.0.113.111` 的三次请求均收到回复。

```text
 *>  203.0.113.111/32   198.18.239.2          0            65202 65201 65201 i
```

IPv6 邻居在 `ipv6-family unicast` 单独设置，对应查询为 `display bgp ipv6 routing-table`。通过 `undo peer PEER allow-as-loop` 恢复该地址族的默认环路检查。

### 按地址族引入 VPN 缺省路由

PE 间已有 VPNv4、VPNv6 和 MPLS 传输。发布端 BLUE 实例已有可用静态缺省。在 BGP 的 BLUE 地址族配置以下命令。

先创建 VPN 实例 BLUE 并启用所需地址族，再在 BGP 65202 下应用以下增量。

```cfg
bgp 65202
 #
 ipv4-family vpn-instance BLUE
  import-route static
  default-route imported
 #
 ipv6-family vpn-instance BLUE
  import-route static
  default-route imported
 #
#
```

接收端分别用 `display bgp vpnv4 vpn-instance BLUE routing-table` 和 `display bgp vpnv6 vpn-instance BLUE routing-table` 查缺省路由。IPv4 实测如下。

```text
 *>  0.0.0.0/0          192.0.2.102           0            65202 ?
```

从 BLUE 探测经对端 PE 可达的业务目标，实测双栈各 3/3。只在 IPv4 地址族执行 `undo default-route imported` 后，IPv4 缺省撤销，IPv6 保留并继续转发。

### 对应案例的当前版本回显

以下节选取自 [直连 eBGP 双向发布环回地址](bgp/cases/example-4.md) 的实际查询，地址、接口及运行状态均对应链接中的案例。

```text
<VortexROS> display bgp peer
 BGP local router ID : 198.51.100.1
 Local AS number : 64512
 Total number of peers : 1                 Peers in established state : 1

  Peer            V          AS  MsgRcvd  MsgSent  OutQ  Up/Down       State       PrefRcv
  192.0.2.2       4       64513        5        5     0  00:00:17      Established       1
```

<span id="precautions"></span>

(section-operator-05-dynamic-routing-bgp-5)=
### 聚合时选择性抑制明细

在单播地址族的 `aggregate` 命令中，`suppress-policy` 选择不向邻居通告的明细，`attribute-policy` 设置聚合路由的属性。被抑制的明细仍可在本机用于转发。需要抑制所有明细时使用 `detail-suppressed`，两种抑制方式只能选一种。

实测拓扑中，R1 GE0/0/1 与 R2 GE0/0/1 建立 EBGP。R1 通告 `192.0.2.0/24` 和两个本地的 /32 前缀。设置以下配置后，R2 只收到聚合与未命中抑制策略的明细。

```text
ip ip-prefix COMPONENT4 index 10 permit 192.0.2.1 32
#
route-policy COMPONENT4 permit node 10
 if-match ip-prefix COMPONENT4
#
route-policy AGG-PROP permit node 10
 apply cost 37
#
bgp 65201
 #
 ipv4-family unicast
  network 192.0.2.1 32
  network 192.0.2.2 32
  aggregate 192.0.2.0 24 suppress-policy COMPONENT4 attribute-policy AGG-PROP
#
```

以下为 R2 上 `display bgp routing-table` 的实测节选。

```text
     Network            NextHop             MED     LocPrf Path/Ogn
 *>  192.0.2.0/24       198.18.245.1         37            65201 i
 *>  192.0.2.2/32       198.18.245.1          0            65201 i

 Total Number of Routes: 2
```

重新配置不带策略的 `aggregate 192.0.2.0 24` 会保留聚合并恢复明细通告。使用 `undo aggregate 192.0.2.0 24` 删除聚合。

### 配置和查询四字节 AS

输入 BGP 进程或邻居 AS 时，可以使用十进制，也可以把高、低两个 16 位值用点连接。输入 `1.20` 与输入 `65556` 含义相同。设备保存配置、显示邻居和路由时使用十进制。

使用 AS_Path 正则查询或编写过滤器时，匹配路由回显中的十进制值。两端邻居建立后，以下查询实测匹配到对端发布的一条路由。

```text
<VortexROS> display bgp routing-table regular-expression _65556$
     Network            NextHop             MED     LocPrf Path/Ogn
 *>  203.0.113.84/32    198.18.244.2          0            65556 i
 Total Number of Routes: 1
```

### 通告多个 BGP 路径

BGP 可通过 Add-Path 向同一邻居通告同一前缀的多条路径。发送端和接收端须在对应地址族协商各自的收发方向。通告多条路径后，本机是否把多条路径同时安装到转发表仍由 BGP 选路和负载分担配置决定。

在对应的 BGP 地址族视图配置 `peer ADDRESS add-path send all`。也可以用 `peer ADDRESS add-path send COUNT`，其中 COUNT 是最佳路径之外要通告的额外路径数，范围 1 至 6。对于支持接收上限协商的对端，可在接收端设置 `peer ADDRESS add-path receive limit COUNT`，按前缀通告接收上限。上限范围为 1 至 65535，配置在单个邻居上。

```text
display bgp peer ADDRESS verbose
display bgp ipv6 peer ADDRESS verbose
display bgp routing-table
display bgp ipv6 routing-table
```

在邻居详细信息中检查 `Add-Path negotiated` 的发送和接收方向。协商得到正数上限时，发送端显示对端的接收上限，接收端显示本机的接收上限。用对应地址族的 BGP 路由表确认目标前缀的候选路径。变更已有发送策略或接收上限时，邻居会重新协商。用 `undo peer ADDRESS add-path send` 撤销发送策略，或用 `undo peer ADDRESS add-path receive limit` 恢复默认接收行为。

四设备验证中，两个不同 AS 把同一双栈前缀通告给中间设备，再由中间设备通告给接收端。发送开启后接收端获得两条不同 AS_PATH。仅对 IPv4 邻居配置接收上限 1 时，IPv4 路由表保留一条路径，IPv6 路由表仍显示两条。接收端的实测邻居输出节选如下。

```text
 Address family ipv4Unicast: Received routes 1, Advertised routes 1
  Add-Path negotiated: Receive
  Local receive path limit: 1
```

数值发送策略也遵循协商得到的上限。配置 `send 1` 后，未协商正数上限时可通告最佳路径和一条备用路径，对端的接收上限为 1 时只通告一条。出口策略拒绝的路径不会占用此上限。此组合已实际验证 IPv4、IPv6 各收一条，撤销接收上限后各恢复两条。

`peer ADDRESS add-path send best-per-as` 向对应邻居通告每个相邻 AS 中的最佳路径。实测同一个 AS 发布两条路径时，接收端使用 `all` 可见两条，改为 `best-per-as` 后只见一条。该策略启用时，BGP 进程按相邻 AS 先比较 MED。最后一个依赖此行为的策略被撤销后，恢复本机已有的 `deterministic-med` 配置。

### 按扩展团体检索 BGP 路径

`extcommunity rt` 直接按 Route Target 筛选路径。`extcommunity-filter` 可引用已有的基本扩展团体过滤器。查询依序使用过滤器规则，首条匹配规则的允许或拒绝决定该路径是否出现。基本规则如包含多个 Route Target，路径需要同时携带这些值。使用 `whole-match` 时，扩展团体属性须与查询值或规则中的完整集合一致。两种查询仅用于查看路由。

```text
display bgp vpnv4 all routing-table extcommunity rt 65000:1
display bgp vpnv6 vpn-instance BLUE routing-table extcommunity-filter RT-QUERY
display bgp vpnv6 vpn-instance BLUE routing-table extcommunity-filter RT-QUERY whole-match
```

在双 PE 实测中，BLUE 的三个 VPNv6 前缀携带 `65000:1` 和 `65000:222`。基本过滤器允许 `65000:1` 后，子集查找显示三条路径，加上 `whole-match` 后显示零条。

```text
<VortexROS> display bgp vpnv6 vpn-instance BLUE routing-table extcommunity-filter RT-QUERY
     Network                                      NextHop                                  MED     LocPrf Path/Ogn
     2001:db8:239::1/128                         ::ffff:198.18.238.2                           0            65002 i
     2001:db8:239::2/128                         ::ffff:198.18.238.2                           0            65002 i
     2001:db8:239::3/128                         ::ffff:198.18.238.2                           0            65002 i

 Total Number of Routes: 3
```

### 查看 VPN 路径标签

使用 VPNv4 或 VPNv6 的 `routing-table label` 查看 BGP 路径携带的标签栈。`all` 按 Route Distinguisher 列出所有 VPN 路径，`vpn-instance` 限定在指定实例。如果本地路由已为 VPN 通告分配标签，可用 `all` 在通告 PE 上查看。标签栈按报文标签顺序显示，用 `/` 分隔多标签。

```text
display bgp vpnv4 all routing-table label
display bgp vpnv6 vpn-instance BLUE routing-table label
```

同一拓扑中，接收 PE 的 VPNv4 查询显示发送 PE 的 RD、下一跳和三个前缀的标签。以下为实测节选。

```text
<VortexROS> display bgp vpnv4 all routing-table label
 Route Distinguisher  Network                                      NextHop                                  Label Stack
 65000:22             198.51.101.1/32                              198.18.238.2                             81
 65000:22             198.51.101.2/32                              198.18.238.2                             81
 65000:22             198.51.101.3/32                              198.18.238.2                             81

 Total Number of Routes: 3
```

### 查询同一前缀的不同起源 AS

使用 `routing-table different-origin-as` 检查同一地址和掩码是否有多个起源 AS。AS_PATH 以有序 AS_SEQUENCE 结尾时，设备取该段最右侧的 AS 号。一个前缀有至少两个不同的已知起源时，设备列出该前缀下能判定起源的路径。邻居不同但起源相同的路径不会触发筛选。末段为 AS_SET 或联盟段，以及本地产生且 AS_PATH 为空的路径不参与比较。

```text
display bgp routing-table different-origin-as
display bgp ipv6 routing-table different-origin-as
display bgp vpnv4 all routing-table different-origin-as
display bgp vpnv6 all routing-table different-origin-as
display bgp vpnv4 vpn-instance BLUE routing-table different-origin-as
display bgp vpnv6 vpn-instance BLUE routing-table different-origin-as
```

实测中，R1 从 R2、R3 分别收到目标前缀 `192.0.2.250/32`。以下为两条路径起源不同时的回显节选。

```text
<VortexROS> display bgp routing-table different-origin-as
     Network            NextHop             MED     LocPrf Path/Ogn
 *>  192.0.2.250/32     198.18.250.2          0            65202 65300 i
 *   192.0.2.250/32     198.18.251.2          0            65203 65400 i

 Total Number of Routes: 2
```

`65300` 和 `65400` 是这两条路径的起源 AS。撤销第二条通告后，实测 `Total Number of Routes` 回到 `0`，剩余路径继续转发。诊断时可同时查询未筛选的前缀详情，确认设备到底收到多少条路径。

在 VPN 的 `all` 查询中，同一前缀的比较范围限于同一个 RD。实测两条路径属于不同 RD 时，全局查询返回 0 条。两条路径仍导入同一 VPN 实例时，指定实例的查询按该实例路由表显示两条。

### 长时优雅重启

长时优雅重启 LLGR 允许协助端在普通优雅重启时间结束后，继续保留重启端的路由一段时间。被延长保留的路由带有 `LLGR_STALE` 团体。对端恢复会话时按照新的路由更新恢复，超时后清除仍未恢复的路由。

在 BGP 进程视图执行 `graceful-restart timer long-lived-stale SECONDS`。范围为 1 至 16777215 秒，默认值为 0。普通 GR 需要在对端会话上有效。实测的双端 VortexROS 中，收到的对端值和本地进程值取较小值。有任一值为 0 时没有延长保留。设置或撤销计时不主动重置现有会话。如果现有会话没有协商动态能力，应在维护时让邻居重新建立，再检查有效时间。

```text
display bgp peer 198.18.254.2 graceful-restart
display bgp ipv6 peer 2001:db8:254::2 graceful-restart
display bgp routing-table community 65535:6
display bgp ipv6 routing-table community 65535:6
```

双栈实测中，协助端设置 25 秒，重启端设置 15 秒，协助端在两个地址族都报告 15 秒。以下为 IPv6 实测回显。

```text
<VortexROS> display bgp ipv6 peer 2001:db8:254::2 graceful-restart
 BGP peer: 2001:db8:254::2
 State: Established
 Local GR role: Helper
 Peer GR role: Restart
 Configured restart time: 5 s
 Peer restart time: 5 s
 Configured LLGR stale time: 25 s
 Address family   Effective LLGR stale time
 IPv6 unicast     15 s
```

在保留期内，双栈查询 `community 65535:6` 各显示一条路由，对应地址各收到三次探测回复。保持会话断开直至计时到期后，两条路由均从 BGP 路由表删除。要取消长时保留，在 BGP 进程视图执行 `undo graceful-restart timer long-lived-stale`。实测重建邻居后，协助端两个地址族的有效值均回到 0，普通优雅重启仍有效。

当前版本的 VPNv4 和 VPNv6 邻居不协商 LLGR 保留时间。即使 BGP 邻居已建立，查询中这两个地址族的有效时间仍为 0。

当前版本的 MPLS VPNv4 和 VPNv6 不会延长路由保留。即使为 BGP 进程配置了非零值，邻居详情中这两个地址族的 `Effective LLGR stale time` 仍为 `0 s`。

### 抑制反复变动的 BGP 路径

抖动抑制默认关闭。IPv4 和 IPv6 公网单播地址族可独立使用 `dampening`。反复撤销的路径累计惩罚分数。惩罚到达抑制门槛的路径暂时不参与选路，并在惩罚降至重用门槛后恢复。CFG 保存参数，实际抖动计数属于运行状态。

在地址族视图使用 `dampening` 可接受设备默认参数。显式设置的最后一项 `max-suppress-time` 是分钟数。以下格式展示如何配置四个参数，案例中的低门槛用于隔离环境中验证抑制。

```text
bgp 65201
 ipv4-family unicast
  dampening half-life 1 reuse 750 suppress 1200 max-suppress-time 4
 #
#
return
```

```text
display bgp routing-table dampening parameter
display bgp routing-table dampened
display bgp routing-table flap-info
display bgp ipv6 routing-table flap-info
```

在双路径实测中，同一路由由其中一个邻居撤销并重新发布三次后，`dampened` 只列出该邻居的路径，`flap-info` 的 `Flaps` 显示 `3`。备用路径上的 IPv4 和 IPv6 探测各收到三次回复。在对应地址族执行 `undo dampening` 停用抑制，再查询该族的参数和抖动路径。另一个地址族维持原配置。

两设备实测的 `flap-info` 节选如下。`Reuse(s)` 是查询时剩余的重用时间，`Path/Ogn` 的最后一个字符表示路径的 Origin 属性。

```text
<VortexROS> display bgp routing-table flap-info
 State     Network                                      Peer                                     Flaps      Reuse(s)   Path/Ogn
 Dampened  192.0.2.254/32                               198.18.254.2                             3          102        65202 i

 Total Number of Routes: 1
```

```text
<VortexROS> display bgp ipv6 routing-table flap-info
 State     Network                                      Peer                                     Flaps      Reuse(s)   Path/Ogn
 Dampened  2001:db8:255::1/128                          2001:db8:254::2                          3          97         65202 e

 Total Number of Routes: 1
```

### 本机路由优先级

在 IPv4 或 IPv6 单播地址族视图中使用 `preference EXTERNAL INTERNAL LOCAL`，依次设置 EBGP、IBGP 和本地产生的 BGP 路由优先级。每个数值范围为 1 至 255，缺省均为 254。优先级越小，本机路由表越优先选用该来源。

```text
bgp 65201
 #
 ipv4-family unicast
  preference 41 42 43
 #
 ipv6-family unicast
  preference 51 52 53
#
```

用 `display ip routing-table` 的 `Pre` 列和 `display ipv6 routing-table <目的地址>` 的 `Preference` 字段验证。执行 `undo preference` 恢复当前地址族的默认值。BGP 路径之间的优选继续按各项路径属性比较。

以下为已学习的 IPv4 EBGP 和 IBGP 路由实测节选。两个前缀分别通过 GE0/0/1 和 GE0/0/2 学到。

本页实测节选保留旧版端口名。

```text
Destination/Mask   Proto   Pre  Cost    Flags  NextHop          Interface       VPN-Instance

  192.0.2.242/32   BGP     41   0         D    198.18.242.2     Ethernet0       default
  192.0.2.243/32   BGP     42   0         DR   198.18.243.2     Ethernet1       default
```

迁移 BGP 配置时，原生 FRR 可以在指定邻居的入策略中通过 `set distance` 设置接收路由的本机管理距离，作用于该邻居和地址族。当前产品的三值 `preference` 按路由来源分类设置管理距离。地址族级 `preference route-policy` 与 FRR 原生命令属于不同的配置入口。

## 静态 eBGP 路由服务器

路由服务器让交换网络上的路由器通过少量 BGP 会话互换路由。客户端之间直接转发，业务报文使用原始下一跳。服务器分别在 IPv4、IPv6 单播地址族下为静态 eBGP 邻居配置 `peer PEER route-server-client`。对端的 AS_PATH 保留原发布者的 AS。客户端应只对服务器会话配置 `peer PEER check-first-as disable`，允许接收由服务器转发的客户端 AS_PATH。

静态对等组也可在单播地址族继承路由服务器角色。修改角色时邻接可能短时重建。三机配置、撤销和实测回显见[双栈静态 eBGP 路由服务器案例](/operator/05-dynamic-routing/bgp/cases/static-route-server.md)。

## 动态邻居

公网 BGP 进程可用 `peer GROUP listen-net ADDRESS MASK-LENGTH` 接收指定来源网段的连接。监听端按前缀选择已配置的邻居组，发起端配置静态邻居。IPv4 支持点分掩码。不同组的监听前缀不能重叠。外部组使用固定的对端 AS。

`bgp dynamic-session-limit LIMIT` 设置 IPv4 和 IPv6 共享的会话上限，取值 1 至 65535，默认 100。用 `display bgp group` 查已建立的动态成员和监听前缀，用 `display bgp tcp-protection` 检查两个地址族的准入范围。撤销监听网段可能断开该网段的会话。参见[配置双栈动态 BGP 邻居](/operator/05-dynamic-routing/bgp/cases/dynamic-neighbors.md)。

### MED 与 AS_PATH 选路

在 BGP 进程视图使用 `compare-different-as-med`，允许比较来自不同相邻 AS 的路径的 MED。只在可比较 MED 的互联策略下使用该命令。用 `deterministic-med` 先在同一相邻 AS 的路径中选择候选。`bestroute as-path-ignore` 跳过最优路径比较中的 AS_PATH 长度，等价多路径另由 `load-balancing as-path-ignore` 控制。

`bestroute med-none-as-maximum` 将缺少 MED 的路径按最高 MED 比较，显式 MED 0 仍按 0 比较。执行 `undo bestroute med-none-as-maximum` 恢复缺少 MED 时按 0 比较。两条路径符合 MED 比较条件时，启用后可用 `display bgp routing-table` 查看选中的下一跳。

```vortexros-config
bgp 65201
 compare-different-as-med
#
```

对端以不同 AS 发布同一 IPv4 前缀时，实际查询可看到选中的下一跳和两条路径的 MED。下面节选中，`>` 标记 MED 为 20 的选中路径。

```text
<VortexROS> display bgp routing-table
     Network            NextHop             MED     LocPrf Path/Ogn
 *>  192.0.2.242/32     198.18.243.2         20            65203 i
 *   192.0.2.242/32     198.18.242.2         80            65202 i
```

使用各命令对应的 `undo` 撤销，提交后复查最佳路径及业务转发。

## 注意事项

会话已建立只表示 TCP/BGP 正常。还需检查指定地址族的前缀、策略效果和实际路径。共享密钥按设备保存。

(section-operator-05-dynamic-routing-bgp-6)=
### 验证与撤销

按{ref}`邻居和路由查询步骤 <section-operator-05-dynamic-routing-bgp-4>`检查会话和收发的前缀。按需选择以下一项，提交后再核对结果。

- 取消入方向策略绑定时，在原配置视图执行 `undo peer 10.0.0.2 route-policy RP-IN import`。
- 只删除描述时，在 BGP 视图执行 `undo peer 10.0.0.2 description`。
- 删除整个邻居时，在 BGP 视图执行 `undo peer 10.0.0.2`。该邻居的会话将中断。

在 BGP 视图执行 `undo default tcp-protected` 会关闭监听端口的邻居源地址限制。删除单个邻居无需关闭此保护。

<p data-legacy-id="id1" class="manual-previous-section" data-section-moved><a href="#overview">介绍</a></p>
<p data-legacy-id="id2" class="manual-previous-section" data-section-moved><a href="#case-conditions-05-dynamic-routing-bgp">配置准备</a></p>
<p data-legacy-id="id3" class="manual-previous-section" data-section-moved><a href="#examples">配置案例</a></p>
<p data-legacy-id="id5" class="manual-previous-section" data-section-moved><a href="#case-verification-05-dynamic-routing-bgp">验证配置</a></p>
<p data-legacy-id="id4" class="manual-previous-section" data-section-moved><a href="#precautions">验证与撤销</a></p>
<p data-legacy-id="ipv4" class="manual-previous-section" data-section-moved><a href="cases/example-1/">建立IPv4邻居</a></p>
<p data-legacy-id="tcp-md5" class="manual-previous-section" data-section-moved><a href="cases/example-2/">邻居组与TCP MD5认证</a></p>
<p data-legacy-id="vpnipv6" class="manual-previous-section" data-section-moved><a href="cases/example-3/">VPN与IPv6地址族</a></p>
<p data-legacy-id="ebgp" class="manual-previous-section" data-section-moved><a href="cases/example-4/">直连 eBGP 双向发布环回地址</a></p>


## 查询带指定 Route Target 的 BGP 路由

使用 `routing-table extcommunity rt VALUE` 查找带指定 RT 的路径。加 `whole-match` 可把匹配范围收紧为完整的扩展团体集合。要按有序规则筛选，使用 `routing-table extcommunity-filter NAME` 并引用已提交的基本扩展团体过滤器。以 IPv4 或 IPv6 查询入口选择地址族。

同一次普通 eBGP 实测学习了 192.0.2.253/32 和 192.0.2.254/32。两条都带 RT 65253:253，第二条还带 65253:999。过滤器 BD08 先拒绝 65253:999，再放行 65253:253。以下为实测回显节选。

```text
<VortexROS> display bgp routing-table extcommunity-filter BD08
     Network            NextHop             MED     LocPrf Path/Ogn
 *>  192.0.2.253/32     198.18.253.2          0            65254 i

 Total Number of Routes: 1
```

执行 `display bgp ipv6 routing-table extcommunity rt 65253:253 whole-match` 时，同场景只显示 2001:db8:254::1/128。此查询独立于进出方向策略，只影响回显。

## 邻居地址与 VPN 实例

对等体不能使用同一 VPN 实例内的本机接口地址。遇到冲突时请检查接口主地址、从地址及 LoopBack 地址。公网 `ipv4-family unicast` 只检查默认实例。其他 VPN 实例可以使用相同地址。

## 发布和汇总前缀

在公网或 VPN 实例的单播视图中，`network` 和 `aggregate` 使用当前地址族。IPv4 地址后可输入点分掩码或前缀长度，IPv6 地址后输入前缀长度。撤销时进入原地址族，使用 `undo network` 或 `undo aggregate` 指定同一前缀。
