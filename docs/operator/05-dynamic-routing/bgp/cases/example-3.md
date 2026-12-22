---
nav_title: VPN 内的双栈 BGP 邻居与前缀
---

# VPN 内的双栈 BGP 邻居与前缀

## 拓扑与配置条件

![R1 与 R2 的设备互联](example-3.svg)

GE0/0/1 和 LoopBack0 均绑定 BLUE，在 VPN 地址族下建立直连 eBGP 邻居，分别发布 IPv4、IPv6 业务环回。此例不是 MPLS 的 VPNv4/VPNv6 核心会话。已完成[数据面激活](../../../../installation/05-vpp-startup.md)，两端使用独立 Console 管理；不要把正在使用的管理接口加入本例聚合或桥域。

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
 ip address 192.0.2.1 24
 ipv6 enable
 ipv6 address 2001:db8:12::1 64
#
interface LoopBack0
 ip bind vpn BLUE
 ip address 198.51.100.1 32
 ipv6 enable
 ipv6 address 2001:db8:1::1 128
#
bgp 64512
 router-id 198.51.100.1
 ipv4-family vpn-instance BLUE
  peer 192.0.2.2 as-number 64513
  network 198.51.100.1 32
 #
 ipv6-family vpn-instance BLUE
  peer 2001:db8:12::2 as-number 64513
  network 2001:db8:1::1 128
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
 ip address 192.0.2.2 24
 ipv6 enable
 ipv6 address 2001:db8:12::2 64
#
interface LoopBack0
 ip bind vpn BLUE
 ip address 198.51.100.2 32
 ipv6 enable
 ipv6 address 2001:db8:2::1 128
#
bgp 64513
 router-id 198.51.100.2
 ipv4-family vpn-instance BLUE
  peer 192.0.2.1 as-number 64512
  network 198.51.100.2 32
 #
 ipv6-family vpn-instance BLUE
  peer 2001:db8:12::1 as-number 64512
  network 2001:db8:2::1 128
#
return
```

## Display 与业务实测结果

以下为查询节选。

**R1**

```text
<VortexROS> ping -vpn-instance BLUE -c 3 198.51.100.2
PING 198.51.100.2 (198.51.100.2) 56(84) bytes of data.
64 bytes from 198.51.100.2: icmp_seq=1 ttl=64 time=0.567 ms
64 bytes from 198.51.100.2: icmp_seq=2 ttl=64 time=0.861 ms
64 bytes from 198.51.100.2: icmp_seq=3 ttl=64 time=1.86 ms

--- 198.51.100.2 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2027ms
rtt min/avg/max/mdev = 0.567/1.095/1.857/0.552 ms
```

**R1**

```text
<VortexROS> ping ipv6 vpn-instance BLUE -c 3 2001:db8:2::1
PING 2001:db8:2::1 (2001:db8:2::1) 56 data bytes
64 bytes from 2001:db8:2::1: icmp_seq=1 ttl=64 time=2.40 ms
64 bytes from 2001:db8:2::1: icmp_seq=2 ttl=64 time=1.16 ms
64 bytes from 2001:db8:2::1: icmp_seq=3 ttl=64 time=0.684 ms

--- 2001:db8:2::1 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2003ms
rtt min/avg/max/mdev = 0.684/1.414/2.399/0.722 ms
```

**R2**

```text
<VortexROS> ping -vpn-instance BLUE -c 3 198.51.100.1
PING 198.51.100.1 (198.51.100.1) 56(84) bytes of data.
64 bytes from 198.51.100.1: icmp_seq=1 ttl=64 time=3.01 ms
64 bytes from 198.51.100.1: icmp_seq=2 ttl=64 time=1.45 ms
64 bytes from 198.51.100.1: icmp_seq=3 ttl=64 time=1.68 ms

--- 198.51.100.1 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2002ms
rtt min/avg/max/mdev = 1.446/2.046/3.014/0.690 ms
```

**R2**

```text
<VortexROS> ping ipv6 vpn-instance BLUE -c 3 2001:db8:1::1
PING 2001:db8:1::1 (2001:db8:1::1) 56 data bytes
64 bytes from 2001:db8:1::1: icmp_seq=1 ttl=64 time=1.56 ms
64 bytes from 2001:db8:1::1: icmp_seq=2 ttl=64 time=0.693 ms
64 bytes from 2001:db8:1::1: icmp_seq=3 ttl=64 time=0.624 ms

