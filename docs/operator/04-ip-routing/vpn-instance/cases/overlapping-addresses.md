# 两个 VPN 使用重叠地址并保持隔离

## 拓扑与配置条件

![两个 VPN 使用重叠地址并保持隔离](overlapping-addresses.svg)

两台设备 GE0/0/1 直连，VLAN 100 子接口归 BLUE，VLAN 200 子接口归 RED。两个 VPN 使用相同的互联 IPv4 和 IPv6 子网；LoopBack100 / 200 使用不同业务前缀，便于检查没有配置路由泄漏时的隔离。

## 完整配置与操作

下列配置以 PCI 设备 `0000:03:00.0` 对应 `GE0/0/1` 为例。按本机映射替换 PCI 地址和接口名。端口已在 DPDK 模式下工作时，沿用原有的 `dataplane` 配置。首次切换模式请先[保存并重启设备](/installation/05-vpp-startup.md)。

**R1**：
```vortexros-config
dataplane
 device 0000:03:00.0 name GE0/0/1
  mode dpdk
 #
#
ip vpn-instance BLUE
 ipv4-family
 ipv6-family
#
interface GE0/0/1.100
 vlan-type dot1q 100
 ip bind vpn BLUE
 ipv6 enable
 ip address 10.0.0.1 24
 ipv6 address 2001:db8:100::1 64
#
interface LoopBack100
 ip bind vpn BLUE
 ipv6 enable
 ip address 198.19.1.1 32
 ipv6 address 2001:db8:1::1 128
#
ip route-static vpn-instance BLUE 198.19.1.2 32 10.0.0.2
ipv6 route-static vpn-instance BLUE 2001:db8:1::2 128 2001:db8:100::2
#
ip vpn-instance RED
 ipv4-family
 ipv6-family
#
interface GE0/0/1.200
 vlan-type dot1q 200
 ip bind vpn RED
 ipv6 enable
 ip address 10.0.0.1 24
 ipv6 address 2001:db8:100::1 64
#
interface LoopBack200
 ip bind vpn RED
 ipv6 enable
 ip address 198.19.2.1 32
 ipv6 address 2001:db8:2::1 128
#
ip route-static vpn-instance RED 198.19.2.2 32 10.0.0.2
ipv6 route-static vpn-instance RED 2001:db8:2::2 128 2001:db8:100::2
#
return
```
**R2**：
```vortexros-config
dataplane
 device 0000:03:00.0 name GE0/0/1
  mode dpdk
 #
#
ip vpn-instance BLUE
 ipv4-family
 ipv6-family
#
interface GE0/0/1.100
 vlan-type dot1q 100
 ip bind vpn BLUE
 ipv6 enable
 ip address 10.0.0.2 24
 ipv6 address 2001:db8:100::2 64
#
interface LoopBack100
 ip bind vpn BLUE
 ipv6 enable
 ip address 198.19.1.2 32
 ipv6 address 2001:db8:1::2 128
#
ip route-static vpn-instance BLUE 198.19.1.1 32 10.0.0.1
ipv6 route-static vpn-instance BLUE 2001:db8:1::1 128 2001:db8:100::1
#
ip vpn-instance RED
 ipv4-family
 ipv6-family
#
interface GE0/0/1.200
 vlan-type dot1q 200
 ip bind vpn RED
 ipv6 enable
 ip address 10.0.0.2 24
 ipv6 address 2001:db8:100::2 64
#
interface LoopBack200
 ip bind vpn RED
 ipv6 enable
 ip address 198.19.2.2 32
 ipv6 address 2001:db8:2::2 128
#
ip route-static vpn-instance RED 198.19.2.1 32 10.0.0.1
ipv6 route-static vpn-instance RED 2001:db8:2::1 128 2001:db8:100::1
#
return
```
分别提交，再在指定 VPN 内查询路由与 FIB，并双向探测远端 LoopBack。

## 实测结果

IPv4 表用 `PathType` 标明路径类型，用 `Flag` 标明路径标志。IPv6 按目的前缀分组，跨表查询看 `LookupTable`。详见[静态路由的 FIB 查询](../../static-routes.md)。


### VPN 内转发 · R1

IPv4 使用 `-vpn-instance`，IPv6 在 `ipv6` 后使用 `vpn-instance`。

```text
<VortexROS> ping -vpn-instance BLUE -c 3 198.19.1.2
PING 198.19.1.2 (198.19.1.2) 56(84) bytes of data.
64 bytes from 198.19.1.2: icmp_seq=1 ttl=64 time=0.978 ms
64 bytes from 198.19.1.2: icmp_seq=2 ttl=64 time=0.856 ms
64 bytes from 198.19.1.2: icmp_seq=3 ttl=64 time=0.833 ms

--- 198.19.1.2 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2019ms
rtt min/avg/max/mdev = 0.833/0.889/0.978/0.063 ms
```

