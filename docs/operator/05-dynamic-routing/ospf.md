---
nav_title: OSPF（IPv4）
nav_overview: 介绍
nav_feature: true
---


(section-operator-05-dynamic-routing-ospf-1)=
# OSPF（IPv4）

<span id="overview"></span>

OSPF 为 IPv4 域内路由交换链路状态，可用多区域组织网络。

<span id="principles"></span>

(section-operator-05-dynamic-routing-ospf-2)=
## 工作原理

OSPF 路由器通过 Hello 发现同链路邻居，再在区域内同步链路状态。邻接完成后使用 SPF 选路。多接入网络中部分邻居可停留在 2-Way，判断时结合网络类型与 DR 角色。

支持通过 area 的 network 或接口命令激活。

在区域视图下，`network 192.0.2.2 0.0.0.0` 只匹配该地址。点分反掩码必须对应连续前缀。输入 `0.0.0.0.` 后按空格和 `?`，系统标出错误参数。

不同区域类型和接口开销用于控制拓扑与路由发布。

### 邻接、区域与路由的关系

| 阶段或对象 | 协议作用 | 操作时应检查的内容 |
| --- | --- | --- |
| Hello 与邻居 | 在链路上发现对端、维持存活关系 | 区域、认证、Hello/Dead 参数和网络类型匹配；Router ID 不重复。 |
| DR/BDR | 在广播等多接入网络上减少同步关系 | 两台非 DR/BDR 之间停留 2-Way 可以是正常状态，不应要求所有邻居都 Full。 |
| 数据库同步 | 通过数据库描述与链路状态交换形成区域内 LSDB | 目标邻接达到 Full，再检查相关链路与前缀通告。 |
| SPF 与区域内路由 | 按链路开销计算到目的的路径 | 邻接正常但没有目的前缀时，核对接口激活、前缀与开销。 |
| ABR 与多区域 | 在骨干区域与其他区域之间传递区域间可达性 | 规划 Area 0 连通性；区域类型在同链路两端一致。 |
| ASBR 与外部路由 | 将其他来源路由按导入策略发布进 OSPF | 源路由存在、策略允许和导入命令是三个独立条件。 |
| NSSA | 在区域内使用 Type-7 表达外部路由，再按条件转换到其他区域 | 查看 NSSA 与外部 LSA，并在撤销导入、变更区域后复查旧前缀是否消失。 |

配置 `network` 或接口 `ospf enable` 用于选择参与协议的接口；不是把任意未配置的地址直接发布出去。先确认接口所在 VPN，再选择对应的进程和区域。路由策略热修改后，除了显示新参数，还要核对对端旧路由的撤销及实际转发。

### 接口带宽与 Cost

链路速率、逻辑带宽和 OSPF Cost 分别表示物理能力、管理员为协议配置的参考值和路径开销。配置 `bandwidth` 不改变接口协商速率，也不限制实际吞吐量。

| 配置或输入 | 单位及作用 | 优先级 |
| --- | --- | --- |
| 接口 `ospf cost VALUE` | 手工指定 1～65535 的接口开销 | 最高。配置后不再使用自动值。 |
| 接口 `bandwidth VALUE` | 逻辑带宽，单位 Mbit/s | 进程启用 `bandwidth-config enable` 后参与自动计算。 |
| 接口实际链路速率 | 由实际网卡提供 | 未启用配置带宽或接口未配置带宽时使用。 |
| 进程 `bandwidth-reference VALUE` | 自动计算参考带宽，单位 Mbit/s，默认 100 | 自动 Cost 取参考带宽除以有效接口带宽的整数部分。 |

普通接口自动 Cost 最小为 1，最大为 65535。参考带宽为 100 时，40 Mbit/s 的 Cost 为 2，60 Mbit/s 的 Cost 为 1。大于等于 100 Mbit/s 的接口默认都为 1；需要区分高速链路时，在整个 OSPF 域内统一提高参考带宽。

