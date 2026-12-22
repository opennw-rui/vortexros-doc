---
nav_title: OSPFv3 联动 BFD
---


# OSPFv3 联动 BFD

## 拓扑

![R1、R2 的设备互联](example-4.svg)

## 配置条件

确保两端已经具有可用的三层路径。按链路条件确定计时及检测次数。

R1、R2 的 GE0/0/1 直连作为主链路，使用 2001:db8:12::/64、OSPFv3 cost 10 和动态 BFD；GE0/0/2 直连作为备用链路，使用 2001:db8:13::/64、cost 100。两条链路均为 p2p，先确认两组邻接均 Full，再测试主链路关闭、备用转发、主链路恢复与 BFD 撤销。

## 配置步骤

两台设备分别在系统视图录入各自的配置片段，退出功能视图后提交。

**R1**

```vortexros-config
bfd
#
ospfv3 1 router-id 198.51.100.1
 area 0.0.0.0
#
interface GE0/0/1
 ipv6 enable
 ipv6 address 2001:db8:12::1 64
 ospfv3 1 area 0.0.0.0
 ospfv3 network-type p2p
 ospfv3 cost 10
 ospfv3 bfd enable
 ospfv3 bfd min-tx-interval 300 min-rx-interval 300
#
interface LoopBack 0
 ipv6 enable
 ipv6 address 2001:db8:1::1 128
 ospfv3 1 area 0.0.0.0
#
interface GE0/0/2
 ipv6 enable
 ipv6 address 2001:db8:13::1 64
 ospfv3 1 area 0.0.0.0
 ospfv3 network-type p2p
 ospfv3 cost 100
#
return
```

**R2**

```vortexros-config
bfd
#
ospfv3 1 router-id 198.51.100.2
 area 0.0.0.0
#
interface GE0/0/1
 ipv6 enable
 ipv6 address 2001:db8:12::2 64
 ospfv3 1 area 0.0.0.0
 ospfv3 network-type p2p
 ospfv3 cost 10
 ospfv3 bfd enable
 ospfv3 bfd min-tx-interval 300 min-rx-interval 300
#
interface LoopBack 0
 ipv6 enable
 ipv6 address 2001:db8:2::1 128
 ospfv3 1 area 0.0.0.0
#
interface GE0/0/2
 ipv6 enable
 ipv6 address 2001:db8:13::2 64
 ospfv3 1 area 0.0.0.0
 ospfv3 network-type p2p
 ospfv3 cost 100
#
return
```

## 验证方法

```vortexros-cli
display bfd session all
display ospfv3 1 peer brief
display ipv6 routing-table
```

主链路 BFD 为 Up，OSPFv3 为 Full。故障时检查主邻接退出，存在备用路径时远端路由下一跳应切至备用链路。恢复后检查会话、主路径和双向转发。



## 对应配置的实测结果

### 配置后

OSPFv3 简表在 `Neighbor ID` 后显示 `State`。BFD 检测时间见 `display bfd session all` 的 `Detect(ms)`，控制报文收发数见 `display bfd statistics`。

**R1**

```text
<VortexROS> display ospfv3 1 peer brief
OSPFv3 Process 1 with Router ID 198.51.100.1
 VPN-Instance : default
----------------------------------------------------------------------------------------------------
 Area Id         Pri   State Duration  Dead Time       Interface         Neighbor ID      State

 0.0.0.0         1     00:00:42        00:00:37        GE0/0/1           198.51.100.2     Full/PointToPoint
 0.0.0.0         1     00:00:37        00:00:37        GE0/0/2           198.51.100.2     Full/PointToPoint
----------------------------------------------------------------------------------------------------
 Total Peer(s):     2
```

**R1**