--- 2001:db8:1::1 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2003ms
rtt min/avg/max/mdev = 0.624/0.959/1.561/0.426 ms
```

**R1**

```text
<VortexROS> display bgp vpnv4 vpn-instance BLUE peer
 BGP local router ID : 198.51.100.1
 Local AS number : 64512
 Total number of peers : 1                 Peers in established state : 1

  Peer            V          AS  MsgRcvd  MsgSent  OutQ  Up/Down       State       PrefRcv
  192.0.2.2       4       64513        5        5     0  00:00:14      Established       1
```

**R1**

```text
<VortexROS> display bgp vpnv6 vpn-instance BLUE peer
 BGP local router ID : 198.51.100.1
 Local AS number : 64512
 Total number of peers : 1                 Peers in established state : 1

  Peer            V          AS  MsgRcvd  MsgSent  OutQ  Up/Down       State       PrefRcv
  2001:db8:12::2  4       64513        6        8     0  00:00:13      Established       1
```

**R1**

```text
<VortexROS> display ip routing-table vpn-instance BLUE
Route Flags: R - relay, D - download to fib, T - nexthop VPN instance, B - black hole route
-----------------------------------------------------------------------------------------------
Routing Table : BLUE
         Destinations : 4         Routes : 4

Destination/Mask   Proto   Pre  Cost    Flags  NextHop          Interface       VPN-Instance

    192.0.2.0/24   Direct  0    0         D    -                GE0/0/1         BLUE
    192.0.2.1/32   Direct  0    0         D    -                GE0/0/1         BLUE
 198.51.100.1/32   Direct  0    0         D    -                LoopBack0       BLUE
 198.51.100.2/32   BGP     254  0         D    192.0.2.2        GE0/0/1         BLUE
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
NextHop      : fe80::5054:ff:fe42:1100                  Preference   : 254
Cost         : 0                                        Protocol     : BGP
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
<VortexROS> display bgp vpnv4 vpn-instance BLUE peer
 BGP local router ID : 198.51.100.2
 Local AS number : 64513
 Total number of peers : 1                 Peers in established state : 1

  Peer            V          AS  MsgRcvd  MsgSent  OutQ  Up/Down       State       PrefRcv
  192.0.2.1       4       64512        5        5     0  00:00:14      Established       1
```

**R2**

```text
<VortexROS> display bgp vpnv6 vpn-instance BLUE peer
 BGP local router ID : 198.51.100.2
 Local AS number : 64513
 Total number of peers : 1                 Peers in established state : 1

  Peer            V          AS  MsgRcvd  MsgSent  OutQ  Up/Down       State       PrefRcv
  2001:db8:12::1  4       64512        5        5     0  00:00:14      Established       1
```

**R2**

```text
<VortexROS> display ip routing-table vpn-instance BLUE
Route Flags: R - relay, D - download to fib, T - nexthop VPN instance, B - black hole route
-----------------------------------------------------------------------------------------------
Routing Table : BLUE
         Destinations : 4         Routes : 4

Destination/Mask   Proto   Pre  Cost    Flags  NextHop          Interface       VPN-Instance

    192.0.2.0/24   Direct  0    0         D    -                GE0/0/1         BLUE
    192.0.2.2/32   Direct  0    0         D    -                GE0/0/1         BLUE
 198.51.100.1/32   BGP     254  0         D    192.0.2.1        GE0/0/1         BLUE
 198.51.100.2/32   Direct  0    0         D    -                LoopBack0       BLUE
```

**R2**

```text
<VortexROS> display ipv6 routing-table vpn-instance BLUE
Routing Table : BLUE
         Destinations : 5         Routes : 5

Destination  : 2001:db8:1::1                            PrefixLength : 128
NextHop      : fe80::5054:ff:fe42:1000                  Preference   : 254
Cost         : 0                                        Protocol     : BGP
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