逻辑 LoopBack 的自动 Cost 为 0。`undo ospf cost` 恢复自动计算。`undo bandwidth` 删除逻辑带宽配置。`undo bandwidth-config enable` 恢复使用实际链路速率。`undo bandwidth-reference` 恢复默认参考带宽。修改后检查本端接口开销、远端 OSPF 路由和业务连通性。

### 查询顺序

| 顺序 | 查询或操作 | 通过条件 |
| --- | --- | --- |
| 1 | `display ospf 1 interface` | 目标接口进入正确进程、区域与网络类型。 |
| 2 | `display ospf 1 peer brief` | 应同步的邻接为 Full；其他状态结合 DR/BDR 判断。 |
| 3 | `display ospf 1 lsdb` | 目的前缀所需的链路状态或外部通告存在。 |
| 4 | `display ospf 1 routing`、IP 路由表 | 下一跳与出接口符合拓扑。 |
| 5 | 从业务端发送报文，随后撤销或切换再复查 | 路由和实际流量随配置改变，恢复后再次可用。 |

<span id="examples"></span>

(section-operator-05-dynamic-routing-ospf-3)=
## 配置与验证

(case-conditions-05-dynamic-routing-ospf)=
### 配置条件

为每台路由器选独立的 Router ID。检查链路地址、区域、网络类型和计时两端一致。

[查看配置案例](/examples/05-dynamic-routing-ospf.md)：拓扑、完整配置、Display 实测结果与撤销步骤。

(case-verification-05-dynamic-routing-ospf)=
### 通用验证

```vortexros-cli
display ospf peer brief
display ip routing-table protocol ospf
```

核对邻接状态、学习的前缀及下一跳，并从下游测试连通性。

### 按区域查询链路状态数据库

`display ospf 1 lsdb area 42` 只查看进程 1 在区域 `0.0.0.42` 的数据库。区域号可以写成十进制或点分形式。在区域号后可再指定 LSA 类型、Link State ID、发起 Router ID 和年龄条件。无匹配时会显示 `Total LSAs: 0`。

以下用两条点到点链路连接 R1 与 R2。两端的 `Ethernet0` 属于区域 `0.0.0.0`，`Ethernet1` 属于区域 `0.0.0.42`。两条链路邻接为 Full 后，在 R1 查询 R2 在区域 `0.0.0.42` 发布的 Router LSA。

```vortexros-cli
display ospf 1 lsdb area 0.0.0.42 router 244.0.0.2 originate-router 244.0.0.2
```

```text
OSPF Process 1 with Router ID 244.0.0.1
                 Link State Database

                         Area: 0.0.0.42

  Type      : Router
  Ls id     : 244.0.0.2
  Adv rtr   : 244.0.0.2
```

实测节选中的 `Area`、`Ls id` 和 `Adv rtr` 分别对应区域、LSA 标识和发布路由器。移除 `area 0.0.0.42` 可同时查看两个区域中的同组标识。

Type-5 AS External 和 Type-11 Opaque 由整个 OSPF 进程维护。使用 `display ospf 1 lsdb ase` 或 `display ospf 1 lsdb opaque-as` 查看这些通告，命令中省略 `area`。

(section-operator-05-dynamic-routing-ospf-4)=
### 验证与撤销

```vortexros-cli
display ospf 1 brief
display ospf 1 peer brief
display ospf 1 peer 10.0.0.2
display ospf 1 interface
display ospf 1 lsdb
display ospf 1 routing
```

`display ospf peer brief`按以下顺序显示，Interface位于Neighbor id左侧：

```text
Area Id    Pri  Up Time   Dead Time  Interface   Neighbor id  State
0.0.0.0      1  00:12:31  00:00:38   Vlanif12    10.0.0.2     Full
```

修改与删除示例：

```text
interface Vlanif 12
 undo ospf dr-priority
 undo ospf network-type
 undo ospf enable 1
undo ospf 1
commit
```

撤销接口激活只影响该接口；删除进程会撤销该进程的全部邻居和路由。

<span id="observed"></span>

实测节选中的物理接口按文档端口编号记为 EthernetX。其他表项保留原始验证值。

