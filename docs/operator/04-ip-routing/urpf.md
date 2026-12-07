---
nav_title: uRPF 反向路径检查
nav_overview: 介绍
nav_feature: true
---


(section-operator-04-ip-routing-urpf-1)=
# uRPF 反向路径检查

<span id="overview"></span>

uRPF 用源地址的路由检查入站流量，适用于限制来源与网络拓扑不符的报文。

<span id="principles"></span>

(section-operator-04-ip-routing-urpf-2)=
## 工作原理

uRPF 在入向用源地址反查路由，默认使用入接口所属 VPN 的路由表。宽松模式要求源地址可达。严格模式还要求选中的反向路径包含实际入接口，因此非对称路径可能通过宽松检查而被严格检查丢弃。与 ACL、接口限速及 MQC 同用时，查看{ref}`接口处理顺序 <interface-packet-order>`。

<span id="examples"></span>

(section-operator-04-ip-routing-urpf-3)=
## 配置与验证

(section-operator-04-ip-routing-urpf-4)=
### 拓扑

![源终端、R1、目的终端 的设备互联](urpf/cases.svg)

(case-conditions-04-ip-routing-urpf)=
### 配置条件

直连客户或路径对称时可考虑严格模式。存在非对称路径时先核对回程，再选择宽松模式。

(section-operator-04-ip-routing-urpf-5)=
### 配置步骤

接口可以启用严格或宽松的反向路径检查：

```cfg
interface Vlanif100
 ip urpf strict
 ipv6 urpf strict
#
```

以上片段应用在已配置的 Vlanif100 上。

- `strict`：源地址的最佳返回路径必须从收到报文的接口到达；
- `loose`：源地址只需在路由表中可达；
- `disable`或对应的`undo ip urpf`、`undo ipv6 urpf`：关闭该地址族检查。

IPv4和IPv6 uRPF是两个独立配置对象，修改或撤销其中一个不会覆盖另一个。使用 `display urpf` 查看全部地址族，使用`display ipv6 urpf`只查看IPv6接口模式；通过`display ip routing-table ... verbose`或`display ipv6 routing-table ... verbose`检查作为判断依据的路由。

(case-verification-04-ip-routing-urpf)=
### 验证方法

```vortexros-cli
display urpf
display ipv6 urpf
display ip routing-table
```

核对已启用的接口与模式。分别从符合和不符合回程条件的地址发包，观察允许和丢弃结果。

<span id="observed"></span>

(section-operator-04-ip-routing-urpf-6)=
### 严格模式的实际丢弃计数

GRE 组合测试的 VPP 统计中，IPv4 严格反向检查记录了 4 个 uRPF Drop。合法同流 TCP 继续通过并完成 PAT。宽松模式另验证了只要求源前缀可达的场景。

<span id="precautions"></span>

(section-operator-04-ip-routing-urpf-7)=
## 注意事项

存在非对称路由时，启用严格模式可能丢弃正常业务。先从允许和不允许的源地址做对照。

<p data-legacy-id="id1" class="manual-previous-section" data-section-moved><a href="#overview">介绍</a></p>
<p data-legacy-id="id2" class="manual-previous-section" data-section-moved><a href="#case-conditions-04-ip-routing-urpf">配置准备</a></p>
<p data-legacy-id="id3" class="manual-previous-section" data-section-moved><a href="#examples">配置案例</a></p>
<p data-legacy-id="id4" class="manual-previous-section" data-section-moved><a href="#case-verification-04-ip-routing-urpf">验证配置</a></p>

[完整配置与当前版本实测案例](ip-access/cases/urpf-strict-loose.md)。
