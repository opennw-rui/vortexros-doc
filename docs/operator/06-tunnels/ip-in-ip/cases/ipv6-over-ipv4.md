---
nav_title: IPv6 业务经 IPv4 底层
---


# IPv6 业务经 IPv4 底层

## 拓扑

![R1、R2 的设备互联](ipv6-over-ipv4.svg)

## 配置条件

准备两个可达的三层外层端点，并按内层和外层地址族选择相同的封装模式。隧道网络与底层链路使用不同网段。

R1 与 R2 的 Ethernet0 互联。外层使用两端真实接口地址，内层通过 Tunnel2 组成独立的业务网段。以下模式分别部署，不在同一个 Tunnel2 上叠加。

## 配置步骤

两台设备分别在系统视图录入各自的配置片段，退出功能视图后提交。

**R1**

```vortexros-config
interface Ethernet 0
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
interface Ethernet 0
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

以下节选对应上面两台设备的配置，使用 VortexROS 0.1.0-dev（integrated-r20）。地址与端口未作替换；时间、计数和动态学习结果会随实际环境变化。

**R1**

```text
<VortexROS> ping ipv6 -c 3 2001:db8:40::2
PING 2001:db8:40::2 (2001:db8:40::2) 56 data bytes
64 bytes from 2001:db8:40::2: icmp_seq=1 ttl=64 time=1.36 ms
64 bytes from 2001:db8:40::2: icmp_seq=2 ttl=64 time=0.787 ms
64 bytes from 2001:db8:40::2: icmp_seq=3 ttl=64 time=0.655 ms

--- 2001:db8:40::2 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2066ms
rtt min/avg/max/mdev = 0.655/0.932/1.356/0.304 ms
```

**R2**

```text
<VortexROS> ping ipv6 -c 3 2001:db8:40::1
PING 2001:db8:40::1 (2001:db8:40::1) 56 data bytes
64 bytes from 2001:db8:40::1: icmp_seq=1 ttl=64 time=0.812 ms
64 bytes from 2001:db8:40::1: icmp_seq=2 ttl=64 time=0.797 ms
64 bytes from 2001:db8:40::1: icmp_seq=3 ttl=64 time=0.779 ms

--- 2001:db8:40::1 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2040ms
rtt min/avg/max/mdev = 0.779/0.796/0.812/0.013 ms
```

**R1**

```text
<VortexROS> display interface Tunnel 2
Tunnel2 current state : UP
Line protocol current state : UP
Description:
Route Port,The Maximum Transmit Unit is 1480
IPv6 Address is 2001:db8:40::1/64
IPv6 Address is fe80::a8ef:37c0:c6c2:8c1f/64 Sub
IP Sending Frames' Format is PKTFMT_ETHNT_2, Hardware address is 0000-0000-0000
Last physical up time   : 2026-11-29 11:44:13 UTC+00:00
Last physical down time : 2026-11-29 11:44:12 UTC+00:00
Physical is IP tunnel
VPN-Instance Name is default
Tunnel protocol: ipv6-ipv4
Source: 192.0.2.1
Destination: 192.0.2.2
Current system time: 2026-11-29 11:44:33+00:00
Current input rate 832 bits/sec, 1 packets/sec
Current output rate 992 bits/sec, 1 packets/sec
Last 300 seconds input rate -- bits/sec, -- packets/sec
Last 300 seconds output rate -- bits/sec, -- packets/sec

Input:  7 packets, 700 bytes
Output: 12 packets, 1320 bytes

    Input bandwidth utilization  : --
    Output bandwidth utilization : --

Dataplane statistics:
  Detailed counters     : disabled
  Flow steering         : disabled
  Dropped packets       : 1
  Receive errors        : 0
  Transmit errors       : 0
```

**R1**

```text
<VortexROS> display ipv6 interface brief
*down: administratively down
^down: standby down
(s): spoofing

