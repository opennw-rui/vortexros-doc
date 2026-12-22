---
nav_title: RIPng（IPv6）
nav_overview: 介绍
nav_feature: true
---


(section-operator-05-dynamic-routing-ripng-1)=
# RIPng（IPv6）

<span id="overview"></span>

RIPng 根据跳数交换 IPv6 路由。可在指定三层接口接收和发送路由更新。

<span id="principles"></span>

(section-operator-05-dynamic-routing-ripng-2)=
## 工作原理

RIPng 在 IPv6 接口上交换路由，路径度量仍为跳数。查看学习到的前缀时应同时核对其出接口和链路本地下一跳，再用 IPv6 流量验证双向可达。

RIPng 根据跳数发布 IPv6 路由，可在独立 VPN 内运行。

### 邻接链路、下一跳与收敛

| 对象 | 含义与检查方法 |
| --- | --- |
| 协议报文 | 使用 IPv6 和 UDP/521 在启用的链路交换路由，不能直接沿用 RIPv2 的地址族配置。 |
| 下一跳 | 常见为链路本地地址，必须连同出接口解释；相同链路本地地址出现在不同接口时不是同一条邻接路径。 |
| 度量 | 使用跳数，16 表示不可达；不适合依赖很长跳数路径的大型域。 |
| 更新与老化 | 周期更新维持路由，触发更新传播变化；超时后路由进入失效和清理过程。 |
| 环路约束 | 水平分割等机制限制反向通告，重分发仍需检查路由回灌。 |

