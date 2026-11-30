---
nav_title: OSPFv3 联动 BFD
---


# OSPFv3 联动 BFD

## 拓扑

![R1、R2 的设备互联](example-4.svg)

## 配置条件

确保两端已经具有可用的三层路径。按链路条件确定计时及检测次数。

R1、R2 的 Ethernet0 直连作为主链路，使用 2001:db8:12::/64、OSPFv3 cost 10 和动态 BFD；Ethernet1 直连作为备用链路，使用 2001:db8:13::/64、cost 100。两条链路均为 p2p，先确认两组邻接均 Full，再测试主链路关闭、备用转发、主链路恢复与 BFD 撤销。

## 配置步骤

两台设备分别在系统视图录入各自的配置片段，退出功能视图后提交。

**R1**

```vortexros-config
bfd
#
ospfv3 1 router-id 198.51.100.1
 area 0.0.0.0
#
interface Ethernet 0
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
interface Ethernet 1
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
interface Ethernet 0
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
interface Ethernet 1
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

以下是上述配置在当前版本上重新采集的稳定状态。CLI 节选只去除命令回显和提示符，动态计数、计时和会话编号以实际设备为准。

### 配置后

**R1**

```text
<VortexROS> display ospfv3 1 peer brief
OSPFv3 Process (1)

Neighbor ID     Pri  State          Dead Time  Interface
198.51.100.2    1    Full/PointToPoint 00:00:38   Ethernet0
198.51.100.2    1    Full/PointToPoint 00:00:38   Ethernet1
```

**R1**

```text
<VortexROS> display ipv6 routing-table 2001:db8:2::1 128
Routing Table : default
         Destinations : 1         Routes : 1

Destination  : 2001:db8:2::1                           PrefixLength : 128
NextHop      : fe80::5054:ff:fe56:100                  Preference   : 10
Cost         : 20                                      Protocol     : OSPF
RelayNextHop : fe80::5054:ff:fe56:100                  Flags        : D
Interface    : Ethernet0                               VPN-Instance : default
```

**R1**

```text
<VortexROS> ping ipv6 -c 3 2001:db8:2::1
PING 2001:db8:2::1 (2001:db8:2::1) 56 data bytes
64 bytes from 2001:db8:2::1: icmp_seq=1 ttl=64 time=0.546 ms
64 bytes from 2001:db8:2::1: icmp_seq=2 ttl=64 time=0.517 ms
64 bytes from 2001:db8:2::1: icmp_seq=3 ttl=64 time=0.417 ms

--- 2001:db8:2::1 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2065ms
rtt min/avg/max/mdev = 0.417/0.493/0.546/0.055 ms
```

**R1**

```text
<VortexROS> display ospfv3 1 routing
OSPFv3 Process (1) Routing Table
Destination/Prefix                          Type         NextHop                                  Interface
2001:db8:1::1/128                           IA           ::                                       LoopBack0
2001:db8:2::1/128                           IA           fe80::5054:ff:fe56:100                   Ethernet0
2001:db8:12::/64                            IA           ::                                       Ethernet0
2001:db8:12::/64                            IA           fe80::5054:ff:fe56:100                   Ethernet0
2001:db8:12::1/128                          IA           -                                        -
2001:db8:12::2/128                          IA           fe80::5054:ff:fe56:100                   Ethernet0
2001:db8:13::/64                            IA           ::                                       Ethernet1
2001:db8:13::/64                            IA           fe80::5054:ff:fe56:100                   Ethernet0
2001:db8:13::1/128                          IA           -                                        -
2001:db8:13::2/128                          IA           fe80::5054:ff:fe56:100                   Ethernet0
Total Routes: 10
```

**R2**

```text
<VortexROS> display ospfv3 1 peer brief
OSPFv3 Process (1)

Neighbor ID     Pri  State          Dead Time  Interface
198.51.100.1    1    Full/PointToPoint 00:00:36   Ethernet0
198.51.100.1    1    Full/PointToPoint 00:00:39   Ethernet1
```

**R2**

```text
<VortexROS> display ipv6 routing-table 2001:db8:1::1 128
Routing Table : default
         Destinations : 1         Routes : 1

Destination  : 2001:db8:1::1                           PrefixLength : 128
NextHop      : fe80::5054:ff:fe56:0                    Preference   : 10
Cost         : 20                                      Protocol     : OSPF
RelayNextHop : fe80::5054:ff:fe56:0                    Flags        : D
Interface    : Ethernet0                               VPN-Instance : default
```

**R2**

```text
<VortexROS> ping ipv6 -c 3 2001:db8:1::1
PING 2001:db8:1::1 (2001:db8:1::1) 56 data bytes
64 bytes from 2001:db8:1::1: icmp_seq=1 ttl=64 time=0.612 ms
64 bytes from 2001:db8:1::1: icmp_seq=2 ttl=64 time=0.431 ms
64 bytes from 2001:db8:1::1: icmp_seq=3 ttl=64 time=0.575 ms

