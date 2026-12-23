---
nav_title: IPv6 业务经 IPv4 底层
---


# IPv6 业务经 IPv4 底层

## 拓扑

![R1、R2 的设备互联](ipv6-over-ipv4.svg)

## 配置条件

准备两个可达的三层外层端点，并按内层和外层地址族选择相同的封装模式。隧道网络与底层链路使用不同网段。

R1 与 R2 的 GE0/0/1 互联。外层使用两端真实接口地址，内层通过 Tunnel2 组成独立的业务网段。以下模式分别部署，不在同一个 Tunnel2 上叠加。

## 配置步骤

两台设备分别在系统视图录入各自的配置片段，退出功能视图后提交。

**R1**

```vortexros-config
interface GE0/0/1
 ip address 192.0.2.1 255.255.255.0
#
interface Tunnel 2
 tunnel-protocol ipv6-ipv4
 source 192.0.2.1
 destination 192.0.2.2
 ipv6 enable
 ipv6 address 2001:db8:40::1 64
#
return
```

**R2**

```vortexros-config
interface GE0/0/1
 ip address 192.0.2.2 255.255.255.0
#
interface Tunnel 2
 tunnel-protocol ipv6-ipv4
 source 192.0.2.2
 destination 192.0.2.1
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
64 bytes from 2001:db8:40::2: icmp_seq=1 ttl=64 time=0.851 ms
64 bytes from 2001:db8:40::2: icmp_seq=2 ttl=64 time=0.596 ms
64 bytes from 2001:db8:40::2: icmp_seq=3 ttl=64 time=0.659 ms

--- 2001:db8:40::2 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2035ms
rtt min/avg/max/mdev = 0.596/0.702/0.851/0.108 ms
```

**R2**

```text
<VortexROS> ping ipv6 -c 3 2001:db8:40::1
PING 2001:db8:40::1 (2001:db8:40::1) 56 data bytes
64 bytes from 2001:db8:40::1: icmp_seq=1 ttl=64 time=1.68 ms
64 bytes from 2001:db8:40::1: icmp_seq=2 ttl=64 time=0.706 ms
64 bytes from 2001:db8:40::1: icmp_seq=3 ttl=64 time=0.784 ms

--- 2001:db8:40::1 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2047ms
rtt min/avg/max/mdev = 0.706/1.055/1.675/0.439 ms
```

**R1**

```text
<VortexROS> display interface Tunnel 2
Tunnel2 current state : UP
Line protocol current state : UP
Description:
Route Port, The Maximum Transmit Unit is 1480 bytes
IPv6 Address is 2001:db8:40::1/64
IPv6 Address is fe80::1829:41fa:b32d:56c3/64 Sub
Hardware address : 0000-0000-0000
Last physical up time   : 2026-12-22 09:28:26 UTC+00:00
Physical is IP tunnel
VPN-Instance Name is default
Tunnel protocol: ipv6-ipv4
Source: 192.0.2.1
Destination: 192.0.2.2
Current system time: 2026-12-22 09:29:08 UTC+00:00
Current input rate 1664 bits/sec, 2 packets/sec
Current output rate 1984 bits/sec, 2 packets/sec

Input:  7 packets, 700 bytes
Output: 15 packets, 1608 bytes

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
The number of interface that is UP in Protocol is 1
The number of interface that is DOWN in Protocol is 4

Interface                Physical  Protocol  VPN-Instance
GE0/0/1                  up        down      default
[IPv6 Address] Unassigned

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
         Destinations : 3        Routes : 3        Configured Routes : 3

Direct routing table status : <Active>
         Destinations : 3        Routes : 3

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
Route Port, The Maximum Transmit Unit is 1480 bytes
IPv6 Address is 2001:db8:40::2/64
IPv6 Address is fe80::c2fb:e520:79da:f4bf/64 Sub
Hardware address : 0000-0000-0000
Last physical up time   : 2026-12-22 09:28:25 UTC+00:00
Physical is IP tunnel
VPN-Instance Name is default
Tunnel protocol: ipv6-ipv4
Source: 192.0.2.2
Destination: 192.0.2.1
Current system time: 2026-12-22 09:29:08 UTC+00:00
Current input rate 1663 bits/sec, 1 packets/sec
Current output rate 1983 bits/sec, 1 packets/sec

Input:  7 packets, 700 bytes
Output: 15 packets, 1608 bytes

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
The number of interface that is UP in Protocol is 1
The number of interface that is DOWN in Protocol is 4

Interface                Physical  Protocol  VPN-Instance
GE0/0/1                  up        down      default
[IPv6 Address] Unassigned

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
         Destinations : 3        Routes : 3        Configured Routes : 3

Direct routing table status : <Active>
         Destinations : 3        Routes : 3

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