(recorded-result-05-dynamic-routing-ospf)=
### 运行查询实测节选

三节点 IPv4 OSPF 实测。P2 在区域 0 中与 1.1.1.1 和 3.3.3.3 都到达 Full。

```text
<VortexROS> display ospf 1 peer brief
OSPF Process 1 with Router ID 2.2.2.2
                  Peer Statistic Information
 ---------------------------------------------------------------------------------------------
 Area Id    Pri   Up Time        Dead Time       Interface         Neighbor id      State

 0.0.0.0    110   5.748s         9.239s          Ethernet0         1.1.1.1          Full
 0.0.0.0    110   2.830s         10.855s         Ethernet1         3.3.3.3          Full
 ---------------------------------------------------------------------------------------------
 Total Peer(s):     2
```

<span id="precautions"></span>

(section-operator-05-dynamic-routing-ospf-5)=
### 发布缺省路由

边界路由器可使用 `default-route-advertise` 向本进程发布缺省路由。有本地缺省路由时才发布。使用 `always` 时无需先有本地缺省路由，配置前先确认边界路由器能转发相应流量。`cost` 范围为 0 至 16777214。`type 1` 将自治系统内部路径开销纳入选路，`type 2` 先比较外部开销。调整发布属性时，重新指定要保留的选项。

下例在进程 1 发布一条 OSPFv2 缺省路由。

```text
ospf 1
 default-route-advertise always cost 5 type 1
#
```

同区域对端查询 OSPFv2 路由表。实测节选保留了表头和对应路由行。

```text
<VortexROS> display ospf 1 routing
 Destination/Mask    Cost  Type       NextHop         AdvRouter       Area
 0.0.0.0/0           6     N E1       198.18.225.1    225.0.0.1        (Ethernet0)
```

在源端进程视图使用 `undo default-route-advertise` 后提交，确认对端已无这台路由器发布的缺省路由。

需要从本机缺省的属性决定是否发布时，在 OSPF 进程视图配置 `default-route-advertise route-policy NAME`。策略只对符合条件的 `0.0.0.0/0` 求值。设备仍可用其他策略引入明细。支持匹配 IPv4 目的前缀、路由标签和开销，并可设置外部通告的开销和标签。策略模式可以指定 `cost`、`type`，与 `always` 互斥。见 [按路由策略发布 OSPF 缺省路由](/operator/05-dynamic-routing/ospf/cases/conditional-default.md)。

### NBMA 静态邻居

在 NBMA 网络上，使用对端接口的 IPv4 地址配置静态邻居。接口的 DR 优先级决定本端的选举资格。`peer` 的 `dr-priority` 记录该邻居的初始优先级，收到 Hello 后可在 `display ospf peer` 检查对端实际通告的优先级。

下例连接 R1 Ethernet0 与 R2 Ethernet0。两个接口处于同一 IPv4 子网、同一 OSPF 区域，Hello 与 Dead 间隔一致。

R1

```text
ospf 1
 peer 198.18.227.2 dr-priority 20
#
```

R2

```text
ospf 1
 peer 198.18.227.1 dr-priority 20
#
```

在 R2 查询邻接。实测回显节选如下。

```text
<VortexROS> display ospf 1 peer
OSPF Process 1 with Router ID 227.0.0.2
                 Neighbors
 Area 0 interface 198.18.227.2(Ethernet0)'s neighbors
 Router ID: 227.0.0.1          Address: 198.18.227.1
   State: Full  Priority: 50
```

`undo peer` 撤销该邻居的静态配置。已有邻接可能继续由 Hello 维持，可用 `display ospf 1 peer` 观察实际状态。完整拓扑和双栈验证见 [NBMA 静态邻居案例](ospf/cases/nbma-static-neighbors.md)。

### 调整 LSA 接收间隔

`lsa-arrival-interval` 设置接收同一 LSA 新实例的最小间隔，单位为毫秒，范围为 0 至 5000。默认是 1000。设为 0 时取消该间隔限制。间隔内重复更新同一 LSA 时，新的实例可能暂不采用。

