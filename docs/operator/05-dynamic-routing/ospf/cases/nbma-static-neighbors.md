---
nav_title: NBMA 静态邻居
---

# NBMA 静态邻居

## 拓扑与配置条件

![R1 和 R2 通过 Ethernet0 互联](nbma-static-neighbors.svg)

R1、R2 的 Ethernet0 直连。两端 OSPFv2 使用 NBMA 和区域 0。OSPFv3 在同一链路使用点到点网络，便于独立验证 IPv6 路由。R1 通告 LoopBack227 的双栈地址。配置前确认两端接口可互通，保持 OSPFv2 的 Hello 和 Dead 间隔一致。

## 完整配置

R1

```vortexros-config
ospf 1
 router-id 227.0.0.1
 peer 198.18.227.2 dr-priority 20
#
ospfv3 1
 router-id 227.0.0.1
#
interface Ethernet0
 ip address 198.18.227.1 255.255.255.0
 ipv6 enable
 ipv6 address 2001:db8:254::1 64
 ospf enable 1 area 0.0.0.0
 ospf network-type nbma
 ospf timer hello 1
 ospf timer dead 4
 ospf dr-priority 50
 ospfv3 1 area 0.0.0.0
 ospfv3 network-type p2p
#
interface LoopBack227
 ip address 192.0.2.227 255.255.255.255
 ipv6 enable
 ipv6 address 2001:db8:227::1 128
 ospf enable 1 area 0.0.0.0
 ospfv3 1 area 0.0.0.0
#
return
```

R2

```vortexros-config
ospf 1
 router-id 227.0.0.2
 peer 198.18.227.1 dr-priority 20
#
ospfv3 1
 router-id 227.0.0.2
#
interface Ethernet0
 ip address 198.18.227.2 255.255.255.0
 ipv6 enable
 ipv6 address 2001:db8:254::2 64
 ospf enable 1 area 0.0.0.0
 ospf network-type nbma
 ospf timer hello 1
 ospf timer dead 4
 ospf dr-priority 20
 ospfv3 1 area 0.0.0.0
 ospfv3 network-type p2p
#
return
```

提交两端配置。

## 验证邻接与转发

在 R2 执行以下查询。实测中 R1 邻接为 Full，远端 IPv4 环回经 Ethernet0 学习。

```text
<VortexROS> display ospf 1 peer
OSPF Process 1 with Router ID 227.0.0.2
                 Neighbors

 Area 0 interface 198.18.227.2(Ethernet0)'s neighbors
 Router ID: 227.0.0.1          Address: 198.18.227.1
   State: Full  Priority: 50
   Dead timer due in 3.203s
   Neighbor is up for 4.796s

<VortexROS> display ospf 1 routing
OSPF Process 1 with Router ID 227.0.0.2
                  Routing Tables
 -------------------------------------------------------------------------------
 Destination/Mask    Cost  Type       NextHop         AdvRouter       Area
 192.0.2.227/32      1     N          198.18.227.1    227.0.0.1       0.0.0.0 (Ethernet0)
 198.18.227.0/24     1     N          -               -               0.0.0.0 (Ethernet0)
 -------------------------------------------------------------------------------
 Total Routes: 2
```

从 R2 探测 R1 的双栈环回，以下为实测统计。

```text
<VortexROS> ping -c 3 192.0.2.227
3 packets transmitted, 3 received, 0% packet loss, time 2032ms

<VortexROS> ping ipv6 -c 3 2001:db8:227::1
3 packets transmitted, 3 received, 0% packet loss, time 2034ms
```

## 撤销静态邻居

在两端的 OSPF 进程视图使用 `undo peer` 加对端 IPv4 地址，分别提交。用 `display current-configuration` 检查静态邻居条目已消失。已有邻接可能继续交换 Hello。待两端 OSPFv2 接口重新启用时，未配置静态邻居的链路无法从空状态建立邻接。补回静态邻居后，用 `display ospf 1 peer` 确认恢复 Full。
