---
nav_title: IPv6 业务经 IPv6 底层
---


# IPv6 业务经 IPv6 底层

## 拓扑

![R1、R2 的设备互联](ipv6-over-ipv6.svg)

## 配置条件

准备两个可达的三层外层端点，并按内层和外层地址族选择相同的封装模式。隧道网络与底层链路使用不同网段。

R1 与 R2 的 GE0/0/1 互联。外层使用两端真实接口地址，内层通过 Tunnel2 组成独立的业务网段。以下模式分别部署，不在同一个 Tunnel2 上叠加。

## 配置步骤

两台设备分别在系统视图录入各自的配置片段，退出功能视图后提交。

**R1**

```vortexros-config
interface GE0/0/1
 ipv6 enable
 ipv6 address 2001:db8:12::1 64
#
interface Tunnel 2
 tunnel-protocol ipv6-ipv6
 source 2001:db8:12::1
 destination 2001:db8:12::2
 ipv6 enable
 ipv6 address 2001:db8:40::1 64
#
return
```

**R2**

```vortexros-config
interface GE0/0/1
 ipv6 enable
 ipv6 address 2001:db8:12::2 64
#
interface Tunnel 2
 tunnel-protocol ipv6-ipv6
 source 2001:db8:12::2
 destination 2001:db8:12::1
 ipv6 enable
 ipv6 address 2001:db8:40::2 64
#
return
```

## 验证方法

```vortexros-cli
display interface Tunnel 2
display ipv6 interface brief
display ipv6 routing-table protocol direct
```

隧道接口应为 up，直连前缀 2001:db8:40::/64 指向 Tunnel2。分别从两端 ping 对端的隧道 IPv6 地址。

## 对应配置的实测结果

本例保留旧版接口详情。当前版本只在物理口显示 `Flow steering`。IPv6 地址不再标记 `Sub`，链路本地地址单独列出。

核对隧道内层地址时，在简表的 `Tunnel2` 下查看 `[IPv6 Address]` 行。

下面是两端的实际探测及隧道查询回显。

**R1**

```text
<VortexROS> ping ipv6 -c 3 2001:db8:40::2
PING 2001:db8:40::2 (2001:db8:40::2) 56 data bytes
64 bytes from 2001:db8:40::2: icmp_seq=1 ttl=64 time=1.80 ms
64 bytes from 2001:db8:40::2: icmp_seq=2 ttl=64 time=2.02 ms
64 bytes from 2001:db8:40::2: icmp_seq=3 ttl=64 time=1.32 ms

--- 2001:db8:40::2 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2004ms
rtt min/avg/max/mdev = 1.316/1.709/2.017/0.292 ms
```

**R2**

```text
<VortexROS> ping ipv6 -c 3 2001:db8:40::1
PING 2001:db8:40::1 (2001:db8:40::1) 56 data bytes
64 bytes from 2001:db8:40::1: icmp_seq=1 ttl=64 time=0.831 ms
64 bytes from 2001:db8:40::1: icmp_seq=2 ttl=64 time=0.750 ms
64 bytes from 2001:db8:40::1: icmp_seq=3 ttl=64 time=0.663 ms

--- 2001:db8:40::1 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2072ms
rtt min/avg/max/mdev = 0.663/0.748/0.831/0.068 ms
```

**R1**

```text
<VortexROS> display interface Tunnel 2
Tunnel2 current state : UP
Line protocol current state : UP
Description:
Route Port, The Maximum Transmit Unit is 1460 bytes
IPv6 Address is 2001:db8:40::1/64
IPv6 Address is fe80::55f0:39b0:2d62:73c8/64 Sub
Hardware address : 0000-0000-0000
Last physical up time   : 2026-12-22 09:28:26 UTC+00:00
Physical is IP tunnel
VPN-Instance Name is default
Tunnel protocol: ipv6-ipv6
Source: 2001:db8:12::1
Destination: 2001:db8:12::2
Current system time: 2026-12-22 09:29:22 UTC+00:00
Current input rate 1662 bits/sec, 1 packets/sec
Current output rate 2302 bits/sec, 1 packets/sec

Input:  6 packets, 624 bytes
Output: 13 packets, 1676 bytes

Dataplane statistics:
  Detailed counters     : disabled
  Flow steering         : disabled
  Punted packets        : 0
  Receive errors        : 0
  Transmit errors       : 0
```

**R1**

```text
<VortexROS> display ipv6 interface brief
*down: administratively down
^down: standby down
(s): spoofing

The number of interface that is UP in Physical is 5
The number of interface that is DOWN in Physical is 0
The number of interface that is UP in Protocol is 2
The number of interface that is DOWN in Protocol is 3

Interface                Physical  Protocol  VPN-Instance
GE0/0/1                  up        up        default
[IPv6 Address] 2001:db8:12::1/64

GE0/0/2                  up        down      default
[IPv6 Address] Unassigned

GE0/0/3                  up        down      default
[IPv6 Address] Unassigned

GE0/0/4                  up        down      default
[IPv6 Address] Unassigned

Tunnel2                  up        up        default
[IPv6 Address] 2001:db8:40::1/64
```

