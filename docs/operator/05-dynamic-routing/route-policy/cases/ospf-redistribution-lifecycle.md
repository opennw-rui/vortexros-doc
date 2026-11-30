# OSPF 与 OSPFv3 重分发策略热改、撤销和恢复

## 拓扑与配置条件

![三台设备的区域和接口连接](ospf-redistribution-lifecycle.svg)

R1 发布本机 LoopBack61，R2 连接区域 0.0.0.1 与骨干区域，R3 从骨干学习该路由。三个 Router ID 依次为 192.0.2.2、192.0.2.1、192.0.2.3。各物理口已完成三层数据面配置，使用独立 Console。不要为同一目标另外配置静态路由或其他协议，避免它们掩盖策略撤销的效果。

先将区域 0.0.0.1 配置为 NSSA。OSPF 的外部路由由 Type-7 向区域内发布，再经边界转换为 Type-5；OSPFv3 同样需要有效的转发地址与可达下一跳。策略作用于直连重分发入口，不是接口报文过滤。

## 完整配置

以下为业务 CFG，按缩进录入，`#` 为分节符。三台设备分别提交；邻接完成后开始核对。

**R1**

```vortexros-config
route-policy F16-V4 permit node 10
 if-match cost 0
#
route-policy F16-V6 permit node 10
 if-match cost 0
#
ospf 1 router-id 192.0.2.2
 import-route direct route-policy F16-V4
 area 0.0.0.1
  nssa
#
ospfv3 1 router-id 192.0.2.2
 import-route direct route-policy F16-V6
 area 0.0.0.1
  nssa
#
interface Ethernet0
 ip address 198.18.60.2 255.255.255.252
 ipv6 enable
 ipv6 address 2001:db8:60::2 64
 ospf enable 1 area 0.0.0.1
 ospfv3 1 area 0.0.0.1
#
interface LoopBack61
 ip address 198.19.61.2 255.255.255.255
 ipv6 enable
 ipv6 address 2001:db8:61::2 128
#
return
```

**R2**

```vortexros-config
ospf 1 router-id 192.0.2.1
 area 0.0.0.1
  nssa
#
ospfv3 1 router-id 192.0.2.1
 area 0.0.0.1
  nssa
#
interface Ethernet0
 ip address 198.18.60.1 255.255.255.252
 ipv6 enable
 ipv6 address 2001:db8:60::1 64
 ospf enable 1 area 0.0.0.1
 ospfv3 1 area 0.0.0.1
#
interface Ethernet1
 ip address 198.18.62.1 255.255.255.252
 ipv6 enable
 ipv6 address 2001:db8:62::1 64
 ospf enable 1 area 0.0.0.0
 ospfv3 1 area 0.0.0.0
#
return
```

**R3**

```vortexros-config
ospf 1 router-id 192.0.2.3
#
ospfv3 1 router-id 192.0.2.3
#
interface Ethernet0
 ip address 198.18.62.2 255.255.255.252
 ipv6 enable
 ipv6 address 2001:db8:62::2 64
 ospf enable 1 area 0.0.0.0
 ospfv3 1 area 0.0.0.0
#
return
```

## 匹配与实际转发

直连路由的匹配度量为 0，两个策略当前均允许重分发。下面保留同一拓扑的实际查询值。R2 应有到 R1 的下一跳，R3 应经 R2；两处都要看到 OSPF 路由和实际回应。

**R2**

```text
<VortexROS> display ip routing-table 198.19.61.2 32
Route Flags: R - relay, D - download to fib, T - nexthop VPN instance, B - black hole route
-----------------------------------------------------------------------------------------------
Routing Table : default
         Destinations : 1         Routes : 1

Destination/Mask   Proto   Pre  Cost    Flags  NextHop          Interface       VPN-Instance

  198.19.61.2/32   OSPF    150  20        D    198.18.60.2      Ethernet0       default
```

**R2**

```text
<VortexROS> ping -c 3 198.19.61.2
PING 198.19.61.2 (198.19.61.2) 56(84) bytes of data.
64 bytes from 198.19.61.2: icmp_seq=1 ttl=64 time=1.42 ms
64 bytes from 198.19.61.2: icmp_seq=2 ttl=64 time=0.721 ms
64 bytes from 198.19.61.2: icmp_seq=3 ttl=64 time=0.682 ms

--- 198.19.61.2 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2043ms
rtt min/avg/max/mdev = 0.682/0.941/1.422/0.340 ms
```