```vortexros-config
ospf 1
 lsa-arrival-interval 50
#
```

提交后检查实际生效值。以下是实测节选。

```text
<VortexROS> display ospf 1 brief
OSPF Process 1 with Router ID 241.0.0.1
        OSPF Protocol Information
 LSA arrival interval      : 50 ms
```

在同一进程执行 `undo lsa-arrival-interval` 并提交即可恢复默认值。通过 `display ospf 1 peer` 复查邻接状态。

### 调整 LSA 发起间隔

在 OSPF 进程视图用 `lsa-originate-interval 0` 关闭同一 LSA 再次发起的最小间隔。该设置适用于需要快速重新发布 LSA 的场景。频繁拓扑变化时，默认间隔可以减少重复泛洪。`undo lsa-originate-interval` 恢复 5000 毫秒。

以下是 `display ospf 1 brief` 的实测节选。发起间隔与接收间隔可以独立调整。

```text
 LSA arrival interval      : 70 ms
 LSA originate interval   : 0 ms
```

### 汇总引入的外部路由

在 ASBR 的 OSPF 进程视图配置外部汇总。引入的外部路由匹配汇总前缀后，其他路由器可以学习到一条汇总路由。标签供接收方的路由策略匹配。

```vortexros-config
ospf 1
 import-route direct
 asbr-summary 192.0.2.0 255.255.255.0 tag 789
#
```

提交后，使用 `display ospf 1 asbr-summary` 查看所有汇总，也可附加地址和掩码精确查询。以下是匹配两条明细路由的实测回显。

```text
<VortexROS> display ospf 1 asbr-summary 192.0.2.0 255.255.255.0
OSPF ASBR Summary Addresses
VPN instance  Destination/Mask  Type  Cost  Tag  Routes
-------------------------------------------------------------------------------
Public        192.0.2.0/24      E2    20    789  2
-------------------------------------------------------------------------------
```

如需抑制这个范围的外部路由，使用 `asbr-summary 192.0.2.0 255.255.255.0 not-advertise` 替换原配置。若要恢复逐条通告，用 `undo asbr-summary 192.0.2.0 255.255.255.0` 撤销汇总。提交后在对端用 `display ospf 1 routing` 检查明细和汇总的变化，再检查实际可达性。外部汇总的通告变化在聚合计时完成后生效。

### 按目的前缀过滤本机安装的路由

接收设备可以让 OSPF 继续处理和同步 LSA，同时控制哪些 OSPF 路由进入本机路由表。使用本族前缀列表和允许或拒绝节点。策略的作用范围是所在进程的本机路由安装。

```vortexros-config
ip ip-prefix OSPF-LOCAL-V4 index 5 deny 203.0.113.41 32
ip ip-prefix OSPF-LOCAL-V4 index 10 permit 0.0.0.0 0 less-equal 32
#
route-policy OSPF-ALLOW-V4 permit node 10
 if-match ip-prefix OSPF-LOCAL-V4
#
ospf 1
 filter-policy route-policy OSPF-ALLOW-V4 import
#
```

提交后用 `display ip routing-table 203.0.113.41 32` 查看本机安装结果。实测 `Destinations : 0`、`Routes : 0`。同一邻居通告的 `203.0.113.42/32` 保留，探测收发 3/3。`display ospf 1 routing` 仍可查看 OSPF 已计算的两条路径。用 `undo filter-policy import` 撤销策略绑定并提交，受影响的路由重新参与安装。

VPN 实例使用同一过滤命令。在 `ospf 2 vpn-instance OSPF-FILTER` 中配置后，使用 `display ip routing-table vpn-instance OSPF-FILTER 203.0.113.41 32` 查询该实例的结果。

### 启用 Graceful Restart 协助角色

OSPF 邻居计划重启时，可以通过 Grace-LSA 请求本端暂时保持现有邻接和路由。默认关闭协助角色。协助要求双方已经达到 Full，并满足协议检查及本端策略。去掉 `planned-only` 可接受计划和非计划请求。

