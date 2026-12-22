---
nav_title: 配置 VPN 实例的 RIPng
---

# 配置 VPN 实例的 RIPng

## 拓扑与配置条件

![R1 与 R2 的设备互联](example-1.svg)

两台设备的 GE0/0/1 直连，接口和业务环回都属于 BLUE，协议也在同一 VPN 中运行。两个 VPN 名称在各自设备本地使用，无需让默认表学习业务路由。已完成[数据面激活](../../../../installation/05-vpp-startup.md)，两端使用独立 Console 管理；不要把正在使用的管理接口加入本例聚合或桥域。

## 完整配置

分别在系统视图录入以下配置，执行 `commit`、`return`，验证后再 `save`。

**R1**

```vortexros-config
ip vpn-instance BLUE
 ipv4-family
 ipv6-family
#
interface GE0/0/1
 ip bind vpn BLUE
 ipv6 enable
 ipv6 address 2001:db8:12::1 64
#
interface LoopBack 0
 ip bind vpn BLUE
 ipv6 enable
 ipv6 address 2001:db8:1::1 128
#
ripng 2 vpn-instance BLUE
 network 2001:db8:12::/64
 network 2001:db8:1::1/128
#
return
```

**R2**

```vortexros-config
ip vpn-instance BLUE
 ipv4-family
 ipv6-family
#
interface GE0/0/1
 ip bind vpn BLUE
 ipv6 enable
 ipv6 address 2001:db8:12::2 64
#
interface LoopBack 0
 ip bind vpn BLUE
 ipv6 enable
 ipv6 address 2001:db8:2::1 128
#
ripng 2 vpn-instance BLUE
 network 2001:db8:12::/64
 network 2001:db8:2::1/128
#
return
```

## Display 与业务实测结果

以下为查询节选。

**R1**

```text
<VortexROS> ping ipv6 vpn-instance BLUE -c 3 2001:db8:2::1
PING 2001:db8:2::1 (2001:db8:2::1) 56 data bytes
64 bytes from 2001:db8:2::1: icmp_seq=1 ttl=64 time=0.591 ms
64 bytes from 2001:db8:2::1: icmp_seq=2 ttl=64 time=1.31 ms
64 bytes from 2001:db8:2::1: icmp_seq=3 ttl=64 time=0.681 ms

--- 2001:db8:2::1 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2057ms
rtt min/avg/max/mdev = 0.591/0.862/1.314/0.321 ms
```

**R2**

```text
<VortexROS> ping ipv6 vpn-instance BLUE -c 3 2001:db8:1::1
PING 2001:db8:1::1 (2001:db8:1::1) 56 data bytes
64 bytes from 2001:db8:1::1: icmp_seq=1 ttl=64 time=2.13 ms
64 bytes from 2001:db8:1::1: icmp_seq=2 ttl=64 time=0.699 ms
64 bytes from 2001:db8:1::1: icmp_seq=3 ttl=64 time=0.825 ms

--- 2001:db8:1::1 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2050ms
rtt min/avg/max/mdev = 0.699/1.217/2.127/0.645 ms
```

**R1**

```text
<VortexROS> display ripng 2 interface
RIPng Process 2, VPN-Instance BLUE
Interface                Send  Receive Authentication
LoopBack0                1     1       -
GE0/0/1                  1     1       -
```

**R1**

```text
<VortexROS> display ripng 2 route
RIPng Process 2 Routing Table
Destination/Mask                            Cost  NextHop                                  Interface/Source       Tag  TimeLeft
2001:db8:2::1/128                           2     fe80::5054:ff:fe42:1100                  GE0/0/1                0    02:38
Total Routes: 1
```

**R1**

```text
<VortexROS> display ipv6 routing-table vpn-instance BLUE
Routing Table : BLUE
         Destinations : 5         Routes : 5

Destination  : 2001:db8:1::1                            PrefixLength : 128
NextHop      : -                                        Preference   : 0
Cost         : 0                                        Protocol     : Direct
RelayNextHop : -                                        Flags        : D
Interface    : LoopBack0                                VPN-Instance : BLUE

Destination  : 2001:db8:2::1                            PrefixLength : 128
NextHop      : fe80::5054:ff:fe42:1100                  Preference   : 100
Cost         : 2                                        Protocol     : RIP
RelayNextHop : fe80::5054:ff:fe42:1100                  Flags        : D
Interface    : GE0/0/1                                  VPN-Instance : BLUE

Destination  : 2001:db8:12::                            PrefixLength : 64
NextHop      : -                                        Preference   : 0
Cost         : 0                                        Protocol     : Direct
RelayNextHop : -                                        Flags        : D
Interface    : GE0/0/1                                  VPN-Instance : BLUE

Destination  : 2001:db8:12::1                           PrefixLength : 128
NextHop      : -                                        Preference   : 0
Cost         : 0                                        Protocol     : Direct
RelayNextHop : -                                        Flags        : D
Interface    : GE0/0/1                                  VPN-Instance : BLUE

Destination  : fe80::                                   PrefixLength : 64
NextHop      : -                                        Preference   : 0
Cost         : 0                                        Protocol     : Direct
RelayNextHop : -                                        Flags        : D
Interface    : LoopBack0                                VPN-Instance : BLUE
```

**R2**

```text
<VortexROS> display ripng 2 interface
RIPng Process 2, VPN-Instance BLUE
Interface                Send  Receive Authentication
LoopBack0                1     1       -
GE0/0/1                  1     1       -
```

**R2**

```text
<VortexROS> display ripng 2 route
RIPng Process 2 Routing Table
Destination/Mask                            Cost  NextHop                                  Interface/Source       Tag  TimeLeft
2001:db8:1::1/128                           2     fe80::5054:ff:fe42:1000                  GE0/0/1                0    02:30
Total Routes: 1
```

**R2**

```text
<VortexROS> display ipv6 routing-table vpn-instance BLUE
Routing Table : BLUE
         Destinations : 5         Routes : 5

Destination  : 2001:db8:1::1                            PrefixLength : 128
NextHop      : fe80::5054:ff:fe42:1000                  Preference   : 100
Cost         : 2                                        Protocol     : RIP
RelayNextHop : fe80::5054:ff:fe42:1000                  Flags        : D
Interface    : GE0/0/1                                  VPN-Instance : BLUE

Destination  : 2001:db8:2::1                            PrefixLength : 128
NextHop      : -                                        Preference   : 0
Cost         : 0                                        Protocol     : Direct
RelayNextHop : -                                        Flags        : D
Interface    : LoopBack0                                VPN-Instance : BLUE

Destination  : 2001:db8:12::                            PrefixLength : 64
NextHop      : -                                        Preference   : 0
Cost         : 0                                        Protocol     : Direct
RelayNextHop : -                                        Flags        : D
Interface    : GE0/0/1                                  VPN-Instance : BLUE

Destination  : 2001:db8:12::2                           PrefixLength : 128
NextHop      : -                                        Preference   : 0
Cost         : 0                                        Protocol     : Direct
RelayNextHop : -                                        Flags        : D
Interface    : GE0/0/1                                  VPN-Instance : BLUE

Destination  : fe80::                                   PrefixLength : 64
NextHop      : -                                        Preference   : 0
Cost         : 0                                        Protocol     : Direct
RelayNextHop : -                                        Flags        : D
Interface    : LoopBack0                                VPN-Instance : BLUE
```

## 撤销与注意事项

撤销本例协议或接口功能后提交，重新查询同一邻居、路由或地址。先解除仍在引用的对象，再删除接口或 VPN。不要用进程已运行替代路由和实际业务验证。