**R2**

```text
<VortexROS> display ipv6 routing-table 2001:db8:61::2
Routing Table : default
         Destinations : 1         Routes : 1

Destination  : 2001:db8:61::2                          PrefixLength : 128
NextHop      : 2001:db8:60::2                          Preference   : 150
Cost         : 20                                      Protocol     : OSPF
RelayNextHop : 2001:db8:60::2                          Flags        : D
Interface    : Ethernet0                               VPN-Instance : default
```

**R2**

```text
<VortexROS> ping ipv6 -c 3 2001:db8:61::2
PING 2001:db8:61::2 (2001:db8:61::2) 56 data bytes
64 bytes from 2001:db8:61::2: icmp_seq=1 ttl=64 time=0.946 ms
64 bytes from 2001:db8:61::2: icmp_seq=2 ttl=64 time=1.01 ms
64 bytes from 2001:db8:61::2: icmp_seq=3 ttl=64 time=1.18 ms

--- 2001:db8:61::2 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2003ms
rtt min/avg/max/mdev = 0.946/1.044/1.175/0.096 ms
```

**R3**

```text
<VortexROS> display ip routing-table 198.19.61.2 32
Route Flags: R - relay, D - download to fib, T - nexthop VPN instance, B - black hole route
-----------------------------------------------------------------------------------------------
Routing Table : default
         Destinations : 1         Routes : 1

Destination/Mask   Proto   Pre  Cost    Flags  NextHop          Interface       VPN-Instance

  198.19.61.2/32   OSPF    150  20        D    198.18.62.1      Ethernet0       default
```

**R3**

```text
<VortexROS> ping -c 3 198.19.61.2
PING 198.19.61.2 (198.19.61.2) 56(84) bytes of data.
64 bytes from 198.19.61.2: icmp_seq=1 ttl=63 time=3.85 ms
64 bytes from 198.19.61.2: icmp_seq=2 ttl=63 time=0.966 ms
64 bytes from 198.19.61.2: icmp_seq=3 ttl=63 time=0.924 ms

--- 198.19.61.2 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2003ms
rtt min/avg/max/mdev = 0.924/1.912/3.846/1.367 ms
```

**R3**

```text
<VortexROS> display ipv6 routing-table 2001:db8:61::2
Routing Table : default
         Destinations : 1         Routes : 1

Destination  : 2001:db8:61::2                          PrefixLength : 128
NextHop      : fe80::5054:ff:fe56:1                    Preference   : 150
Cost         : 20                                      Protocol     : OSPF
RelayNextHop : fe80::5054:ff:fe56:1                    Flags        : D
Interface    : Ethernet0                               VPN-Instance : default
```

**R3**

```text
<VortexROS> ping ipv6 -c 3 2001:db8:61::2
PING 2001:db8:61::2 (2001:db8:61::2) 56 data bytes
64 bytes from 2001:db8:61::2: icmp_seq=1 ttl=63 time=1.16 ms
64 bytes from 2001:db8:61::2: icmp_seq=2 ttl=63 time=1.08 ms
64 bytes from 2001:db8:61::2: icmp_seq=3 ttl=63 time=1.03 ms

--- 2001:db8:61::2 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2003ms
rtt min/avg/max/mdev = 1.034/1.090/1.157/0.050 ms
```

## 热改为不匹配

R1 修改两个已被引用的策略，将条件改成 cost 1；不停止或重启 OSPF 服务。

```vortexros-config
route-policy F16-V4 permit node 10
 if-match cost 1
#
route-policy F16-V6 permit node 10
 if-match cost 1
#
return
```

提交后，原来的 cost 0 直连路由不再匹配。R3 查询同一目标，两族均不应再有该 OSPF 路径。此时原地址还在 R1，本地接口存在不能证明远端还应该保留路由。

**R3**

```text
<VortexROS> display ip routing-table 198.19.61.2 32
Route Flags: R - relay, D - download to fib, T - nexthop VPN instance, B - black hole route
-----------------------------------------------------------------------------------------------
Routing Table : default
         Destinations : 0         Routes : 0

Destination/Mask   Proto   Pre  Cost    Flags  NextHop          Interface       VPN-Instance
```

**R3**

```text
<VortexROS> display ipv6 routing-table 2001:db8:61::2
Routing Table : default
         Destinations : 0         Routes : 0
```