**R1**

```text
<VortexROS> display ipv6 routing-table protocol direct
Routing Table : default
         Destinations : 5        Routes : 5        Configured Routes : 5

Direct routing table status : <Active>
         Destinations : 5        Routes : 5

Destination  : 2001:db8:12::                            PrefixLength : 64
NextHop      : -                                        Preference   : 0
Cost         : 0                                        Protocol     : Direct
RelayNextHop : -                                        Flags        : D
Interface    : GE0/0/1                                  VPN-Instance : default

Destination  : 2001:db8:12::1                           PrefixLength : 128
NextHop      : -                                        Preference   : 0
Cost         : 0                                        Protocol     : Direct
RelayNextHop : -                                        Flags        : D
Interface    : GE0/0/1                                  VPN-Instance : default

Destination  : 2001:db8:40::                            PrefixLength : 64
NextHop      : -                                        Preference   : 0
Cost         : 0                                        Protocol     : Direct
RelayNextHop : -                                        Flags        : D
Interface    : Tunnel2                                  VPN-Instance : default

Destination  : 2001:db8:40::1                           PrefixLength : 128
NextHop      : -                                        Preference   : 0
Cost         : 0                                        Protocol     : Direct
RelayNextHop : -                                        Flags        : D
Interface    : Tunnel2                                  VPN-Instance : default

Destination  : fe80::                                   PrefixLength : 64
NextHop      : -                                        Preference   : 0
Cost         : 0                                        Protocol     : Direct
RelayNextHop : -                                        Flags        : D
Interface    : Tunnel2                                  VPN-Instance : default
```

**R2**

```text
<VortexROS> display interface Tunnel 2
Tunnel2 current state : UP
Line protocol current state : UP
Description:
Route Port, The Maximum Transmit Unit is 1460 bytes
IPv6 Address is 2001:db8:40::2/64
IPv6 Address is fe80::7cf2:a7d5:d114:a71e/64 Sub
Hardware address : 0000-0000-0000
Last physical up time   : 2026-12-22 09:28:25 UTC+00:00
Physical is IP tunnel
VPN-Instance Name is default
Tunnel protocol: ipv6-ipv6
Source: 2001:db8:12::2
Destination: 2001:db8:12::1
Current system time: 2026-12-22 09:29:22 UTC+00:00
Current input rate 1663 bits/sec, 1 packets/sec
Current output rate 2302 bits/sec, 1 packets/sec

Input:  6 packets, 624 bytes
Output: 14 packets, 1792 bytes

Dataplane statistics:
  Detailed counters     : disabled
  Flow steering         : disabled
  Punted packets        : 0
  Receive errors        : 0
  Transmit errors       : 0
```

**R2**

```text
<VortexROS> display ipv6 interface brief
*down: administratively down
^down: standby down
(s): spoofing

The number of interface that is UP in Physical is 5
The number of interface that is DOWN in Physical is 0
The number of interface that is UP in Protocol is 2
The number of interface that is DOWN in Protocol is 3

Interface                Physical  Protocol  VPN-Instance
GE0/0/1                  up        up        default
[IPv6 Address] 2001:db8:12::2/64

GE0/0/2                  up        down      default
[IPv6 Address] Unassigned

GE0/0/3                  up        down      default
[IPv6 Address] Unassigned

GE0/0/4                  up        down      default
[IPv6 Address] Unassigned

Tunnel2                  up        up        default
[IPv6 Address] 2001:db8:40::2/64
```

**R2**

```text
<VortexROS> display ipv6 routing-table protocol direct
Routing Table : default
         Destinations : 5        Routes : 5        Configured Routes : 5

Direct routing table status : <Active>
         Destinations : 5        Routes : 5

Destination  : 2001:db8:12::                            PrefixLength : 64
NextHop      : -                                        Preference   : 0
Cost         : 0                                        Protocol     : Direct
RelayNextHop : -                                        Flags        : D
Interface    : GE0/0/1                                  VPN-Instance : default

Destination  : 2001:db8:12::2                           PrefixLength : 128
NextHop      : -                                        Preference   : 0
Cost         : 0                                        Protocol     : Direct
RelayNextHop : -                                        Flags        : D
Interface    : GE0/0/1                                  VPN-Instance : default

Destination  : 2001:db8:40::                            PrefixLength : 64
NextHop      : -                                        Preference   : 0
Cost         : 0                                        Protocol     : Direct
RelayNextHop : -                                        Flags        : D
Interface    : Tunnel2                                  VPN-Instance : default

Destination  : 2001:db8:40::2                           PrefixLength : 128
NextHop      : -                                        Preference   : 0
Cost         : 0                                        Protocol     : Direct
RelayNextHop : -                                        Flags        : D
Interface    : Tunnel2                                  VPN-Instance : default

Destination  : fe80::                                   PrefixLength : 64
NextHop      : -                                        Preference   : 0
Cost         : 0                                        Protocol     : Direct
RelayNextHop : -                                        Flags        : D
Interface    : Tunnel2                                  VPN-Instance : default
```
