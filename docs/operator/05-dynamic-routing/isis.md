---
nav_title: IS-IS
nav_overview: 介绍
nav_feature: true
---


(section-operator-05-dynamic-routing-isis-1)=
# IS-IS

<span id="overview"></span>

IS-IS 通过交换链路状态建立 IPv4 或 IPv6 域内路由，可按 Level-1、Level-2 划分邻接范围。

<span id="principles"></span>

(section-operator-05-dynamic-routing-isis-2)=
## 工作原理

IS-IS 在链路上建立邻接并同步链路状态数据库。Level-1 负责区域内路径，Level-2 连接区域间路径。排查时按相同级别核对邻居和前缀，避免把邻接存在当成业务路由已经可用。

IS-IS 支持 Level-1、Level-2 以及 IPv4、IPv6 路由交换。端口可指定邻接级别和开销。

### 邻接与双栈路由

| 对象 | 协议作用 | 配置要点 |
| --- | --- | --- |
| NET 与 System ID | 标识区域和路由器 | 每台设备使用唯一 System ID，Level-1 邻接检查区域部分。 |
| Level-1 | 维护区域内链路状态与路径 | 两端存在共同级别；区域规划与业务范围一致。 |
| Level-2 | 维护区域间路径 | 连接区域时检查连续的 Level-2 拓扑。 |
| IPv4/IPv6 | 根据启用的地址族发布前缀 | 分别查询 IPv4 和 IPv6 业务前缀。 |
| 开销与策略 | 影响路径选择及路由导入、导出 | 修改后同时核对对端前缀、下一跳、撤销与流量。 |

IS-IS 直接使用链路层协议建立邻接，不依赖先用 IP 路由到达邻居；转发 IPv4/IPv6 业务仍然需要相应的接口地址和目的路由。

<span id="examples"></span>

(section-operator-05-dynamic-routing-isis-3)=
## 配置与验证

(case-conditions-05-dynamic-routing-isis)=
### 配置条件

为每台设备分配唯一 NET 与 System ID，统一链路两端的 Level、计时和认证。

[查看配置案例](/examples/05-dynamic-routing-isis.md)：拓扑、完整配置、Display 实测结果与撤销步骤。

(case-verification-05-dynamic-routing-isis)=
### 通用验证

```vortexros-cli
display isis peer
display isis route
display ip routing-table
```

确认建立预期级别的邻接，核对远端网段与出接口，再从业务终端测试。

### 引入本机路由

先创建与目标地址族相同的路由策略，再在 IS-IS 进程视图引用它。`cost` 是引入成本，范围为 0～16777215。远端看到的成本还包括到发布设备的路径开销。两族引入互相独立。

```cfg
isis 1
 import-route direct route-policy IMPORT4 cost 40
 ipv6 import-route direct route-policy IMPORT6 cost 60
#
```

在接收设备执行 `display ip routing-table 198.51.100.241` 和 `display ipv6 routing-table 2001:db8:241::1`，核对协议、开销和出接口，再分别探测两个地址。实测链路成本为 10，因此这两个目的的接收成本分别为 50、70。

在 IS-IS 视图执行 `undo import-route direct` 停止引入 IPv4 直连路由。执行 `undo ipv6 import-route direct` 停止引入 IPv6 直连路由。修改或撤销后在对端重复查询，确认另一地址族不受影响。


### 发布 IPv4 与 IPv6 缺省路由

边界设备可向 IS-IS 域发布 `0.0.0.0/0` 和 `::/0`。建议明确选择实际要覆盖的级别。设备在相同 VPN 实例有可用 IPv4 缺省时，`match default` 才发布，路由撤销后停止发布。IPv4 也可用 `always` 始终发布。IPv6 使用 `ipv6 default-route-advertise always`。使用 `always` 前，应确认设备可以转发该缺省路径上的流量。

```text
isis 1
 default-route-advertise match default cost 12 level-2
 ipv6 default-route-advertise always cost 18 level-1
#
```

在对端执行 `display isis 1 route ipv4 level-2` 和 `display isis 1 route ipv6 level-1`。分别确认 `0.0.0.0/0` 和 `::/0` 出现在指定级别。用地址族对应的 `ping` 检查缺省路径上的实际可达性。两种地址族配置独立，使用 `undo default-route-advertise` 或 `undo ipv6 default-route-advertise` 分别撤销。

