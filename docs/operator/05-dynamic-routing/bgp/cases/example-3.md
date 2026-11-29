---
nav_title: VPN 内的双栈 BGP 邻居与前缀
---

# VPN 内的双栈 BGP 邻居与前缀

## 拓扑与配置条件

![R1 与 R2 的设备互联](example-3.svg)

Ethernet0 和 LoopBack0 均绑定 BLUE，在 VPN 地址族下建立直连 eBGP 邻居，分别发布 IPv4、IPv6 业务环回。此例不是 MPLS 的 VPNv4/VPNv6 核心会话。已完成[数据面激活](../../../../installation/05-vpp-startup.md)，两端使用独立 Console 管理；不要把正在使用的管理接口加入本例聚合或桥域。

## 完整配置

分别在系统视图录入以下配置，执行 `commit`、`return`，验证后再 `save`。

**R1**

```vortexros-config
ip vpn-instance BLUE
 ipv4-family
 ipv6-family
#
interface Ethernet0
 ip binding vpn-instance BLUE
 ip address 192.0.2.1 24
 ipv6 enable
 ipv6 address 2001:db8:12::1 64
#
interface LoopBack0
 ip binding vpn-instance BLUE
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
interface Ethernet0
 ip binding vpn-instance BLUE
 ip address 192.0.2.2 24
 ipv6 enable
 ipv6 address 2001:db8:12::2 64
#
interface LoopBack0
 ip binding vpn-instance BLUE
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

以下节选来自上述配置的 integrated-r20 实测。端口与地址未替换，动态计时和计数以自己的设备为准。

**R1**

```text
<VortexROS> ping -vpn-instance BLUE -c 3 198.51.100.2
PING 198.51.100.2 (198.51.100.2) 56(84) bytes of data.
64 bytes from 198.51.100.2: icmp_seq=1 ttl=64 time=0.807 ms
64 bytes from 198.51.100.2: icmp_seq=2 ttl=64 time=0.652 ms
64 bytes from 198.51.100.2: icmp_seq=3 ttl=64 time=0.609 ms

--- 198.51.100.2 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2089ms
rtt min/avg/max/mdev = 0.609/0.689/0.807/0.085 ms
```

**R1**

```text
<VortexROS> ping ipv6 vpn-instance BLUE -c 3 2001:db8:2::1
PING 2001:db8:2::1 (2001:db8:2::1) 56 data bytes
64 bytes from 2001:db8:2::1: icmp_seq=1 ttl=64 time=0.711 ms
64 bytes from 2001:db8:2::1: icmp_seq=2 ttl=64 time=0.864 ms
64 bytes from 2001:db8:2::1: icmp_seq=3 ttl=64 time=0.808 ms

--- 2001:db8:2::1 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2037ms
rtt min/avg/max/mdev = 0.711/0.794/0.864/0.063 ms
```

**R2**

```text
<VortexROS> ping -vpn-instance BLUE -c 3 198.51.100.1
PING 198.51.100.1 (198.51.100.1) 56(84) bytes of data.
64 bytes from 198.51.100.1: icmp_seq=1 ttl=64 time=0.586 ms
64 bytes from 198.51.100.1: icmp_seq=2 ttl=64 time=0.679 ms
64 bytes from 198.51.100.1: icmp_seq=3 ttl=64 time=0.663 ms

--- 198.51.100.1 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2066ms
rtt min/avg/max/mdev = 0.586/0.642/0.679/0.040 ms
```

**R2**

```text
<VortexROS> ping ipv6 vpn-instance BLUE -c 3 2001:db8:1::1
PING 2001:db8:1::1 (2001:db8:1::1) 56 data bytes
64 bytes from 2001:db8:1::1: icmp_seq=1 ttl=64 time=0.678 ms
64 bytes from 2001:db8:1::1: icmp_seq=2 ttl=64 time=0.704 ms
64 bytes from 2001:db8:1::1: icmp_seq=3 ttl=64 time=0.678 ms

