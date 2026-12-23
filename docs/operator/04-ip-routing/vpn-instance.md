---
nav_title: VPN 实例与路由隔离
nav_overview: 介绍
nav_feature: true
---


(section-operator-04-ip-routing-vpn-instance-1)=
# VPN 实例与路由隔离

<span id="overview"></span>

VPN 实例提供独立的路由表。在一台设备上可隔离不同租户的三层接口与路由，共用的设备可以承载重叠的地址规划。

<span id="principles"></span>

(section-operator-04-ip-routing-vpn-instance-2)=
## 工作原理

接口绑定到 VPN 后，直连路由进入该 VPN 的路由表。不同 VPN 可以使用重叠的地址。RD 和 RT 用于交换 VPN 路由。只在本机隔离三层业务时，先规划地址族和接口归属。

系统启动时，Linux 将 IPv4 和 IPv6 的本机地址查询规则设为优先级 `32765`。数值更小的策略路由规则先匹配。创建或删除 VPN 实例不会改变这个顺序。

在接口视图执行 `ip bind vpn BLUE`。首次绑定、切换 VPN 或解除绑定会清除该接口候选配置中的 IPv4 和 IPv6 地址、RA 设置、静态 IPv6 邻居，以及相关 DHCP 服务端和中继配置。与目标 VPN 不一致的 OSPF、OSPFv3 接口配置也会移除。DHCP 客户端配置保留，使用前缀委派时须复查上下游接口的 VPN。

先绑定，再配置地址。修改管理口前准备独立控制台，并在同次提交中补齐地址和回程路由。父口与三层子接口分别绑定。

<span id="examples"></span>

(section-operator-04-ip-routing-vpn-instance-3)=
## 配置与验证

(section-operator-04-ip-routing-vpn-instance-4)=
### 拓扑

![R1、R2 的设备互联](vpn-instance/cases.svg)

(case-conditions-04-ip-routing-vpn-instance)=
### 配置条件

规划实例名称、地址族及关联接口。如果接口已有地址，绑定或切换 VPN 后须按目标实例重新配置所需的地址。

(section-operator-04-ip-routing-vpn-instance-5)=
### 配置步骤

```vortexros-config
ip vpn-instance BLUE
 ipv4-family
  route-distinguisher 65000:100
  vpn-target 65000:100 both
 ipv6-family
#
interface GE0/0/2
 ip bind vpn BLUE
 ip address 192.0.2.2 255.255.255.0
#
return
```

提交后检查接口和路由表。解除绑定时，在原接口视图执行 `undo ip bind vpn BLUE`，名称须与当前绑定一致。重新配置所需地址后提交。删除 VPN 前解除接口、路由和协议引用。

(case-verification-04-ip-routing-vpn-instance)=
### 验证方法

```vortexros-cli
display ip vpn-instance
display ip vpn-instance interface
display ip routing-table vpn-instance BLUE
```

确认 GE0/0/2 属于 BLUE，并检查该路由表中的直连路径。从对应 VPN 发起连通性测试。

<span id="observed"></span>

(section-operator-04-ip-routing-vpn-instance-6)=
### 运行查询实测节选

示例设备中创建了名为 ALL 的 VPN 实例，IPv4 地址族已启用。进一步验证需查询该实例自己的路由表。

```text
<VortexROS> display ip vpn-instance
VPN-Instance Name                RD                     Address-family
ALL                              -                      IPv4
```

动态路由配置过的另一套开发拓扑中，ALL 的路由表实际回显节选如下。不同 VPN 中相同地址的条目应通过各自名称查询。

```text
<VortexROS> display ip routing-table vpn-instance ALL
Route Flags: R - relay, D - download to fib, T - nexthop VPN instance, B - black hole route
-----------------------------------------------------------------------------------------------
Routing Table : ALL
         Destinations : 5         Routes : 6

Destination/Mask   Proto   Pre  Cost    Flags  NextHop          Interface       VPN-Instance

 172.31.255.1/32   Direct  0    0         D    -                LoopBack200     ALL
 172.31.255.1/32   Direct  0    0         D    -                LoopBack200     ALL
 172.31.255.2/32   BGP     254  0         D    198.51.100.2     Vlanif200       ALL
 172.31.255.3/32   BGP     254  0         D    198.51.100.3     Vlanif200       ALL
```

<span id="precautions"></span>

(section-operator-04-ip-routing-vpn-instance-7)=
## 注意事项

接口切换 VPN 后重新配置目标实例的地址。删除 VPN 前解除对它的接口、路由和协议引用。

<p data-legacy-id="id1" class="manual-previous-section" data-section-moved><a href="#overview">介绍</a></p>
<p data-legacy-id="id2" class="manual-previous-section" data-section-moved><a href="#case-conditions-04-ip-routing-vpn-instance">配置准备</a></p>
<p data-legacy-id="id3" class="manual-previous-section" data-section-moved><a href="#examples">配置案例</a></p>
<p data-legacy-id="id4" class="manual-previous-section" data-section-moved><a href="#case-verification-04-ip-routing-vpn-instance">验证配置</a></p>

[重叠地址隔离案例](vpn-instance/cases/overlapping-addresses.md)使用相同 IPv4/IPv6 互联地址的两个 VPN，完整列出两端配置、RIB/FIB、VPN 内访问和跨 VPN 的拒绝结果。

需要让两个 VPN 之间的指定业务互通时，参见[跨 VPN 指定双栈静态路由下一跳](static-routes/cases/cross-vpn-next-hop.md)。