以下在默认 VPN 的 OSPF 进程 1 启用计划重启协助。在重启方和协助方之间，确认双方已启用 Opaque LSA 能力。

```vortexros-config
ospf 1
 opaque-capability enable
 graceful-restart helper-role planned-only
#
```

提交后用 `display ospf 1 graceful-restart` 核对角色和当前协助邻居数。邻居准备发送 Grace-LSA 后，再检查协助状态、`display ospf 1 peer brief` 和实际流量。使用 `undo graceful-restart helper-role` 停止协助，保留 Opaque LSA 配置。

下列是 R1 收到对端计划 Grace-LSA 后的实测回显。

```text
OSPF Graceful Restart Information
Router ID: 244.0.0.1
Helper status: Enabled
Restart support: Planned Restart only
Strict LSA checking: Enabled
Maximum grace period: 1800 s
Active neighbors: 1
```

`Helper status` 表示本端已启用协助能力。`Active neighbors` 只统计本端当前正在协助的邻居。测试中邻接保持 Full，远端环回地址探测 3/3。执行撤销后，`Helper status` 变为 `Disabled`，活动邻居数归零。

### 调整本机路由优先级

在 OSPF 进程视图使用 `preference` 设置区域内和区域间路由的优先级，使用 `preference ase` 设置外部路由的优先级。两项范围都是 1 至 255，数值越小越优先。默认内部路由为 10，外部路由为 150。

```text
ospf 1
 preference 51
 preference ase 157
#
```

提交后用 `display ip routing-table <目的地址>` 核对已学习路由的 `Pre` 列。分别执行 `undo preference` 和 `undo preference ase` 恢复各项默认值。

以下为热改后对外部路由 `192.0.2.238/32` 的实测节选。管理距离为 157，路由成本保持 20。

```text
Destination/Mask   Proto   Pre  Cost    Flags  NextHop          Interface       VPN-Instance

  192.0.2.238/32   OSPF    157  20        D    198.18.239.2     Ethernet0       default
```

### 指定区域汇总开销

在 ABR 的源区域下用 `abr-summary` 汇总区域内前缀。选填 `cost`，范围为 0 至 16777214。接收设备的路由总开销是到 ABR 的路径开销加上该汇总开销。以下为源区域配置。

```cfg
ospf 1
 area 0.0.0.7
  abr-summary 203.0.113.64 255.255.255.192 cost 47
 #
#
```

骨干路由器到 ABR 的接口开销为 1 时，`display ip routing-table 203.0.113.64 26` 的实测条目如下。

```text
 203.0.113.64/26   OSPF    10   48        D    198.18.230.1     Ethernet0       default
```

同一前缀重新运行 `abr-summary` 并省略 `cost`，即可恢复自动汇总开销。要撤销汇总并重新发布明细，使用 `undo abr-summary 203.0.113.64 255.255.255.192`，然后在对端核对具体目的地址的路由与转发。

### 指定 NSSA 的 Type-7 转换与转发地址

在连接 NSSA 和骨干的 ABR 上进入对应区域。使用 `translator-always` 可让本机始终参与符合转换条件的 Type-7 通告转换。存在另一个活跃转换者时，骨干区域可能同时收到两个 ABR 发布的 Type-5。

必要时使用 `suppress-forwarding-address` 将本机转换的 Type-5 转发地址置为 `0.0.0.0`，使外部到达路径指向发布该 Type-5 的 ABR。NSSA 内原始 Type-7 的转发地址保留。重新配置 `nssa` 时写全需要保留的选项。

```cfg
ospf 1
 area 0.0.0.7
  nssa no-summary translator-always suppress-forwarding-address
 #
#
```

先在 NSSA 侧查询源 Type-7，再在骨干侧按 ABR 的 Router ID 核对 Type-5。以下节选来自同一个外部前缀的实测，其他仍有效的 Type-5 由各自发布者标识。

