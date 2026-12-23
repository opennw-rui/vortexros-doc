---
nav_title: IPv4 业务经 IPv4 底层
---


# IPv4 业务经 IPv4 底层

## 拓扑

![R1、R2 的设备互联](ipv4-over-ipv4.svg)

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
 tunnel-protocol ipv4-ipv4
 source 192.0.2.1
 destination 192.0.2.2
 ip address 10.0.12.1 255.255.255.252
#
return
```

**R2**

```vortexros-config
interface GE0/0/1
 ip address 192.0.2.2 255.255.255.0
#
interface Tunnel 2
 tunnel-protocol ipv4-ipv4
 source 192.0.2.2
 destination 192.0.2.1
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

本例保留旧版接口详情。当前版本只在物理口显示 `Flow steering`。

下面是两端的实际探测及隧道查询回显。

**R1**

```text
<VortexROS> ping -c 3 10.0.12.2
PING 10.0.12.2 (10.0.12.2) 56(84) bytes of data.
64 bytes from 10.0.12.2: icmp_seq=1 ttl=64 time=1.66 ms
64 bytes from 10.0.12.2: icmp_seq=2 ttl=64 time=2.07 ms
64 bytes from 10.0.12.2: icmp_seq=3 ttl=64 time=1.21 ms

--- 10.0.12.2 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2003ms
rtt min/avg/max/mdev = 1.205/1.646/2.071/0.353 ms
```

**R2**

```text
<VortexROS> ping -c 3 10.0.12.1
PING 10.0.12.1 (10.0.12.1) 56(84) bytes of data.
64 bytes from 10.0.12.1: icmp_seq=1 ttl=64 time=0.478 ms
64 bytes from 10.0.12.1: icmp_seq=2 ttl=64 time=0.720 ms
64 bytes from 10.0.12.1: icmp_seq=3 ttl=64 time=0.799 ms

--- 10.0.12.1 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2036ms
rtt min/avg/max/mdev = 0.478/0.665/0.799/0.136 ms
```

**R1**

```text
<VortexROS> display interface Tunnel 2
Tunnel2 current state : UP
Line protocol current state : UP
Description:
Route Port, The Maximum Transmit Unit is 1480 bytes
Internet Address is 10.0.12.1/30
Hardware address : 0000-0000-0000
Last physical up time   : 2026-12-22 09:28:26 UTC+00:00
Physical is IP tunnel
VPN-Instance Name is default
Tunnel protocol: ipv4-ipv4
Source: 192.0.2.1
Destination: 192.0.2.2
Current system time: 2026-12-22 09:28:38 UTC+00:00
Current input rate 1345 bits/sec, 2 packets/sec
Current output rate 1665 bits/sec, 2 packets/sec

Input:  10 packets, 808 bytes
Output: 10 packets, 1008 bytes

Dataplane statistics:
  Detailed counters     : disabled
  Flow steering         : disabled
  Punted packets        : 0
  Receive errors        : 0
  Transmit errors       : 0
```

**R1**

```text
<VortexROS> display ip interface brief
*down: administratively down
^down: standby down
(s): spoofing

The number of interface that is UP in Physical is 5
The number of interface that is DOWN in Physical is 0
The number of interface that is UP in Protocol is 2
The number of interface that is DOWN in Protocol is 3

Interface               IP Address/Mask     Physical  Protocol  VPN-Instance
GE0/0/1                 192.0.2.1/24        up        up        default
GE0/0/2                 unassigned          up        down      default
GE0/0/3                 unassigned          up        down      default
GE0/0/4                 unassigned          up        down      default
Tunnel2                 10.0.12.1/30        up        up        default
```

**R1**

```text
<VortexROS> display ip routing-table protocol direct
Route Flags: R - relay, D - download to fib, T - nexthop VPN instance, B - black hole route
-----------------------------------------------------------------------------------------------
Routing Table : default
         Destinations : 4        Routes : 4        Configured Routes : 4

Direct routing table status : <Active>
         Destinations : 4        Routes : 4

Destination/Mask   Proto   Pre  Cost    Flags  NextHop          Interface       VPN-Instance

    10.0.12.0/30   Direct  0    0         D    -                Tunnel2         default
    10.0.12.1/32   Direct  0    0         D    -                Tunnel2         default
    192.0.2.0/24   Direct  0    0         D    -                GE0/0/1         default
    192.0.2.1/32   Direct  0    0         D    -                GE0/0/1         default
```

**R2**

```text
<VortexROS> display interface Tunnel 2
Tunnel2 current state : UP
Line protocol current state : UP
Description:
Route Port, The Maximum Transmit Unit is 1480 bytes
Internet Address is 10.0.12.2/30
Hardware address : 0000-0000-0000
Last physical up time   : 2026-12-22 09:28:25 UTC+00:00
Physical is IP tunnel
VPN-Instance Name is default
Tunnel protocol: ipv4-ipv4
Source: 192.0.2.2
Destination: 192.0.2.1
Current system time: 2026-12-22 09:28:38 UTC+00:00
Current input rate 1344 bits/sec, 2 packets/sec
Current output rate 1664 bits/sec, 2 packets/sec

Input:  8 packets, 656 bytes
Output: 10 packets, 1008 bytes

Dataplane statistics:
  Detailed counters     : disabled
  Flow steering         : disabled
  Punted packets        : 0
  Receive errors        : 0
  Transmit errors       : 0
```

**R2**

```text
<VortexROS> display ip interface brief
*down: administratively down
^down: standby down
(s): spoofing

The number of interface that is UP in Physical is 5
The number of interface that is DOWN in Physical is 0
The number of interface that is UP in Protocol is 2
The number of interface that is DOWN in Protocol is 3

Interface               IP Address/Mask     Physical  Protocol  VPN-Instance
GE0/0/1                 192.0.2.2/24        up        up        default
GE0/0/2                 unassigned          up        down      default
GE0/0/3                 unassigned          up        down      default
GE0/0/4                 unassigned          up        down      default
Tunnel2                 10.0.12.2/30        up        up        default
```

**R2**

```text
<VortexROS> display ip routing-table protocol direct
Route Flags: R - relay, D - download to fib, T - nexthop VPN instance, B - black hole route
-----------------------------------------------------------------------------------------------
Routing Table : default
         Destinations : 4        Routes : 4        Configured Routes : 4

Direct routing table status : <Active>
         Destinations : 4        Routes : 4

Destination/Mask   Proto   Pre  Cost    Flags  NextHop          Interface       VPN-Instance

    10.0.12.0/30   Direct  0    0         D    -                Tunnel2         default
    10.0.12.2/32   Direct  0    0         D    -                Tunnel2         default
    192.0.2.0/24   Direct  0    0         D    -                GE0/0/1         default
    192.0.2.2/32   Direct  0    0         D    -                GE0/0/1         default
```