```text
<VortexROS> ping ipv6 vpn-instance BLUE -c 3 2001:db8:1::2
PING 2001:db8:1::2 (2001:db8:1::2) 56 data bytes
64 bytes from 2001:db8:1::2: icmp_seq=1 ttl=64 time=0.712 ms
64 bytes from 2001:db8:1::2: icmp_seq=2 ttl=64 time=0.792 ms
64 bytes from 2001:db8:1::2: icmp_seq=3 ttl=64 time=0.649 ms

--- 2001:db8:1::2 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2054ms
rtt min/avg/max/mdev = 0.649/0.717/0.792/0.058 ms
```

```text
<VortexROS> ping -vpn-instance RED -c 3 198.19.2.2
PING 198.19.2.2 (198.19.2.2) 56(84) bytes of data.
64 bytes from 198.19.2.2: icmp_seq=1 ttl=64 time=0.727 ms
64 bytes from 198.19.2.2: icmp_seq=2 ttl=64 time=0.756 ms
64 bytes from 198.19.2.2: icmp_seq=3 ttl=64 time=0.825 ms

--- 198.19.2.2 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2085ms
rtt min/avg/max/mdev = 0.727/0.769/0.825/0.041 ms
```

```text
<VortexROS> ping ipv6 vpn-instance RED -c 3 2001:db8:2::2
PING 2001:db8:2::2 (2001:db8:2::2) 56 data bytes
64 bytes from 2001:db8:2::2: icmp_seq=1 ttl=64 time=0.749 ms
64 bytes from 2001:db8:2::2: icmp_seq=2 ttl=64 time=0.949 ms
64 bytes from 2001:db8:2::2: icmp_seq=3 ttl=64 time=0.774 ms

--- 2001:db8:2::2 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2030ms
rtt min/avg/max/mdev = 0.749/0.824/0.949/0.088 ms
```

```text
<VortexROS> display ip routing-table vpn-instance BLUE
Route Flags: R - relay, D - download to fib, T - nexthop VPN instance, B - black hole route
-----------------------------------------------------------------------------------------------
Routing Table : BLUE
         Destinations : 4         Routes : 4

Destination/Mask   Proto   Pre  Cost    Flags  NextHop          Interface       VPN-Instance

     10.0.0.0/24   Direct  0    0         D    -                GE0/0/1.100     BLUE
     10.0.0.1/32   Direct  0    0         D    -                GE0/0/1.100     BLUE
   198.19.1.1/32   Direct  0    0         D    -                LoopBack100     BLUE
   198.19.1.2/32   Static  60   0         DR   10.0.0.2         GE0/0/1.100     BLUE
```

```text
<VortexROS> display ipv6 routing-table vpn-instance BLUE
Routing Table : BLUE
         Destinations : 5         Routes : 5

Destination  : 2001:db8:1::1                            PrefixLength : 128
NextHop      : -                                        Preference   : 0
Cost         : 0                                        Protocol     : Direct
RelayNextHop : -                                        Flags        : D
Interface    : LoopBack100                              VPN-Instance : BLUE

Destination  : 2001:db8:1::2                            PrefixLength : 128
NextHop      : 2001:db8:100::2                          Preference   : 60
Cost         : 0                                        Protocol     : Static
RelayNextHop : 2001:db8:100::2                          Flags        : DR
Interface    : GE0/0/1.100                              VPN-Instance : BLUE

Destination  : 2001:db8:100::                           PrefixLength : 64
NextHop      : -                                        Preference   : 0
Cost         : 0                                        Protocol     : Direct
RelayNextHop : -                                        Flags        : D
Interface    : GE0/0/1.100                              VPN-Instance : BLUE

Destination  : 2001:db8:100::1                          PrefixLength : 128
NextHop      : -                                        Preference   : 0
Cost         : 0                                        Protocol     : Direct
RelayNextHop : -                                        Flags        : D
Interface    : GE0/0/1.100                              VPN-Instance : BLUE

Destination  : fe80::                                   PrefixLength : 64
NextHop      : -                                        Preference   : 0
Cost         : 0                                        Protocol     : Direct
RelayNextHop : -                                        Flags        : D
Interface    : LoopBack100                              VPN-Instance : BLUE
```

