---
nav_title: 使用接口命令激活 OSPF
---

# 使用接口命令激活 OSPF

## 拓扑与配置条件

![R1 与 R2 的设备互联](example-2.svg)

Ethernet0 为点到点 OSPF 链路，LoopBack0 发布各自的业务地址。同一进程使用接口激活方式，不再配置 network。已完成[数据面激活](../../../../installation/05-vpp-startup.md)，两端使用独立 Console 管理；不要把正在使用的管理接口加入本例聚合或桥域。

## 完整配置

分别在系统视图录入以下配置，执行 `commit`、`return`，验证后再 `save`。

**R1**

```vortexros-config
interface Ethernet0
 ip address 192.0.2.1 255.255.255.0
 ipv6 enable
 ipv6 address 2001:db8:12::1 64
#
interface LoopBack0
 ip address 198.51.100.1 255.255.255.255
#
ospf 1 router-id 198.51.100.1
#
interface Ethernet0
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
interface Ethernet0
 ip address 192.0.2.2 255.255.255.0
 ipv6 enable
 ipv6 address 2001:db8:12::2 64
#
interface LoopBack0
 ip address 198.51.100.2 255.255.255.255
#
ospf 1 router-id 198.51.100.2
#
interface Ethernet0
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

以下节选来自上述配置的 integrated-r20 实测。端口与地址未替换，动态计时和计数以自己的设备为准。

**R1**

```text
<VortexROS> ping -c 3 198.51.100.2
PING 198.51.100.2 (198.51.100.2) 56(84) bytes of data.
64 bytes from 198.51.100.2: icmp_seq=1 ttl=64 time=0.997 ms
64 bytes from 198.51.100.2: icmp_seq=2 ttl=64 time=0.722 ms
64 bytes from 198.51.100.2: icmp_seq=3 ttl=64 time=0.676 ms

--- 198.51.100.2 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2049ms
rtt min/avg/max/mdev = 0.676/0.798/0.997/0.141 ms
```

**R2**

```text
<VortexROS> ping -c 3 198.51.100.1
PING 198.51.100.1 (198.51.100.1) 56(84) bytes of data.
64 bytes from 198.51.100.1: icmp_seq=1 ttl=64 time=2.23 ms
64 bytes from 198.51.100.1: icmp_seq=2 ttl=64 time=0.615 ms
64 bytes from 198.51.100.1: icmp_seq=3 ttl=64 time=0.701 ms

--- 198.51.100.1 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2019ms
rtt min/avg/max/mdev = 0.615/1.181/2.227/0.740 ms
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
<VortexROS> display ospf 1 peer brief
OSPF Process 1 with Router ID 198.51.100.1
                  Peer Statistic Information
 ---------------------------------------------------------------------------------------------
 Area Id    Pri   Up Time        Dead Time       Interface         Neighbor id      State

 0.0.0.0    1     12.193s        37.844s         Ethernet0         198.51.100.2     Full
 ---------------------------------------------------------------------------------------------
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

 198.51.100.2/32   OSPF    10   20        D    192.0.2.2        Ethernet0       default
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
<VortexROS> display ospf 1 peer brief
OSPF Process 1 with Router ID 198.51.100.2
                  Peer Statistic Information
 ---------------------------------------------------------------------------------------------
 Area Id    Pri   Up Time        Dead Time       Interface         Neighbor id      State

 0.0.0.0    1     14.469s        35.529s         Ethernet0         198.51.100.1     Full
 ---------------------------------------------------------------------------------------------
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

 198.51.100.1/32   OSPF    10   20        D    192.0.2.1        Ethernet0       default
```

## 撤销与注意事项

撤销本例协议或接口功能后提交，重新查询同一邻居、路由或地址。先解除仍在引用的对象，再删除接口或 VPN。不要用进程已运行替代路由和实际业务验证。
