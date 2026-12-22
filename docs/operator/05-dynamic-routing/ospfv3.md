---
nav_title: OSPFv3（IPv6）
nav_overview: 介绍
nav_feature: true
---


(section-operator-05-dynamic-routing-ospfv3-1)=
# OSPFv3（IPv6）

<span id="overview"></span>

OSPFv3 为 IPv6 域内业务学习路由，在指定链路的三层接口建立邻居。

<span id="principles"></span>

(section-operator-05-dynamic-routing-ospfv3-2)=
## 工作原理

OSPFv3 使用 IPv6 链路本地地址建立邻接，并发布 IPv6 前缀。对端链路本地地址只在所在接口有效，查询路由时同时核对下一跳和出接口。邻居达到 Full 后，再从业务端点检查连通性。

按三层接口建立 IPv6 邻接，可用独立 VPN 的进程和不同区域组织路由。

NSSA 中的外部路由通过 Type-7 通告，由区域边界路由器转换为 Type-5 后传到普通区域。需要向区域外传播的 Type-7 必须携带全局 IPv6 转发地址；仅有链路本地地址足以建立 OSPFv3 邻接，却不足以完成这种外部路由通告。转发地址位于直连网段时，它是外部路由的下一跳，远端目的前缀本身不属于该直连网段。

### 协议对象与检查顺序

| 对象 | 作用 | 配置与验证要点 |
| --- | --- | --- |
| Router ID | 标识路由器，仍为 32 位标识 | 在同一 OSPF 域内使用唯一的 Router ID。 |
| 链路本地邻居 | 在指定接口交换 OSPFv3 协议报文 | 对端 `fe80::` 地址必须与实际出接口一起解释。 |
| 区域与 LSDB | 在区域内同步链路状态与前缀信息 | 进程、区域与接口启用一致；Full 后再检查目的前缀。 |
| IPv6 下一跳 | 路由选中的邻居与作用接口 | 路由存在但下一跳缺失不能记为可转发，应继续核对接口与邻居。 |
| 外部导入 | 将指定来源按策略发布进协议 | 分别核对源路由、外部通告和远端转发表。 |
| NSSA 转换 | 将符合条件的区域内 Type-7 转换为区域外 Type-5 | 转发地址需要在目的设备上可达，不能把远端目的前缀误当作直连邻居。 |

切换区域类型、撤销导入或修改策略后，重新查询目标前缀。确认旧外部通告已撤销，并根据变更目的核对下一跳和业务连通性。

### 接口带宽与自动成本

OSPFv3 的参考带宽默认 100 Mbit/s，使用有效带宽计算整数 Cost。进程启用 `bandwidth-config enable` 后才使用接口配置的 `bandwidth`；否则使用实际链路速率。`ospfv3 cost` 手工值优先，撤销后恢复自动计算。逻辑 LoopBack 的自动成本为 0。

完整双栈配置、40/60 Mbit/s 的整数边界和实际查询见[双栈自动成本与逻辑带宽](ospf/cases/bandwidth-cost.md)。带宽配置不改变网卡速率或吞吐量，OSPF 与 OSPFv3 的开关和参考带宽独立管理。

<span id="examples"></span>

(section-operator-05-dynamic-routing-ospfv3-3)=
## 配置与验证

跨区域发布外部路由的完整双栈配置及实际回显见[三节点 NSSA](ospf/cases/example-3.md)。

NSSA 的 ABR 可以在区域视图执行 `nssa default-route-advertise`，向该区域通告 IPv6 Type-7 缺省。提交后，在区域内运行 `display ospfv3 1 lsdb nssa`。以下实测中 ABR 的 Router ID 为 244.6.0.1。

```text
Type       Link State ID   Adv Router      Age   Sequence
Type7      0.0.0.0         244.6.0.1       4     0x80000001
Total LSAs: 1
```

继续执行 `display ipv6 routing-table :: 0`，并从区域内探测经 ABR 可达的目的。实测目的 `2001:db8:119::2` 的三次探测均收到回复。重新配置该区域的 `nssa` 并省略缺省通告选项后，Type-7 清除。

可以为该 Type-7 设置 `cost` 和 `type`。使用 `type 1` 时，总开销包含到 ABR 的内部开销。使用 `type 2` 时，路由表的开销为通告的外部度量。

```cfg
ospfv3 1
 area 0.0.0.7
  nssa default-route-advertise cost 23 type 1
#
```