双节点实测中，两台设备通过 GE0/0/1 相连，链路地址为 `198.18.244.1/24`、`198.18.244.2/24` 和 `2001:db8:244::1/64`、`2001:db8:244::2/64`。发布设备具有 IPv4 缺省路由，接收设备学到两个地址族的缺省路由。对发布设备上未在 IS-IS 发布的两个 LoopBack 地址分别发起探测，均收到 3 个应答。

本页实测节选保留旧版端口名。

```text
<VortexROS> display isis 1 route ipv4 level-2
Route information for ISIS(1)
                         -------------------------------
                         ISIS(IPv4) Level-2 Forwarding Table
 Destination/Mask    Cost  Flags NextHop         Interface
 0.0.0.0/0           22    D     198.18.244.1    Ethernet0
 198.18.244.0/24     20    D     198.18.244.1    Ethernet0
 Total Routes: 2

<VortexROS> display isis 1 route ipv6 level-1
Route information for ISIS(1)
                         -------------------------------
                         ISIS(IPv6) Level-1 Forwarding Table
 Destination/Mask                            Cost  Flags NextHop                                  Interface
 ::/0                                        28    D     fe80::5054:ff:fe56:0                     Ethernet0
 2001:db8:244::/64                           0     D     -                                        -
 Total Routes: 2
```

### 设置 Hello 发送间隔

在已启用 IS-IS 的三层接口下，`isis timer hello SECONDS` 为当前接口设置 1 至 600 秒的 Hello 发送间隔。广播接口可以为 Level-1、Level-2 分别设置，点对点接口使用无级别写法。点对点链路只发送一种 Hello 报文。切换到点对点前，先统一或撤销接口上不同的分级配置。

下面的配置片段用在启用两个级别的广播接口上。

```text
interface GE0/0/1
 isis timer hello 4 level-1
 isis timer hello 7 level-2
#
```

提交后用 `display isis interface GE0/0/1 verbose` 检查两个级别的 `Hello interval`，再用 `display isis peer interface GE0/0/1` 确认邻接仍为 Up。调小发送间隔会增加控制报文数量。设备用各级别配置值安排发送，成为 DIS 时沿用原间隔。

双栈广播链路上，设备的实际查询结果如下。两个级别的邻接均处于活动状态。

```vortexros-cli
display isis interface GE0/0/1 verbose 1
```

```text
Interface information for ISIS(1)
                       -----------------------------------
 Interface       Id      IPV4.State IPV6.State   MTU  Type  DIS
 Ethernet0       0x4     Up         Up         1497 lan   No
   Interface level : L1L2
   Circuit mode    : active
   L1:
     Cost            : 10
     Active peers    : 1
     Hello interval  : 4 s
     CSNP interval   : 10 s
     PSNP interval   : 2 s
   L2:
     Cost            : 10
     Active peers    : 1
     Hello interval  : 7 s
     CSNP interval   : 10 s
     PSNP interval   : 2 s
```

用 `undo isis timer hello level-1` 仅恢复 Level-1 的默认值，Level-2 保持 7 秒。省略级别可同时撤销全部配置。当前版本的默认间隔为 3 秒。

### 按接口查看邻接与计时

使用 `display isis peer interface GE0/0/1 verbose` 查看指定接口的邻接。邻接明细包括正在运行的地址族、链路类型和最近一次邻接变化。广播链路上的对端设备如果在同一个区域内同时运行 Level-1 和 Level-2，简表和明细都会为这两个级别各显示一行。检查邻接时应同时核对接口、级别与状态。

使用 `display isis interface GE0/0/1 verbose` 查看同一个接口的运行状态。明细按级别列出接口成本、活动邻接数量和接口实际使用的 Hello、CSNP、PSNP 定时器。通过明细核对成本时，应查看该接口和目标路由使用的同一级别。

设备存在多个 IS-IS 进程时，可以在查询末尾加上进程编号或 `vpn-instance NAME`。例如 `display isis peer interface GE0/0/1 verbose 1`。现有的 `display isis 1 peer` 仍可用来查看进程内全部邻接。

在一条双栈广播链路上，两台设备的 GE0/0/1 分别建立了 Level-1 和 Level-2 邻接。以下查询节选显示同一系统 ID 的两个级别，`Type` 列区分级别，`Total Peer(s)` 统计邻接条目。收到对端通告的动态主机名后，`System Id` 列也可能显示主机名。