```text
<VortexROS> display ipv6 routing-table 2001:db8:2::1 128
Routing Table : default
         Destinations : 1         Routes : 1

Destination  : 2001:db8:2::1                            PrefixLength : 128
NextHop      : fe80::5054:ff:fe42:1100                  Preference   : 10
Cost         : 10                                       Protocol     : OSPF
RelayNextHop : fe80::5054:ff:fe42:1100                  Flags        : D
Interface    : GE0/0/1                                  VPN-Instance : default
```

**R1**

```text
<VortexROS> ping ipv6 -c 3 2001:db8:2::1
PING 2001:db8:2::1 (2001:db8:2::1) 56 data bytes
64 bytes from 2001:db8:2::1: icmp_seq=1 ttl=64 time=0.408 ms
64 bytes from 2001:db8:2::1: icmp_seq=2 ttl=64 time=0.547 ms
64 bytes from 2001:db8:2::1: icmp_seq=3 ttl=64 time=0.528 ms

--- 2001:db8:2::1 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2047ms
rtt min/avg/max/mdev = 0.408/0.494/0.547/0.061 ms
```

**R1**

```text
<VortexROS> display ospfv3 1 routing
OSPFv3 Process (1) Routing Table
Destination/Prefix                          Type         NextHop                                  Interface
2001:db8:1::1/128                           IA           ::                                       LoopBack0
2001:db8:2::1/128                           IA           fe80::5054:ff:fe42:1100                  GE0/0/1
2001:db8:12::/64                            IA           ::                                       GE0/0/1
2001:db8:12::/64                            IA           fe80::5054:ff:fe42:1100                  GE0/0/1
2001:db8:12::1/128                          IA           -                                        -
2001:db8:12::2/128                          IA           fe80::5054:ff:fe42:1100                  GE0/0/1
2001:db8:13::/64                            IA           ::                                       GE0/0/2
2001:db8:13::/64                            IA           fe80::5054:ff:fe42:1100                  GE0/0/1
2001:db8:13::1/128                          IA           -                                        -
2001:db8:13::2/128                          IA           fe80::5054:ff:fe42:1100                  GE0/0/1
Total Routes: 10
```

**R2**

```text
<VortexROS> display ospfv3 1 peer brief
OSPFv3 Process 1 with Router ID 198.51.100.2
 VPN-Instance : default
----------------------------------------------------------------------------------------------------
 Area Id         Pri   State Duration  Dead Time       Interface         Neighbor ID      State

 0.0.0.0         1     00:00:42        00:00:37        GE0/0/1           198.51.100.1     Full/PointToPoint
 0.0.0.0         1     00:00:37        00:00:38        GE0/0/2           198.51.100.1     Full/PointToPoint
----------------------------------------------------------------------------------------------------
 Total Peer(s):     2
```

**R2**

```text
<VortexROS> display ipv6 routing-table 2001:db8:1::1 128
Routing Table : default
         Destinations : 1         Routes : 1

Destination  : 2001:db8:1::1                            PrefixLength : 128
NextHop      : fe80::5054:ff:fe42:1000                  Preference   : 10
Cost         : 10                                       Protocol     : OSPF
RelayNextHop : fe80::5054:ff:fe42:1000                  Flags        : D
Interface    : GE0/0/1                                  VPN-Instance : default
```

**R2**

```text
<VortexROS> ping ipv6 -c 3 2001:db8:1::1
PING 2001:db8:1::1 (2001:db8:1::1) 56 data bytes
64 bytes from 2001:db8:1::1: icmp_seq=1 ttl=64 time=0.581 ms
64 bytes from 2001:db8:1::1: icmp_seq=2 ttl=64 time=0.605 ms
64 bytes from 2001:db8:1::1: icmp_seq=3 ttl=64 time=0.544 ms

--- 2001:db8:1::1 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2055ms
rtt min/avg/max/mdev = 0.544/0.576/0.605/0.025 ms
```

**R2**