实测到 ABR 的内部开销为 1。在区域内查询 `display ipv6 routing-table :: 0` 时，结果的开销为 24。

```text
Cost         : 24                                      Protocol     : OSPF
```

改为 `cost 0 type 2` 后，实测开销为 0，转发正常。使用不带 `cost` 或 `type` 的缺省通告配置，恢复默认度量。

(case-conditions-05-dynamic-routing-ospfv3)=
### 配置条件

准备 IPv6 上联、非重复的 Router ID 和两端相同的区域。

[查看配置案例](/examples/05-dynamic-routing-ospfv3.md)：拓扑、完整配置、Display 实测结果与撤销步骤。

(case-verification-05-dynamic-routing-ospfv3)=
### 通用验证

```vortexros-cli
display ospfv3 peer
display ospfv3 routing
display ipv6 routing-table
```

`display ospfv3 peer` 先显示进程、Router ID 和 VPN，再列出 `Area Id`、`Pri`、`State Duration`、`Dead Time`、`Interface`、`Neighbor ID` 和 `State`。`State Duration` 是邻居保持当前状态的时间。确认邻接建立后，核对远端 IPv6 前缀并在所属 VPN 中测试连通性。

### 定向查询邻居与接口

`display ospfv3 1 peer GE0/0/1` 按接口筛选邻居。`display ospfv3 1 peer 248.0.0.2` 按邻居 Router ID 筛选。以下旧版简表记录了两台路由器建立点到点邻接后的状态。

```text
OSPFv3 Process (1)

Neighbor ID     Pri  State          Dead Time  Interface
248.0.0.2       1    Full/PointToPoint 00:00:36   Ethernet0
```

`display ospfv3 1 interface area 0 GE0/0/1` 同时匹配区域和接口，无交集时显示空表。仅指定 `area` 可列出区域内所有参与接口。

在 `peer` 查询最后加 `verbose` 查看邻居详情。可以先指定接口或 Router ID。以下是通过 GE0/0/1 建立邻接后的实测节选。

```vortexros-cli
display ospfv3 1 peer GE0/0/1 verbose
```

```text
OSPFv3 Process 1

 Area 0.0.0.0 interface Ethernet0's neighbors
 Router ID: 244.0.0.2  Address: fe80::5054:ff:fe56:100
 State: Full  Duration: 00:00:03
 DR: 0.0.0.0  BDR: 0.0.0.0
 Neighbor interface ID: 2
 Database Summary List: 0
 Link State Request List: 0
 Link State Retransmission List: 2
 Authentication: disabled

 Total Neighbors: 1
```

若邻居停在 Exchange 或 Loading，可查看数据库摘要、请求和重传列表，判断同步进行到了哪一步。认证字段表示最近一次通过校验的邻居 Hello 是否使用认证。对端撤销认证后，收到下一份有效 Hello 时更新。

OSPFv3 认证可在区域统一启用，也可在三层接口覆盖区域配置。两端 HMAC-SHA-256 的算法、Key ID 和密钥须一致。配置与实测见[OSPF 双栈邻接认证](ospf/cases/dual-stack-authentication.md)和[具名密钥链与轮换](ospf/cases/named-keychain.md)。

`display ospfv3 1 routing 2001:db8:249::2 128` 按 IPv6 目的前缀精确查询 OSPFv3 路由，前缀长度也须匹配。实测 /128 查到一条路由，改用 /127 得到 `Total Routes: 0`。

### LSDB 选择

`display ospfv3 1 lsdb` 查看数据库摘要。可以先限定 `area AREA`，再用 `originate-router ROUTER-ID` 或 `self-originate` 选择发布者，最后指定类型及可选的 Link State ID。Link State ID 使用 IPv4 格式的 32 位标识，与 IPv6 目的前缀不同。查询只读，不改变邻接、路由或保存配置。

| 类型 | 选择对象 |
| --- | --- |
| router、network | 路由器拓扑及广播网络信息 |
| inter-prefix、inter-router | 区域间前缀及 ASBR 可达信息 |
| external | AS 作用域的外部 LSA，不能与 area 组合 |
| nssa | NSSA 区域中的 Type-7 外部 LSA |
| link、intra-prefix | 接口链路信息与区域内 IPv6 前缀 |

查询不存在的区域、发布者或标识返回零条，不会改查全部对象。完整两端配置和实测节选见[按区域、发布者和类型查询 LSDB](ospfv3/cases/lsdb-selectors.md)。

<span id="observed"></span>

