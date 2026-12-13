---
nav_title: IPIP Tunnel
nav_overview: 介绍
nav_feature: true
---


(section-operator-06-tunnels-ip-in-ip-1)=
# IPIP Tunnel

<span id="overview"></span>

IP-in-IP 用 IP 包封装另一个 IP 包，连接跨底层网络的三层网段。按需搭配 IPv4 或 IPv6 内外层。

<span id="principles"></span>

(section-operator-06-tunnels-ip-in-ip-2)=
## 工作原理

外层地址族决定底层运输方式，内层地址族决定实际承载的业务。两端分别设置相反的源和目的，底层路由选择必须能解析外层目的，验证用内层流量而非仅 ping 外层地址。

隧道模式由内层、外层地址族决定，两端必须一致。

| 模式 | 内层 | 外层 |
| --- | --- | --- |
| `ipv4-ipv4` | IPv4 | IPv4 |
| `ipv6-ipv4` | IPv6 | IPv4 |
| `ipv4-ipv6` | IPv4 | IPv6 |
| `ipv6-ipv6` | IPv6 | IPv6 |
| `dual-stack-ipv4` | IPv4 和 IPv6 | IPv4 |
| `dual-stack-ipv6` | IPv4 和 IPv6 | IPv6 |

与 [GRE Tunnel](gre.md) 一样，外层端点不完整时显示 `^down`。PHY up 要求隧道已启用且底层目的地址存在可用的最终转发路径。路径转入另一张表时，继续在目标表核对。Protocol up 还要求内层地址有效。

<span id="examples"></span>

(section-operator-06-tunnels-ip-in-ip-3)=
## 配置与验证

(case-conditions-06-tunnels-ip-in-ip)=
### 配置条件

准备两个可达的三层外层端点，并按内层和外层地址族选择相同的封装模式。隧道网络与底层链路使用不同网段。

配置前确认两个外层地址互相可达。以下四个单栈案例独立使用。需要共用一对外层端点转发双栈业务时，在同一 Tunnel 选择双栈模式。

[查看配置案例](/examples/06-tunnels-ip-in-ip.md)：拓扑、完整配置、Display 实测结果与撤销步骤。

### 同一条隧道承载双栈业务

使用 [IPv4 底层案例的设备互联和外层地址](ip-in-ip/cases/ipv4-over-ipv4.md)。两端 Ethernet0 互联，外层地址分别为 `192.0.2.1` 和 `192.0.2.2`。以下配置放在已有底层连通性的设备上。

**R1**

```vortexros-config
interface Tunnel 2
 tunnel-protocol dual-stack-ipv4
 source 192.0.2.1
 destination 192.0.2.2
 ip address 10.0.12.1 255.255.255.252
 ipv6 enable
 ipv6 address 2001:db8:12::1 64
#
return
```

**R2**

```vortexros-config
interface Tunnel 2
 tunnel-protocol dual-stack-ipv4
 source 192.0.2.2
 destination 192.0.2.1
 ip address 10.0.12.2 255.255.255.252
 ipv6 enable
 ipv6 address 2001:db8:12::2 64
#
return
```

两端提交后执行 `display interface Tunnel 2`，核对同一接口的两族地址及状态。从 R1 执行 `ping 10.0.12.2` 和 `ping ipv6 2001:db8:12::2`，再从 R2 反向验证。正常时两族探测均有回包。使用 IPv6 外层时，两端都选择 `dual-stack-ipv6`，并改用各自外层 IPv6 源地址和对端 IPv6 目的地址。

(case-verification-06-tunnels-ip-in-ip)=
### 通用验证

```vortexros-cli
display interface Tunnel 2
display ip routing-table protocol direct
```

检查接口和直连前缀，随后从两端分别 ping 对端隧道地址。用 undo interface Tunnel 2 删除不再使用的隧道。

<span id="observed"></span>

(recorded-result-06-tunnels-ip-in-ip)=
### 按封装模式查看配置案例

按所需的内外层地址族选择案例，每个案例包含两端配置、查询回显、双向探测结果和撤销步骤。

- [IPv4 业务经 IPv4 底层](ip-in-ip/cases/ipv4-over-ipv4.md)
- [IPv6 业务经 IPv4 底层](ip-in-ip/cases/ipv6-over-ipv4.md)
- [IPv4 业务经 IPv6 底层](ip-in-ip/cases/ipv4-over-ipv6.md)
- [IPv6 业务经 IPv6 底层](ip-in-ip/cases/ipv6-over-ipv6.md)

<span id="precautions"></span>

(section-operator-06-tunnels-ip-in-ip-4)=
## 注意事项

- 底层应能独立到达远端外层地址。不要把到该地址的路径指回同一 Tunnel。
- 同一底层路由表中，一对有方向的外层地址只配置一个手工 IP-in-IP 接口。
- 外层 IPv6 的基础头比外层 IPv4 更长。切换外层地址族后，按实际路径 MTU 核对内层报文大小。

<p data-legacy-id="id1" class="manual-previous-section" data-section-moved><a href="#overview">介绍</a></p>
<p data-legacy-id="id2" class="manual-previous-section" data-section-moved><a href="#principles">功能特性</a></p>
<p data-legacy-id="id5" class="manual-previous-section" data-section-moved><a href="#precautions">注意事项</a></p>
<p data-legacy-id="id3" class="manual-previous-section" data-section-moved><a href="#examples">配置案例</a></p>
<p data-legacy-id="id4" class="manual-previous-section" data-section-moved><a href="#case-verification-06-tunnels-ip-in-ip">验证配置</a></p>
<p data-legacy-id="ipv4-ipv4" class="manual-previous-section" data-section-moved><a href="cases/ipv4-over-ipv4/">IPv4 业务经 IPv4 底层</a></p>
<p data-legacy-id="ipv6-ipv4" class="manual-previous-section" data-section-moved><a href="cases/ipv6-over-ipv4/">IPv6 业务经 IPv4 底层</a></p>
<p data-legacy-id="ipv4-ipv6" class="manual-previous-section" data-section-moved><a href="cases/ipv4-over-ipv6/">IPv4 业务经 IPv6 底层</a></p>
<p data-legacy-id="ipv6-ipv6" class="manual-previous-section" data-section-moved><a href="cases/ipv6-over-ipv6/">IPv6 业务经 IPv6 底层</a></p>