```text
<VortexROS> display ip fib vpn-instance BLUE
Route Flags: G - Gateway, H - Host, B - Black Hole
IPv4 FIB Table: BLUE
Destinations: 11    Paths: 11

Destination/Mask    NextHop     Flag  Interface    PathType  Pre  Weight  Lookup-Table  PathFlags
0.0.0.0/0           -           B     -            drop      0    1       -             -
0.0.0.0/32          -           HB    -            drop      0    1       -             -
10.0.0.0/24         -           -     GE0/0/1.100  normal    0    1       -             -
10.0.0.1/32         10.0.0.1    H     GE0/0/1.100  local     0    1       -             -
10.0.0.2/32         10.0.0.2    GH    GE0/0/1.100  normal    0    1       -             -
10.0.0.255/32       -           H     GE0/0/1.100  local     0    1       -             -
198.19.1.1/32       198.19.1.1  H     LoopBack100  local     0    1       -             -
198.19.1.2/32       10.0.0.2    GH    GE0/0/1.100  normal    20   1       -             -
224.0.0.0/4         -           B     -            drop      0    1       -             -
240.0.0.0/4         -           B     -            drop      0    1       -             -
255.255.255.255/32  -           H     local0       local     0    1       -             -
```

```text
<VortexROS> display ipv6 fib vpn-instance BLUE
Route Flags: G - Gateway, H - Host, B - Black Hole
IPv6 FIB Table: BLUE
Destinations: 7    Paths: 7

Destination  : ::                                       PrefixLength : 0
NextHop      : -                                        Flag         : B
Interface    : -                                        PathType     : drop
Preference   : 0                                        Weight       : 1
LookupTable  : -                                        PathFlags    : -

Destination  : 2001:db8:1::1                            PrefixLength : 128
NextHop      : 2001:db8:1::1                            Flag         : H
Interface    : LoopBack100                              PathType     : local
Preference   : 0                                        Weight       : 1
LookupTable  : -                                        PathFlags    : -

Destination  : 2001:db8:1::2                            PrefixLength : 128
NextHop      : 2001:db8:100::2                          Flag         : GH
Interface    : GE0/0/1.100                              PathType     : normal
Preference   : 20                                       Weight       : 1
LookupTable  : -                                        PathFlags    : -

Destination  : 2001:db8:100::                           PrefixLength : 64
NextHop      : -                                        Flag         : -
Interface    : GE0/0/1.100                              PathType     : normal
Preference   : 0                                        Weight       : 1
LookupTable  : -                                        PathFlags    : -

Destination  : 2001:db8:100::1                          PrefixLength : 128
NextHop      : 2001:db8:100::1                          Flag         : H
Interface    : GE0/0/1.100                              PathType     : local
Preference   : 0                                        Weight       : 1
LookupTable  : -                                        PathFlags    : -

Destination  : 2001:db8:100::2                          PrefixLength : 128
NextHop      : 2001:db8:100::2                          Flag         : GH
Interface    : GE0/0/1.100                              PathType     : normal
Preference   : 0                                        Weight       : 1
LookupTable  : -                                        PathFlags    : -

Destination  : fe80::                                   PrefixLength : 10
NextHop      : -                                        Flag         : -
Interface    : -                                        PathType     : normal
Preference   : 0                                        Weight       : 1
LookupTable  : -                                        PathFlags    : -
```

```text
<VortexROS> display ip routing-table vpn-instance RED
Route Flags: R - relay, D - download to fib, T - nexthop VPN instance, B - black hole route
-----------------------------------------------------------------------------------------------
Routing Table : RED
         Destinations : 4         Routes : 4

Destination/Mask   Proto   Pre  Cost    Flags  NextHop          Interface       VPN-Instance

     10.0.0.0/24   Direct  0    0         D    -                GE0/0/1.200     RED
     10.0.0.1/32   Direct  0    0         D    -                GE0/0/1.200     RED
   198.19.2.1/32   Direct  0    0         D    -                LoopBack200     RED
   198.19.2.2/32   Static  60   0         DR   10.0.0.2         GE0/0/1.200     RED
```

```text
<VortexROS> display ipv6 routing-table vpn-instance RED
Routing Table : RED
         Destinations : 5         Routes : 5

Destination  : 2001:db8:2::1                            PrefixLength : 128
NextHop      : -                                        Preference   : 0
Cost         : 0                                        Protocol     : Direct
RelayNextHop : -                                        Flags        : D
Interface    : LoopBack200                              VPN-Instance : RED

Destination  : 2001:db8:2::2                            PrefixLength : 128
NextHop      : 2001:db8:100::2                          Preference   : 60
Cost         : 0                                        Protocol     : Static
RelayNextHop : 2001:db8:100::2                          Flags        : DR
Interface    : GE0/0/1.200                              VPN-Instance : RED

Destination  : 2001:db8:100::                           PrefixLength : 64
NextHop      : -                                        Preference   : 0
Cost         : 0                                        Protocol     : Direct
RelayNextHop : -                                        Flags        : D
Interface    : GE0/0/1.200                              VPN-Instance : RED

Destination  : 2001:db8:100::1                          PrefixLength : 128
NextHop      : -                                        Preference   : 0
Cost         : 0                                        Protocol     : Direct
RelayNextHop : -                                        Flags        : D
Interface    : GE0/0/1.200                              VPN-Instance : RED

Destination  : fe80::                                   PrefixLength : 64
NextHop      : -                                        Preference   : 0
Cost         : 0                                        Protocol     : Direct
RelayNextHop : -                                        Flags        : D
Interface    : LoopBack200                              VPN-Instance : RED
```