(recorded-result-05-dynamic-routing-ospfv3)=
#### 查看一条链路状态通告的详情

在现有区域、发布者和类型筛选之后追加 `verbose`。可按 Router-LSA 核对对端链路及度量，按 Intra-Prefix 查区域内前缀，按 External 查外部前缀、开销和存在的路由标签。以下是同一区域两台路由器形成邻接后，查询对端 Router-LSA 的实测节选。

```text
<VortexROS> display ospfv3 1 lsdb area 0 originate-router 244.0.211.2 router 0.0.0.0 verbose
OSPFv3 Process (1) Link State Database

Area: 0.0.0.0
 LSA type: Router
 Link State ID: 0.0.0.0
 Advertising Router: 244.0.211.2
 Age: 23
 Sequence: 0x80000002
 Checksum: 0xa7c7
 Length: 40
 Bits: ------E-
 Options: --|-|--|-|-|--|R|-|--|E|V6
 Link: Point-To-Point  Metric: 22
  Interface ID: 0.0.0.2  Neighbor Interface ID: 0.0.0.2
  Neighbor Router: 244.0.211.1

Total LSAs: 1
```

### 邻接建成、断开和恢复的实测结果

测试中在主路径上制造邻接故障，再恢复链路。看同一个 Router ID 与接口的状态转换，最后一条 `Full` 表示邻接重新同步完成。以下为实际协议事件节选。

```text
2026/11/26 06:15:32 OSPF6: [GHN28-AMRE7] AdjChg: Nbr 2.2.2.2(default) on 2.2.2.2%Ethernet0: Loading -> Full (LoadingDone)
2026/11/26 06:15:45 OSPF6: [GHN28-AMRE7] AdjChg: Nbr 2.2.2.2(default) on 2.2.2.2%Ethernet0: Loading -> Full (LoadingDone)
2026/11/26 06:15:57 OSPF6: [GHN28-AMRE7] AdjChg: Nbr 2.2.2.2(default) on 2.2.2.2%Ethernet0: Loading -> Full (LoadingDone)
2026/11/26 06:15:45 OSPF6: [GHN28-AMRE7] AdjChg: Nbr 2.2.2.2(default) on 2.2.2.2%Ethernet0: Full -> Down (InactivityTimer)
```

(section-operator-05-dynamic-routing-ospfv3-4)=
### 运行查询实测节选

以下是三节点组网的旧版邻居简表。核对对端 Router ID、接口和邻接状态。

```text
<VortexROS> display ospfv3 1 peer brief
OSPFv3 Process (1)

Neighbor ID     Pri  State          Dead Time  Interface
1.1.1.1         0    Full/PointToPoint 00:00:10   Ethernet0
3.3.3.3         0    Full/PointToPoint 00:00:11   Ethernet1
```

<span id="precautions"></span>

(section-operator-05-dynamic-routing-ospfv3-5)=
### 发布缺省路由

边界路由器可使用 `default-route-advertise` 向本进程发布缺省路由。有本地缺省路由时才发布。使用 `always` 时无需先有本地缺省路由，配置前先确认边界路由器能转发相应流量。`cost` 范围为 0 至 16777214。`type 1` 将自治系统内部路径开销纳入选路，`type 2` 先比较外部开销。调整发布属性时，重新指定要保留的选项。

下例在进程 1 发布一条 OSPFv3 缺省路由。

```text
ospfv3 1
 default-route-advertise always cost 10 type 2
#
```

同区域对端查询 OSPFv3 路由表。实测节选保留了表头和对应路由行。

```text
<VortexROS> display ospfv3 1 routing
Destination/Prefix                          Type         NextHop                                  Interface
::/0                                        E2           fe80::5054:ff:fe56:0                     Ethernet0
```

在源端进程视图使用 `undo default-route-advertise` 后提交，确认对端已无这台路由器发布的缺省路由。

需要按选中的缺省路由决定是否发布时，在 OSPFv3 进程视图使用 `default-route-advertise route-policy NAME`。OSPFv3 学来的缺省可以继续用于转发。本机要生成外部缺省，选中的路由须来自其他协议，并通过指定策略。策略可匹配 IPv6 目的前缀、路由标签和开销，也可设置通告的开销和标签。策略模式可指定 `cost`、`type`，与 `always` 互斥。完整配置和撤销实测见 [按路由策略发布 OSPFv3 缺省路由](/operator/05-dynamic-routing/ospfv3/cases/conditional-default.md)。

