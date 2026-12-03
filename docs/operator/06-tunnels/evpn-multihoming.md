---
nav_title: All-Active 多归属
nav_overview: 介绍
nav_feature: true
---


(section-operator-06-tunnels-evpn-multihoming-1)=
# EVPN All-Active 多归属

<span id="overview"></span>

All-Active 允许一个客户以太网段同时通过两台 PE 转发。

<span id="principles"></span>

(section-operator-06-tunnels-evpn-multihoming-2)=
## 工作原理

同一 Ethernet Segment 以 ESI 标识。Type-4 用于发现同段 PE 和参与 DF 选举，Type-1 辅助发现和撤销可用路径。All-Active 可以有多条单播路径，DF 负责指定方向的某些泛洪流量。核对切换时，关闭一条接入链路，观察剩余路径和客户侧连通性。

All-Active 允许多个 PE 承载同一 Ethernet Segment。DF 和不同路径的 EVPN 通告共同控制泛洪与冗余。

<span id="examples"></span>

(section-operator-06-tunnels-evpn-multihoming-3)=
## 配置与验证

(section-operator-06-tunnels-evpn-multihoming-4)=
### 拓扑

![三台PE、独立RR、静态双归CE和单归终端](evpn-multihoming/cases/all-active-rr.svg)

(case-conditions-06-tunnels-evpn-multihoming)=
### 配置条件

两台接入PE的ESI、客户VLAN、VNI和RT匹配，RD各自唯一。CE使用同一个静态聚合连接两台PE；远端H3接入第三台PE。PE间先有三层底层和VTEP地址可达，再建立EVPN会话。本例的P4为独立FRR路由反射器，RR与PE配置分别说明。

(section-operator-06-tunnels-evpn-multihoming-5)=
### 配置步骤

完整接线、三台VortexROS PE配置、FRR RR配置和Linux客户配置见下面的案例。

[查看配置案例](/examples/06-tunnels-evpn-multihoming.md)：拓扑、完整配置、Display 实测结果与撤销步骤。

(case-verification-06-tunnels-evpn-multihoming)=
### 验证方法

先核对EVPN会话，再查看相同ESI的本地接入、DF角色和远端路由。最后从客户终端发流，并逐路验证故障与恢复。

```vortexros-cli
display bgp evpn peer
display bgp evpn ethernet-segment verbose
display bgp evpn all routing-table ad-route
display bgp evpn all routing-table es-route
display mac-address bridge-domain 101
```

<span id="observed"></span>

(section-operator-06-tunnels-evpn-multihoming-6)=
### 当前镜像实测

当前版本在上述四节点拓扑通过：Type-1/Type-4、DF状态、客户实际转发、分别关闭P1/P2接入成员，以及两台PE的独立VPP重启恢复。完整公开查询与三个阶段的3/3业务回显在[同一案例](evpn-multihoming/cases/all-active-rr.md)中，不使用另一套全互联拓扑的回显替代。

<span id="precautions"></span>

(section-operator-06-tunnels-evpn-multihoming-7)=
## 注意事项

两台接入 PE 使用相同 ESI，CE 双活聚合应与 PE 行为匹配。故障验证要覆盖单成员、双成员恢复和对端实际流量。

<p data-legacy-id="id1" class="manual-previous-section" data-section-moved><a href="#overview">介绍</a></p>
<p data-legacy-id="id2" class="manual-previous-section" data-section-moved><a href="#case-conditions-06-tunnels-evpn-multihoming">配置准备</a></p>
<p data-legacy-id="id3" class="manual-previous-section" data-section-moved><a href="#examples">配置案例</a></p>
<p data-legacy-id="id4" class="manual-previous-section" data-section-moved><a href="#case-verification-06-tunnels-evpn-multihoming">验证配置</a></p>
