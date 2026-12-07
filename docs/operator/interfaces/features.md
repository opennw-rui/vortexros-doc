---
nav_title: 功能特性
nav_feature: true
---

# 接口功能特性

接口的工作模式决定报文是交换还是路由。配置策略时，先确定报文经过的逻辑接口，再选择入向或出向。同一报文可以先经过二层接入口，再进入本机三层网关。每处绑定独立生效。

## 二层与三层功能范围

| 功能 | 二层接口或 VLAN | 三层接口 | 绑定位置 |
| --- | --- | --- | --- |
| VLAN、Access、Trunk、Hybrid、二层 QinQ | 支持 | 三层子接口可识别接入标签 | 桥接端口用 `portswitch`。聚合的业务属性配置在 Eth-Trunk。 |
| Bridge Domain | 二层接入口加入桥域 | 同号 Vbdif 作为网关 | 客户 VID、桥域和 VXLAN VNI 各有用途。 |
| IPv4、IPv6 地址、VPN 绑定 | 在其网关配置 | 支持 | VLAN 网关用 Vlanif，桥域网关用 Vbdif。 |
| DHCP/DHCPv6、IPv6 RA/ND、ARP-Proxy | 在其网关配置 | 按接口类型支持 | DHCP 服务器还需全局启用及配置地址池。ARP-Proxy 使用具有 MAC 的 IPv4 三层接口。 |
| OSPF、IS-IS、RIP、BFD、VRRP | 在其网关配置 | 按协议和接口类型支持 | 接口地址、链路状态和邻接条件按各协议配置。 |
| [接口 ACL](../07-policy/acl.md) | 可在支持的交换端点过滤 IP 报文 | 支持 | `traffic-filter` 按地址族和方向应用。单独创建 ACL 不会过滤业务。 |
| [MQC](../07-policy/mqc.md) | 端口和 VLAN 支持分类、CAR 与重标记 | 支持，含三层入向策略重定向 | 用 `traffic-policy` 选择方向。VLAN 与 Vlanif 是两个挂载点。 |
| [接口 QoS](../07-policy/interface-qos.md) | 交换端口及 VLAN 可配置 | 支持入向和出向 | `qos lr` 对该绑定点限速。与 MQC CAR 同向配置时分别执行。 |
| [uRPF](../04-ip-routing/urpf.md) | 不适用 | IPv4/IPv6 入向单播 | 按地址族检查源地址的回程路由。 |
| [TCP MSS](../07-policy/tcp-mss.md) | 不适用 | 支持 IPv4/IPv6 TCP | 调整经过该接口的 SYN 和 SYN-ACK。 |
| [NAT-Policy](../07-policy/nat.md) | 不适用 | 处理 IPv4 三层转发 | 按进入和离开 NAT 阶段时可见的地址、端口匹配。 |
| [Flow Steering](../03-interfaces-l2/flow-steering.md) | VPP 物理 Ethernet 接收口 | VPP 物理 Ethernet 接收口 | 接收时选择 worker。适用于聚合成员物理口，成员转交给 Eth-Trunk 后再应用逻辑口业务策略。 |

选择物理口、三层子接口、Vlanif、Vbdif 或 Tunnel 时，按各功能页核对接口类型和数据面要求。

(interface-packet-order)=
## 处理顺序

以下为 VPP 数据面的正常路径。只有启用的功能参与处理，命中丢弃条件时结束该报文的转发。三层入向 ACL、uRPF、接口限速及 MQC 的固定顺序适用于包含该数据面更新的镜像。较早的 RC2 镜像也支持入向接口限速，其位置在查路之前，但这几项的相对顺序可能不同。

(receive-interface-selection)=
### 接收与接口识别

```{figure} diagrams/receive-flow.svg
:alt: 网卡接收和物理口分流后，设备识别聚合成员与 VLAN 标签，再进入二层交换或三层路由。
:figclass: manual-flow-diagram

已启用 Flow Steering 且有多个 worker 时，先在物理接收口选线程，再识别逻辑接口。
```

| 顺序 | 处理 | 后续路径 |
| --- | --- | --- |
| 1 | 网卡和 RX 队列接收 | 网卡将帧交给数据面。 |
| 2 | 物理口 Flow Steering | 启用且有多个 worker 时，按流选择后续处理线程。 |
| 3 | 聚合成员识别、以太网和标签分类 | 确定实际接收的 Eth-Trunk、子接口或交换接入口。 |
| 4 | 二层交换或三层路由 | 进入下列对应路径。 |

### 三层 IPv4