### 调整 LSA 接收间隔

在 OSPFv3 进程视图用 `lsa-arrival-interval` 设置同一 LSA 新实例的最小接收间隔。范围为 0 至 10000 毫秒，默认 1000 毫秒。显式 0 关闭间隔限制。此设置和 OSPFv2 的设置分别生效。

```vortexros-config
ospfv3 1
 lsa-arrival-interval 10000
#
```

提交后查询对应进程。以下是实测节选。

```text
<VortexROS> display ospfv3 1 brief
OSPFv3 Process (1) with Router ID 241.0.0.1
        OSPFv3 Protocol Information
 LSA arrival interval      : 10000 ms
```

使用 `undo lsa-arrival-interval` 恢复默认值。

### 设置固定 SPF 调度间隔

在 OSPFv3 进程视图设置 `spf-schedule-interval millisecond 1250`。范围为 1 至 10000 毫秒。该设置作用于本机 SPF 调度，和 OSPFv2 分别生效。执行 `undo spf-schedule-interval` 后恢复该进程的默认调度。

```cfg
ospfv3 1
 spf-schedule-interval millisecond 1250
#
```

在邻接建立后检查进程状态。以下是实测输出的两行节选。调整链路开销后，远端 IPv6 前缀重新计算并保持可达。

```text
<VortexROS> display ospfv3 1 brief
 LSA arrival interval      : 1000 ms
 SPF scheduling interval   : 1250 ms
```

### 汇总引入的外部路由

在 ASBR 的 OSPFv3 进程视图对引入的 IPv6 路由配置汇总。属于汇总范围的明细由一条外部汇总路由表示。可为汇总设置路由标签和发布开销，开销范围为 1 至 16777214。需要指定开销时直接配置 `cost`。

```vortexros-config
ospfv3 1
 import-route direct
 asbr-summary 2001:db8:248:: 64 tag 678 cost 111
#
```

提交后在对端用 `display ospfv3 1 routing` 和 `display ipv6 routing-table 2001:db8:248:: 64` 分别核对 OSPFv3 和本机路由表。以下是本机路由表的实测节选。

```text
Destination  : 2001:db8:248::                          PrefixLength : 64
NextHop      : fe80::5054:ff:fe56:0                    Preference   : 150
Cost         : 111                                     Protocol     : OSPF
RelayNextHop : fe80::5054:ff:fe56:0                    Flags        : D
Interface    : Ethernet0                               VPN-Instance : default
```

使用 `asbr-summary 2001:db8:248:: 64 not-advertise` 可以抑制该汇总和覆盖的外部明细。使用 `undo asbr-summary 2001:db8:248:: 64` 撤销汇总，原先引入的明细恢复通告。等待聚合完成后分别检查路由和实际连通性。

### 按目的前缀过滤本机安装的路由

OSPFv3 本机安装过滤使用 IPv6 前缀列表和允许或拒绝节点。以下配置保持 OSPFv3 的邻接和链路状态数据库正常同步，拒绝本机安装指定目的前缀。

```vortexros-config
ip ipv6-prefix OSPF-LOCAL-V6 index 5 deny 2001:db8:245::41 128
ip ipv6-prefix OSPF-LOCAL-V6 index 10 permit :: 0 less-equal 128
#
route-policy OSPF-ALLOW-V6 permit node 10
 if-match ipv6 address prefix-list OSPF-LOCAL-V6
#
ospfv3 1
 filter-policy route-policy OSPF-ALLOW-V6 import
#
```

对被拒绝的前缀执行 `display ipv6 routing-table 2001:db8:245::41 128`。以下是实测回显。

```text
Routing Table : default
         Destinations : 0         Routes : 0
```

同源 `2001:db8:245::42/128` 保持可达，探测收发 3/3。查询 `display ospfv3 1 routing` 可以继续查看协议计算结果。执行 `undo filter-policy import` 并提交，只撤掉 OSPFv3 的安装过滤。

VPN 实例使用同一过滤命令。在 `ospfv3 2 vpn-instance OSPF-FILTER` 中配置后，用 `display ipv6 routing-table vpn-instance OSPF-FILTER` 查看本机实际安装的路由。

### 调整本机路由优先级

在 OSPFv3 进程视图使用 `preference` 设置区域内和区域间路由的优先级，使用 `preference ase` 设置外部路由的优先级。默认值分别是 10 和 150。两项接受 1 至 255，数值越小越优先。

