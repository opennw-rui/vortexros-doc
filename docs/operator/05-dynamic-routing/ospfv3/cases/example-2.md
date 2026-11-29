---
nav_title: 双节点 OSPFv3 发布 IPv6 环回
---


# 双节点 OSPFv3 发布 IPv6 环回

## 拓扑

![R1、R2 的设备互联](example-2.svg)

## 配置条件

准备 IPv6 上联、非重复的 Router ID 和两端相同的区域。

R1 和 R2 以 Ethernet0 直连，分别使用 2001:db8:12::1/64 和 ::2/64。两端在同一区域发布不同的 IPv6 环回。

## 配置步骤

两台设备分别在系统视图录入各自的配置片段，退出功能视图后提交。

**R1**

```vortexros-config
ospfv3 1 router-id 198.51.100.1
 area 0.0.0.0
#
interface Ethernet 0
 ipv6 enable
 ipv6 address 2001:db8:12::1 64
 ospfv3 1 area 0.0.0.0
#
interface LoopBack 0
 ipv6 enable
 ipv6 address 2001:db8:1::1 128
 ospfv3 1 area 0.0.0.0
#
return
```

**R2**

```vortexros-config
ospfv3 1 router-id 198.51.100.2
 area 0.0.0.0
#
interface Ethernet 0
 ipv6 enable
 ipv6 address 2001:db8:12::2 64
 ospfv3 1 area 0.0.0.0
#
interface LoopBack 0
 ipv6 enable
 ipv6 address 2001:db8:2::1 128
 ospfv3 1 area 0.0.0.0
#
return
```

## 验证方法

```vortexros-cli
display ospfv3 1 peer brief
display ospfv3 1 routing
display ipv6 routing-table
```

两端均看到对方 Router ID，邻接为 Full。R1 应学到 2001:db8:2::1/128，下一跳通常为对端链路本地地址。用 IPv6 ping 验证远端环回。

## 对应配置的实测结果

以下节选对应上面两台设备的配置，使用 VortexROS 0.1.0-dev（integrated-r20）。地址与端口未作替换；时间、计数和动态学习结果会随实际环境变化。

**R1**

```text
<VortexROS> ping ipv6 -c 3 2001:db8:2::1
PING 2001:db8:2::1 (2001:db8:2::1) 56 data bytes
64 bytes from 2001:db8:2::1: icmp_seq=1 ttl=64 time=2.54 ms
64 bytes from 2001:db8:2::1: icmp_seq=2 ttl=64 time=0.727 ms
64 bytes from 2001:db8:2::1: icmp_seq=3 ttl=64 time=0.603 ms

--- 2001:db8:2::1 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2011ms
rtt min/avg/max/mdev = 0.603/1.288/2.535/0.882 ms
```

**R2**

```text
<VortexROS> ping ipv6 -c 3 2001:db8:1::1
PING 2001:db8:1::1 (2001:db8:1::1) 56 data bytes
64 bytes from 2001:db8:1::1: icmp_seq=1 ttl=64 time=1.03 ms
64 bytes from 2001:db8:1::1: icmp_seq=2 ttl=64 time=0.747 ms
64 bytes from 2001:db8:1::1: icmp_seq=3 ttl=64 time=0.706 ms

--- 2001:db8:1::1 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2038ms
rtt min/avg/max/mdev = 0.706/0.826/1.025/0.141 ms
```

**R1**

```text
<VortexROS> display ospfv3 1 peer brief
OSPFv3 Process (1)

Neighbor ID     Pri  State          Dead Time  Interface
198.51.100.2    1    Twoway/DROther 00:00:31   Ethernet0
```

**R1**

```text
<VortexROS> display ospfv3 1 routing
OSPFv3 Process (1) Routing Table
Destination/Prefix                          Type         NextHop                                  Interface
2001:db8:1::1/128                           IA           ::                                       LoopBack0
2001:db8:12::/64                            IA           ::                                       Ethernet0
Total Routes: 2
```

**R1**

```text
<VortexROS> display ipv6 routing-table
Routing Table : default
         Destinations : 4         Routes : 4

Destination  : 2001:db8:1::1                           PrefixLength : 128
NextHop      : -                                       Preference   : 0
Cost         : 0                                       Protocol     : Direct
RelayNextHop : -                                       Flags        : D
Interface    : LoopBack0                               VPN-Instance : default

Destination  : 2001:db8:2::1                           PrefixLength : 128
NextHop      : 2001:db8:12::2                          Preference   : 60
Cost         : 0                                       Protocol     : Static
RelayNextHop : 2001:db8:12::2                          Flags        : DR
Interface    : Ethernet0                               VPN-Instance : default

Destination  : 2001:db8:12::                           PrefixLength : 64
NextHop      : -                                       Preference   : 0
Cost         : 0                                       Protocol     : Direct
RelayNextHop : -                                       Flags        : D
Interface    : Ethernet0                               VPN-Instance : default

Destination  : 2001:db8:12::1                          PrefixLength : 128
NextHop      : -                                       Preference   : 0
Cost         : 0                                       Protocol     : Direct
RelayNextHop : -                                       Flags        : D
Interface    : Ethernet0                               VPN-Instance : default
```

**R2**

```text
<VortexROS> display ospfv3 1 peer brief
OSPFv3 Process (1)

Neighbor ID     Pri  State          Dead Time  Interface
198.51.100.1    1    Twoway/DROther 00:00:38   Ethernet0
```

**R2**

```text
<VortexROS> display ospfv3 1 routing
OSPFv3 Process (1) Routing Table
Destination/Prefix                          Type         NextHop                                  Interface
2001:db8:2::1/128                           IA           ::                                       LoopBack0
2001:db8:12::/64                            IA           ::                                       Ethernet0
Total Routes: 2
```

**R2**

```text
<VortexROS> display ipv6 routing-table
Routing Table : default
         Destinations : 4         Routes : 4

Destination  : 2001:db8:1::1                           PrefixLength : 128
NextHop      : fe80::5054:ff:fe56:0                    Preference   : 15
Cost         : 20                                      Protocol     : ISIS
RelayNextHop : fe80::5054:ff:fe56:0                    Flags        : D
Interface    : Ethernet0                               VPN-Instance : default

Destination  : 2001:db8:2::1                           PrefixLength : 128
NextHop      : -                                       Preference   : 0
Cost         : 0                                       Protocol     : Direct
RelayNextHop : -                                       Flags        : D
Interface    : LoopBack0                               VPN-Instance : default

Destination  : 2001:db8:12::                           PrefixLength : 64
NextHop      : -                                       Preference   : 0
Cost         : 0                                       Protocol     : Direct
RelayNextHop : -                                       Flags        : D
Interface    : Ethernet0                               VPN-Instance : default

Destination  : 2001:db8:12::2                          PrefixLength : 128
NextHop      : -                                       Preference   : 0
Cost         : 0                                       Protocol     : Direct
RelayNextHop : -                                       Flags        : D
Interface    : Ethernet0                               VPN-Instance : default
```