## 恢复及显式撤销重分发

在 R1 把两个策略改回 `if-match cost 0` 并提交，R3 路由和业务恢复：

**R3**

```text
<VortexROS> ping -c 3 198.19.61.2
PING 198.19.61.2 (198.19.61.2) 56(84) bytes of data.
64 bytes from 198.19.61.2: icmp_seq=1 ttl=63 time=1.10 ms
64 bytes from 198.19.61.2: icmp_seq=2 ttl=63 time=0.810 ms
64 bytes from 198.19.61.2: icmp_seq=3 ttl=63 time=0.826 ms

--- 198.19.61.2 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2062ms
rtt min/avg/max/mdev = 0.810/0.911/1.098/0.132 ms
```

**R3**

```text
<VortexROS> ping ipv6 -c 3 2001:db8:61::2
PING 2001:db8:61::2 (2001:db8:61::2) 56 data bytes
64 bytes from 2001:db8:61::2: icmp_seq=1 ttl=63 time=1.42 ms
64 bytes from 2001:db8:61::2: icmp_seq=2 ttl=63 time=1.23 ms
64 bytes from 2001:db8:61::2: icmp_seq=3 ttl=63 time=0.946 ms

--- 2001:db8:61::2 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2004ms
rtt min/avg/max/mdev = 0.946/1.198/1.423/0.195 ms
```

再在 R1 执行以下修改，显式撤销两个协议的直连重分发，保留邻接与原 LoopBack 地址：

```vortexros-config
ospf 1
 undo import-route direct
#
ospfv3 1
 undo import-route direct
#
return
```

提交后 R3 的实际结果如下。不能只查接口是否存在，必须查询之前发布的目标路由。

**R3**

```text
<VortexROS> display ip routing-table 198.19.61.2 32
Route Flags: R - relay, D - download to fib, T - nexthop VPN instance, B - black hole route
-----------------------------------------------------------------------------------------------
Routing Table : default
         Destinations : 0         Routes : 0

Destination/Mask   Proto   Pre  Cost    Flags  NextHop          Interface       VPN-Instance
```

**R3**

```text
<VortexROS> display ipv6 routing-table 2001:db8:61::2
Routing Table : default
         Destinations : 0         Routes : 0
```

## 普通区域对照与注意事项

本拓扑还将 R1、R2 的两个协议区域视图分别执行 `undo nssa`，保留区域号 0.0.0.1，形成普通区域；随后重新绑定策略，重复 cost 0 → cost 1 → cost 0 和显式撤销。两族同样完成路由撤销和业务恢复。普通区域恢复阶段的 R3 实际结果：

**R3**

```text
<VortexROS> ping -c 3 198.19.61.2
PING 198.19.61.2 (198.19.61.2) 56(84) bytes of data.
64 bytes from 198.19.61.2: icmp_seq=1 ttl=63 time=0.843 ms
64 bytes from 198.19.61.2: icmp_seq=2 ttl=63 time=0.927 ms
64 bytes from 198.19.61.2: icmp_seq=3 ttl=63 time=1.11 ms

--- 198.19.61.2 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2004ms
rtt min/avg/max/mdev = 0.843/0.959/1.109/0.111 ms
```

**R3**

```text
<VortexROS> ping ipv6 -c 3 2001:db8:61::2
PING 2001:db8:61::2 (2001:db8:61::2) 56 data bytes
64 bytes from 2001:db8:61::2: icmp_seq=1 ttl=63 time=0.991 ms
64 bytes from 2001:db8:61::2: icmp_seq=2 ttl=63 time=1.15 ms
64 bytes from 2001:db8:61::2: icmp_seq=3 ttl=63 time=1.14 ms

--- 2001:db8:61::2 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2003ms
rtt min/avg/max/mdev = 0.991/1.096/1.154/0.074 ms
```

- 本例按度量筛选直连路由，可能包含其他度量相同的直连前缀。生产配置应按业务需要进一步明确发布范围，不能原样开放所有直连重分发。
- 两个协议分别绑定同地址族策略；只改未被引用的策略，不会改变协议输出。
- 撤销重分发不会关闭 OSPF 邻接，也不删除本机 LoopBack。检查目标路由与业务，不把邻居仍为 Full 误认为撤销失败。
- 区域类型必须在区域内设备保持一致。变更会影响外部路由传播，先准备独立管理入口，再安排切换。
