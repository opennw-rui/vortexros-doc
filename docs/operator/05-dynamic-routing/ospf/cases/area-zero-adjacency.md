---
nav_title: 两台设备建立 Area 0 邻接
---


# 两台设备建立 Area 0 邻接

## 拓扑

![R1、R2 的设备互联](area-zero-adjacency.svg)

## 配置条件

为每台路由器选独立的 Router ID。检查链路地址、区域、网络类型和计时两端一致。

R1 Ethernet0 192.0.2.1/24 直连 R2 Ethernet0 192.0.2.2/24。两端通告各自 LoopBack0 的 198.51.100.1/32 和 198.51.100.2/32。

## 配置步骤

两台设备分别在系统视图录入各自的配置片段，退出功能视图后提交。

**R1**

```vortexros-config
ospf 1 router-id 198.51.100.1
 area 0.0.0.0
#
interface Ethernet 0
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
interface Ethernet 0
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

```vortexros-cli
display ospf 1 peer brief
display ospf 1 interface
display ip routing-table protocol ospf
```

两端 Area 均为 0.0.0.0，邻居为 Full。R1 应看到 198.51.100.2/32 的 OSPF 路由，下一跳为 192.0.2.2。R2 应看到相反方向的路由。从 R1 ping 198.51.100.2 核对转发。

## 对应配置的实测结果

以下节选对应上面两台设备的配置，使用 VortexROS 0.1.0-dev（integrated-r20）。地址与端口未作替换；时间、计数和动态学习结果会随实际环境变化。

**R1**

```text
<VortexROS> ping -c 3 198.51.100.2
PING 198.51.100.2 (198.51.100.2) 56(84) bytes of data.
64 bytes from 198.51.100.2: icmp_seq=1 ttl=64 time=0.710 ms
64 bytes from 198.51.100.2: icmp_seq=2 ttl=64 time=0.760 ms
64 bytes from 198.51.100.2: icmp_seq=3 ttl=64 time=0.774 ms

--- 198.51.100.2 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2070ms
rtt min/avg/max/mdev = 0.710/0.748/0.774/0.027 ms
```

**R2**

```text
<VortexROS> ping -c 3 198.51.100.1
PING 198.51.100.1 (198.51.100.1) 56(84) bytes of data.
64 bytes from 198.51.100.1: icmp_seq=1 ttl=64 time=0.834 ms
64 bytes from 198.51.100.1: icmp_seq=2 ttl=64 time=0.608 ms
64 bytes from 198.51.100.1: icmp_seq=3 ttl=64 time=0.718 ms

--- 198.51.100.1 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2038ms
rtt min/avg/max/mdev = 0.608/0.720/0.834/0.092 ms
```

**R1**

```text
<VortexROS> display ospf 1 peer brief
OSPF Process 1 with Router ID 198.51.100.1
                  Peer Statistic Information
 ---------------------------------------------------------------------------------------------
 Area Id    Pri   Up Time        Dead Time       Interface         Neighbor id      State

 0.0.0.0    1     11.557s        38.439s         Ethernet0         198.51.100.2     Full
 ---------------------------------------------------------------------------------------------
 Total Peer(s):     1
```

**R1**

```text
<VortexROS> display ospf 1 interface
OSPF Process 1 with Router ID 198.51.100.1

 Interface: 192.0.2.1 (Ethernet0)
   Area: 0.0.0.0         Cost: 10       State: Point-To-Point
   Type: POINTOPOINT     Priority: 1     MTU: 1500
   Timers: Hello 10s, Dead 40s, Retransmit 5s
   Neighbor Count: 1, Adjacent Neighbor Count: 1

 Interface: 198.51.100.1 (LoopBack0)
   Area: 0.0.0.0         Cost: 10       State: Loopback
   Type: LOOPBACK        Priority: 0     MTU: 1500
   Timers: Hello 10s, Dead 40s, Retransmit 5s
   Neighbor Count: 0, Adjacent Neighbor Count: 0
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

 198.51.100.2/32   OSPF    10   20        D    192.0.2.2        Ethernet0       default
```

**R2**

```text
<VortexROS> display ospf 1 peer brief
OSPF Process 1 with Router ID 198.51.100.2
                  Peer Statistic Information
 ---------------------------------------------------------------------------------------------
 Area Id    Pri   Up Time        Dead Time       Interface         Neighbor id      State

 0.0.0.0    1     13.846s        36.256s         Ethernet0         198.51.100.1     Full
 ---------------------------------------------------------------------------------------------
 Total Peer(s):     1
```

**R2**

```text
<VortexROS> display ospf 1 interface
OSPF Process 1 with Router ID 198.51.100.2

 Interface: 192.0.2.2 (Ethernet0)
   Area: 0.0.0.0         Cost: 10       State: Point-To-Point
   Type: POINTOPOINT     Priority: 1     MTU: 1500
   Timers: Hello 10s, Dead 40s, Retransmit 5s
   Neighbor Count: 1, Adjacent Neighbor Count: 1

 Interface: 198.51.100.2 (LoopBack0)
   Area: 0.0.0.0         Cost: 10       State: Loopback
   Type: LOOPBACK        Priority: 0     MTU: 1500
   Timers: Hello 10s, Dead 40s, Retransmit 5s
   Neighbor Count: 0, Adjacent Neighbor Count: 0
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

 198.51.100.1/32   OSPF    10   20        D    192.0.2.1        Ethernet0       default
```