| 查询设备 | 验证命令 |
| --- | --- |
| NSSA 的 ABR | `display ospf 1 lsdb nssa 203.0.113.73 originate-router 244.0.0.3` |
| 骨干路由器 | `display ospf 1 lsdb ase 203.0.113.73` |

```text
Type      : NSSA
Ls id     : 203.0.113.73
Adv rtr   : 244.0.0.3
Forwarding Address : 198.18.231.3
```

```text
Type      : External
Ls id     : 203.0.113.73
Adv rtr   : 244.0.0.1
Forwarding Address : 0.0.0.0
```

保留强制转换并去掉抑制时，重新执行 `nssa no-summary translator-always`。用相同查询确认该 ABR 发布的 Type-5 转发地址恢复，再从骨干路由器探测 `203.0.113.73`。

### 从 NSSA 的 ABR 通告 Type-7 缺省

ABR 的一侧接骨干区域 0，另一侧接 NSSA 区域 7。两侧邻接建立后，在 ABR 的区域 7 配置缺省通告。

```cfg
ospf 1
 area 0.0.0.7
  nssa default-route-advertise
#
```

在 NSSA 内查询 `display ospf 1 lsdb nssa 0.0.0.0`。实测下列 LSA 由 ABR 244.6.0.1 发布。

```text
  Type      : NSSA
  Ls id     : 0.0.0.0
  Adv rtr   : 244.6.0.1
```

保留 NSSA 的其他设置并省略 `default-route-advertise`，可撤销该 Type-7。保留区域间摘要的 IPv4 NSSA 关闭显式 Type-7 后会撤销该缺省。使用 no-summary 时，ABR 会发布区域内 Type-3 缺省。使用 `display ospf 1 lsdb summary 0.0.0.0` 区分这两种通告。

### 按网络类型选择默认定时

| 接口网络类型 | 默认 Hello | 默认 Dead |
| --- | ---: | ---: |
| 广播、点到点 | 10 秒 | 40 秒 |
| 点到多点、非广播点到多点、NBMA | 30 秒 | 120 秒 |

表中是未显式配置定时的值。调整网络类型或与另一台设备建立邻接时核对两端定时。以下为两端设成点到多点后 `display ospf 1 interface` 的实测节选。

```text
   Type: POINTOMULTIPOINT Priority: 1     MTU: 1500
   Timers: Hello 30s, Dead 120s, Retransmit 5s
```

用 `display ospf 1 peer brief` 确认邻居进入 Full。需要指定定时时在两端使用相同的 `ospf timer hello` 和 `ospf timer dead`。

### 在非广播点到多点网络上建立邻接

链路无法传送组播 Hello 时，在两端使用 `ospf network-type p2mp non-broadcast`。每端在 OSPF 进程内用 `peer` 指定对端 IPv4 地址。此模式保持点到多点的链路状态语义，无 DR 选举。用 `display ospf 1 peer brief` 确认邻接达到 Full，再查看目标路由及探测业务地址。撤销静态邻居前应确认备用路径可用。

### 调整 SPF 计算间隔

在 OSPF 进程视图用 `spf-schedule-interval millisecond 750` 控制本机调度，范围为 1 至 10000 毫秒。`undo spf-schedule-interval` 恢复默认。独立测试中 `display ospf 1 brief` 输出以下运行值，调整接口 Cost 后目标仍然可达。

```text
 SPF scheduling interval   : 750 ms
```

### 流量工程链路通告

默认 VPN 实例的 OSPFv2 可以用 Type 10 Opaque LSA 在各链路所属区域发布流量工程属性。区域内路由器根据收到的属性建立流量工程数据库。进程视图 `traffic-eng enable` 控制通告，接口视图 `mpls te` 启用该链路的参数。普通 IPv4 业务继续按 OSPF 的 SPF 结果转发。启用条件、完整组网和实测查询见[OSPFv2 流量工程链路通告](ospf/cases/traffic-engineering.md)。

### 验证邻居身份

