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
interface Ethernet 0
 ip binding vpn-instance BLUE
 ip address 192.0.2.1 255.255.255.0
 ospf enable 2 area 0.0.0.200
 ospf network-type p2p
#
interface LoopBack 0
 ip binding vpn-instance BLUE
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
interface Ethernet 0
 ip binding vpn-instance BLUE
 ip address 192.0.2.2 255.255.255.0
 ospf enable 2 area 0.0.0.200
 ospf network-type p2p
#
interface LoopBack 0
 ip binding vpn-instance BLUE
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

以下节选对应上面两台设备的配置，使用 VortexROS 0.1.0-dev（integrated-r20）。地址与端口未作替换；时间、计数和动态学习结果会随实际环境变化。

**R1**

```text
<VortexROS> display ospf 2 peer brief
OSPF Process 2 with Router ID 198.51.100.1
                  Peer Statistic Information
 ---------------------------------------------------------------------------------------------
 Area Id    Pri   Up Time        Dead Time       Interface         Neighbor id      State

 0.0.0.200  1     9.506s         30.492s         Ethernet0         198.51.100.2     Init
 ---------------------------------------------------------------------------------------------
 Total Peer(s):     1
```

**R1**

```text
<VortexROS> display ip routing-table vpn-instance BLUE protocol ospf
Route Flags: R - relay, D - download to fib, T - nexthop VPN instance, B - black hole route
-----------------------------------------------------------------------------------------------
Routing Table : BLUE
         Destinations : 0        Routes : 0        Configured Routes : 0

OSPF routing table status : <Active>
         Destinations : 0        Routes : 0

Destination/Mask   Proto   Pre  Cost    Flags  NextHop          Interface       VPN-Instance
```

**R2**

```text
<VortexROS> display ospf 2 peer brief
OSPF Process 2 with Router ID 198.51.100.2
                  Peer Statistic Information
 ---------------------------------------------------------------------------------------------
 Area Id    Pri   Up Time        Dead Time       Interface         Neighbor id      State

 0.0.0.200  1     1.063s         38.934s         Ethernet0         198.51.100.1     Full
 ---------------------------------------------------------------------------------------------
 Total Peer(s):     1
```

**R2**

```text
<VortexROS> display ip routing-table vpn-instance BLUE protocol ospf
Route Flags: R - relay, D - download to fib, T - nexthop VPN instance, B - black hole route
-----------------------------------------------------------------------------------------------
Routing Table : BLUE
         Destinations : 0        Routes : 0        Configured Routes : 0

OSPF routing table status : <Active>
         Destinations : 0        Routes : 0

Destination/Mask   Proto   Pre  Cost    Flags  NextHop          Interface       VPN-Instance
```