--- 2001:db8:1::1 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2047ms
rtt min/avg/max/mdev = 0.678/0.686/0.704/0.012 ms
```

**R1**

```text
<VortexROS> display bgp vpnv4 vpn-instance BLUE peer
BGP local router ID : 198.51.100.1
 Local AS number : 64512
 Total number of peers : 1                 Peers in established state : 1

  Peer            V          AS  MsgRcvd  MsgSent  OutQ  Up/Down       State       PrefRcv
  192.0.2.2       4       64513        5        5     0  00:00:25      Established       1
```

**R1**

```text
<VortexROS> display bgp vpnv6 vpn-instance BLUE peer
BGP local router ID : 198.51.100.1
 Local AS number : 64512
 Total number of peers : 1                 Peers in established state : 1

  Peer            V          AS  MsgRcvd  MsgSent  OutQ  Up/Down       State       PrefRcv
  2001:db8:12::2  4       64513        5        5     0  00:00:26      Established       1
```

**R1**

```text
<VortexROS> display ip routing-table vpn-instance BLUE
Route Flags: R - relay, D - download to fib, T - nexthop VPN instance, B - black hole route
-----------------------------------------------------------------------------------------------
Routing Table : BLUE
         Destinations : 4         Routes : 4

Destination/Mask   Proto   Pre  Cost    Flags  NextHop          Interface       VPN-Instance

    192.0.2.0/24   Direct  0    0         D    -                Ethernet0       BLUE
    192.0.2.1/32   Direct  0    0         D    -                Ethernet0       BLUE
 198.51.100.1/32   Direct  0    0         D    -                LoopBack0       BLUE
 198.51.100.2/32   BGP     254  0         D    192.0.2.2        Ethernet0       BLUE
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
NextHop      : fe80::5054:ff:fe56:100                  Preference   : 254
Cost         : 0                                       Protocol     : BGP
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
<VortexROS> display bgp vpnv4 vpn-instance BLUE peer
BGP local router ID : 198.51.100.2
 Local AS number : 64513
 Total number of peers : 1                 Peers in established state : 1

  Peer            V          AS  MsgRcvd  MsgSent  OutQ  Up/Down       State       PrefRcv
  192.0.2.1       4       64512        5        5     0  00:00:29      Established       1
```

**R2**

```text
<VortexROS> display bgp vpnv6 vpn-instance BLUE peer
BGP local router ID : 198.51.100.2
 Local AS number : 64513
 Total number of peers : 1                 Peers in established state : 1

  Peer            V          AS  MsgRcvd  MsgSent  OutQ  Up/Down       State       PrefRcv
  2001:db8:12::1  4       64512        5        5     0  00:00:30      Established       1
```

**R2**

```text
<VortexROS> display ip routing-table vpn-instance BLUE
Route Flags: R - relay, D - download to fib, T - nexthop VPN instance, B - black hole route
-----------------------------------------------------------------------------------------------
Routing Table : BLUE
         Destinations : 4         Routes : 4

Destination/Mask   Proto   Pre  Cost    Flags  NextHop          Interface       VPN-Instance

    192.0.2.0/24   Direct  0    0         D    -                Ethernet0       BLUE
    192.0.2.2/32   Direct  0    0         D    -                Ethernet0       BLUE
 198.51.100.1/32   BGP     254  0         D    192.0.2.1        Ethernet0       BLUE
 198.51.100.2/32   Direct  0    0         D    -                LoopBack0       BLUE
```

**R2**

```text
<VortexROS> display ipv6 routing-table vpn-instance BLUE
Routing Table : BLUE
         Destinations : 4         Routes : 4

Destination  : 2001:db8:1::1                           PrefixLength : 128
NextHop      : fe80::5054:ff:fe56:0                    Preference   : 254
Cost         : 0                                       Protocol     : BGP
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