```text
<VortexROS> display ospfv3 1 routing
OSPFv3 Process (1) Routing Table
Destination/Prefix                          Type         NextHop                                  Interface
2001:db8:1::1/128                           IA           fe80::5054:ff:fe42:1000                  GE0/0/1
2001:db8:2::1/128                           IA           ::                                       LoopBack0
2001:db8:12::/64                            IA           ::                                       GE0/0/1
2001:db8:12::/64                            IA           fe80::5054:ff:fe42:1000                  GE0/0/1
2001:db8:12::1/128                          IA           fe80::5054:ff:fe42:1000                  GE0/0/1
2001:db8:12::2/128                          IA           -                                        -
2001:db8:13::/64                            IA           ::                                       GE0/0/2
2001:db8:13::/64                            IA           fe80::5054:ff:fe42:1000                  GE0/0/1
2001:db8:13::1/128                          IA           fe80::5054:ff:fe42:1000                  GE0/0/1
2001:db8:13::2/128                          IA           -                                        -
Total Routes: 10
```

**R1**

```text
<VortexROS> display bfd session all
BFD Session Brief Information
-------------------------------------------------------------------------------------------------------------------------------
Name     Peer                     Local       Remote      VPN      Interface  Mode        Tx(ms)    Rx(ms)    Detect(ms)  State
dynamic  fe80::5054:ff:fe42:1100  1671859282  3918224391  default  GE0/0/1    Single-hop  300       300       900         Up
-------------------------------------------------------------------------------------------------------------------------------
Total session(s): 1
```

**R1**

```text
<VortexROS> display bfd statistics
BFD Session Statistic Information
-----------------------------------------------------------------------------------------------------------------------------
Name     Peer                     Local       Source                   VPN      Interface  Mode        Control Tx  Control Rx
dynamic  fe80::5054:ff:fe42:1100  1671859282  fe80::5054:ff:fe42:1000  default  GE0/0/1    Single-hop         170         169
-----------------------------------------------------------------------------------------------------------------------------
Total session(s): 1
```

**R2**

```text
<VortexROS> display bfd session all
BFD Session Brief Information
-------------------------------------------------------------------------------------------------------------------------------
Name     Peer                     Local       Remote      VPN      Interface  Mode        Tx(ms)    Rx(ms)    Detect(ms)  State
dynamic  fe80::5054:ff:fe42:1000  3918224391  1671859282  default  GE0/0/1    Single-hop  300       300       900         Up
-------------------------------------------------------------------------------------------------------------------------------
Total session(s): 1
```

**R2**

```text
<VortexROS> display bfd statistics
BFD Session Statistic Information
-----------------------------------------------------------------------------------------------------------------------------
Name     Peer                     Local       Source                   VPN      Interface  Mode        Control Tx  Control Rx
dynamic  fe80::5054:ff:fe42:1000  3918224391  fe80::5054:ff:fe42:1100  default  GE0/0/1    Single-hop         169         170
-----------------------------------------------------------------------------------------------------------------------------
Total session(s): 1
```

### 主链路关闭后

**R1**

```text
<VortexROS> display ipv6 routing-table 2001:db8:2::1 128
Routing Table : default
         Destinations : 1         Routes : 1

Destination  : 2001:db8:2::1                            PrefixLength : 128
NextHop      : fe80::5054:ff:fe42:1101                  Preference   : 10
Cost         : 100                                      Protocol     : OSPF
RelayNextHop : fe80::5054:ff:fe42:1101                  Flags        : D
Interface    : GE0/0/2                                  VPN-Instance : default
```

**R1**

```text
<VortexROS> display bfd session all
BFD Session Brief Information
---------------------------------------------------------------------------------------------------
Name     Peer  Local  Remote  VPN      Interface  Mode        Tx(ms)    Rx(ms)    Detect(ms)  State
---------------------------------------------------------------------------------------------------
Total session(s): 0
```

**R1**

