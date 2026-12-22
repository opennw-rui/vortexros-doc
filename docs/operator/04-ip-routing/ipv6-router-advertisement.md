---
nav_title: IPv6 路由通告与 SLAAC
nav_overview: 介绍
nav_feature: true
---


(section-operator-04-ip-routing-ipv6-router-advertisement-1)=
# IPv6 路由通告与 SLAAC

<span id="overview"></span>

主机可从 RA 学习 IPv6 前缀和默认路由。VortexROS 可在上联接收 RA，也可在下游三层接口发布 RA。

<span id="principles"></span>

(section-operator-04-ip-routing-ipv6-router-advertisement-2)=
## 工作原理

主机可从路由器通告获取默认路由和前缀。前缀用于 SLAAC 时，主机还要在链路上完成重复地址检测。拿到地址与得到默认路由是两个独立结果，验证时分别读取。

可在指定上联接收 RA 并获取 SLAAC 地址或默认路由，也可向下游通告前缀。

### RA 字段与终端结果

| 字段或机制 | 作用 | 容易混淆的条件 |
| --- | --- | --- |
| 前缀与 A 标志 | 允许终端按前缀进行 SLAAC | 默认路由由 RA 中的路由器有效期决定。 |
| 前缀与 L 标志 | 告诉终端哪些目的在本链路 | 地址生成与目的是否 on-link 是不同判断。 |
| Router Lifetime | 通告本设备作为默认路由器的有效期 | 为零时不作为默认路由器，并不自动删除通告中的所有地址前缀。 |
| Preferred/Valid Lifetime | 控制地址的优选期和有效期 | 优选期结束与地址失效不是同一个时刻。 |
| M/O 标志 | 引导终端使用 DHCPv6 获取地址或其他参数 | 实际行为还受终端支持及 DHCPv6 服务可用性影响。 |
| DHCPv6 | 提供地址、前缀或其他参数 | 不替代 RA 的 IPv6 默认网关发现。 |

在终端分别检查 IPv6 地址、默认路由及下一跳邻居，再发起业务探测。撤销前缀或停止通告后，按终端显示的剩余有效期复查地址和路由。

<span id="examples"></span>

(section-operator-04-ip-routing-ipv6-router-advertisement-3)=
## 配置与验证

(case-conditions-04-ip-routing-ipv6-router-advertisement)=
### 配置条件

确认上游在指定链路提供路由通告。独立使用 DHCPv6 时，仍需为默认路由准备 RA 或静态路由。

[查看配置案例](/examples/04-ip-routing-ipv6-router-advertisement.md)：拓扑、完整配置、Display 实测结果与撤销步骤。

(case-verification-04-ip-routing-ipv6-router-advertisement)=
### 通用验证

```vortexros-cli
display ipv6 interface brief
display ipv6 neighbors
display ipv6 routing-table
```

确认地址与通告前缀匹配，默认路由指向上游路由器的链路本地地址。撤销后检查对应自动学习的地址和路由已消失。

如果设备在发出 RA，从下游主机检查自动生成的 IPv6 地址和默认路由，并测试网关连通。

<span id="observed"></span>

(recorded-result-04-ip-routing-ipv6-router-advertisement)=
(r4-ra-slaac-result)=
### RA、SLAAC 和缺省路由的实测回显

在两台直连设备上，上游发布 `2001:db8:20::/64`。下游 GE0/0/1 获得该前缀的地址，缺省路由指向上游链路本地地址。探测上游收到 3/3 应答。撤销自动配置后，自动地址和缺省路由均消失。

```text
<VortexROS> display ipv6 interface brief
*down: administratively down
^down: standby down
(s): spoofing

The number of interface that is UP in Physical is 4
The number of interface that is DOWN in Physical is 0
The number of interface that is UP in Protocol is 1
The number of interface that is DOWN in Protocol is 3

Interface                Physical  Protocol  VPN-Instance
GE0/0/1                  up        up        default
[IPv6 Address] 2001:db8:20:0:5054:ff:fe42:1100/64

GE0/0/2                  up        down      default
[IPv6 Address] Unassigned

GE0/0/3                  up        down      default
[IPv6 Address] Unassigned

GE0/0/4                  up        down      default
[IPv6 Address] Unassigned
```

```text
<VortexROS> display ipv6 routing-table
Routing Table : default
         Destinations : 4         Routes : 4

Destination  : ::                                       PrefixLength : 0
NextHop      : fe80::5054:ff:fe42:1000                  Preference   : 0
Cost         : 1024                                     Protocol     : Kernel
RelayNextHop : fe80::5054:ff:fe42:1000                  Flags        : D
Interface    : GE0/0/1                                  VPN-Instance : default

Destination  : 2001:db8:20::                            PrefixLength : 64
NextHop      : -                                        Preference   : 0
Cost         : 0                                        Protocol     : Direct
RelayNextHop : -                                        Flags        : D
Interface    : GE0/0/1                                  VPN-Instance : default

Destination  : 2001:db8:20:0:5054:ff:fe42:1100          PrefixLength : 128
NextHop      : -                                        Preference   : 0
Cost         : 0                                        Protocol     : Direct
RelayNextHop : -                                        Flags        : D
Interface    : GE0/0/1                                  VPN-Instance : default

Destination  : fe80::                                   PrefixLength : 64
NextHop      : -                                        Preference   : 0
Cost         : 0                                        Protocol     : Direct
RelayNextHop : -                                        Flags        : D
Interface    : GE0/0/1                                  VPN-Instance : default
```

### 对应案例的当前版本回显

以下节选取自 [接收 RA 并取得 SLAAC 地址](ipv6-router-advertisement/cases/example-1.md) 的实际查询，地址、接口及运行状态均对应链接中的案例。

```text
<VortexROS> display ipv6 interface brief
*down: administratively down
^down: standby down
(s): spoofing

The number of interface that is UP in Physical is 4
The number of interface that is DOWN in Physical is 0
The number of interface that is UP in Protocol is 1
The number of interface that is DOWN in Protocol is 3

Interface                Physical  Protocol  VPN-Instance
GE0/0/1                  up        up        default
[IPv6 Address] 2001:db8:12:0:5054:ff:fe42:1100/64

GE0/0/2                  up        down      default
[IPv6 Address] Unassigned

GE0/0/3                  up        down      default
[IPv6 Address] Unassigned

GE0/0/4                  up        down      default
[IPv6 Address] Unassigned
```

<span id="precautions"></span>

(section-operator-04-ip-routing-ipv6-router-advertisement-4)=
## 注意事项

DHCPv6 的地址或前缀委派独立于 RA 默认路由。测试多类自动地址时，逐项核对来源及撤销效果。

<p data-legacy-id="id1" class="manual-previous-section" data-section-moved><a href="#overview">介绍</a></p>
<p data-legacy-id="id2" class="manual-previous-section" data-section-moved><a href="#case-conditions-04-ip-routing-ipv6-router-advertisement">配置准备</a></p>
<p data-legacy-id="id3" class="manual-previous-section" data-section-moved><a href="#examples">配置案例</a></p>
<p data-legacy-id="id4" class="manual-previous-section" data-section-moved><a href="#case-verification-04-ip-routing-ipv6-router-advertisement">验证配置</a></p>
<p data-legacy-id="ipv6" class="manual-previous-section" data-section-moved><a href="cases/example-2/">向下游发布 IPv6 前缀</a></p>
