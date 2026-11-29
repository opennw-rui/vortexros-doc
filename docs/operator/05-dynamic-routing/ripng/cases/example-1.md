---
nav_title: 配置 VPN 实例的 RIPng
---

# 配置 VPN 实例的 RIPng

## 拓扑与配置条件

![R1 与 R2 的设备互联](example-1.svg)

两台设备的 Ethernet0 直连，接口和业务环回都属于 BLUE，协议也在同一 VPN 中运行。两个 VPN 名称在各自设备本地使用，无需让默认表学习业务路由。已完成[数据面激活](../../../../installation/05-vpp-startup.md)，两端使用独立 Console 管理；不要把正在使用的管理接口加入本例聚合或桥域。

## 完整配置

分别在系统视图录入以下配置，执行 `commit`、`return`，验证后再 `save`。

**R1**

```vortexros-config
ip vpn-instance BLUE
 ipv4-family
 ipv6-family
#
interface Ethernet 0
 ip binding vpn-instance BLUE
 ipv6 enable
 ipv6 address 2001:db8:12::1 64
#
interface LoopBack 0
 ip binding vpn-instance BLUE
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
interface Ethernet 0
 ip binding vpn-instance BLUE
 ipv6 enable
 ipv6 address 2001:db8:12::2 64
#
interface LoopBack 0
 ip binding vpn-instance BLUE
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

以下节选来自上述配置的 integrated-r20 实测。端口与地址未替换，动态计时和计数以自己的设备为准。

**R1**

```text
<VortexROS> ping ipv6 vpn-instance BLUE -c 3 2001:db8:2::1
PING 2001:db8:2::1 (2001:db8:2::1) 56 data bytes
64 bytes from 2001:db8:2::1: icmp_seq=1 ttl=64 time=0.667 ms
64 bytes from 2001:db8:2::1: icmp_seq=2 ttl=64 time=0.720 ms
64 bytes from 2001:db8:2::1: icmp_seq=3 ttl=64 time=0.688 ms

--- 2001:db8:2::1 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2083ms
rtt min/avg/max/mdev = 0.667/0.691/0.720/0.021 ms
```

**R2**

```text
<VortexROS> ping ipv6 vpn-instance BLUE -c 3 2001:db8:1::1
PING 2001:db8:1::1 (2001:db8:1::1) 56 data bytes
64 bytes from 2001:db8:1::1: icmp_seq=1 ttl=64 time=0.716 ms
64 bytes from 2001:db8:1::1: icmp_seq=2 ttl=64 time=0.709 ms
64 bytes from 2001:db8:1::1: icmp_seq=3 ttl=64 time=0.734 ms

--- 2001:db8:1::1 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2059ms
rtt min/avg/max/mdev = 0.709/0.719/0.734/0.010 ms
```

**R1**

```text
<VortexROS> display ripng 2 interface
RIPng Process 2, VPN-Instance BLUE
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
<VortexROS> display ipv6 routing-table vpn-instance BLUE
Routing Table : BLUE
         Destinations : 4         Routes : 4

Destination  : 2001:db8:1::1                           PrefixLength : 128
NextHop      : -                                       Preference   : 0
Cost         : 0                                       Protocol     : Direct
RelayNextHop : -                                       Flags        : D
Interface    : LoopBack0                               VPN-Instance : BLUE

Destination  : 2001:db8:2::1                           PrefixLength : 128
NextHop      : fe80::5054:ff:fe56:100                  Preference   : 100
Cost         : 2                                       Protocol     : RIP
RelayNextHop : fe80::5054:ff:fe56:100                  Flags        : D
Interface    : Ethernet0                               VPN-Instance : BLUE

Destination  : 2001:db8:12::                           PrefixLength : 64
NextHop      : -                                       Preference   : 0
Cost         : 0                                       Protocol     : Direct
RelayNextHop : -                                       Flags        : D
Interface    : Ethernet0                               VPN-Instance : BLUE

Destination  : 2001:db8:12::1                          PrefixLength : 128
NextHop      : -                                       Preference   : 0
Cost         : 0                                       Protocol     : Direct
RelayNextHop : -                                       Flags        : D
Interface    : Ethernet0                               VPN-Instance : BLUE
```

**R2**

```text
<VortexROS> display ripng 2 interface
RIPng Process 2, VPN-Instance BLUE
Interface                Send  Receive Authentication
Ethernet0                1     1       -
LoopBack0                1     1       -
```

**R2**

```text
<VortexROS> display ripng 2 route
RIPng Process 2 Routing Table
Destination/Mask                            Cost  NextHop                                  Interface/Source       Tag  TimeLeft
2001:db8:1::1/128                           2     fe80::5054:ff:fe56:0                     Ethernet0              0    02:39
Total Routes: 1
```

**R2**

```text
<VortexROS> display ipv6 routing-table vpn-instance BLUE
Routing Table : BLUE
         Destinations : 4         Routes : 4

Destination  : 2001:db8:1::1                           PrefixLength : 128
NextHop      : fe80::5054:ff:fe56:0                    Preference   : 100
Cost         : 2                                       Protocol     : RIP
RelayNextHop : fe80::5054:ff:fe56:0                    Flags        : D
Interface    : Ethernet0                               VPN-Instance : BLUE

Destination  : 2001:db8:2::1                           PrefixLength : 128
NextHop      : -                                       Preference   : 0
Cost         : 0                                       Protocol     : Direct
RelayNextHop : -                                       Flags        : D
Interface    : LoopBack0                               VPN-Instance : BLUE

Destination  : 2001:db8:12::                           PrefixLength : 64
NextHop      : -                                       Preference   : 0
Cost         : 0                                       Protocol     : Direct
RelayNextHop : -                                       Flags        : D
Interface    : Ethernet0                               VPN-Instance : BLUE

Destination  : 2001:db8:12::2                          PrefixLength : 128
NextHop      : -                                       Preference   : 0
Cost         : 0                                       Protocol     : Direct
RelayNextHop : -                                       Flags        : D
Interface    : Ethernet0                               VPN-Instance : BLUE
```

## 撤销与注意事项

撤销本例协议或接口功能后提交，重新查询同一邻居、路由或地址。先解除仍在引用的对象，再删除接口或 VPN。不要用进程已运行替代路由和实际业务验证。