```text
<VortexROS> display ospfv3 1 peer brief
OSPFv3 Process 1 with Router ID 198.51.100.1
 VPN-Instance : default
----------------------------------------------------------------------------------------------------
 Area Id         Pri   State Duration  Dead Time       Interface         Neighbor ID      State

 0.0.0.0         1     00:00:54        00:00:30        GE0/0/2           198.51.100.2     Full/PointToPoint
----------------------------------------------------------------------------------------------------
 Total Peer(s):     1
```

**R2**

```text
<VortexROS> display bfd session all
BFD Session Brief Information
---------------------------------------------------------------------------------------------------
Name     Peer  Local  Remote  VPN      Interface  Mode        Tx(ms)    Rx(ms)    Detect(ms)  State
---------------------------------------------------------------------------------------------------
Total session(s): 0
```

**R2**

```text
<VortexROS> display ospfv3 1 peer brief
OSPFv3 Process 1 with Router ID 198.51.100.2
 VPN-Instance : default
----------------------------------------------------------------------------------------------------
 Area Id         Pri   State Duration  Dead Time       Interface         Neighbor ID      State

 0.0.0.0         1     00:00:54        00:00:31        GE0/0/2           198.51.100.1     Full/PointToPoint
----------------------------------------------------------------------------------------------------
 Total Peer(s):     1
```

**R1**

```text
<VortexROS> ping ipv6 -c 3 2001:db8:2::1
PING 2001:db8:2::1 (2001:db8:2::1) 56 data bytes
64 bytes from 2001:db8:2::1: icmp_seq=1 ttl=64 time=0.769 ms
64 bytes from 2001:db8:2::1: icmp_seq=2 ttl=64 time=0.639 ms
64 bytes from 2001:db8:2::1: icmp_seq=3 ttl=64 time=0.826 ms

--- 2001:db8:2::1 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2038ms
rtt min/avg/max/mdev = 0.639/0.744/0.826/0.078 ms
```

**R2**

```text
<VortexROS> ping ipv6 -c 3 2001:db8:1::1
PING 2001:db8:1::1 (2001:db8:1::1) 56 data bytes
64 bytes from 2001:db8:1::1: icmp_seq=1 ttl=64 time=10.7 ms
64 bytes from 2001:db8:1::1: icmp_seq=2 ttl=64 time=0.840 ms
64 bytes from 2001:db8:1::1: icmp_seq=3 ttl=64 time=0.823 ms

--- 2001:db8:1::1 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2007ms
rtt min/avg/max/mdev = 0.823/4.117/10.688/4.646 ms
```

### 主链路恢复后

**R1**

```text
<VortexROS> display ipv6 routing-table 2001:db8:2::1 128
Routing Table : default
         Destinations : 1         Routes : 1

Destination  : 2001:db8:2::1                            PrefixLength : 128
NextHop      : fe80::5054:ff:fe42:1100                  Preference   : 10
Cost         : 10                                       Protocol     : OSPF
RelayNextHop : fe80::5054:ff:fe42:1100                  Flags        : D
Interface    : GE0/0/1                                  VPN-Instance : default
```

**R1**

```text
<VortexROS> display bfd session all
BFD Session Brief Information
------------------------------------------------------------------------------------------------------------------------------
Name     Peer                     Local       Remote     VPN      Interface  Mode        Tx(ms)    Rx(ms)    Detect(ms)  State
dynamic  fe80::5054:ff:fe42:1100  3527396924  636379076  default  GE0/0/1    Single-hop  300       300       900         Up
------------------------------------------------------------------------------------------------------------------------------
Total session(s): 1
```

**R1**

```text
<VortexROS> ping ipv6 -c 3 2001:db8:2::1
PING 2001:db8:2::1 (2001:db8:2::1) 56 data bytes
64 bytes from 2001:db8:2::1: icmp_seq=1 ttl=64 time=0.614 ms
64 bytes from 2001:db8:2::1: icmp_seq=2 ttl=64 time=0.456 ms
64 bytes from 2001:db8:2::1: icmp_seq=3 ttl=64 time=0.460 ms

--- 2001:db8:2::1 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2085ms
rtt min/avg/max/mdev = 0.456/0.510/0.614/0.073 ms
```