```vortexros-cli
display isis peer interface GE0/0/1 verbose 1
```

```text
Peer information for ISIS(1)
                          ------------------------------
 System Id        Interface       Circuit Id   State HoldTime Type PRI
 0000.0000.0242   Ethernet0       0000.0000.0000 Up    28s      1    64
   Adj Protocol           : IPv4, IPv6
   Circuit Type           : L1L2
   SNPA                   : 5254.0056.0100
   Last adjacency change  : 2s
   Adjacency changes      : 1
 0000.0000.0242   Ethernet0       0000.0000.0000 Up    28s      2    64
   Adj Protocol           : IPv4, IPv6
   Circuit Type           : L1L2
   SNPA                   : 5254.0056.0100
   Last adjacency change  : 2s
   Adjacency changes      : 1
 Total Peer(s): 2
```

对同一接口执行详细查询时，`Active peers` 按级别计数，两个级别各有一个邻接。

```vortexros-cli
display isis interface GE0/0/1 verbose 1
```

```text
Interface information for ISIS(1)
                       -----------------------------------
 Interface       Id      IPV4.State IPV6.State   MTU  Type  DIS
 Ethernet0       0x4     Up         Up         1497 lan   No
   Interface level : L1L2
   Circuit mode    : active
   L1:
     Cost            : 10
     Active peers    : 1
     Hello interval  : 3 s
     CSNP interval   : 10 s
     PSNP interval   : 2 s
   L2:
     Cost            : 10
     Active peers    : 1
     Hello interval  : 3 s
     CSNP interval   : 10 s
     PSNP interval   : 2 s
```

### 查看指定前缀、路由详情和统计

在 `route` 后选择 `ipv4` 或 `ipv6`，可按完整前缀查找并再用 `level-1` 或 `level-2` 缩小范围。输入 CIDR，或输入地址和单独的前缀长度。IPv4 也接受连续点分掩码。仅输入地址时按主机前缀查找。

| 命令 | 用途 |
| --- | --- |
| `display isis 1 route ipv4 192.0.2.246/32 level-2 verbose` | 查看指定 IPv4 路由的成本、下一跳、出接口和实际可用的标签。 |
| `display isis 1 route ipv6 2001:db8:246:1::1 128 level-1 verbose` | 查看指定 IPv6 路由详情。下一跳为链路本地地址时，同时核对出接口。 |
| `display isis 1 route ipv6 level-1 statistics` | 统计 Level-1 IPv6 前缀及其下一跳。一个前缀可有多个下一跳；本地前缀可没有下一跳。 |
| `display isis 1 statistics` | 查看区级报文收发、LSP 重传和各级别的 LSP 及 SPF 状态。 |

协议视图反映 IS-IS 的计算结果。确认目标实际选用的路径时，再查看 `display ip routing-table` 或 `display ipv6 routing-table`，并从业务方向发起探测。IS-IS 邻接报文由两个地址族共用，报文计数按类型显示。

[双栈路由详情与统计案例](isis/cases/route-detail-statistics.md)包含两端完整配置、查询结果和撤销步骤。

### 按级别查询路由和链路状态

`display isis route ipv4 level-1` 与 `display isis route ipv6 level-2` 分别查看指定地址族及级别的 IS-IS 路由。使用 `display isis lsdb level-2 lsp-id ID` 可从 Level-2 数据库选出一个 LSP。存在多个进程时，在 `isis` 后指定进程编号。

以下为两台设备建立双级别邻接后的实测节选。发送端将 IPv4 前缀引入 Level-1，将 IPv6 前缀引入 Level-2。接收端按 Level-2 查询可看到引入的 IPv6 前缀及对应下一跳。

```text
<VortexROS> display isis 5 route ipv6 level-2
Route information for ISIS(5)
                         -------------------------------
                         ISIS(IPv6) Level-2 Forwarding Table
 Destination/Mask                            Cost  Flags NextHop                                  Interface
 2001:db8:230::1/128                         50    D     fe80::5054:ff:fe56:0                     Ethernet0
 2001:db8:245::/64                           0     D     -                                        -
 Total Routes: 2
<VortexROS> display isis 5 lsdb level-2 lsp-id 0000.0000.0001.00-00
IS-IS(5) Link State Database
LSP ID                   Level  PduLen  SeqNumber   Chksum  Holdtime  ATT/P/OL
VortexROS.00-00          2      128     0x00000003  0xf947  1147      0/0/0
Total LSP(s): 1
```

