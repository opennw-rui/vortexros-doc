---
nav_title: 默认路由表中的双端 GRE
---


# 默认路由表中的双端 GRE

## 拓扑

![R1、R2 的设备互联](default-routing-table.svg)

## 配置条件

准备两台三层设备。各端的本机外层地址必须存在，且能在选定底层路由表中到达对端地址。规划独立的隧道内层网段。

R1、R2 用 GE0/0/1 上的 192.0.2.1 和 192.0.2.2 作为外层地址，经 Tunnel1 承载 10.0.12.0/30。双方 GRE key 均为 100。

## 配置步骤

两台设备分别在系统视图录入各自的配置片段，退出功能视图后提交。

**R1**

```vortexros-config
interface GE0/0/1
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
interface GE0/0/1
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

两端隧道为 up，10.0.12.0/30 为直连。R1 ping 10.0.12.2，R2 ping 10.0.12.1。撤掉某端底层可达路径后检查状态变化，恢复路径时复查双向流量。

## 对应配置的实测结果

本例保留旧版接口详情。当前版本只在物理口显示 `Flow steering`。

以下为两台设备的查询节选。

**R1**

```text
<VortexROS> display interface Tunnel 1
Tunnel1 current state : UP
Line protocol current state : UP
Description:
Route Port, The Maximum Transmit Unit is 1472 bytes
Internet Address is 10.0.12.1/30
Hardware address : 0000-0000-0000
Last physical up time   : 2026-12-22 09:33:41 UTC+00:00
Physical is GRE tunnel
VPN-Instance Name is default
Tunnel protocol: gre
Source: 192.0.2.1
Destination: 192.0.2.2
GRE key: 100
Current system time: 2026-12-22 09:34:09 UTC+00:00
Current input rate 0 bits/sec, 0 packets/sec
Current output rate 0 bits/sec, 0 packets/sec

Input:  5 packets, 420 bytes
Output: 11 packets, 1192 bytes

Dataplane statistics:
  Detailed counters     : disabled
  Flow steering         : disabled
  Punted packets        : 0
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
    192.0.2.0/24   Direct  0    0         D    -                GE0/0/1         default
    192.0.2.1/32   Direct  0    0         D    -                GE0/0/1         default
```

**R2**

```text
<VortexROS> display interface Tunnel 1
Tunnel1 current state : UP
Line protocol current state : UP
Description:
Route Port, The Maximum Transmit Unit is 1472 bytes
Internet Address is 10.0.12.2/30
Hardware address : 0000-0000-0000
Last physical up time   : 2026-12-22 09:33:41 UTC+00:00
Physical is GRE tunnel
VPN-Instance Name is default
Tunnel protocol: gre
Source: 192.0.2.2
Destination: 192.0.2.1
GRE key: 100
Current system time: 2026-12-22 09:34:10 UTC+00:00
Current input rate 0 bits/sec, 0 packets/sec
Current output rate 0 bits/sec, 0 packets/sec

Input:  5 packets, 420 bytes
Output: 10 packets, 1080 bytes

Dataplane statistics:
  Detailed counters     : disabled
  Flow steering         : disabled
  Punted packets        : 0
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
    192.0.2.0/24   Direct  0    0         D    -                GE0/0/1         default
    192.0.2.2/32   Direct  0    0         D    -                GE0/0/1         default
```

**R1**

```text
<VortexROS> ping -c 3 10.0.12.2
PING 10.0.12.2 (10.0.12.2) 56(84) bytes of data.
64 bytes from 10.0.12.2: icmp_seq=1 ttl=64 time=0.466 ms
64 bytes from 10.0.12.2: icmp_seq=2 ttl=64 time=0.670 ms
64 bytes from 10.0.12.2: icmp_seq=3 ttl=64 time=0.788 ms

--- 10.0.12.2 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2073ms
rtt min/avg/max/mdev = 0.466/0.641/0.788/0.133 ms
```

**R2**

```text
<VortexROS> ping -c 3 10.0.12.1
PING 10.0.12.1 (10.0.12.1) 56(84) bytes of data.
64 bytes from 10.0.12.1: icmp_seq=1 ttl=64 time=1.21 ms
64 bytes from 10.0.12.1: icmp_seq=2 ttl=64 time=1.54 ms
64 bytes from 10.0.12.1: icmp_seq=3 ttl=64 time=0.910 ms

--- 10.0.12.1 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2003ms
rtt min/avg/max/mdev = 0.910/1.219/1.538/0.256 ms
```