区域可以统一配置简单或 MD5 认证。接入相同区域的接口默认继承区域认证，也可配置独立认证模式。使用 MD5 时，两端的 Key ID 和密钥都要一致。使用具名密钥链时可分别设置发送和接收时间窗。操作和实测回显见[OSPF 双栈邻接认证](ospf/cases/dual-stack-authentication.md)和[具名密钥链与轮换](ospf/cases/named-keychain.md)。

### 用虚连接接入骨干

当两个区域边界路由器之间只能经非骨干区域通信，可通过该普通区域建立虚连接。虚连接在逻辑上属于 Area 0。两端都在过渡区域视图配置对端 Router ID。过渡区域不能使用 Stub 或 NSSA。下面是 R1 的配置，R3 在同一个 Area 7 使用 `vlink-peer 192.0.2.191`。

```vortexros-config
ospf 1 router-id 192.0.2.191
 area 0.0.0.7
  vlink-peer 192.0.2.193
#
return
```

R1 与 R3 的物理邻接仍在 Area 7。用 `display ospf 1 peer brief` 检查运行中的虚连接，再用 `display ip routing-table` 验证远端区域的实际前缀。两端需要为虚连接设置独立 MD5 认证时，参见[OSPF 虚连接 MD5 认证](ospf/cases/virtual-link-authentication.md)。此次三节点实测的邻接行如下。

```text
 Area Id    Pri   Up Time        Dead Time       Interface         Neighbor id      State
 0.0.0.0    1     0.585s         35.537s         VLINK0            192.0.2.193      Full
```

在同一区域视图使用 `undo vlink-peer 192.0.2.193` 撤销本端配置。撤销前核对对端区域是否有其他骨干路径。

## 注意事项

同一进程不要混用两种接口激活方式。邻居未到 Full 时，先核对两端 Area、计时、网络类型和 MTU。

(section-operator-05-dynamic-routing-ospf-6)=
### 验证与撤销

```vortexros-cli
display ospf 1 brief
display ospf 1 peer brief
display ospf 1 peer 10.0.0.2
display ospf 1 interface
display ospf 1 lsdb
display ospf 1 routing
```

`display ospf peer brief`按以下顺序显示，Interface位于Neighbor id左侧：

```text
Area Id    Pri  Up Time   Dead Time  Interface   Neighbor id  State
0.0.0.0      1  00:12:31  00:00:38   Vlanif12    10.0.0.2     Full
```

修改与删除示例：

```text
interface Vlanif 12
 undo ospf dr-priority
 undo ospf network-type
 undo ospf enable 1
undo ospf 1
commit
```

撤销接口激活只影响该接口。删除进程会撤销该进程的全部邻居和路由。

在用户视图执行 `reset ospf 1 process` 可重置进程 1。该操作仅在整机已提交配置中只有一个 OSPFv2 进程时可用。设备同时配置公网和具名 VPN 的 OSPFv2 进程，或配置多个具名进程时，会拒绝重置。操作前查看 Running 中的进程数量，操作后用 `display ospf peer` 核对邻接恢复。

(ospfv2-adjacency-logs)=
## 邻接日志

在 OSPF 进程视图设置邻接日志模式。同一邻居状态稳定时，周期性 Hello 不产生邻接状态日志。

| 设置 | 记录范围 |
| --- | --- |
| 默认或 `log-adjacency-changes detail` | 记录各阶段的邻接状态变化。 |
| `log-adjacency-changes` 或 `undo log-adjacency-changes detail` | 记录邻居进入 Full 和状态回退。 |
| `undo log-adjacency-changes` | 关闭该进程的邻接状态日志。 |

使用 `display ospf peer` 查询当前状态，用 `display logbuffer service ospf` 查看状态变化的时间、接口、邻居 ID 和原因。配置中没有日志设置行时，使用默认详细模式。正常 DBD 交换和 LSA 调度记录可在原始 journal 中查看。邻接状态、回退原因和协议故障仍可从日志中心查看。