<span id="observed"></span>

(recorded-result-05-dynamic-routing-isis)=
### 运行查询实测节选

实际 IS-IS 邻接回显。测试使用进程 20，查看邻居、接口、级别与状态。

```text
<VortexROS> display isis 20 peer
Peer information for ISIS(20)
                          ------------------------------
 System Id        Interface       Circuit Id   State HoldTime Type PRI
 VortexROS        Ethernet0       2020.2020.2020 Up    28s      2    -
 VortexROS        Ethernet1       2020.2020.2020 Up    29s      2    -
 Total Peer(s): 2
```

### 对应案例的当前版本回显

以下节选取自 [在指定 VPN 启用双栈 IS-IS](isis/cases/example-1.md) 的实际查询，地址、接口及运行状态均对应链接中的案例。

```text
<VortexROS> display isis 10 peer
                          Peer information for ISIS(10)
                          ------------------------------
 System Id        Interface       Circuit Id   State HoldTime Type PRI
 VortexROS        GE0/0/1         2020.2020.2020 Up    28s      2    -
 Total Peer(s): 1
```

<span id="precautions"></span>

(section-operator-05-dynamic-routing-isis-4)=
### 调整广播接口的 DIS 优先级

同一广播链路的 Level-1 与 Level-2 分别选举 DIS。优先级越高越优先，缺省为 64。省略级别时设置两级。在本例中，对端两级优先级均为 70。本端的 Level-1 优先级为 95，Level-2 为 10，因此本端担任 Level-1 DIS，对端担任 Level-2 DIS。

先配置带 NET 的 IS-IS 进程，并在 GE0/0/1 下用 `isis enable 1` 启用该进程，再应用以下接口增量。

```cfg
interface GE0/0/1
 isis priority 95 level-1
 isis priority 10 level-2
#
```

查询两级运行值。以下是选举收敛后的实测节选。

```vortexros-cli
display isis 1 interface GE0/0/1 verbose
```

```text
   L1:
     Cost            : 10
     Active peers    : 1
     DIS priority    : 95
     Hello interval  : 3 s
   L2:
     Cost            : 10
     Active peers    : 1
     DIS priority    : 10
     Hello interval  : 3 s
```

在接口视图使用 `undo isis priority level-2` 将 Level-2 恢复为 64，Level-1 保持 95。DIS 变动后，用 `display isis 1 peer` 查看两级邻接，待路由恢复后从两种地址族分别发起探测。

在接口视图使用 `isis small-hello` 停止发送 Hello 填充，`undo isis small-hello` 恢复填充。该设置不更改接口 MTU。两节点实测中，启用小 Hello 后本端两级的 Hello 都缩短，对端保持原填充，双栈路由和探测正常。

### 配置广播接口的 CSNP 间隔

广播链路由 DIS 定期发送完整序列号报文，让邻居核对链路状态数据库。如果接口同时运行 Level-1 和 Level-2，可以分级配置 CSNP 间隔。合法范围为 1 至 600 秒，默认 10 秒。这是设定的调度间隔，实际发送时间受协议抖动影响。

先配置带 NET 的 IS-IS 进程，并在 GE0/0/1 下用 `isis enable 1` 启用该进程，再应用以下接口增量。

```cfg
interface GE0/0/1
 isis timer csnp 2 level-1
 isis timer csnp 5 level-2
#
```

以下是本端担任两级 DIS 时的实测节选。

```vortexros-cli
display isis 1 interface GE0/0/1 verbose
```

```text
   L1:
     CSNP interval   : 2 s
   L2:
     CSNP interval   : 5 s
```

执行 `undo isis timer csnp level-2` 并提交后，Level-2 恢复 10 秒，Level-1 保持 2 秒。点到点链路设置一个间隔，省略级别。

### 调整 PSNP 调度与 LSP 生存期

PSNP 用于确认接收或请求缺失的链路状态通告。`isis timer psnp` 的默认值为 2 秒，范围为 1 至 120 秒。点到点接口的两级使用同一个间隔。示例将 PSNP 调度改为 4 秒，并将 CSNP 调度改为 5 秒。

先配置带 NET 的 IS-IS 进程，并在 GE0/0/1 下用 `isis enable 1` 启用该进程，再应用以下接口增量。