--- 2001:db8:1::1 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2054ms
rtt min/avg/max/mdev = 0.431/0.539/0.612/0.078 ms
```

**R2**

```text
<VortexROS> display ospfv3 1 routing
OSPFv3 Process (1) Routing Table
Destination/Prefix                          Type         NextHop                                  Interface
2001:db8:1::1/128                           IA           fe80::5054:ff:fe56:0                     Ethernet0
2001:db8:2::1/128                           IA           ::                                       LoopBack0
2001:db8:12::/64                            IA           ::                                       Ethernet0
2001:db8:12::/64                            IA           fe80::5054:ff:fe56:0                     Ethernet0
2001:db8:12::1/128                          IA           fe80::5054:ff:fe56:0                     Ethernet0
2001:db8:12::2/128                          IA           -                                        -
2001:db8:13::/64                            IA           ::                                       Ethernet1
2001:db8:13::/64                            IA           fe80::5054:ff:fe56:0                     Ethernet0
2001:db8:13::1/128                          IA           fe80::5054:ff:fe56:0                     Ethernet0
2001:db8:13::2/128                          IA           -                                        -
Total Routes: 10
```

**R1**

```text
<VortexROS> display bfd session all
BFD Session Brief Information
-----------------------------------------------------------------------------------------------
Name     Peer                    Local      Remote      VPN      Interface  Mode        State
dynamic  fe80::5054:ff:fe56:100  276400393  2677397004  default  Ethernet0  Single-hop  Up
-----------------------------------------------------------------------------------------------
Total session(s): 1
```

**R1**

```text
<VortexROS> display bfd statistics
BFD Session Statistic Information
--------------------------------------------------------------------------------
Peer             State       Detect(ms)  Rx(ms)  Tx(ms)  Multiplier
fe80::5054:ff:fe56:100 Up          900         300     300     3
--------------------------------------------------------------------------------
Total session(s): 1
```

**R2**

```text
<VortexROS> display bfd session all
BFD Session Brief Information
---------------------------------------------------------------------------------------------
Name     Peer                  Local       Remote     VPN      Interface  Mode        State
dynamic  fe80::5054:ff:fe56:0  2677397004  276400393  default  Ethernet0  Single-hop  Up
---------------------------------------------------------------------------------------------
Total session(s): 1
```

**R2**

```text
<VortexROS> display bfd statistics
BFD Session Statistic Information
--------------------------------------------------------------------------------
Peer             State       Detect(ms)  Rx(ms)  Tx(ms)  Multiplier
fe80::5054:ff:fe56:0 Up          900         300     300     3
--------------------------------------------------------------------------------
Total session(s): 1
```

### 主链路关闭后

**R1**

```text
<VortexROS> display ipv6 routing-table 2001:db8:2::1 128
Routing Table : default
         Destinations : 1         Routes : 1

Destination  : 2001:db8:2::1                           PrefixLength : 128
NextHop      : fe80::5054:ff:fe56:101                  Preference   : 10
Cost         : 110                                     Protocol     : OSPF
RelayNextHop : fe80::5054:ff:fe56:101                  Flags        : D
Interface    : Ethernet1                               VPN-Instance : default
```

**R1**

```text
<VortexROS> display bfd session all
BFD Session Brief Information
---------------------------------------------------------------------
Name     Peer  Local  Remote  VPN      Interface  Mode        State
---------------------------------------------------------------------
Total session(s): 0
```

**R1**

```text
<VortexROS> display ospfv3 1 peer brief
OSPFv3 Process (1)

Neighbor ID     Pri  State          Dead Time  Interface
198.51.100.2    1    Full/PointToPoint 00:00:39   Ethernet1
```

**R2**

```text
<VortexROS> display bfd session all
BFD Session Brief Information
---------------------------------------------------------------------
Name     Peer  Local  Remote  VPN      Interface  Mode        State
---------------------------------------------------------------------
Total session(s): 0
```

**R2**

```text
<VortexROS> display ospfv3 1 peer brief
OSPFv3 Process (1)

Neighbor ID     Pri  State          Dead Time  Interface
198.51.100.1    1    Full/PointToPoint 00:00:33   Ethernet1
```

**R1**

```text
<VortexROS> ping ipv6 -c 3 2001:db8:2::1
PING 2001:db8:2::1 (2001:db8:2::1) 56 data bytes
64 bytes from 2001:db8:2::1: icmp_seq=1 ttl=64 time=0.659 ms
64 bytes from 2001:db8:2::1: icmp_seq=2 ttl=64 time=0.632 ms
64 bytes from 2001:db8:2::1: icmp_seq=3 ttl=64 time=0.600 ms

