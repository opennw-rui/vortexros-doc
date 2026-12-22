---
nav_title: 在管理 VPN 内建立独立 OSPF 邻居
---


# 在管理 VPN 内建立独立 OSPF 邻居

## 拓扑

![R1、R2 的设备互联](vpn-adjacency.svg)

## 配置条件

为每台路由器选独立的 Router ID。检查链路地址、区域、网络类型和计时两端一致。

沿用 [Area 0 邻接案例](area-zero-adjacency.md) 的物理连线。在独立配置中把两个接口都放入 BLUE，进程改为 2，区域改为 0.0.0.200。

## 配置步骤

两台设备分别在系统视图录入各自的配置片段，退出功能视图后提交。

**R1**

```vortexros-config
ip vpn-instance BLUE
 ipv4-family
#
ospf 2 router-id 198.51.100.1 vpn-instance BLUE
 area 0.0.0.200
#
interface GE0/0/1
 ip bind vpn BLUE
 ip address 192.0.2.1 255.255.255.0
 ospf enable 2 area 0.0.0.200
 ospf network-type p2p
#
interface LoopBack 0
 ip bind vpn BLUE
 ip address 198.51.100.1 255.255.255.255
 ospf enable 2 area 0.0.0.200
#
return
```

**R2**

```vortexros-config
ip vpn-instance BLUE
 ipv4-family
#
ospf 2 router-id 198.51.100.2 vpn-instance BLUE
 area 0.0.0.200
#
interface GE0/0/1
 ip bind vpn BLUE
 ip address 192.0.2.2 255.255.255.0
 ospf enable 2 area 0.0.0.200
 ospf network-type p2p
#
interface LoopBack 0
 ip bind vpn BLUE
 ip address 198.51.100.2 255.255.255.255
 ospf enable 2 area 0.0.0.200
#
return
```

## 验证方法

```vortexros-cli
display ospf 2 peer brief
display ip routing-table vpn-instance BLUE protocol ospf
```

进程 2 中邻居达到 Full。远端环回应出现在 BLUE 路由表。从 R1 执行 `ping -vpn-instance BLUE 198.51.100.2` 检查。




## 对应配置的实测结果

### 配置后

简表的第三列是 `Last Progress`，邻居标识列为 `Neighbor ID`。

**R1**

```text
<VortexROS> display ospf 2 peer brief
OSPF Process 2 with Router ID 198.51.100.1
 VPN-Instance : BLUE
----------------------------------------------------------------------------------------------------
 Area Id         Pri   Last Progress   Dead Time       Interface         Neighbor ID      State

 0.0.0.200       1     7.748s          32.245s         GE0/0/1           198.51.100.2     Full
----------------------------------------------------------------------------------------------------
 Total Peer(s):     1
```

**R1**

```text
<VortexROS> display ip routing-table vpn-instance BLUE 198.51.100.2 32
Route Flags: R - relay, D - download to fib, T - nexthop VPN instance, B - black hole route
-----------------------------------------------------------------------------------------------
Routing Table : BLUE
         Destinations : 1         Routes : 1

Destination/Mask   Proto   Pre  Cost    Flags  NextHop          Interface       VPN-Instance

 198.51.100.2/32   OSPF    10   1         D    192.0.2.2        GE0/0/1         BLUE
```

**R1**

```text
<VortexROS> display ip routing-table vpn-instance BLUE protocol ospf
Route Flags: R - relay, D - download to fib, T - nexthop VPN instance, B - black hole route
-----------------------------------------------------------------------------------------------
Routing Table : BLUE
         Destinations : 1        Routes : 1        Configured Routes : 1

OSPF routing table status : <Active>
         Destinations : 1        Routes : 1

Destination/Mask   Proto   Pre  Cost    Flags  NextHop          Interface       VPN-Instance

 198.51.100.2/32   OSPF    10   1         D    192.0.2.2        GE0/0/1         BLUE
```

**R1**

```text
<VortexROS> ping -vpn-instance BLUE -c 3 198.51.100.2
PING 198.51.100.2 (198.51.100.2) 56(84) bytes of data.
64 bytes from 198.51.100.2: icmp_seq=1 ttl=64 time=0.937 ms
64 bytes from 198.51.100.2: icmp_seq=2 ttl=64 time=0.639 ms
64 bytes from 198.51.100.2: icmp_seq=3 ttl=64 time=0.916 ms

--- 198.51.100.2 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2026ms
rtt min/avg/max/mdev = 0.639/0.830/0.937/0.135 ms
```

**R2**

```text
<VortexROS> display ospf 2 peer brief
OSPF Process 2 with Router ID 198.51.100.2
 VPN-Instance : BLUE
----------------------------------------------------------------------------------------------------
 Area Id         Pri   Last Progress   Dead Time       Interface         Neighbor ID      State

 0.0.0.200       1     7.712s          32.498s         GE0/0/1           198.51.100.1     Full
----------------------------------------------------------------------------------------------------
 Total Peer(s):     1
```

**R2**

```text
<VortexROS> display ip routing-table vpn-instance BLUE 198.51.100.1 32
Route Flags: R - relay, D - download to fib, T - nexthop VPN instance, B - black hole route
-----------------------------------------------------------------------------------------------
Routing Table : BLUE
         Destinations : 1         Routes : 1

Destination/Mask   Proto   Pre  Cost    Flags  NextHop          Interface       VPN-Instance

 198.51.100.1/32   OSPF    10   1         D    192.0.2.1        GE0/0/1         BLUE
```

**R2**

```text
<VortexROS> display ip routing-table vpn-instance BLUE protocol ospf
Route Flags: R - relay, D - download to fib, T - nexthop VPN instance, B - black hole route
-----------------------------------------------------------------------------------------------
Routing Table : BLUE
         Destinations : 1        Routes : 1        Configured Routes : 1

OSPF routing table status : <Active>
         Destinations : 1        Routes : 1

Destination/Mask   Proto   Pre  Cost    Flags  NextHop          Interface       VPN-Instance

 198.51.100.1/32   OSPF    10   1         D    192.0.2.1        GE0/0/1         BLUE
```

**R2**

```text
<VortexROS> ping -vpn-instance BLUE -c 3 198.51.100.1
PING 198.51.100.1 (198.51.100.1) 56(84) bytes of data.
64 bytes from 198.51.100.1: icmp_seq=1 ttl=64 time=2.49 ms
64 bytes from 198.51.100.1: icmp_seq=2 ttl=64 time=0.792 ms
64 bytes from 198.51.100.1: icmp_seq=3 ttl=64 time=0.943 ms

--- 198.51.100.1 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2061ms
rtt min/avg/max/mdev = 0.792/1.409/2.492/0.768 ms
```

## 撤销与复查

在同一拓扑撤销本例进程或接口上的协议引用后提交，重新查询远端路由与实际业务。需要保留连通性时先准备其他路由；接口或 VPN 仍被其他业务引用时，不随协议一起删除。