```cfg
interface GE0/0/1
 isis timer csnp 5
 isis timer psnp 4
#
```

```vortexros-cli
display isis 1 interface GE0/0/1 verbose
```

```text
   L1:
     Cost            : 10
     Active peers    : 1
     Hello interval  : 3 s
     CSNP interval   : 5 s
     PSNP interval   : 4 s
   L2:
     Cost            : 10
     Active peers    : 1
     Hello interval  : 3 s
     CSNP interval   : 5 s
     PSNP interval   : 4 s
```

| 进程视图命令 | 默认值 | 含义 |
| --- | ---: | --- |
| `timer lsp-generation` | 30 秒 | 同一 LSP 两次生成之间的最小间隔。 |
| `timer lsp-refresh` | 900 秒 | 周期性刷新自发布 LSP 的间隔。 |
| `timer lsp-max-age` | 1200 秒 | 通告的最大生存期。 |

生成间隔须小于刷新间隔，生存期至少比刷新间隔长 300 秒。一次提交相互依赖的值。在两节点示例中，生成间隔为 1 秒、刷新间隔为 6 秒、生存期为 350 秒，对端 `display isis 1 lsdb` 显示对应 LSP 的 Holdtime 为 333 和 336。使用 `undo timer` 加对应定时器恢复默认值。

### 启动期间通告过载标志

使用 `set-overload on-startup` 让设备在 IS-IS 启动后的收敛期向邻居通告过载标志。邻居可据此避开该设备的过境路径。时间范围为 5 至 86400 秒，省略时为 600 秒。以下配置使用 45 秒。

```vortexros-config
isis 1
 set-overload on-startup 45
#
```

提交并保存后，在邻居查询本设备的 LSP。以下是实测节选，`ATT/P/OL` 最后一位为 1，表示过载标志已置位。定时结束后，该位恢复为 0。

```text
<VortexROS> display isis 1 lsdb level-2 lsp-id 0000.0000.0241.00-00
IS-IS(1) Link State Database
LSP ID                   Level  PduLen  SeqNumber   Chksum  Holdtime  ATT/P/OL
VortexROS.00-00          2      89      0x00000004  0xf84a  1128      0/0/1
Total LSP(s): 1
```

在相同进程执行 `undo set-overload on-startup` 并提交，移除启动定时。

### 接口、区域和域认证

接口认证校验 Hello 并控制邻接建立。区域认证保护 Level-1 的链路状态交换，域认证保护 Level-2 的链路状态交换。检查区域或域密钥时要同时确认对应级别的前缀及实际转发，邻居可以在密钥错配时继续显示 `Up`。参见[链路与区域认证配置案例](isis/cases/routing-authentication.md)。

### 流量工程与 SR-MPLS

IS-IS 流量工程扩展在链路状态报文中通告链路参数，接收设备据此建立流量工程数据库。检查指定进程的链路属性可使用 `display isis 88 traffic-eng database` 和 `display isis 88 traffic-eng interface`。普通 IP 业务仍沿 SPF 选择的路径转发。

SR-MPLS 在 IS-IS 中为前缀通告段标识。沿路径的设备安装对应的入标签动作。启用 Linux MPLS 数据面和宽开销后，配置进程的标签块以及环回前缀的 SID。完成后用 `display mpls forwarding-table` 核对标签及动作。两端完整配置、设备拓扑和实测回显见[流量工程与 SR-MPLS 配置案例](isis/cases/traffic-engineering-segment-routing.md)。

## 注意事项

为每台设备分配唯一的 NET。对端级别、网络类型和认证应兼容；加入接口的 VPN 应与进程一致。

<p data-legacy-id="id1" class="manual-previous-section" data-section-moved><a href="#overview">介绍</a></p>
<p data-legacy-id="id2" class="manual-previous-section" data-section-moved><a href="#case-conditions-05-dynamic-routing-isis">配置准备</a></p>
<p data-legacy-id="id3" class="manual-previous-section" data-section-moved><a href="#examples">配置案例</a></p>
<p data-legacy-id="id4" class="manual-previous-section" data-section-moved><a href="#case-verification-05-dynamic-routing-isis">验证配置</a></p>
<p data-legacy-id="level-2" class="manual-previous-section" data-section-moved><a href="cases/example-2/">Level-2 双栈邻接与路由</a></p>
