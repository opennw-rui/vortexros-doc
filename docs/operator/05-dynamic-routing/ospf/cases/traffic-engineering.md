---
nav_title: OSPFv2 流量工程通告
---

# OSPFv2 流量工程链路通告

在默认 VPN 实例的 OSPFv2 进程中，可以发布链路带宽等流量工程属性。路由器把这些属性携带在区域内泛洪的 Type 10 Opaque LSA 中，区域内支持 Opaque LSA 的其他路由器据此建立流量工程数据库。TE 路由器地址采用 MPLS LSR ID。普通 OSPF 选路仍使用 OSPF 接口开销。

在区域内各台路由器上配置 `opaque-capability enable`，以便交换 Opaque LSA。进程下的 `traffic-eng enable` 启用通告，接口下的 `mpls te` 启用该接口的链路属性。进程开关适用于该 OSPF 进程的各个接口。每条链路的 Type 10 LSA 留在所属区域。

## 拓扑与配置条件

三台路由器均在 Area 0。R2 通过 R1 到达 R3，三个 LoopBack240 分别用作路由器 ID 和 MPLS LSR ID。

![R2 和 R3 都通过 R1 接入 Area 0](traffic-engineering.svg)

| 设备 | LoopBack240 | 互联接口 |
| --- | --- | --- |
| R1 | `192.0.2.240/32` | Ethernet0 `198.18.240.1/30`，Ethernet1 `198.18.240.5/30` |
| R2 | `192.0.2.241/32` | Ethernet0 `198.18.240.2/30` |
| R3 | `192.0.2.242/32` | Ethernet0 `198.18.240.6/30` |

## 配置三台设备

R1 配置

~~~vortexros-config
mpls lsr-id 192.0.2.240
#
mpls
#
ospf 1 router-id 192.0.2.240
 opaque-capability enable
 traffic-eng enable
#
interface LoopBack240
 ip address 192.0.2.240 255.255.255.255
 ospf enable 1 area 0.0.0.0
#
interface Ethernet0
 ip address 198.18.240.1 255.255.255.252
 mpls
 mpls te
 ospf enable 1 area 0.0.0.0
 ospf network-type p2p
#
interface Ethernet1
 ip address 198.18.240.5 255.255.255.252
 mpls
 mpls te
 ospf enable 1 area 0.0.0.0
 ospf network-type p2p
#
return
~~~

R2 配置

~~~vortexros-config
mpls lsr-id 192.0.2.241
#
mpls
#
ospf 1 router-id 192.0.2.241
 opaque-capability enable
 traffic-eng enable
#
interface LoopBack240
 ip address 192.0.2.241 255.255.255.255
 ospf enable 1 area 0.0.0.0
#
interface Ethernet0
 ip address 198.18.240.2 255.255.255.252
 mpls
 mpls te
 ospf enable 1 area 0.0.0.0
 ospf network-type p2p
#
return
~~~

R3 配置

~~~vortexros-config
mpls lsr-id 192.0.2.242
#
mpls
#
ospf 1 router-id 192.0.2.242
 opaque-capability enable
 traffic-eng enable
#
interface LoopBack240
 ip address 192.0.2.242 255.255.255.255
 ospf enable 1 area 0.0.0.0
#
interface Ethernet0
 ip address 198.18.240.6 255.255.255.252
 mpls
 mpls te
 ospf enable 1 area 0.0.0.0
 ospf network-type p2p
#
return
~~~

在三台设备分别执行 `commit`。

## 验证配置

在 R1 通过 `display ospf 1 peer` 确认两个邻居都为 Full。在 R2 执行 `display ospf 1 mpls-te database`，可看到三台设备的 Router-id、四条有向链路和七条子网记录。实测开头如下。

~~~text
OSPF MPLS-TE Database
Ted
  Name                         : OSPF
  Key                          : 1
  Vertices Count               : 3
  Edges Count                  : 4
  Subnets Count                : 7
~~~

在 R2 执行 `ping -c 3 192.0.2.242`，实测 3 发 3 收。在 R3 的 OSPF 进程视图执行 `undo traffic-eng enable` 后提交，R3 查询显示以下状态，R1 的普通 OSPF 邻居仍保持 Full，R2 到 R3 的 IPv4 转发仍然可用。

~~~text
MPLS-TE database is not enabled
~~~

要重新发布 R3 的链路属性，在 R3 的 OSPF 进程视图执行 `traffic-eng enable` 并提交。保留接口的 `mpls te` 和进程的 `opaque-capability enable`。在 R2 复查 `display ospf 1 mpls-te database`，确认 R3 的 Router ID 和相应链路恢复。
