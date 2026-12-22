---
nav_title: DHCPv6 中继
nav_overview: 介绍
nav_feature: true
---


(section-operator-08-network-services-dhcpv6-relay-1)=
# DHCPv6 中继

<span id="overview"></span>

在不同 IPv6 网段之间传递 DHCPv6 请求，使接入网段可使用远端服务器。

<span id="principles"></span>

(section-operator-08-network-services-dhcpv6-relay-2)=
## 工作原理

中继把客户端本地链路上的请求送到另一网段的服务器。客户端侧用三层接口接入；接入口为二层时应把中继配置在相应 Vlanif。检查中继出口和服务器返回路径之后，再在客户端确认租约。

可以指定服务器地址，也可以指定同一 VPN 内的上联接口。增删目的地址或更换上联时，中继进程继续运行。提交后用 `display dhcp service verbose` 核对状态，再让客户端申请地址或前缀。中继进程重启后，系统会重新下发运行配置。

### Relay-forward 与 Relay-reply

中继将客户端报文封装为 Relay-forward，服务端通过 Relay-reply 回复。服务端根据中继提供的客户端链路地址选择业务池，按回复中的对端地址交付。上联路径由服务器地址和所属 VPN 决定。

| 检查项 | 要求 |
| --- | --- |
| 客户侧 | 配置在实际三层接口；二层接入口通过对应 Vlanif 提供三层服务。 |
| 上联选择 | 显式服务器地址与按上联接口发送是不同配置方式，按实际组网选择。 |
| 回程 | 服务器能把回复送回中继；链路本地地址还必须与正确接口共同使用。 |
| 验证结果 | 在客户端检查地址和 PD，在服务端查询对应租约，在中继查询转发状态，再探测业务。 |

<span id="examples"></span>

(section-operator-08-network-services-dhcpv6-relay-3)=
## 配置与验证

(case-conditions-08-network-services-dhcpv6-relay)=
### 配置条件

在客户端所在的三层接口配置中继，确认目标服务器可达并为接入链路准备 IPv6 地址池。

[查看配置案例](/examples/08-network-services-dhcpv6-relay.md)：拓扑、完整配置、Display 实测结果与撤销步骤。

(case-verification-08-network-services-dhcpv6-relay)=
### 通用验证

本页实测节选保留旧版端口名。

```vortexros-cli
display dhcpv6 relay
display ipv6 routing-table
```

核对中继接口与目标地址，用接入客户端实际请求租约并检查服务器返回的地址或前缀。原生 VLAN 子接口或 LCP 上联重建后，中继会重新确认接口身份。按服务器地址选路的单播中继还会检查实际出口。改动上联后，复查中继状态并重新申请租约。

<span id="observed"></span>

(recorded-result-08-network-services-dhcpv6-relay)=
### 中继运行状态的实测回显

在另一套双栈拓扑中，指定的中继上联为 GE0/0/2。行中的 `running` 表示中继正在运行。客户端能否取得地址仍用实际租约验证。

```vortexros-cli
display dhcpv6 relay interface GE0/0/1
```

```text
Interface  Address-Family  Role   Pool/Servers         VPN-Instance  State    Address  Delegated-Prefix
Ethernet0  IPv6            relay  interface Ethernet1  default       running  -        -
```

<span id="precautions"></span>

(section-operator-08-network-services-dhcpv6-relay-4)=
## 注意事项

在接入网段的三层接口配置下联。服务端地址池及回程需匹配客户端网段。

<p data-legacy-id="id1" class="manual-previous-section" data-section-moved><a href="#overview">介绍</a></p>
<p data-legacy-id="id2" class="manual-previous-section" data-section-moved><a href="#case-conditions-08-network-services-dhcpv6-relay">配置准备</a></p>
<p data-legacy-id="id3" class="manual-previous-section" data-section-moved><a href="#examples">配置案例</a></p>
<p data-legacy-id="id5" class="manual-previous-section" data-section-moved><a href="#case-verification-08-network-services-dhcpv6-relay">验证配置</a></p>
<p data-legacy-id="id4" class="manual-previous-section" data-section-moved><a href="cases/example-2/">上联接口模式与三节点租约</a></p>

[双栈中继运行查询](dhcpv6-relay/cases/runtime-query.md)补充实际上联选择和运行状态，与客户端租约分开判断。

[在 VPN 实例内中继到指定服务器](dhcpv6-relay/cases/vpn-server-address.md)使用同地址的默认表网段核对报文的实际出口。
