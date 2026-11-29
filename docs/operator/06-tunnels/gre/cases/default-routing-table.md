---
nav_title: 默认路由表中的双端 GRE
---


# 默认路由表中的双端 GRE

## 拓扑

![R1、R2 的设备互联](default-routing-table.svg)

## 配置条件

准备两台三层设备。各端的本机外层地址必须存在，且能在选定底层路由表中到达对端地址。规划独立的隧道内层网段。

R1、R2 用 Ethernet0 上的 192.0.2.1 和 192.0.2.2 作为外层地址，经 Tunnel1 承载 10.0.12.0/30。双方 GRE key 均为 100。

## 配置步骤

两台设备分别在系统视图录入各自的配置片段，退出功能视图后提交。

**R1**

```vortexros-config
interface Ethernet 0
 ip address 192.0.2.1 255.255.255.0
#
interface Tunnel 1
 tunnel-protocol gre
 source 192.0.2.1
 destination 192.0.2.2
 gre key 100
 mtu 1472
 ip address 10.0.12.1 255.255.255.252
#
return
```

**R2**

```vortexros-config
interface Ethernet 0
 ip address 192.0.2.2 255.255.255.0
#
interface Tunnel 1
 tunnel-protocol gre
 source 192.0.2.2
 destination 192.0.2.1
 gre key 100
 mtu 1472
 ip address 10.0.12.2 255.255.255.252
#
return
```

## 验证方法

```vortexros-cli
display interface Tunnel 1
display ip routing-table protocol direct
```

R1 执行 `display interface Tunnel 1` 的预期回显节选如下。

```text
Tunnel1 current state : UP
Line protocol current state : UP
Internet Address is 10.0.12.1/30
```

两端隧道为 up，10.0.12.0/30 为直连。R1 ping 10.0.12.2，R2 ping 10.0.12.1。撤掉某端底层可达路径后检查状态变化，恢复路径时复查双向流量。

## 对应配置的实测结果

以下节选对应上面两台设备的配置，使用 VortexROS 0.1.0-dev（integrated-r20）。地址与端口未作替换；时间、计数和动态学习结果会随实际环境变化。

**R1**

```text
<VortexROS> display interface Tunnel 1
Tunnel1 current state : UP
Line protocol current state : UP
Description:
Route Port,The Maximum Transmit Unit is 1472
Internet Address is 10.0.12.1/30
IP Sending Frames' Format is PKTFMT_ETHNT_2, Hardware address is 0000-0000-0000
Last physical up time   : 2026-11-29 11:38:05 UTC+00:00
Last physical down time : -
Physical is GRE tunnel
VPN-Instance Name is default
Tunnel protocol: gre
Source: 192.0.2.1
Destination: 192.0.2.2
GRE key: 100
Current system time: 2026-11-29 11:38:15+00:00
Current input rate 0 bits/sec, 0 packets/sec
Current output rate 0 bits/sec, 0 packets/sec
Last 300 seconds input rate -- bits/sec, -- packets/sec
Last 300 seconds output rate -- bits/sec, -- packets/sec

Input:  3 packets, 228 bytes
Output: 3 packets, 312 bytes

    Input bandwidth utilization  : --
    Output bandwidth utilization : --

Dataplane statistics:
  Detailed counters     : disabled
  Flow steering         : disabled
  Dropped packets       : 3
  Receive errors        : 0
  Transmit errors       : 0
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

    10.0.12.0/30   Direct  0    0         D    -                Tunnel1         default
    10.0.12.1/32   Direct  0    0         D    -                Tunnel1         default
    192.0.2.0/24   Direct  0    0         D    -                Ethernet0       default
    192.0.2.1/32   Direct  0    0         D    -                Ethernet0       default
```

**R2**

```text
<VortexROS> display interface Tunnel 1
Tunnel1 current state : UP
Line protocol current state : UP
Description:
Route Port,The Maximum Transmit Unit is 1472
Internet Address is 10.0.12.2/30
IP Sending Frames' Format is PKTFMT_ETHNT_2, Hardware address is 0000-0000-0000
Last physical up time   : 2026-11-29 11:38:05 UTC+00:00
Last physical down time : -
Physical is GRE tunnel
VPN-Instance Name is default
Tunnel protocol: gre
Source: 192.0.2.2
Destination: 192.0.2.1
GRE key: 100
Current system time: 2026-11-29 11:38:17+00:00
Current input rate 0 bits/sec, 0 packets/sec
Current output rate 0 bits/sec, 0 packets/sec
Last 300 seconds input rate -- bits/sec, -- packets/sec
Last 300 seconds output rate -- bits/sec, -- packets/sec

Input:  1 packets, 76 bytes
Output: 3 packets, 312 bytes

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
<VortexROS> display ip routing-table protocol direct
Route Flags: R - relay, D - download to fib, T - nexthop VPN instance, B - black hole route
-----------------------------------------------------------------------------------------------
Routing Table : default
         Destinations : 4        Routes : 4        Configured Routes : 4

Direct routing table status : <Active>
         Destinations : 4        Routes : 4

Destination/Mask   Proto   Pre  Cost    Flags  NextHop          Interface       VPN-Instance

    10.0.12.0/30   Direct  0    0         D    -                Tunnel1         default
    10.0.12.2/32   Direct  0    0         D    -                Tunnel1         default
    192.0.2.0/24   Direct  0    0         D    -                Ethernet0       default
    192.0.2.2/32   Direct  0    0         D    -                Ethernet0       default
```

**R1**

```text
<VortexROS> ping -c 3 10.0.12.2
PING 10.0.12.2 (10.0.12.2) 56(84) bytes of data.
64 bytes from 10.0.12.2: icmp_seq=1 ttl=64 time=1.91 ms
64 bytes from 10.0.12.2: icmp_seq=2 ttl=64 time=0.868 ms
64 bytes from 10.0.12.2: icmp_seq=3 ttl=64 time=0.873 ms

--- 10.0.12.2 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2045ms
rtt min/avg/max/mdev = 0.868/1.217/1.912/0.490 ms
```

**R2**

```text
<VortexROS> ping -c 3 10.0.12.1
PING 10.0.12.1 (10.0.12.1) 56(84) bytes of data.
64 bytes from 10.0.12.1: icmp_seq=1 ttl=64 time=0.920 ms
64 bytes from 10.0.12.1: icmp_seq=2 ttl=64 time=0.722 ms
64 bytes from 10.0.12.1: icmp_seq=3 ttl=64 time=0.785 ms

--- 10.0.12.1 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2006ms
rtt min/avg/max/mdev = 0.722/0.809/0.920/0.082 ms
```