The number of interface that is UP in Physical is 3
The number of interface that is DOWN in Physical is 0
The number of interface that is UP in Protocol is 1
The number of interface that is DOWN in Protocol is 2

Interface               IPv6 Address/Mask     Physical  Protocol  VPN-Instance
Ethernet0               unassigned            up        down      default
Ethernet1               unassigned            up        down      default
Tunnel2                 2001:db8:40::1/64     up        up        default
```

**R1**

```text
<VortexROS> display ipv6 routing-table protocol direct
Routing Table : default
         Destinations : 2        Routes : 2        Configured Routes : 2

Direct routing table status : <Active>
         Destinations : 2        Routes : 2

Destination  : 2001:db8:40::                           PrefixLength : 64
NextHop      : -                                       Preference   : 0
Cost         : 0                                       Protocol     : Direct
RelayNextHop : -                                       Flags        : D
Interface    : Tunnel2                                 VPN-Instance : default

Destination  : 2001:db8:40::1                          PrefixLength : 128
NextHop      : -                                       Preference   : 0
Cost         : 0                                       Protocol     : Direct
RelayNextHop : -                                       Flags        : D
Interface    : Tunnel2                                 VPN-Instance : default
```

**R2**

```text
<VortexROS> display interface Tunnel 2
Tunnel2 current state : UP
Line protocol current state : UP
Description:
Route Port,The Maximum Transmit Unit is 1480
IPv6 Address is 2001:db8:40::2/64
IPv6 Address is fe80::9874:ecca:4de0:4356/64 Sub
IP Sending Frames' Format is PKTFMT_ETHNT_2, Hardware address is 0000-0000-0000
Last physical up time   : 2026-11-29 11:44:13 UTC+00:00
Last physical down time : 2026-11-29 11:44:12 UTC+00:00
Physical is IP tunnel
VPN-Instance Name is default
Tunnel protocol: ipv6-ipv4
Source: 192.0.2.2
Destination: 192.0.2.1
Current system time: 2026-11-29 11:44:36+00:00
Current input rate 0 bits/sec, 0 packets/sec
Current output rate 0 bits/sec, 0 packets/sec
Last 300 seconds input rate -- bits/sec, -- packets/sec
Last 300 seconds output rate -- bits/sec, -- packets/sec

Input:  7 packets, 700 bytes
Output: 13 packets, 1416 bytes

    Input bandwidth utilization  : --
    Output bandwidth utilization : --

Dataplane statistics:
  Detailed counters     : disabled
  Flow steering         : disabled
  Dropped packets       : 1
  Receive errors        : 0
  Transmit errors       : 0
```

**R2**

```text
<VortexROS> display ipv6 interface brief
*down: administratively down
^down: standby down
(s): spoofing

The number of interface that is UP in Physical is 3
The number of interface that is DOWN in Physical is 0
The number of interface that is UP in Protocol is 1
The number of interface that is DOWN in Protocol is 2

Interface               IPv6 Address/Mask     Physical  Protocol  VPN-Instance
Ethernet0               unassigned            up        down      default
Ethernet1               unassigned            up        down      default
Tunnel2                 2001:db8:40::2/64     up        up        default
```

**R2**

```text
<VortexROS> display ipv6 routing-table protocol direct
Routing Table : default
         Destinations : 2        Routes : 2        Configured Routes : 2

Direct routing table status : <Active>
         Destinations : 2        Routes : 2

Destination  : 2001:db8:40::                           PrefixLength : 64
NextHop      : -                                       Preference   : 0
Cost         : 0                                       Protocol     : Direct
RelayNextHop : -                                       Flags        : D
Interface    : Tunnel2                                 VPN-Instance : default

Destination  : 2001:db8:40::2                          PrefixLength : 128
NextHop      : -                                       Preference   : 0
Cost         : 0                                       Protocol     : Direct
RelayNextHop : -                                       Flags        : D
Interface    : Tunnel2                                 VPN-Instance : default
```