```text
ospfv3 1
 preference 52
 preference ase 158
#
```

提交后用 `display ipv6 routing-table <目的地址>` 核对 `Preference` 字段。执行 `undo preference` 或 `undo preference ase` 时，只恢复对应的一类路由。

以下为热改后对外部路由 `2001:db8:239::3/128` 的实测节选。

```text
Destination  : 2001:db8:239::3                         PrefixLength : 128
NextHop      : fe80::5054:ff:fe56:100                  Preference   : 158
Cost         : 20                                      Protocol     : OSPF
```

### 指定区域汇总开销

在 ABR 的源区域使用 `abr-summary` 汇总 IPv6 前缀。可选 `cost` 为 0 至 16777214。以下为源区域的实测配置。

```cfg
ospfv3 1
 area 0.0.0.7
  abr-summary 2001:db8:118:: 48 cost 57
 #
#
```

骨干设备到 ABR 的开销为 1。提交后，`display ipv6 routing-table 2001:db8:118:: 48` 的实测条目显示如下。

```text
Destination  : 2001:db8:118::                          PrefixLength : 48
NextHop      : fe80::5054:ff:fe56:0                    Preference   : 10
Cost         : 58                                      Protocol     : OSPF
```

对同一个汇总重新执行命令并省略 `cost`，即可恢复自动开销。撤销汇总后，通过实际明细路由和业务探测确认恢复。

## 注意事项

检查两端 IPv6 与区域，VPN 内接口和进程必须一致。同一 VPN 仅建立一个 OSPFv3 进程。

修改区域类型时，两端都要修改并提交，邻接可能重新同步。区域边界的 Full、外部前缀的路由和端点实际通信应分别检查。不要把临时重新绑定 `import-route` 或重启协议当作常规配置步骤。

<p data-legacy-id="id1" class="manual-previous-section" data-section-moved><a href="#overview">介绍</a></p>
<p data-legacy-id="id2" class="manual-previous-section" data-section-moved><a href="#case-conditions-05-dynamic-routing-ospfv3">配置准备</a></p>
<p data-legacy-id="id3" class="manual-previous-section" data-section-moved><a href="#examples">配置案例</a></p>
<p data-legacy-id="id5" class="manual-previous-section" data-section-moved><a href="#case-verification-05-dynamic-routing-ospfv3">验证配置</a></p>
<p data-legacy-id="id4" class="manual-previous-section" data-section-moved><a href="cases/example-2/">双节点 OSPFv3 发布 IPv6 环回</a></p>

### 进程和区域选项

进程可以配置 `maximum load-balancing`、`bandwidth-reference`、`import-route`。VPN 进程创建时指定 `vpn-instance`，接口必须属于同一 VPN。区域下 `stub` 与 `nssa` 互斥；`nssa no-summary` 限制区域间摘要。`abr-summary PREFIX LENGTH not-advertise` 控制指定范围的摘要发布。默认路由通告是否依赖本机已有默认路由由 `default-route-advertise` 的 `always` 选项决定。`silent-interface` 保留前缀发布但不在该接口建立邻接。完整跨区域双栈案例见上方 NSSA 链接。


## 按 IPv6 前缀过滤区域摘要

在 ABR 的区域视图使用 `filter ipv6-prefix NAME import` 控制进入区域的 Inter-Area-Prefix-LSA，或用 `filter ipv6-prefix NAME export` 控制从该区域向其他区域发布的摘要。仅引用 IPv6 前缀列表。执行 `undo filter import` 或 `undo filter export` 可分别撤销对应方向。详见 [OSPF 区域摘要过滤](ospf.md)。

三节点对照中，Area 0 向 Area 7 发送两个 IPv6 环回前缀。ABR 导出过滤其中一个后，在 Area 7 得到实测结果。

```text
<VortexROS> display ipv6 routing-table 2001:db8:291::211 128
Routing Table : default
         Destinations : 0         Routes : 0
```

同时用 `display ospfv3 1 lsdb area 7 inter-prefix verbose` 检查摘要，确认未被过滤的 2001:db8:291::212/128 仍可探测。撤销过滤后，再检查两个前缀的路由和连通性。

## 重启协助

启用协助后，设备收到符合条件的 Grace-LSA 时，可在邻居重启期间保留邻接并继续转发。若只允许计划重启，在 OSPFv3 进程视图执行 `graceful-restart helper-role planned-only` 并提交。省略 `planned-only` 则允许计划及非计划重启。执行 `undo graceful-restart helper-role` 可撤销。

