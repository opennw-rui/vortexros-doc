---
nav_title: 两台设备建立 Area 0 邻接
---


# 两台设备建立 Area 0 邻接

## 拓扑

![R1、R2 的设备互联](area-zero-adjacency.svg)

## 配置条件

为每台路由器选独立的 Router ID。检查链路地址、区域、网络类型和计时两端一致。

R1 GE0/0/1 192.0.2.1/24 直连 R2 GE0/0/1 192.0.2.2/24。两端通告各自 LoopBack0 的 198.51.100.1/32 和 198.51.100.2/32。

## 配置步骤

两台设备分别在系统视图录入各自的配置片段，退出功能视图后提交。

**R1**

```vortexros-config
ospf 1 router-id 198.51.100.1
 area 0.0.0.0
#
interface GE0/0/1
 ip address 192.0.2.1 255.255.255.0
 ospf enable 1 area 0.0.0.0
 ospf network-type p2p
#
interface LoopBack 0
 ip address 198.51.100.1 255.255.255.255
 ospf enable 1 area 0.0.0.0
#
return
```

**R2**

```vortexros-config
ospf 1 router-id 198.51.100.2
 area 0.0.0.0
#
interface GE0/0/1
 ip address 192.0.2.2 255.255.255.0
 ospf enable 1 area 0.0.0.0
 ospf network-type p2p
#
interface LoopBack 0
 ip address 198.51.100.2 255.255.255.255
 ospf enable 1 area 0.0.0.0
#
return
```

## 验证方法

简表的第三列是 `Last Progress`，邻居标识列为 `Neighbor ID`。

```vortexros-cli
display ospf 1 peer brief
display ospf 1 interface
display ip routing-table protocol ospf
```

两端 Area 均为 0.0.0.0，邻居为 Full。R1 应看到 198.51.100.2/32 的 OSPF 路由，下一跳为 192.0.2.2。R2 应看到相反方向的路由。从 R1 ping 198.51.100.2 核对转发。

## 对应配置的实测结果

以下为两台设备的查询节选。

**R1**

```text
<VortexROS> ping -c 3 198.51.100.2
PING 198.51.100.2 (198.51.100.2) 56(84) bytes of data.
64 bytes from 198.51.100.2: icmp_seq=1 ttl=64 time=2.59 ms
64 bytes from 198.51.100.2: icmp_seq=2 ttl=64 time=3.74 ms
64 bytes from 198.51.100.2: icmp_seq=3 ttl=64 time=0.497 ms

--- 198.51.100.2 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2003ms
rtt min/avg/max/mdev = 0.497/2.274/3.738/1.341 ms
```

**R2**

```text
<VortexROS> ping -c 3 198.51.100.1
PING 198.51.100.1 (198.51.100.1) 56(84) bytes of data.
64 bytes from 198.51.100.1: icmp_seq=1 ttl=64 time=1.04 ms
64 bytes from 198.51.100.1: icmp_seq=2 ttl=64 time=0.953 ms
64 bytes from 198.51.100.1: icmp_seq=3 ttl=64 time=0.748 ms

--- 198.51.100.1 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2003ms
rtt min/avg/max/mdev = 0.748/0.913/1.038/0.121 ms
```

**R1**

```text
<VortexROS> display ospf 1 peer brief
OSPF Process 1 with Router ID 198.51.100.1
 VPN-Instance : default
----------------------------------------------------------------------------------------------------
 Area Id         Pri   Last Progress   Dead Time       Interface         Neighbor ID      State

 0.0.0.0         1     9.725s          30.306s         GE0/0/1           198.51.100.2     Full
----------------------------------------------------------------------------------------------------
 Total Peer(s):     1
```

**R1**

```text
<VortexROS> display ospf 1 interface

         OSPF Process 1 with Router ID 198.51.100.1

 Interface: 198.51.100.1 (LoopBack0)
   Area: 0.0.0.0         Cost: 0        State: Loopback
   Type: LOOPBACK        Priority: 0     MTU: 1500
   Timers: Hello 10s, Dead 40s, Retransmit 5s
   Neighbor Count: 0, Adjacent Neighbor Count: 0

 Interface: 192.0.2.1 (GE0/0/1)
   Area: 0.0.0.0         Cost: 1        State: Point-To-Point
   Type: POINTOPOINT     Priority: 1     MTU: 1500
   Timers: Hello 10s, Dead 40s, Retransmit 5s
   Neighbor Count: 1, Adjacent Neighbor Count: 1
```

**R1**

```text
<VortexROS> display ip routing-table protocol ospf
Route Flags: R - relay, D - download to fib, T - nexthop VPN instance, B - black hole route
-----------------------------------------------------------------------------------------------
Routing Table : default
         Destinations : 1        Routes : 1        Configured Routes : 1

OSPF routing table status : <Active>
         Destinations : 1        Routes : 1

Destination/Mask   Proto   Pre  Cost    Flags  NextHop          Interface       VPN-Instance

 198.51.100.2/32   OSPF    10   1         D    192.0.2.2        GE0/0/1         default
```

**R2**

```text
<VortexROS> display ospf 1 peer brief
OSPF Process 1 with Router ID 198.51.100.2
 VPN-Instance : default
----------------------------------------------------------------------------------------------------
 Area Id         Pri   Last Progress   Dead Time       Interface         Neighbor ID      State

 0.0.0.0         1     9.731s          30.262s         GE0/0/1           198.51.100.1     Full
----------------------------------------------------------------------------------------------------
 Total Peer(s):     1
```

**R2**

```text
<VortexROS> display ospf 1 interface

         OSPF Process 1 with Router ID 198.51.100.2

 Interface: 198.51.100.2 (LoopBack0)
   Area: 0.0.0.0         Cost: 0        State: Loopback
   Type: LOOPBACK        Priority: 0     MTU: 1500
   Timers: Hello 10s, Dead 40s, Retransmit 5s
   Neighbor Count: 0, Adjacent Neighbor Count: 0

 Interface: 192.0.2.2 (GE0/0/1)
   Area: 0.0.0.0         Cost: 1        State: Point-To-Point
   Type: POINTOPOINT     Priority: 1     MTU: 1500
   Timers: Hello 10s, Dead 40s, Retransmit 5s
   Neighbor Count: 1, Adjacent Neighbor Count: 1
```

**R2**

```text
<VortexROS> display ip routing-table protocol ospf
Route Flags: R - relay, D - download to fib, T - nexthop VPN instance, B - black hole route
-----------------------------------------------------------------------------------------------
Routing Table : default
         Destinations : 1        Routes : 1        Configured Routes : 1

OSPF routing table status : <Active>
         Destinations : 1        Routes : 1

Destination/Mask   Proto   Pre  Cost    Flags  NextHop          Interface       VPN-Instance

 198.51.100.1/32   OSPF    10   1         D    192.0.2.1        GE0/0/1         default
```