**R2**

```text
<VortexROS> display bfd session all
BFD Session Brief Information
------------------------------------------------------------------------------------------------------------------------------
Name     Peer                     Local      Remote      VPN      Interface  Mode        Tx(ms)    Rx(ms)    Detect(ms)  State
dynamic  fe80::5054:ff:fe42:1000  636379076  3527396924  default  GE0/0/1    Single-hop  300       300       900         Up
------------------------------------------------------------------------------------------------------------------------------
Total session(s): 1
```

**R2**

```text
<VortexROS> ping ipv6 -c 3 2001:db8:1::1
PING 2001:db8:1::1 (2001:db8:1::1) 56 data bytes
64 bytes from 2001:db8:1::1: icmp_seq=1 ttl=64 time=0.539 ms
64 bytes from 2001:db8:1::1: icmp_seq=2 ttl=64 time=0.390 ms
64 bytes from 2001:db8:1::1: icmp_seq=3 ttl=64 time=0.625 ms

--- 2001:db8:1::1 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2043ms
rtt min/avg/max/mdev = 0.390/0.518/0.625/0.097 ms
```

### 撤销 BFD 后

**R1**

```text
<VortexROS> display bfd session all
BFD Session Brief Information
---------------------------------------------------------------------------------------------------
Name     Peer  Local  Remote  VPN      Interface  Mode        Tx(ms)    Rx(ms)    Detect(ms)  State
---------------------------------------------------------------------------------------------------
Total session(s): 0
```

**R1**

```text
<VortexROS> display ospfv3 1 peer brief
OSPFv3 Process 1 with Router ID 198.51.100.1
 VPN-Instance : default
----------------------------------------------------------------------------------------------------
 Area Id         Pri   State Duration  Dead Time       Interface         Neighbor ID      State

 0.0.0.0         1     00:00:00        00:00:39        GE0/0/1           198.51.100.2     Init/PointToPoint
 0.0.0.0         1     00:01:55        00:00:39        GE0/0/2           198.51.100.2     Full/PointToPoint
----------------------------------------------------------------------------------------------------
 Total Peer(s):     2
```

**R2**

```text
<VortexROS> display bfd session all
BFD Session Brief Information
---------------------------------------------------------------------------------------------------
Name     Peer  Local  Remote  VPN      Interface  Mode        Tx(ms)    Rx(ms)    Detect(ms)  State
---------------------------------------------------------------------------------------------------
Total session(s): 0
```

**R2**

```text
<VortexROS> display ospfv3 1 peer brief
OSPFv3 Process 1 with Router ID 198.51.100.2
 VPN-Instance : default
----------------------------------------------------------------------------------------------------
 Area Id         Pri   State Duration  Dead Time       Interface         Neighbor ID      State

 0.0.0.0         1     00:01:55        00:00:39        GE0/0/2           198.51.100.1     Full/PointToPoint
----------------------------------------------------------------------------------------------------
 Total Peer(s):     1
```

## 切换、恢复与撤销步骤

在 R1 GE0/0/1 视图执行 `shutdown` 并提交；远端环回路由应转由 GE0/0/2 承载。恢复主口用 `undo shutdown` 并提交，再核对 BFD Up、主路由回到 GE0/0/1 和双向业务。

在两端 GE0/0/1 视图分别执行 `undo ospfv3 bfd enable` 并提交。先完成两端恢复检查，再撤销 BFD；不要先停一端会话，再要求另一端仍保持 Up。撤销 BFD 后 OSPFv3 邻接和业务可独立维持。这里的管理关闭验证路径切换，不作为纯 BFD 超时耗时的基准。
