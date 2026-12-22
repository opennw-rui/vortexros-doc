---
nav_title: RIP（IPv4）
nav_overview: 介绍
nav_feature: true
---


(section-operator-05-dynamic-routing-rip-1)=
# RIP（IPv4）

<span id="overview"></span>

RIP 根据跳数交换 IPv4 路由，适用于已有 RIP 设备的小型网络。

<span id="principles"></span>

(section-operator-05-dynamic-routing-rip-2)=
## 工作原理

RIP 用到目的地的跳数计算度量。相邻设备周期通告，路由也可能因超时失效。需要核对接收接口、选中的下一跳和跳数是否与拓扑一致。

RIPv2 用跳数发布 IPv4 路由。可调整更新计时、默认开销及等价路径数。

### 度量、环路与失效处理

| 机制 | 工作方式 | 配置与验证要点 |
| --- | --- | --- |
| 跳数 | 1–15 表示可达，16 表示不可达。 | 经过的路由器越多，度量通常越大；增加接口开销会影响候选路径。 |
| 周期更新 | 定期向邻居发送路由；未再次刷新会触发超时处理。 | 查看计时和路由年龄，不能把短暂保留的旧路由当成永久静态路由。 |
| 触发更新 | 路由变化时尽快通知邻居。 | 从链路变化开始观察撤销和下一跳变化，不以进程仍运行判断业务正常。 |
| 水平分割 | 避免把从某方向学来的可达路由原样通告回去。 | 在汇聚、共享介质或特殊组网中，检查它是否影响所需的通告。 |
| 毒性逆转 | 对反向通告使用不可达度量，帮助消除两节点环路。 | 它不是所有多节点环路的完整解决办法，仍要合理设计重分发和拓扑。 |

