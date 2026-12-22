---
nav_title: DHCPv4 中继
nav_overview: 介绍
nav_feature: true
---


(section-operator-08-network-services-dhcpv4-relay-1)=
# DHCPv4 中继

<span id="overview"></span>

DHCPv4 中继将本地客户端的请求转发到其他子网的 DHCPv4 服务器，使多个接入网段可以共用服务。

<span id="principles"></span>

(section-operator-08-network-services-dhcpv4-relay-2)=
## 工作原理

中继把客户端本地链路上的请求送到另一网段的服务器。客户端侧用三层接口接入；接入口为二层时应把中继配置在相应 Vlanif。检查中继出口和服务器返回路径之后，再在客户端确认租约。

同一台设备可以在不同三层接口上分别提供 DHCPv4 服务器和中继服务。两者可以位于同一 VPN，也可以位于不同 VPN。同一接口只选择一种 DHCPv4 角色。

用 `display dhcp service verbose` 核对两个实例的运行状态。再让两侧客户端分别申请地址。直连客户端应从本机地址池取址，中继侧客户端应从上游服务器为该接入网段配置的地址池取址。

### 请求与返回路径

| 方向 | 中继行为 | 常见配置条件 |
| --- | --- | --- |
| 客户端到服务器 | 接收接入链路上的请求，并携带可识别客户端网段的中继信息。 | 接入口为三层物理口、Vlanif 等实际三层接口。 |
| 服务器选池 | 按中继地址等信息选择与客户端链路对应的池。 | 不能给所有接入网段使用服务器自身上联网段的池。 |
| 服务器到客户端 | 经中继的请求由服务器回复到中继，再交付客户端。 | 服务器有到中继地址的路由；VPN 选择和回程必须一致。 |

IPv4 DHCP 服务器使用 `giaddr` 识别客户端链路。核对服务器路径后，在客户端确认收到 ACK 并安装有效租约。不同 VPN 存在重叠地址时，分别检查各实例的地址池和回程路径。即使接口地址相同，回复也应从发起请求的 VPN 下行接口发出。

首次取址和广播重绑定通过中继。客户端向远端服务器单播续租时，设备按路由转发，服务器还需有返回客户端地址的路由。排查重复应答时，可对照客户端和服务器两侧同一事务的请求与 ACK。

静态路由服务异常时，先检查服务器地址在对应 VPN 中是否可达。上游服务器与设备直连时，中继仍可通过直连路由转发请求。服务器依赖的路由缺失时，先恢复路由，再核对中继状态和实际取址结果。

替换 IPv4 中继服务器时，在同一次提交中添加新地址并撤销旧地址。提交后立即使用新的服务器列表，中继进程继续运行。用 `display dhcp service verbose` 检查状态，再让客户端重新取址，确认实际应答来自预期的服务器。中继进程重启后，系统会重新下发运行配置。

<span id="examples"></span>

(section-operator-08-network-services-dhcpv4-relay-3)=
## 配置与验证

(case-conditions-08-network-services-dhcpv4-relay)=
### 配置条件

在客户端网段准备三层接口与地址。确认服务器有该网段的地址池，并能路由回中继地址。

[查看配置案例](/examples/08-network-services-dhcpv4-relay.md)：拓扑、完整配置、Display 实测结果与撤销步骤。

(case-verification-08-network-services-dhcpv4-relay)=
### 通用验证

本页实测节选保留旧版端口名。

```vortexros-cli
display dhcp relay
display ip interface brief
```

检查目标服务器和接口。让接入终端实际发起 DHCP 请求，并检查其获取的地址、网关和续租。

<span id="observed"></span>

(recorded-result-08-network-services-dhcpv4-relay)=
### 中继运行状态的实测回显

在另一套双栈拓扑中，中继目标是服务器 198.18.82.2。行中的 `running` 表示中继正在运行。客户端能否取得地址仍用实际租约验证。

```vortexros-cli
display dhcp relay interface GE0/0/1
```

```text
Interface  Address-Family  Role   Pool/Servers  VPN-Instance  State    Address  Delegated-Prefix
Ethernet0  IPv4            relay  198.18.82.2   default       running  -        -
```

<span id="precautions"></span>

(section-operator-08-network-services-dhcpv4-relay-4)=
## 注意事项

中继配置在客户端所在的三层接口。服务端需有匹配的池和到中继的回程。

<p data-legacy-id="id1" class="manual-previous-section" data-section-moved><a href="#overview">介绍</a></p>
<p data-legacy-id="id2" class="manual-previous-section" data-section-moved><a href="#case-conditions-08-network-services-dhcpv4-relay">配置准备</a></p>
<p data-legacy-id="id3" class="manual-previous-section" data-section-moved><a href="#examples">配置案例</a></p>
<p data-legacy-id="id5" class="manual-previous-section" data-section-moved><a href="#case-verification-08-network-services-dhcpv4-relay">验证配置</a></p>
<p data-legacy-id="id4" class="manual-previous-section" data-section-moved><a href="cases/example-2/">三节点中继和服务端回程</a></p>

[双栈中继运行查询](dhcpv6-relay/cases/runtime-query.md)补充相同中继配置的实际 Role/State；租约结果仍由相应三节点案例提供。