在默认路由实例查询当前状态。下例在邻居发出计划重启通告后实测记录到 1 个活动协助邻居。

```text
<VortexROS> display ospfv3 1 graceful-restart helper
OSPFv3 Graceful Restart Information
Router ID: 244.0.214.1
Helper status: Enabled
Restart support: Planned Restart only
Strict LSA checking: Enabled
Maximum grace period: 1800 s
Active neighbors: 1
```

同时核对 `display ospfv3 1 peer` 仍为 Full，确认业务前缀有路由并可达。

## 非广播点到多点

链路无法传送组播时，在已启用 OSPFv3 的三层口上配置非广播点到多点。对端地址使用同链路的 IPv6 链路本地地址，可先执行 `display ipv6 interface GE0/0/1` 查询。两端使用一致的 Hello 与 Dead 定时。以下配置为 R1 的对应接口片段。对端配置同一模式和定时，静态邻居指向 R1 的 fe80::5054:ff:fe56:0。

```vortexros-config
interface GE0/0/1
 ipv6 enable
 ospfv3 1 area 0.0.0.0
 ospfv3 network-type p2mp non-broadcast
 ospfv3 timer hello 2
 ospfv3 timer dead 8
 ospfv3 peer fe80::5054:ff:fe56:100 poll-interval 2
#
return
```

以下为同一链路上点到多点邻接的旧版回显。

```text
<VortexROS> display ospfv3 1 peer
OSPFv3 Process (1)

Neighbor ID     Pri  State          Dead Time  Interface
244.0.215.2     1    Full/PtMultipoint 00:00:06   Ethernet0
```

用 `display ipv6 routing-table` 查看学到的路由。若对端发布了环回地址 `2001:db8::2/128`，可用 `ping ipv6 2001:db8::2` 测试连通性。用 `undo ospfv3 peer ADDRESS` 撤销单个静态邻居。已有邻接可以继续发送单播 Hello，链路重建后无静态邻居时无法从两端启动新邻接。恢复组播时使用 `ospfv3 network-type p2mp`。

### 本端计划重启

在本端 OSPFv3 进程视图配置 `graceful-restart [grace-period SECONDS]`。省略定时使用 120 秒。配置后提交，并在对端开启重启协助。该配置声明具备重启能力。实际维护按运维流程发送准备通告和重启协议。执行 `undo graceful-restart` 只撤销本端重启能力，邻居协助设置可以独立保留。

两节点使用 52 秒等待时间，在对端看到活动协助邻居后实际重新启动 OSPFv3 进程。对端路径持续可达，实测 24 个探测全部返回。维护时在对侧观察 `display ospfv3 1 graceful-restart helper`、`display ospfv3 1 peer` 和业务路由。

允许非计划协助时，实际进程异常退出并恢复期间也有 24 个连续探测全部返回。命名 VPN 的进程同样可以配置重启和协助。下方保留 VPN BLUE 的旧版邻居简表和业务探测结果。查询路由可用 `display ipv6 routing-table vpn-instance BLUE 2001:db8:217:2::2 128`，协助状态查询适用于默认实例。

```text
<VortexROS> display ospfv3 2 peer
OSPFv3 Process (2)

Neighbor ID     Pri  State          Dead Time  Interface
244.0.217.2     1    Full/PointToPoint 00:00:07   Ethernet1
```

```text
<VortexROS> ping ipv6 vpn-instance BLUE -c 3 2001:db8:217:2::2
3 packets transmitted, 3 received, 0% packet loss, time 2004ms
```

### 由 NSSA 内部 ASBR 发布缺省路由

在只加入 NSSA 的 ASBR 上，配置 `nssa default-route-advertise` 并提交。内部 ASBR 还需要通过 OSPFv3 以外的方式得到可用的 IPv6 缺省路由。以下是邻接路由器在内部 ASBR 已安装本地静态缺省后查到的 Type-7 节选。

```text
<VortexROS> display ospfv3 1 lsdb area 7 originate-router 244.6.0.3 nssa
OSPFv3 Process (1) Link State Database

Area: 0.0.0.7
Type       Link State ID   Adv Router      Age   Sequence
Type7      0.0.0.0         244.6.0.3       3     0x80000001
Total LSAs: 1
```

移除本机缺省路由，或保留其他 NSSA 选项并省略 `default-route-advertise` 后提交，均会撤销此发布。用相同查询按发布者核对。