RIPv2 携带前缀掩码，支持无类别路由。RIP 的协议度量与路由表中的 preference 是两个不同概念；前者用于协议内选路，后者参与不同路由来源的选择。协议机制参见 [RFC 2453](https://www.rfc-editor.org/rfc/rfc2453.html)，实际可配置项以本设备 CLI 为准。

<span id="examples"></span>

### 接口水平分割与毒性逆转

水平分割默认开启，对从本接口学到的路由不向同一接口发更新。毒性逆转开启后，会把这些路由以不可达跳数 16 向同一接口通告。两个开关可独立设置，毒性逆转优先。RIP 和 RIPng 分别配置。

| 目标 | IPv4 接口命令 | IPv6 接口命令 |
| --- | --- | --- |
| 启用水平分割 | `rip split-horizon` | `ripng split-horizon` |
| 关闭水平分割 | `undo rip split-horizon` | `undo ripng split-horizon` |
| 启用毒性逆转 | `rip poison-reverse` | `ripng poison-reverse` |
| 撤销毒性逆转 | `undo rip poison-reverse` | `undo ripng poison-reverse` |

在接口视图用 `display this` 核对配置，用 `display rip 1 route` 或 `display ripng 1 route` 核对学到的路由。需要确认反向行为时，观察该接口的更新。两节点实测中，默认更新省略反向前缀；关闭水平分割时 IPv4 反向跳数为 2；启用毒性逆转时对应族反向跳数为 16。撤销毒性逆转会恢复此前的水平分割设置。


(section-operator-05-dynamic-routing-rip-3)=
## 配置与验证

(case-conditions-05-dynamic-routing-rip)=
### 配置条件

在同一 IPv4 链路上配置兼容的 RIP 版本并准备要通告的网段。

[查看配置案例](/examples/05-dynamic-routing-rip.md)：拓扑、完整配置、Display 实测结果与撤销步骤。

### 按策略引入其他路由

在 RIP 视图用 `import-route PROTOCOL route-policy NAME cost N` 控制引入范围和度量。先建立路由策略，再引用；不带可选参数重新输入该协议的引入命令，会恢复相应的缺省引入选项。`undo import-route PROTOCOL` 撤销该来源，不删除源路由本身。

前缀、tag、cost 等条件按 RIP 实际支持的属性处理；AS_Path、community、local-preference 等 BGP 专有属性不适用。策略排除路由后，要观察对端的后续更新和老化，而不是只检查本机源路由是否还存在。

[双栈策略引入案例](rip/cases/redistribution-policy.md)给出两端完整配置、度量修改、前缀替换、撤销和实际 Ping/display 结果。

(case-verification-05-dynamic-routing-rip)=
### 通用验证

```vortexros-cli
display rip 1 route
display ip routing-table
```

确认邻居通告的网段与跳数，使用业务终端确认远端网络可达。

<span id="observed"></span>

(recorded-result-05-dynamic-routing-rip)=
### 查询邻居与指定目的路由

`display rip 1 neighbor` 显示向本机发送 RIP 更新的来源。用 `display rip 1 neighbor verbose` 加看该来源的错误包数、错误路由数和优先级。需要核对某个目的时，可用 `display rip 1 route 192.0.2.244/32` 查询学习到的精确前缀。IPv4 也接受地址与单独的位数或点分掩码。用 `display rip 1 database 192.0.2.244/32` 可在协议数据库中查找同一前缀。

两台设备通过 GE0/0/1 直连。接收设备从 `198.18.243.1` 学到对端引入的 LoopBack 路由，使用以下实际回显核对来源和前缀。

```text
<VortexROS> display rip 1 neighbor verbose
RIP Process 1, VPN-Instance Public
Neighbor                                BadPackets BadRoutes Distance Last Update
198.18.243.1                                     0         0      100 00:00:03
Total Neighbors: 1

<VortexROS> display rip 1 route 192.0.2.244/32
RIP Process 1 Routing Table
Destination/Mask                            Cost  NextHop                                  Interface/Source       Tag  TimeLeft
192.0.2.244/32                              2     198.18.243.1                             198.18.243.1           0    00:19
Total Routes: 1
```

### 按接口查询运行状态

`display rip 1 interface GE0/0/1` 和 `display ripng 1 interface GE0/0/1` 分别查询活动的 RIPv4 与 RIPng 接口。省略接口名查看该进程的全部活动接口。

本页实测节选保留旧版端口名。

```text
RIP Process 1, VPN-Instance Public
Interface                Send  Receive Authentication
Ethernet0                2     2       -
```

### 运行查询实测节选

三节点拓扑实际 RIP 路由回显节选。测试采用 RIP 进程 10，实际地址与案例可不同。

```text
<VortexROS> display rip 10 route
RIP Process 10 Routing Table
Destination/Mask                            Cost  NextHop                                  Interface/Source       Tag  TimeLeft
10.255.1.1/32                               2     10.201.12.1                              10.201.12.1            0    00:24
10.255.3.3/32                               2     10.201.23.3                              10.201.23.3            0    00:29
172.30.41.1/32                              2     10.201.12.1                              10.201.12.1            0    00:24
192.0.2.0/30                                2     10.201.12.1                              10.201.12.1            0    00:24
192.0.2.4/30                                2     10.201.12.1                              10.201.12.1            0    00:24
Total Routes: 5
```


### 按前缀过滤路由更新

RIP 和 RIPng 可分别过滤收到或发送的路由。先创建对应地址族的前缀列表。使用 `import` 限制邻居更新进入本地路由表，使用 `export` 限制本机对外发送的更新。未命中允许条目的路由会被过滤。在同一进程和方向重新指定列表时，替换原有列表。

两台路由器通过 `R1 GE0/0/1 ── GE0/0/1 R2` 直连。R1 已经向 R2 发布测试用 IPv4 和 IPv6 环回前缀。以下配置使 R1 只发送指定 IPv4 前缀，R2 只接收指定 IPv6 前缀。

R1

```cfg
ip ip-prefix SEND4A index 10 permit 192.0.2.201 32
#
rip 1
 filter-policy ip-prefix SEND4A export
#
```

R2

```cfg
ip ipv6-prefix RECEIVE6A index 10 permit 2001:db8:202::1 128
#
ripng 1
 filter-policy ipv6-prefix RECEIVE6A import
#
```

在 R2 查询，IPv4 仅学习 `192.0.2.201/32`，IPv6 仅学习 `2001:db8:202::1/128`。

```text
<VortexROS> display rip 1 route
RIP Process 1 Routing Table
Destination/Mask                            Cost  NextHop                                  Interface/Source       Tag  TimeLeft
192.0.2.201/32                              2     198.18.248.1                             198.18.248.1           0    00:27
Total Routes: 1
<VortexROS> display ripng 1 route
RIPng Process 1 Routing Table
Destination/Mask                            Cost  NextHop                                  Interface/Source       Tag  TimeLeft
2001:db8:202::1/128                         2     fe80::5054:ff:fe56:0                     Ethernet0              0    00:27
Total Routes: 1
```

在对应进程执行 `undo filter-policy ip-prefix SEND4A export` 或 `undo filter-policy ipv6-prefix RECEIVE6A import` 恢复原有收发。更换列表后，已学习且不再允许的路由可能保留到超时和清理计时器结束。用查询及业务探测核对收敛。

RIPv4 可在 `import` 或 `export` 后指定三层接口名。以下配置在 R1 的 GE0/0/1 上拒绝向 R2 通告指定前缀，GE0/0/2 继续向 R3 通告。

```text
R2 GE0/0/1 ── GE0/0/1 R1 GE0/0/2 ── GE0/0/1 R3
```

```text
ip ip-prefix FILTER-OUT index 10 deny 192.0.2.244 32
ip ip-prefix FILTER-OUT index 20 permit 0.0.0.0 0 less-equal 32
#
rip 1
 filter-policy ip-prefix FILTER-OUT export GE0/0/1
#
```

用 `display current-configuration` 检查接口和方向，在两侧用 `display ip routing-table 192.0.2.244` 检查路由。实测 R2 老化后显示 `Destinations : 0`，R3 仍有以下路由。

```text
Destination/Mask   Proto   Pre  Cost    Flags  NextHop          Interface       VPN-Instance

  192.0.2.244/32   RIP     100  2         D    198.18.243.1     Ethernet0       default
```

执行 `undo filter-policy ip-prefix FILTER-OUT export GE0/0/1` 撤销此接口的过滤。

### 对应案例的当前版本回显

以下节选取自 [RIPv2 两端交换 IPv4 前缀](rip/cases/example-2.md) 的实际查询，地址、接口及运行状态均对应链接中的案例。

```text
<VortexROS> display rip 1 database
RIP Process 1 Active Database
Destination/Mask                            Cost  NextHop                                  Interface/Source       Tag  TimeLeft
10.12.0.0/24                                1     0.0.0.0                                  self                   0    -
10.255.0.1/32                               2     10.12.0.1                                10.12.0.1              0    02:44
10.255.0.2/32                               1     0.0.0.0                                  self                   0    -
Total Entries: 3
```

<span id="precautions"></span>

(section-operator-05-dynamic-routing-rip-4)=
### 独立控制接口收发

三层接口默认可以接收和发送 RIP 更新。使用 `undo rip input` 停止接收，使用 `undo rip output` 停止发送。关闭接收后，已学习的路由按 RIP 定时器老化。以下配置保留接收，仅停止发送。

```vortexros-config
interface GE0/0/1
 undo rip output
#
```

在对端查询本端原先通告的远端前缀。实测中，该前缀在老化后消失。恢复 `rip output` 并提交后，对端重新学习到此路由。以下是恢复后的实测节选。

```text
<VortexROS> display ip routing-table 192.0.2.245
         Destinations : 1         Routes : 1
Destination/Mask   Proto   Pre  Cost    Flags  NextHop          Interface       VPN-Instance
  192.0.2.245/32   RIP     100  2         D    198.18.244.1     Ethernet0       default
```

### 调整学习路由的优先级与路径数

在 RIP 进程视图配置 `preference 81` 时，学习的 RIPv4 路由在系统路由表中的优先级为 81。执行 `undo preference` 恢复 100。用 `maximum load-balancing` 控制本进程可以安装的等价路径数，各地址族独立。

双链路实测使用 `display ip routing-table 203.0.113.75 32` 查看同一目的地。路径上限为 2 时有以下两条下一跳。

```text
 203.0.113.75/32   RIP     81   2         D    198.18.252.2     Ethernet0       default
 203.0.113.75/32   RIP     81   2         D    198.18.253.2     Ethernet1       default
```

### 发布缺省路由

在 RIP 进程视图使用 `default-route originate` 显式发布缺省。要按本机静态缺省路由的存在情况发布，使用 `import-route static route-policy NAME`，并用前缀列表精确允许 `0.0.0.0/0`。在接收端用 `display ip routing-table 0.0.0.0 0` 核对安装和撤销，再探测经过对应路由的目的。

### 验证更新报文的来源

在 RIPv2 三层接口可配置简单认证或 Keyed-MD5。两端须使用相同的密钥和 Key ID。密钥错配后，旧路由要等到超时才会撤销。需要集中管理多个接口的 MD5 密钥时，可使用具名密钥链。配置和实测回显见[RIPv2 接口认证](rip/cases/interface-authentication.md)和[RIPv2 具名密钥链](rip/cases/named-keychain.md)。

## 注意事项

network 使用主类网络地址，匹配的接口会参与路由交换。核对真实通告范围，并控制无须建立邻居的接口。

<p data-legacy-id="id1" class="manual-previous-section" data-section-moved><a href="#overview">介绍</a></p>
<p data-legacy-id="id2" class="manual-previous-section" data-section-moved><a href="#case-conditions-05-dynamic-routing-rip">配置准备</a></p>
<p data-legacy-id="id3" class="manual-previous-section" data-section-moved><a href="#examples">配置案例</a></p>
<p data-legacy-id="id4" class="manual-previous-section" data-section-moved><a href="#case-verification-05-dynamic-routing-rip">验证配置</a></p>
<p data-legacy-id="ripv2-ipv4" class="manual-previous-section" data-section-moved><a href="cases/example-2/">RIPv2 两端交换 IPv4 前缀</a></p>