先查 RIPng 协议表中收到的前缀，再查所选 IPv6 路由和出接口，最后从两端发流。VPN 内查询和探测使用同一 VPN。协议说明见 [RFC 2080](https://datatracker.ietf.org/doc/html/rfc2080)。

<span id="examples"></span>

(section-operator-05-dynamic-routing-ripng-3)=
## 配置与验证

(case-conditions-05-dynamic-routing-ripng)=
### 配置条件

准备已配置 IPv6 的链路。如果使用 BLUE，先创建并配置相应的 IPv6 VPN 实例。

[查看配置案例](/examples/05-dynamic-routing-ripng.md)：拓扑、完整配置、Display 实测结果与撤销步骤。

### 按策略引入其他路由

RIPng 视图支持 `import-route PROTOCOL route-policy NAME cost N`。策略使用 IPv6 前缀条件；IPv4 前缀或 BGP 专有 AS_Path、community、local-preference 不能用于该引入。先创建策略，再引用；`undo import-route PROTOCOL` 撤销对应来源及其引入选项。

RIPng 的下一跳通常为链路本地地址，必须连同出接口验证。[RIP/RIPng 策略引入案例](rip/cases/redistribution-policy.md)提供双栈完整配置、实际路由及业务结果，并说明策略修改后的老化时序。

### 用 IPv6 前缀列表过滤路由

在 RIPng 视图配置 `filter-policy ipv6-prefix NAME import` 过滤收到的路由，或用 `export` 过滤发给邻居的路由。命令末尾可以指定当前 VPN 的三层接口，只过滤该接口的相应方向。没有接口名时，策略应用于整个 RIPng 进程。同一方向设有两种范围的策略时，路由须同时匹配。先建立包含规则的 IPv6 前缀列表，再绑定。为其他前缀保留通告时，列表须包含允许这些前缀的规则。

使用 `display this` 查看绑定，使用 `display ripng 1 route 2001:db8:243:1::1/128` 在接收设备查看指定前缀及出接口。出方向过滤需到对端核对。入方向策略改变后，等待此前学习的路径老化，再查看路由和实际转发。使用 `undo filter-policy ipv6-prefix NAME import IF` 或相应的 `export` 命令撤销原接口绑定；撤销进程级策略时省略接口。

[双链路接口前缀过滤案例](ripng/cases/interface-prefix-filter.md)给出两端配置、出接口验证和撤销步骤。

### 从 OSPFv3 引入路由

拓扑为 OSPFv3 路由器的 GE0/0/1 接边界路由器的 GE0/0/1，边界的 GE0/0/2 接 RIPng 路由器的 GE0/0/1。边界先从 OSPFv3 学到源路由，RIPng 进程再将它发布给下游。

```cfg
ripng 1
 network 2001:db8:186:13::/64
 import-route ospfv3 cost 5
#
```

在下游查询 `display ipv6 routing-table 2001:db8:186::2 128`。接收路由器增加入方向开销 1，实测如下。

```text
Destination  : 2001:db8:186::2                         PrefixLength : 128
Cost         : 6                                       Protocol     : RIP
```

使用 `ping ipv6 -c 3 2001:db8:186::2` 验证。实测三个报文收到回复。执行 `undo import-route ospfv3` 后，复查下游路由已撤销。

(case-verification-05-dynamic-routing-ripng)=
### 查询邻居与指定目的路由

`display ripng 2 neighbor` 中的邻居使用链路本地 IPv6 地址。加 `verbose` 查看每个更新源的错误包数、错误路由数和优先级。用 `display ripng 2 route 2001:db8:243:1::1/128` 精确核对学习到的 IPv6 前缀，也可在地址后输入独立的前缀长度。要核对 RIPng 数据库，可使用 `display ripng 2 database 2001:db8:243:1::1/128`。

两台设备通过 GE0/0/1 直连并运行进程 1。接收设备从邻居的链路本地地址学习到对端 LoopBack 前缀，实际回显如下。

本页实测节选保留旧版端口名。

```text
<VortexROS> display ripng 1 neighbor verbose
RIPng Process 1, VPN-Instance Public
Neighbor                                BadPackets BadRoutes Distance Last Update
fe80::5054:ff:fe56:0                             0         0      100 00:00:01
Total Neighbors: 1

<VortexROS> display ripng 1 route 2001:db8:243:1::1/128
RIPng Process 1 Routing Table
Destination/Mask                            Cost  NextHop                                  Interface/Source       Tag  TimeLeft
2001:db8:243:1::1/128                       2     fe80::5054:ff:fe56:0                     Ethernet0              0    00:19
Total Routes: 1
```

### 通用验证

```vortexros-cli
display ripng 2 route
display ipv6 routing-table vpn-instance BLUE
```

确认学到的前缀出现在对应 VPN 和接口。撤销进程后，相关学到的路由应退出路由表。

<span id="observed"></span>

(recorded-result-05-dynamic-routing-ripng)=
### 运行查询实测节选

三节点拓扑实际 RIPng 路由回显，使用进程 11。核对前缀、跳数和所在接口。

```text
<VortexROS> display ripng 11 route
RIPng Process 11 Routing Table
Destination/Mask                            Cost  NextHop                                  Interface/Source       Tag  TimeLeft
2001:db8:ffff::1/128                        2     fe80::ff:fe01:1201                       Ethernet0              0    00:22
2001:db8:ffff::3/128                        2     fe80::ff:fe03:2303                       Ethernet1              0    00:19
Total Routes: 2
```

### 对应案例的当前版本回显

以下节选取自 [配置 VPN 实例的 RIPng](ripng/cases/example-1.md) 的实际查询，地址、接口及运行状态均对应链接中的案例。

```text
<VortexROS> display ripng 2 route
RIPng Process 2 Routing Table
Destination/Mask                            Cost  NextHop                                  Interface/Source       Tag  TimeLeft
2001:db8:2::1/128                           2     fe80::5054:ff:fe42:1100                  GE0/0/1                0    02:38
Total Routes: 1
```

<span id="precautions"></span>

(section-operator-05-dynamic-routing-ripng-4)=
### 发布缺省路由和汇总前缀

在 RIPng 进程视图配置 `default-route originate` 可以显式发布 `::/0`。要以本机静态缺省路由为条件，配置 `import-route static route-policy NAME`，并精确匹配 `::/0`。观察接收端在源缺省路由出现或撤销后对应变化。

使用 `aggregate-address 2001:db8:83::/48` 生成汇总。当前实际部署中在撤销汇总后，发送端恢复被覆盖的明细，接收端旧汇总会按 RIPng 的路由超时设置老化。分别检查汇总与实际目的前缀。以下是双设备实测中汇总存在时的路由表节选。

```text
         Destinations : 1         Routes : 1

Destination  : 2001:db8:83::                           PrefixLength : 48
NextHop      : fe80::5054:ff:fe56:100                  Preference   : 100
Cost         : 2                                       Protocol     : RIP
```

```vortexros-cli
display ipv6 routing-table :: 0
display ipv6 routing-table 2001:db8:83:: 48
display ipv6 routing-table 2001:db8:83:1::2 128
```

## 注意事项

核对启用的 IPv6 接口、链路本地下一跳及 VPN。变更通告后等待更新再查询。

<p data-legacy-id="id1" class="manual-previous-section" data-section-moved><a href="#overview">介绍</a></p>
<p data-legacy-id="id2" class="manual-previous-section" data-section-moved><a href="#case-conditions-05-dynamic-routing-ripng">配置准备</a></p>
<p data-legacy-id="id3" class="manual-previous-section" data-section-moved><a href="#examples">配置案例</a></p>
<p data-legacy-id="id5" class="manual-previous-section" data-section-moved><a href="#case-verification-05-dynamic-routing-ripng">验证配置</a></p>
<p data-legacy-id="id4" class="manual-previous-section" data-section-moved><a href="cases/example-2/">RIPng 两端交换 IPv6 环回</a></p>