```text
<VortexROS> display ip fib vpn-instance RED
Route Flags: G - Gateway, H - Host, B - Black Hole
IPv4 FIB Table: RED
Destinations: 11    Paths: 11

Destination/Mask    NextHop     Flag  Interface    PathType  Pre  Weight  Lookup-Table  PathFlags
0.0.0.0/0           -           B     -            drop      0    1       -             -
0.0.0.0/32          -           HB    -            drop      0    1       -             -
10.0.0.0/24         -           -     GE0/0/1.200  normal    0    1       -             -
10.0.0.1/32         10.0.0.1    H     GE0/0/1.200  local     0    1       -             -
10.0.0.2/32         10.0.0.2    GH    GE0/0/1.200  normal    0    1       -             -
10.0.0.255/32       -           H     GE0/0/1.200  local     0    1       -             -
198.19.2.1/32       198.19.2.1  H     LoopBack200  local     0    1       -             -
198.19.2.2/32       10.0.0.2    GH    GE0/0/1.200  normal    20   1       -             -
224.0.0.0/4         -           B     -            drop      0    1       -             -
240.0.0.0/4         -           B     -            drop      0    1       -             -
255.255.255.255/32  -           H     local0       local     0    1       -             -
```

```text
<VortexROS> display ipv6 fib vpn-instance RED
Route Flags: G - Gateway, H - Host, B - Black Hole
IPv6 FIB Table: RED
Destinations: 7    Paths: 7

Destination  : ::                                       PrefixLength : 0
NextHop      : -                                        Flag         : B
Interface    : -                                        PathType     : drop
Preference   : 0                                        Weight       : 1
LookupTable  : -                                        PathFlags    : -

Destination  : 2001:db8:2::1                            PrefixLength : 128
NextHop      : 2001:db8:2::1                            Flag         : H
Interface    : LoopBack200                              PathType     : local
Preference   : 0                                        Weight       : 1
LookupTable  : -                                        PathFlags    : -

Destination  : 2001:db8:2::2                            PrefixLength : 128
NextHop      : 2001:db8:100::2                          Flag         : GH
Interface    : GE0/0/1.200                              PathType     : normal
Preference   : 20                                       Weight       : 1
LookupTable  : -                                        PathFlags    : -

Destination  : 2001:db8:100::                           PrefixLength : 64
NextHop      : -                                        Flag         : -
Interface    : GE0/0/1.200                              PathType     : normal
Preference   : 0                                        Weight       : 1
LookupTable  : -                                        PathFlags    : -

Destination  : 2001:db8:100::1                          PrefixLength : 128
NextHop      : 2001:db8:100::1                          Flag         : H
Interface    : GE0/0/1.200                              PathType     : local
Preference   : 0                                        Weight       : 1
LookupTable  : -                                        PathFlags    : -

Destination  : 2001:db8:100::2                          PrefixLength : 128
NextHop      : 2001:db8:100::2                          Flag         : GH
Interface    : GE0/0/1.200                              PathType     : normal
Preference   : 0                                        Weight       : 1
LookupTable  : -                                        PathFlags    : -

Destination  : fe80::                                   PrefixLength : 10
NextHop      : -                                        Flag         : -
Interface    : -                                        PathType     : normal
Preference   : 0                                        Weight       : 1
LookupTable  : -                                        PathFlags    : -
```

### 跨 VPN 未配置路由 · R1

```text
<VortexROS> ping -vpn-instance BLUE -c 2 198.19.2.2
ping: connect: Network is unreachable
```

```text
<VortexROS> ping ipv6 vpn-instance BLUE -c 2 2001:db8:2::2
ping: connect: Network is unreachable
```

## 撤销与注意事项

相同地址不意味着两个 VPN 互通，转发查表受入口 VPN 约束。本例未配置路由泄漏，跨 VPN 探测失败是预期。删除时先撤销静态路由和接口业务，再解除 VPN 绑定，最后删除不再使用的 VPN 实例。
