---
nav_title: RIPv2 两端交换 IPv4 前缀
---


# RIPv2 两端交换 IPv4 前缀

## 拓扑

![R1、R2 的设备互联](example-2.svg)

## 配置条件

在同一 IPv4 链路上配置兼容的 RIP 版本并准备要通告的网段。

R1 和 R2 运行在同一个 10.0.0.0/8 主类网络中的不同子网。互联链路为 10.12.0.0/24，环回地址分别为 10.255.0.1/32 和 10.255.0.2/32。

## 配置步骤

两台设备分别在系统视图录入各自的配置片段，退出功能视图后提交。

**R1**

```vortexros-config
interface GE0/0/1
 ip address 10.12.0.1 255.255.255.0
#
interface LoopBack 0
 ip address 10.255.0.1 255.255.255.255
#
rip 1
 version 2
 network 10.0.0.0
 silent-interface LoopBack 0
#
return
```

**R2**

```vortexros-config
interface GE0/0/1
 ip address 10.12.0.2 255.255.255.0
#
interface LoopBack 0
 ip address 10.255.0.2 255.255.255.255
#
rip 1
 version 2
 network 10.0.0.0
 silent-interface LoopBack 0
#
return
```

## 验证方法

```vortexros-cli
display rip 1 interface
display rip 1 database
display ip routing-table protocol rip
```

GE0/0/1 发送并接收 RIPv2 更新，环回保留通告但不发更新。R1 应学到经 10.12.0.2 的 10.255.0.2/32。删除对端的 RIP 进程后，该学习路由应被撤销。

## 对应配置的实测结果

以下为两台设备的查询节选。

**R1**

```text
<VortexROS> display rip 1 interface
RIP Process 1, VPN-Instance Public
Interface                Send  Receive Authentication
LoopBack0                2     2       -
GE0/0/1                  2     2       -
```

**R1**

```text
<VortexROS> display rip 1 database
RIP Process 1 Active Database
Destination/Mask                            Cost  NextHop                                  Interface/Source       Tag  TimeLeft
10.12.0.0/24                                1     0.0.0.0                                  self                   0    -
10.255.0.1/32                               1     0.0.0.0                                  self                   0    -
10.255.0.2/32                               2     10.12.0.2                                10.12.0.2              0    02:44
Total Entries: 3
```

**R1**

```text
<VortexROS> display ip routing-table protocol rip
Route Flags: R - relay, D - download to fib, T - nexthop VPN instance, B - black hole route
-----------------------------------------------------------------------------------------------
Routing Table : default
         Destinations : 1        Routes : 1        Configured Routes : 1

Rip routing table status : <Active>
         Destinations : 1        Routes : 1

Destination/Mask   Proto   Pre  Cost    Flags  NextHop          Interface       VPN-Instance

   10.255.0.2/32   RIP     100  2         D    10.12.0.2        GE0/0/1         default
```

**R2**

```text
<VortexROS> display rip 1 interface
RIP Process 1, VPN-Instance Public
Interface                Send  Receive Authentication
LoopBack0                2     2       -
GE0/0/1                  2     2       -
```

**R2**

```text
<VortexROS> display rip 1 database
RIP Process 1 Active Database
Destination/Mask                            Cost  NextHop                                  Interface/Source       Tag  TimeLeft
10.12.0.0/24                                1     0.0.0.0                                  self                   0    -
10.255.0.1/32                               2     10.12.0.1                                10.12.0.1              0    02:44
10.255.0.2/32                               1     0.0.0.0                                  self                   0    -
Total Entries: 3
```

**R2**

```text
<VortexROS> display ip routing-table protocol rip
Route Flags: R - relay, D - download to fib, T - nexthop VPN instance, B - black hole route
-----------------------------------------------------------------------------------------------
Routing Table : default
         Destinations : 1        Routes : 1        Configured Routes : 1

Rip routing table status : <Active>
         Destinations : 1        Routes : 1

Destination/Mask   Proto   Pre  Cost    Flags  NextHop          Interface       VPN-Instance

   10.255.0.1/32   RIP     100  2         D    10.12.0.1        GE0/0/1         default
```

**R1**

```text
<VortexROS> ping -c 3 10.255.0.2
PING 10.255.0.2 (10.255.0.2) 56(84) bytes of data.
64 bytes from 10.255.0.2: icmp_seq=1 ttl=64 time=0.683 ms
64 bytes from 10.255.0.2: icmp_seq=2 ttl=64 time=0.732 ms
64 bytes from 10.255.0.2: icmp_seq=3 ttl=64 time=0.768 ms

--- 10.255.0.2 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2074ms
rtt min/avg/max/mdev = 0.683/0.727/0.768/0.034 ms
```

**R2**

```text
<VortexROS> ping -c 3 10.255.0.1
PING 10.255.0.1 (10.255.0.1) 56(84) bytes of data.
64 bytes from 10.255.0.1: icmp_seq=1 ttl=64 time=1.71 ms
64 bytes from 10.255.0.1: icmp_seq=2 ttl=64 time=1.12 ms
64 bytes from 10.255.0.1: icmp_seq=3 ttl=64 time=1.41 ms

--- 10.255.0.1 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2004ms
rtt min/avg/max/mdev = 1.124/1.414/1.708/0.238 ms
```