```{figure} diagrams/ipv4-flow.svg
:alt: IPv4 入向在查路前执行 ACL、uRPF、接口 QoS、MQC、TCP MSS 和入向 NAT，出向先处理出向 NAT。
:figclass: manual-flow-diagram

图示为包含顺序更新的镜像。入向 ACL 和 MQC 使用入向 NAT 前的字段，出向策略使用出向 NAT 后的字段。
```

| 方向 | 正常路径 | 此时匹配的地址与字段 |
| --- | --- | --- |
| 入方向 | **浅层重组 → ACL → uRPF → 接口 QoS → MQC → TCP MSS → NAT-Policy 入向 → 目的查路** | ACL 和 MQC 使用入向 NAT 转换前的字段。接口限速先执行颜色动作，允许通过且已重标记的报文以新 DSCP 进入 MQC。 |
| 出方向 | **NAT-Policy 出向 → ACL → MQC → TCP MSS → 接口 QoS → 发送** | 出向 ACL 和 MQC 看到经过该出向 NAT 阶段后的字段。 |

### 三层 IPv6

```{figure} diagrams/ipv6-flow.svg
:alt: IPv6 入向经过浅层重组、ACL、uRPF、接口 QoS、MQC 和 TCP MSS，再查路。出向执行 ACL、MQC、TCP MSS 和接口 QoS。
:figclass: manual-flow-diagram

图示为包含顺序更新的镜像。入向 QoS 重标记后的 DSCP 可用于随后执行的 MQC 分类。
```

| 方向 | 正常路径 | 此时匹配的地址与字段 |
| --- | --- | --- |
| 入方向 | **浅层重组 → ACL → uRPF → 接口 QoS → MQC → TCP MSS → 目的查路** | ACL 和 MQC 处理 IPv6。接口限速改变 DSCP 后，MQC 使用更新后的值。 |
| 出方向 | **ACL → MQC → TCP MSS → 接口 QoS → 发送** | MQC 的 DSCP 重标记先于出口 MSS 调整和接口限速。 |

浅层重组为启用的检查提供分片字段。ARP、组播和本机专用协议报文走下表相应路径。

### 二层 IPv4/IPv6 业务

```{figure} diagrams/layer2-flow.svg
:alt: 二层入向先执行 ACL 和 MQC，出向先执行接口限速。另列桥域组播、网关与 IPv6 分片路径。
:figclass: manual-flow-diagram

按报文实际经过的接入端口、VLAN 或桥域核对生效的策略。EVPN 出口资格检查仅适用于相应的多归属流量。
```

| 路径 | 处理关系 | 生效条件 |
| --- | --- | --- |
| 二层入向 | **接口 ACL → MQC → 入向接口 QoS** | 按实际接入口或 VLAN 的绑定处理。 |
| 原生桥域监听 | **入向接口 ACL → MQC → IGMP/MLD 组播成员学习** | 被策略丢弃的报告不进入成员表。 |
| 二层出向 | **出向接口 QoS → EVPN 出口资格检查 → 接口 ACL → MQC → 发送** | EVPN DF 与同网段隔离判断适用于相应的多归属流量。 |
| 本机网关 | **二层接入 → Vlanif 或 Vbdif 三层处理 → 选定的出向路径** | 若业务从另一个二层成员口发送，按该成员口或 VLAN 的出向绑定继续处理。 |
| IPv6 桥接分片 | **按适用的 ACL 处理 → 从首片关联协议和端口 → MQC** | 仅包含相应 IPv6 分片更新且配置需要这些字段的策略启用此阶段。分片按原有边界逐片转发。 |

### 三层入向限速与源地址校验

| 功能 | 挂载位置 | 处理 |
| --- | --- | --- |
| 源地址校验 | 业务三层接口的对应地址族入向 | 默认用入接口所属路由表查询源地址。宽松模式要求源地址可达。严格模式还要求可用的反向路径包含该入接口。 |
| 接口入向限速 | `qos lr inbound`，绑定三层物理口或支持的逻辑三层接口 | 按该接口方向限制通过的业务。包含顺序更新的镜像先做 ACL 与 uRPF，再限速。引流报文也经过该入向限速。 |

(mqc-redirect-path)=
### MQC 重定向后的报文路径

```{figure} diagrams/mqc-redirect.svg
:alt: MQC 放行时继续原入向路径，丢弃时停止，成功重定向时进入目标邻接或 VPN。
:figclass: manual-flow-diagram

重定向成功后，若报文进入所选接口的普通三层出向路径，继续执行该出口策略。
```

