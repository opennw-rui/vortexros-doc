---
nav_title: RIPng 两端交换 IPv6 环回
---


# RIPng 两端交换 IPv6 环回

## 拓扑

![R1、R2 的设备互联](example-2.svg)

## 配置条件

准备已配置 IPv6 的链路。如果使用 BLUE，先创建并配置相应的 IPv6 VPN 实例。

R1 与 R2 的 Ethernet0 接入 2001:db8:12::/64。各自通告 LoopBack0 的 /128。

## 配置步骤

两台设备分别在系统视图录入各自的配置片段，退出功能视图后提交。

**R1**

```vortexros-config
interface Ethernet 0
 ipv6 enable
 ipv6 address 2001:db8:12::1 64
#
interface LoopBack 0
 ipv6 enable
 ipv6 address 2001:db8:1::1 128
#
ripng 2
 network 2001:db8:12::/64
 network 2001:db8:1::1/128
#
return
```

**R2**

```vortexros-config
interface Ethernet 0
 ipv6 enable
 ipv6 address 2001:db8:12::2 64
#
interface LoopBack 0
 ipv6 enable
 ipv6 address 2001:db8:2::1 128
#
ripng 2
 network 2001:db8:12::/64
 network 2001:db8:2::1/128
#
return
```

## 验证方法

```vortexros-cli
display ripng 2 interface
display ripng 2 route
display ipv6 routing-table protocol ripng
```

R1 应学到 2001:db8:2::1/128，下一跳为 R2 的链路本地地址，R2 可看到相反方向的路由。若撤销其中一个 network，等待更新后确认相应路由消失。

## 对应配置的实测结果

以下节选对应上面两台设备的配置，使用 VortexROS 0.1.0-dev（integrated-r20）。地址与端口未作替换；时间、计数和动态学习结果会随实际环境变化。

**R1**

```text
<VortexROS> ping ipv6 -c 3 2001:db8:2::1
PING 2001:db8:2::1 (2001:db8:2::1) 56 data bytes
64 bytes from 2001:db8:2::1: icmp_seq=1 ttl=64 time=2.92 ms
64 bytes from 2001:db8:2::1: icmp_seq=2 ttl=64 time=0.964 ms
64 bytes from 2001:db8:2::1: icmp_seq=3 ttl=64 time=0.614 ms

--- 2001:db8:2::1 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2002ms
rtt min/avg/max/mdev = 0.614/1.499/2.919/1.014 ms
```

**R2**

```text
<VortexROS> ping ipv6 -c 3 2001:db8:1::1
PING 2001:db8:1::1 (2001:db8:1::1) 56 data bytes
64 bytes from 2001:db8:1::1: icmp_seq=1 ttl=64 time=3.35 ms
64 bytes from 2001:db8:1::1: icmp_seq=2 ttl=64 time=0.744 ms
64 bytes from 2001:db8:1::1: icmp_seq=3 ttl=64 time=0.622 ms

--- 2001:db8:1::1 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2056ms
rtt min/avg/max/mdev = 0.622/1.571/3.349/1.257 ms
```

**R1**

```text
<VortexROS> display ripng 2 interface
RIPng Process 2, VPN-Instance Public
Interface                Send  Receive Authentication
Ethernet0                1     1       -
LoopBack0                1     1       -
```

**R1**

```text
<VortexROS> display ripng 2 route
RIPng Process 2 Routing Table
Destination/Mask                            Cost  NextHop                                  Interface/Source       Tag  TimeLeft
2001:db8:2::1/128                           2     fe80::5054:ff:fe56:100                   Ethernet0              0    02:41
Total Routes: 1
```

**R1**

```text
<VortexROS> display ipv6 routing-table protocol ripng
Routing Table : default
         Destinations : 0        Routes : 0        Configured Routes : 0

Ripng routing table status : <Active>
         Destinations : 0        Routes : 0
```

**R2**

```text
<VortexROS> display ripng 2 interface
RIPng Process 2, VPN-Instance Public
Interface                Send  Receive Authentication
Ethernet0                1     1       -
LoopBack0                1     1       -
```

**R2**

```text
<VortexROS> display ripng 2 route
RIPng Process 2 Routing Table
Destination/Mask                            Cost  NextHop                                  Interface/Source       Tag  TimeLeft
2001:db8:1::1/128                           2     fe80::5054:ff:fe56:0                     Ethernet0              0    02:58
Total Routes: 1
```

**R2**

```text
<VortexROS> display ipv6 routing-table protocol ripng
Routing Table : default
         Destinations : 0        Routes : 0        Configured Routes : 0

Ripng routing table status : <Active>
         Destinations : 0        Routes : 0
```
