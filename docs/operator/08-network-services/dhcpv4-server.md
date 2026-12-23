---
nav_title: DHCPv4 服务器
nav_overview: 介绍
nav_feature: true
---


(section-operator-08-network-services-dhcpv4-server-1)=
# DHCPv4 服务器

<span id="overview"></span>

为直连客户端分配 IPv4 地址、网关、DNS 及租期。可使用全局地址池，也可根据三层接口地址建立接口地址池。

<span id="principles"></span>

(section-operator-08-network-services-dhcpv4-server-2)=
## 工作原理

### 租约分配过程

| 阶段 | 客户端与服务器行为 | 查询重点 |
| --- | --- | --- |
| Discover / Offer | 客户端寻找服务，服务器提出可用地址及选项。 | 接入网段或中继信息选择到正确地址池。 |
| Request / ACK | 客户端申请选中的租约，服务器确认。 | 在客户端核对租约、掩码、网关和 DNS。 |
| Renew | 客户端在续租阶段联系原服务器。 | 原租约得到更新，不应无故改成另一客户端的地址。 |
| Rebind / 到期 | 原服务器不可用时尝试重绑定；租期耗尽后停止使用失效租约。 | 区分暂时未收到回复与已经到期的地址。 |

先启用 DHCP 服务，再绑定监听接口和地址池。规划可分配范围时，为网关和静态地址保留空间，并核对同网段是否还有其他 DHCP 服务器。协议过程见 [RFC 2131](https://www.rfc-editor.org/rfc/rfc2131.html)。

服务端根据客户端所在链路选择地址池。经过中继时，使用中继提供的链路信息选择子网。可用地址池、已经分配的租约和客户端实际可用状态需要分别核对。

支持全局池和基于接口的地址池。可指定起止地址、网关、DNS 与租期。

<span id="examples"></span>

(section-operator-08-network-services-dhcpv4-server-3)=
## 配置与验证

(case-conditions-08-network-services-dhcpv4-server)=
### 配置条件

准备三层接口及可用地址范围。一个地址池只绑定同一 VPN 内的一个服务接口。交换端口所在的网段应使用对应 Vlanif 提供 DHCP。

[查看配置案例](/examples/08-network-services-dhcpv4-server.md)：拓扑、完整配置、Display 实测结果与撤销步骤。

(case-verification-08-network-services-dhcpv4-server)=
### 通用验证

```vortexros-cli
display dhcp service verbose
display ip pool
display ip pool used
```

核对服务 Ready 和地址池配置，让终端重新请求租约，检查分配地址、网关与有效期。DHCP 中的 DNS 选项用于客户端。

<span id="observed"></span>

(recorded-result-08-network-services-dhcpv4-server)=
(result-operator-08-network-services-dhcpv4-server)=
### 直连、中继和独立 VPN 的实测结果

两台设备完成直连客户端和经另一节点中继的 IPv4 取址。另在独立 VPN 实例配置 IPv4 地址池，客户端成功获取该实例中的地址，撤销服务后复查结果。

(lab-result-operator-08-network-services-dhcpv4-server)=
### 客户端侧实际拿到的 VPN 租约

服务端在 VPN 实例 ALL 中分配 IPv4 租约。隔离客户端读到的实际地址为 10.253.10.105/24。结合服务端的地址池和客户端显示，可核对同一个租约与 VPN。

本页实测节选保留旧版端口名。

```text
Interface   Address-Family  Role    Pool/Servers  VPN-Instance  State    Address           Delegated-Prefix
Ethernet2   IPv4            client  -             ALL           running  10.253.10.105/24  -
```

### 对应案例的当前版本回显

以下节选取自 [接口地址池与直连客户端](dhcpv4-server/cases/example-1.md) 的实际查询，地址、接口及运行状态均对应链接中的案例。

```text
<VortexROS> display dhcp client interface GE0/0/1
Interface  Address-Family  Role    Pool/Servers  VPN-Instance  State    Address          Delegated-Prefix
GE0/0/1    IPv4            client  -             default       running  10.252.10.21/24  -
```

<span id="precautions"></span>

(section-operator-08-network-services-dhcpv4-server-4)=
## 注意事项

可以先为没有活动成员的 Vlanif 配置地址和地址池。执行 `display dhcp service verbose`，在 `Waiting for interface` 下查看等待的接口。接口的 IPv4 协议状态正常且地址可用后，服务器才开始监听。

`Running` 表示进程在运行，`Ready` 表示服务就绪。链路短时中断时，进程可能仍在运行，其他可用接口继续服务。执行 `shutdown` 关闭最后一个监听接口后，实例可以停止，子网和租约仍保留。执行 `undo shutdown` 并提交，待链路和地址恢复后复查服务状态，再从客户端申请租约。

排除网关、设备本机地址和保留地址。确保当前子网只有预期的地址分配服务。

<p data-legacy-id="id1" class="manual-previous-section" data-section-moved><a href="#overview">介绍</a></p>
<p data-legacy-id="id2" class="manual-previous-section" data-section-moved><a href="#case-conditions-08-network-services-dhcpv4-server">配置准备</a></p>
<p data-legacy-id="id3" class="manual-previous-section" data-section-moved><a href="#examples">配置案例</a></p>
<p data-legacy-id="id4" class="manual-previous-section" data-section-moved><a href="#case-verification-08-network-services-dhcpv4-server">验证配置</a></p>
<p data-legacy-id="vortexros" class="manual-previous-section" data-section-moved><a href="cases/example-2/">使用一台 VortexROS 作为租约客户端</a></p>