| 命中动作 | 后续路径 |
| --- | --- |
| `permit` | 沿原路径执行后续策略和转发。 |
| `deny` 或 CAR 丢弃 | 结束本报文的处理。 |
| 重定向到下一跳、接口或 VPN | 成功引流后进入相应的邻接或目标 VPN 查路，跳过原入向路径余下的 TCP MSS 和 IPv4 NAT。若进入所选接口的普通三层出向路径，仍执行该出口策略。 |

### VLAN、隧道与本机策略的绑定点

```{figure} diagrams/attachment-points.svg
:alt: 交换端口和 VLAN 或桥域处理二层流量，网关处理三层流量。物理接口处理隧道外层，Tunnel 处理内层。
:figclass: manual-flow-diagram

按实际绑定点判断策略看到的是接入流量、网关流量、隧道外层还是内层。
```

| 配置位置 | 生效范围 |
| --- | --- |
| 交换端口、VLAN、网关 | 用交换端口或 VLAN 处理二层业务。用 Vlanif/Vbdif 处理实际交给本机网关的路由业务。 |
| 物理接口和三层 Tunnel | 物理口处理外层报文。Tunnel 处理经过该接口的内层报文。 |
| 本机 IPv6 RA/ND 与单播 VRRP | 进入本机协议处理前，按该报文的实际接收路径应用适用的接口策略。 |
| [Control-Plane Policy](../07-policy/control-plane-policy.md) | 只检查经过 Linux 的本机收发和 Linux 转发业务。VPP 直接转发的过境报文使用其业务接口策略。 |

## MQC 行为内的动作顺序

```{figure} diagrams/mqc-actions.svg
:alt: 启用 CAR 的行为先判色，再按颜色动作继续或丢弃。继续的报文随后重标记并执行转发动作。
:figclass: manual-flow-diagram

同一报文同时配置行为 DSCP 和颜色 DSCP 时，后执行的颜色 DSCP 生效。
```

| 配置组合 | 处理顺序 |
| --- | --- |
| 仅允许、丢弃、标记或重定向 | 执行该动作。允许或标记后继续，丢弃后结束，重定向后改变路径。 |
| CAR 与其他动作组合 | **CAR 判色 → 按颜色放行或丢弃 → 行为 DSCP 重标记 → 颜色 DSCP 重标记 → deny 或重定向 → 正常继续** |
| CAR 判定为丢弃 | 立即结束本报文的处理。 |
| 行为 DSCP 与颜色 DSCP 都配置 | 后执行的颜色 DSCP 值作为报文的最终 DSCP。 |

## 配置与业务核对

| 核对内容 | 命令或验证方法 | 对应功能 |
| --- | --- | --- |
| 模式、地址和接口状态 | `display interface Ethernet0`、`display ip interface brief`、`display ipv6 interface brief` | [物理接口](../03-interfaces-l2/physical-interfaces.md) |
| ACL 规则与方向 | `display acl all`，并在对应接口用 `display this` 查看绑定 | [ACL](../07-policy/acl.md) |
| uRPF 与回程 | `display urpf`，并查询相应地址族及 VPN 的源地址路由 | [uRPF](../04-ip-routing/urpf.md) |
| 限速与流量 | `display current-configuration \| include qos lr`，从绑定方向发送可持续的业务流 | [接口限速](../07-policy/interface-qos.md) |
| 分类、行为和策略 | `display traffic classifier`、`display traffic behavior`、`display traffic policy` | [MQC 配置案例](../07-policy/mqc/cases/index.md) |
| NAT 会话与实际映射 | `display nat-policy sessions`、`display nat-policy statistics` | [NAT 策略](../07-policy/nat.md) |
| TCP 握手的 MSS | 用新建 TCP 连接检查 SYN 通告的值 | [TCP MSS](../07-policy/tcp-mss.md) |
| 接收侧分流 | `display flow-steering interface Ethernet0`、`display dataplane` | [Flow Steering](../03-interfaces-l2/flow-steering.md) |

## 注意事项

| 场景 | 操作 |
| --- | --- |
| 改变二层或三层模式 | 先规划地址、VPN、VLAN 与网关的迁移，再提交接口变更。 |
| 聚合成员 | 在 Eth-Trunk 配置交换或路由业务，在实际收包物理口配置 Flow Steering。 |
| 同一路径多处限速 | 分别核对入口、出口和网关的限速方向。要按某类业务限速时，选用相应的 MQC 分类和 CAR。 |
| 修改 NAT 前后的策略 | 用新连接分别核对 NAT 前后的地址与端口。 |
| 保存与恢复 | `commit` 激活配置，确认转发后执行 `save`。 |