--- 2001:db8:2::1 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2050ms
rtt min/avg/max/mdev = 0.600/0.630/0.659/0.024 ms
```

**R2**

```text
<VortexROS> ping ipv6 -c 3 2001:db8:1::1
PING 2001:db8:1::1 (2001:db8:1::1) 56 data bytes
64 bytes from 2001:db8:1::1: icmp_seq=1 ttl=64 time=0.623 ms
64 bytes from 2001:db8:1::1: icmp_seq=2 ttl=64 time=0.590 ms
64 bytes from 2001:db8:1::1: icmp_seq=3 ttl=64 time=0.657 ms

--- 2001:db8:1::1 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2057ms
rtt min/avg/max/mdev = 0.590/0.623/0.657/0.027 ms
```

### 主链路恢复后

**R1**

```text
<VortexROS> display ipv6 routing-table 2001:db8:2::1 128
Routing Table : default
         Destinations : 1         Routes : 1

Destination  : 2001:db8:2::1                           PrefixLength : 128
NextHop      : fe80::5054:ff:fe56:100                  Preference   : 10
Cost         : 20                                      Protocol     : OSPF
RelayNextHop : fe80::5054:ff:fe56:100                  Flags        : D
Interface    : Ethernet0                               VPN-Instance : default
```

**R1**

```text
<VortexROS> display bfd session all
BFD Session Brief Information
----------------------------------------------------------------------------------------------
Name     Peer                    Local       Remote    VPN      Interface  Mode        State
dynamic  fe80::5054:ff:fe56:100  2157656508  58462901  default  Ethernet0  Single-hop  Up
----------------------------------------------------------------------------------------------
Total session(s): 1
```

**R1**

```text
<VortexROS> ping ipv6 -c 3 2001:db8:2::1
PING 2001:db8:2::1 (2001:db8:2::1) 56 data bytes
64 bytes from 2001:db8:2::1: icmp_seq=1 ttl=64 time=0.571 ms
64 bytes from 2001:db8:2::1: icmp_seq=2 ttl=64 time=0.473 ms
64 bytes from 2001:db8:2::1: icmp_seq=3 ttl=64 time=0.437 ms

--- 2001:db8:2::1 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2083ms
rtt min/avg/max/mdev = 0.437/0.493/0.571/0.056 ms
```

**R2**

```text
<VortexROS> display bfd session all
BFD Session Brief Information
--------------------------------------------------------------------------------------------
Name     Peer                  Local     Remote      VPN      Interface  Mode        State
dynamic  fe80::5054:ff:fe56:0  58462901  2157656508  default  Ethernet0  Single-hop  Up
--------------------------------------------------------------------------------------------
Total session(s): 1
```

**R2**

```text
<VortexROS> ping ipv6 -c 3 2001:db8:1::1
PING 2001:db8:1::1 (2001:db8:1::1) 56 data bytes
64 bytes from 2001:db8:1::1: icmp_seq=1 ttl=64 time=0.629 ms
64 bytes from 2001:db8:1::1: icmp_seq=2 ttl=64 time=0.438 ms
64 bytes from 2001:db8:1::1: icmp_seq=3 ttl=64 time=0.772 ms

--- 2001:db8:1::1 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2048ms
rtt min/avg/max/mdev = 0.438/0.613/0.772/0.136 ms
```

### 撤销 BFD 后

**R1**

```text
<VortexROS> display bfd session all
BFD Session Brief Information
---------------------------------------------------------------------
Name     Peer  Local  Remote  VPN      Interface  Mode        State
---------------------------------------------------------------------
Total session(s): 0
```

**R1**

```text
<VortexROS> display ospfv3 1 peer brief
OSPFv3 Process (1)

Neighbor ID     Pri  State          Dead Time  Interface
198.51.100.2    1    Full/PointToPoint 00:00:30   Ethernet0
198.51.100.2    1    Full/PointToPoint 00:00:39   Ethernet1
```

**R2**

```text
<VortexROS> display bfd session all
BFD Session Brief Information
---------------------------------------------------------------------
Name     Peer  Local  Remote  VPN      Interface  Mode        State
---------------------------------------------------------------------
Total session(s): 0
```

**R2**

```text
<VortexROS> display ospfv3 1 peer brief
OSPFv3 Process (1)

Neighbor ID     Pri  State          Dead Time  Interface
198.51.100.1    1    Full/PointToPoint 00:00:34   Ethernet1
```

## 切换、恢复与撤销步骤

在 R1 Ethernet0 视图执行 `shutdown` 并提交；远端环回路由应转由 Ethernet1 承载。恢复主口用 `undo shutdown` 并提交，再核对 BFD Up、主路由回到 Ethernet0 和双向业务。

在两端 Ethernet0 视图分别执行 `undo ospfv3 bfd enable` 并提交。先完成两端恢复检查，再撤销 BFD；不要先停一端会话，再要求另一端仍保持 Up。撤销 BFD 后 OSPFv3 邻接和业务可独立维持。这里的管理关闭验证路径切换，不作为纯 BFD 超时耗时的基准。
