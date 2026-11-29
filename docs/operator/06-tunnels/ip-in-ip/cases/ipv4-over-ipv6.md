---
nav_title: IPv4 业务经 IPv6 底层
---


# IPv4 业务经 IPv6 底层

## 拓扑

![R1、R2 的设备互联](ipv4-over-ipv6.svg)

## 配置条件

准备两个可达的三层外层端点，并按内层和外层地址族选择相同的封装模式。隧道网络与底层链路使用不同网段。

R1 与 R2 的 Ethernet0 互联。外层使用两端真实接口地址，内层通过 Tunnel2 组成独立的业务网段。以下模式分别部署，不在同一个 Tunnel2 上叠加。

## 配置步骤

两台设备分别在系统视图录入各自的配置片段，退出功能视图后提交。

**R1**

```vortexros-config
interface Ethernet 0
 ipv6 enable
 ipv6 address 2001:db8:12::1 64
#
interface Tunnel 2
 tunnel-protocol ipv4-ipv6
 source 2001:db8:12::1
 destination 2001:db8:12::2
 ip address 10.0.12.1 255.255.255.252
#
return
```

**R2**

```vortexros-config
interface Ethernet 0
 ipv6 enable
 ipv6 address 2001:db8:12::2 64
#
interface Tunnel 2
 tunnel-protocol ipv4-ipv6
 source 2001:db8:12::2
 destination 2001:db8:12::1
 ip address 10.0.12.2 255.255.255.252
#
return
```

## 验证方法

```vortexros-cli
display interface Tunnel 2
display ip interface brief
display ip routing-table protocol direct
```

隧道接口应为 up，直连前缀 10.0.12.0/30 指向 Tunnel2。分别从两端 ping 对端的隧道 IPv4 地址。

## 对应配置的实测结果

以下节选对应上面两台设备的配置，使用 VortexROS 0.1.0-dev（integrated-r20）。地址与端口未作替换；时间、计数和动态学习结果会随实际环境变化。

**R1**

```text
<VortexROS> ping -c 3 10.0.12.2
PING 10.0.12.2 (10.0.12.2) 56(84) bytes of data.
64 bytes from 10.0.12.2: icmp_seq=1 ttl=64 time=0.918 ms
64 bytes from 10.0.12.2: icmp_seq=2 ttl=64 time=0.668 ms
64 bytes from 10.0.12.2: icmp_seq=3 ttl=64 time=0.624 ms

--- 10.0.12.2 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2034ms
rtt min/avg/max/mdev = 0.624/0.736/0.918/0.129 ms
```

**R2**

```text
<VortexROS> ping -c 3 10.0.12.1
PING 10.0.12.1 (10.0.12.1) 56(84) bytes of data.
64 bytes from 10.0.12.1: icmp_seq=1 ttl=64 time=1.56 ms
64 bytes from 10.0.12.1: icmp_seq=2 ttl=64 time=0.627 ms
64 bytes from 10.0.12.1: icmp_seq=3 ttl=64 time=0.575 ms

--- 10.0.12.1 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2008ms
rtt min/avg/max/mdev = 0.575/0.921/1.561/0.453 ms
```

**R1**

```text
<VortexROS> display interface Tunnel 2
Tunnel2 current state : UP
Line protocol current state : UP
Description:
Route Port,The Maximum Transmit Unit is 1460
Internet Address is 10.0.12.1/30
IP Sending Frames' Format is PKTFMT_ETHNT_2, Hardware address is 0000-0000-0000
Last physical up time   : 2026-11-29 11:43:33 UTC+00:00
Last physical down time : 2026-11-29 11:43:32 UTC+00:00
Physical is IP tunnel
VPN-Instance Name is default
Tunnel protocol: ipv4-ipv6
Source: 2001:db8:12::1
Destination: 2001:db8:12::2
Current system time: 2026-11-29 11:44:07+00:00
Current input rate 671 bits/sec, 0 packets/sec
Current output rate 991 bits/sec, 0 packets/sec
Last 300 seconds input rate -- bits/sec, -- packets/sec
Last 300 seconds output rate -- bits/sec, -- packets/sec

Input:  7 packets, 588 bytes
Output: 13 packets, 1580 bytes

    Input bandwidth utilization  : --
    Output bandwidth utilization : --

Dataplane statistics:
  Detailed counters     : disabled
  Flow steering         : disabled
  Dropped packets       : 0
  Punted packets        : 0
  Transmit errors       : 0
```

