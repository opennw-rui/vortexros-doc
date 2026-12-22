---
nav_title: 使用接口命令激活 OSPF
---

# 使用接口命令激活 OSPF

## 拓扑与配置条件

![R1 与 R2 的设备互联](example-2.svg)

GE0/0/1 为点到点 OSPF 链路，LoopBack0 发布各自的业务地址。同一进程使用接口激活方式，不再配置 network。已完成[数据面激活](../../../../installation/05-vpp-startup.md)，两端使用独立 Console 管理；不要把正在使用的管理接口加入本例聚合或桥域。

## 完整配置

分别在系统视图录入以下配置，执行 `commit`、`return`，验证后再 `save`。

**R1**

```vortexros-config
interface GE0/0/1
 ip address 192.0.2.1 255.255.255.0
 ipv6 enable
 ipv6 address 2001:db8:12::1 64
#
interface LoopBack0
 ip address 198.51.100.1 255.255.255.255
#
ospf 1 router-id 198.51.100.1
#
interface GE0/0/1
 ospf enable 1 area 0.0.0.0
 ospf network-type p2p
 ospf cost 10
#
interface LoopBack0
 ospf enable 1 area 0.0.0.0
#
return
```

**R2**

```vortexros-config
interface GE0/0/1
 ip address 192.0.2.2 255.255.255.0
 ipv6 enable
 ipv6 address 2001:db8:12::2 64
#
interface LoopBack0
 ip address 198.51.100.2 255.255.255.255
#
ospf 1 router-id 198.51.100.2
#
interface GE0/0/1
 ospf enable 1 area 0.0.0.0
 ospf network-type p2p
 ospf cost 10
#
interface LoopBack0
 ospf enable 1 area 0.0.0.0
#
return
```

## Display 与业务实测结果

以下为查询节选。

**R1**

```text
<VortexROS> ping -c 3 198.51.100.2
PING 198.51.100.2 (198.51.100.2) 56(84) bytes of data.
64 bytes from 198.51.100.2: icmp_seq=1 ttl=64 time=1.62 ms
64 bytes from 198.51.100.2: icmp_seq=2 ttl=64 time=0.913 ms
64 bytes from 198.51.100.2: icmp_seq=3 ttl=64 time=0.825 ms

--- 198.51.100.2 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2003ms
rtt min/avg/max/mdev = 0.825/1.117/1.615/0.353 ms
```

**R2**

```text
<VortexROS> ping -c 3 198.51.100.1
PING 198.51.100.1 (198.51.100.1) 56(84) bytes of data.
64 bytes from 198.51.100.1: icmp_seq=1 ttl=64 time=0.483 ms
64 bytes from 198.51.100.1: icmp_seq=2 ttl=64 time=0.638 ms
64 bytes from 198.51.100.1: icmp_seq=3 ttl=64 time=0.650 ms

--- 198.51.100.1 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2069ms
rtt min/avg/max/mdev = 0.483/0.590/0.650/0.076 ms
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
   Area: 0.0.0.0         Cost: 10       State: Point-To-Point
   Type: POINTOPOINT     Priority: 1     MTU: 1500
   Timers: Hello 10s, Dead 40s, Retransmit 5s
   Neighbor Count: 1, Adjacent Neighbor Count: 1
```

简表的第三列是 `Last Progress`，邻居标识列为 `Neighbor ID`。

**R1**

```text
<VortexROS> display ospf 1 peer brief
OSPF Process 1 with Router ID 198.51.100.1
 VPN-Instance : default
----------------------------------------------------------------------------------------------------
 Area Id         Pri   Last Progress   Dead Time       Interface         Neighbor ID      State

 0.0.0.0         1     21.102s         39.040s         GE0/0/1           198.51.100.2     Full
----------------------------------------------------------------------------------------------------
 Total Peer(s):     1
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

 198.51.100.2/32   OSPF    10   10        D    192.0.2.2        GE0/0/1         default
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
   Area: 0.0.0.0         Cost: 10       State: Point-To-Point
   Type: POINTOPOINT     Priority: 1     MTU: 1500
   Timers: Hello 10s, Dead 40s, Retransmit 5s
   Neighbor Count: 1, Adjacent Neighbor Count: 1
```

**R2**

```text
<VortexROS> display ospf 1 peer brief
OSPF Process 1 with Router ID 198.51.100.2
 VPN-Instance : default
----------------------------------------------------------------------------------------------------
 Area Id         Pri   Last Progress   Dead Time       Interface         Neighbor ID      State

 0.0.0.0         1     21.230s         38.766s         GE0/0/1           198.51.100.1     Full
----------------------------------------------------------------------------------------------------
 Total Peer(s):     1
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

 198.51.100.1/32   OSPF    10   10        D    192.0.2.1        GE0/0/1         default
```

## 撤销与注意事项

撤销本例协议或接口功能后提交，重新查询同一邻居、路由或地址。先解除仍在引用的对象，再删除接口或 VPN。不要用进程已运行替代路由和实际业务验证。
