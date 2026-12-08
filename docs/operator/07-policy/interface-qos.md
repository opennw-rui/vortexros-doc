---
nav_title: 接口限速
nav_overview: 介绍
nav_feature: true
---


(section-operator-07-policy-interface-qos-1)=
# 接口限速

<span id="overview"></span>

接口 QoS 对指定方向的业务限速，适用于按链路容量限制流量。

<span id="principles"></span>

(section-operator-07-policy-interface-qos-2)=
## 工作原理

接口限速按报文消耗计算绿、黄、红三种颜色，分别执行通过或丢弃动作。CIR 和 PIR 分别为承诺速率和峰值速率，默认单位为 kbit/s。CBS 和 PBS 分别为承诺和峰值突发量，单位为字节。用持续流量测量限速结果，突发量会影响短时间内测得的速率。

| 绑定位置 | 入方向 | 出方向 |
| --- | --- | --- |
| 二层端口或 VLAN | 从该端点进入的交换流量 | 向该端点发送的交换流量 |
| 三层物理口、子接口或网关 | 进入该三层接口的 IPv4/IPv6 单播。按[接口处理顺序](../interfaces/features.md)核对，当前版在 ACL 和 uRPF 之后、MQC 之前限速。 | 经该三层接口发出的 IPv4/IPv6 单播，在该出口的 MQC 和 MSS 后限速。 |

VLAN 限速与同号 Vlanif 限速独立。按业务的实际入口、出口和路由位置选择绑点。双栈和二层顺序参见{ref}`接口功能特性 <interface-packet-order>`。

<span id="examples"></span>

(section-operator-07-policy-interface-qos-3)=
## 配置与验证

[查看配置案例](/examples/07-policy-interface-qos.md)：拓扑、完整配置、Display 实测结果与撤销步骤。

(section-operator-07-policy-interface-qos-4)=
### 拓扑

![发送端、R1、接收端 的设备互联](interface-qos/cases.svg)

(case-conditions-07-policy-interface-qos)=
### 配置条件

先确认链路实际速率和方向，避免与同方向的 MQC 限速重复。

(section-operator-07-policy-interface-qos-5)=
### 配置步骤

同一接口方向已经绑定 MQC 时，录入接口限速会提示存在策略叠加。只需限制某项业务时，在 MQC 分类后使用 CAR。需要同时限制整口及个别业务时，分别设置接口限速和相应分类的 CAR。

```text
interface Ethernet 1
 qos lr outbound cir 1000000 pir 1000000 cbs 187500000 pbs 312500000 green pass yellow pass red discard
```

上述配置对 Ethernet1 出向限速。对应的入向命令为 `qos lr inbound`，在相同位置录入速率和颜色参数。在已进入目标接口视图时可用 `display this` 核对方向。

```vortexros-cli
display interface Ethernet 1
```

```text
interface Ethernet 1
 undo qos lr outbound
commit
```

(case-verification-07-policy-interface-qos)=
### 验证方法

```vortexros-cli
display current-configuration | include qos lr
display interface Ethernet 1
```

从对端发送低于和高于限速的流量，核对接口方向、测得吞吐和丢包计数。

<span id="observed"></span>

(section-operator-07-policy-interface-qos-6)=
### 二层成员口限速的实测结果

VLAN 200 的二层成员口参与转发。在 VLAN 上配置入方向限速、撤销并重新应用后，验证了策略每次都按相应状态生效。若同时设置分类策略，应分别对比匹配流和未匹配流的流量结果。

(r4-result-operator-07-policy-interface-qos)=
### 示例设备实包速率

在 VLAN 200 配置 10 Mbps 入向限速，测试按线路速率计算。复验实测如下。撤销并重挂时继续核对相应接口的运行状态及实际转发。

```text
VLAN200 pure L2 shared qos-lr inbound 10M: 10820910 bps
```

### 二层绕送与 Vlanif 路由的对照

用三台设备分别作为发送端、施加策略的节点以及接收端。二层测试把两个转发成员加入 VLAN 200。路由测试在 `Vlanif200` 上分别应用入向接口限速和出向 MQC 策略，每次只启用一种。以下为配置速率 10 Mbps 时测得的线路速率。

```text
VLAN200 pure L2 shared qos-lr inbound 10M: 10641970 bps
Vlanif200 L3 traffic-policy outbound 10M: 10818241 bps
Vlanif200 L3 qos-lr inbound 10M: 10811061 bps
```

撤销策略并提交，重复同一方向的高于 10 Mbps 的发送，核对不再按该速率限流。恢复策略后确认同一限速再次生效。重启数据面后的操作和复查见 [恢复 VPP 与核对接口状态](../09-operations/operational-reset/cases/example-2.md)。

<span id="precautions"></span>

(section-operator-07-policy-interface-qos-7)=
## 注意事项

参数应符合实际链路能力。避免在同一方向重复部署接口限速与 MQC 限速造成额外丢包。

<p data-legacy-id="id1" class="manual-previous-section" data-section-moved><a href="#overview">介绍</a></p>
<p data-legacy-id="id2" class="manual-previous-section" data-section-moved><a href="#case-conditions-07-policy-interface-qos">配置准备</a></p>
<p data-legacy-id="id3" class="manual-previous-section" data-section-moved><a href="#examples">配置案例</a></p>
<p data-legacy-id="id4" class="manual-previous-section" data-section-moved><a href="#case-verification-07-policy-interface-qos">验证配置</a></p>