**R1**

```text
<VortexROS> display ip interface brief
*down: administratively down
^down: standby down
(s): spoofing

The number of interface that is UP in Physical is 3
The number of interface that is DOWN in Physical is 0
The number of interface that is UP in Protocol is 1
The number of interface that is DOWN in Protocol is 2

Interface               IP Address/Mask     Physical  Protocol  VPN-Instance
Ethernet0               unassigned          up        down      default
Ethernet1               unassigned          up        down      default
Tunnel2                 10.0.12.1/30        up        up        default
```

**R1**

```text
<VortexROS> display ip routing-table protocol direct
Route Flags: R - relay, D - download to fib, T - nexthop VPN instance, B - black hole route
-----------------------------------------------------------------------------------------------
Routing Table : default
         Destinations : 2        Routes : 2        Configured Routes : 2

Direct routing table status : <Active>
         Destinations : 2        Routes : 2

Destination/Mask   Proto   Pre  Cost    Flags  NextHop          Interface       VPN-Instance

    10.0.12.0/30   Direct  0    0         D    -                Tunnel2         default
    10.0.12.1/32   Direct  0    0         D    -                Tunnel2         default
```

**R2**

```text
<VortexROS> display interface Tunnel 2
Tunnel2 current state : UP
Line protocol current state : UP
Description:
Route Port,The Maximum Transmit Unit is 1460
Internet Address is 10.0.12.2/30
IP Sending Frames' Format is PKTFMT_ETHNT_2, Hardware address is 0000-0000-0000
Last physical up time   : 2026-11-29 11:43:33 UTC+00:00
Last physical down time : 2026-11-29 11:43:32 UTC+00:00
Physical is IP tunnel
VPN-Instance Name is default
Tunnel protocol: ipv4-ipv6
Source: 2001:db8:12::2
Destination: 2001:db8:12::1
Current system time: 2026-11-29 11:44:09+00:00
Current input rate 0 bits/sec, 0 packets/sec
Current output rate 0 bits/sec, 0 packets/sec
Last 300 seconds input rate -- bits/sec, -- packets/sec
Last 300 seconds output rate -- bits/sec, -- packets/sec

Input:  8 packets, 672 bytes
Output: 12 packets, 1456 bytes

    Input bandwidth utilization  : --
    Output bandwidth utilization : --

Dataplane statistics:
  Detailed counters     : disabled
  Flow steering         : disabled
  Dropped packets       : 0
  Punted packets        : 0
  Transmit errors       : 0
```

**R2**

```text
<VortexROS> display ip interface brief
*down: administratively down
^down: standby down
(s): spoofing

The number of interface that is UP in Physical is 3
The number of interface that is DOWN in Physical is 0
The number of interface that is UP in Protocol is 1
The number of interface that is DOWN in Protocol is 2

Interface               IP Address/Mask     Physical  Protocol  VPN-Instance
Ethernet0               unassigned          up        down      default
Ethernet1               unassigned          up        down      default
Tunnel2                 10.0.12.2/30        up        up        default
```

**R2**

```text
<VortexROS> display ip routing-table protocol direct
Route Flags: R - relay, D - download to fib, T - nexthop VPN instance, B - black hole route
-----------------------------------------------------------------------------------------------
Routing Table : default
         Destinations : 2        Routes : 2        Configured Routes : 2

Direct routing table status : <Active>
         Destinations : 2        Routes : 2

Destination/Mask   Proto   Pre  Cost    Flags  NextHop          Interface       VPN-Instance

    10.0.12.0/30   Direct  0    0         D    -                Tunnel2         default
    10.0.12.2/32   Direct  0    0         D    -                Tunnel2         default
```