<p data-legacy-id="id1" class="manual-previous-section" data-section-moved><a href="#overview">介绍</a></p>
<p data-legacy-id="id2" class="manual-previous-section" data-section-moved><a href="#case-conditions-05-dynamic-routing-ospf">配置准备</a></p>
<p data-legacy-id="id3" class="manual-previous-section" data-section-moved><a href="#examples">配置案例</a></p>
<p data-legacy-id="id6" class="manual-previous-section" data-section-moved><a href="#case-verification-05-dynamic-routing-ospf">验证配置</a></p>
<p data-legacy-id="id5" class="manual-previous-section" data-section-moved><a href="#precautions">验证与撤销</a></p>
<p data-legacy-id="areanetwork" class="manual-previous-section" data-section-moved><a href="cases/example-1/">使用area下的network激活</a></p>
<p data-legacy-id="id4" class="manual-previous-section" data-section-moved><a href="cases/example-2/">使用接口命令激活</a></p>
<p data-legacy-id="stubnssa" class="manual-previous-section" data-section-moved><a href="cases/example-3/">Stub、NSSA与区域汇总</a></p>
<p data-legacy-id="area-0" class="manual-previous-section" data-section-moved><a href="cases/area-zero-adjacency/">两台设备建立 Area 0 邻接</a></p>
<p data-legacy-id="vpn-ospf" class="manual-previous-section" data-section-moved><a href="cases/vpn-adjacency/">在管理 VPN 内建立独立 OSPF 邻居</a></p>


(section-ospf-area-prefix-filter)=
## 按前缀过滤区域摘要

在 ABR 的区域视图配置。导入过滤控制送入所选区域的 Type-3 区域间摘要，导出过滤控制从所选区域生成并发往其他区域的摘要。选用同地址族的前缀列表。每个区域可分别维护两个方向，配置后提交。

| 协议 | 命令 | 撤销 |
| --- | --- | --- |
| OSPF | `filter ip-prefix NAME import` 或 `filter ip-prefix NAME export` | `undo filter import` 或 `undo filter export` |
| OSPFv3 | `filter ipv6-prefix NAME import` 或 `filter ipv6-prefix NAME export` | `undo filter import` 或 `undo filter export` |

例如，R1 的 Ethernet0 接入 Area 0，Ethernet1 接入 Area 7。Area 0 的设备发布两个环回 192.0.2.211/32 和 192.0.2.212/32。要让 Area 7 保留 192.0.2.212/32，可在 R1 配置：

```vortexros-config
ip ip-prefix OF11-IN4 index 5 deny 192.0.2.211 32
ip ip-prefix OF11-IN4 index 10 permit 0.0.0.0 0 less-equal 32
#
ospf 1
 area 0.0.0.7
  filter ip-prefix OF11-IN4 import
#
return
```

在 Area 7 的接收端核对两条路由。以下为保留路由的实测回显节选。

```text
<VortexROS> display ip routing-table 192.0.2.212 32
Routing Table : default
         Destinations : 1         Routes : 1

Destination/Mask   Proto   Pre  Cost    Flags  NextHop          Interface       VPN-Instance

  192.0.2.212/32   OSPF    10   2         D    198.18.93.1      Ethernet0       default
```

在接收端执行 `display ospf 1 lsdb summary 192.0.2.211`。撤销通告时可能短暂看到 `Ls age : 3600`，随后该摘要从数据库清除。确认目标路由随之移除、保留路由仍可达。若要删除前缀列表，先撤销区域引用。

## 本端优雅重启

在 OSPF 进程启用 `opaque-capability enable` 后，配置 `graceful-restart [grace-period SECONDS]` 并提交。未指定时使用 120 秒。对端需要启用重启协助。计划维护时，在对端使用 `display ospf 1 graceful-restart helper` 查看活动协助邻居，同时核对邻接和路由。两节点实测分别发出准备通告、重启本端 OSPF 进程，另一端对业务前缀的 24 个连续探测全部返回。

撤销本端重启能力使用 `undo graceful-restart`。重启协助由 `graceful-restart helper-role` 独立配置。

对端允许非计划协助时，实际进程异常退出并恢复期间，24 个连续探测全部返回。此项使用默认 VPN，双方均启用 Opaque LSA。
