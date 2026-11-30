# 两个 VPN 使用重叠地址并保持隔离

## 拓扑与配置条件

![两个 VPN 使用重叠地址并保持隔离](overlapping-addresses.svg)

两台设备 Ethernet0 直连，VLAN 100 子接口归 BLUE，VLAN 200 子接口归 RED。两个 VPN 使用相同的互联 IPv4 和 IPv6 子网；LoopBack100 / 200 使用不同业务前缀，便于检查没有配置路由泄漏时的隔离。

## 完整配置与操作

**R1**：
```vortexros-config
ip vpn-instance BLUE
 ipv4-family
 ipv6-family
#
interface Ethernet0.100
 vlan-type dot1q 100
 ip binding vpn-instance BLUE
 ipv6 enable
 ip address 10.0.0.1 24
 ipv6 address 2001:db8:100::1 64
#
interface LoopBack100
 ip binding vpn-instance BLUE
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
interface Ethernet0.200
 vlan-type dot1q 200
 ip binding vpn-instance RED
 ipv6 enable
 ip address 10.0.0.1 24
 ipv6 address 2001:db8:100::1 64
#
interface LoopBack200
 ip binding vpn-instance RED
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
ip vpn-instance BLUE
 ipv4-family
 ipv6-family
#
interface Ethernet0.100
 vlan-type dot1q 100
 ip binding vpn-instance BLUE
 ipv6 enable
 ip address 10.0.0.2 24
 ipv6 address 2001:db8:100::2 64
#
interface LoopBack100
 ip binding vpn-instance BLUE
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
interface Ethernet0.200
 vlan-type dot1q 200
 ip binding vpn-instance RED
 ipv6 enable
 ip address 10.0.0.2 24
 ipv6 address 2001:db8:100::2 64
#
interface LoopBack200
 ip binding vpn-instance RED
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


### VPN 内转发 · R1

```text
<VortexROS> ping -vpn-instance BLUE -c 3 198.19.1.2
PING 198.19.1.2 (198.19.1.2) 56(84) bytes of data.
64 bytes from 198.19.1.2: icmp_seq=1 ttl=64 time=0.702 ms
64 bytes from 198.19.1.2: icmp_seq=2 ttl=64 time=0.597 ms
64 bytes from 198.19.1.2: icmp_seq=3 ttl=64 time=0.576 ms

--- 198.19.1.2 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2051ms
rtt min/avg/max/mdev = 0.576/0.625/0.702/0.055 ms
```

```text
<VortexROS> ping ipv6 -vpn-instance BLUE -c 3 2001:db8:1::2
^
Error: Wrong parameter found at '^' position
```

```text
<VortexROS> ping -vpn-instance BLUE -c 3 198.19.1.2
PING 198.19.1.2 (198.19.1.2) 56(84) bytes of data.
64 bytes from 198.19.1.2: icmp_seq=1 ttl=64 time=0.718 ms
64 bytes from 198.19.1.2: icmp_seq=2 ttl=64 time=0.667 ms
64 bytes from 198.19.1.2: icmp_seq=3 ttl=64 time=0.772 ms

--- 198.19.1.2 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2028ms
rtt min/avg/max/mdev = 0.667/0.719/0.772/0.042 ms
```

```text
<VortexROS> ping ipv6 vpn-instance BLUE -c 3 2001:db8:1::2
PING 2001:db8:1::2 (2001:db8:1::2) 56 data bytes
64 bytes from 2001:db8:1::2: icmp_seq=1 ttl=64 time=0.629 ms
64 bytes from 2001:db8:1::2: icmp_seq=2 ttl=64 time=0.630 ms
64 bytes from 2001:db8:1::2: icmp_seq=3 ttl=64 time=0.602 ms

--- 2001:db8:1::2 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2083ms
rtt min/avg/max/mdev = 0.602/0.620/0.630/0.013 ms
```

```text
<VortexROS> ping -vpn-instance RED -c 3 198.19.2.2
PING 198.19.2.2 (198.19.2.2) 56(84) bytes of data.
64 bytes from 198.19.2.2: icmp_seq=1 ttl=64 time=0.555 ms
64 bytes from 198.19.2.2: icmp_seq=2 ttl=64 time=0.630 ms
64 bytes from 198.19.2.2: icmp_seq=3 ttl=64 time=0.593 ms

--- 198.19.2.2 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2028ms
rtt min/avg/max/mdev = 0.555/0.592/0.630/0.030 ms
```

```text
<VortexROS> ping ipv6 vpn-instance RED -c 3 2001:db8:2::2
PING 2001:db8:2::2 (2001:db8:2::2) 56 data bytes
64 bytes from 2001:db8:2::2: icmp_seq=1 ttl=64 time=0.558 ms
64 bytes from 2001:db8:2::2: icmp_seq=2 ttl=64 time=0.781 ms
64 bytes from 2001:db8:2::2: icmp_seq=3 ttl=64 time=0.613 ms

--- 2001:db8:2::2 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2058ms
rtt min/avg/max/mdev = 0.558/0.650/0.781/0.094 ms
```

```text
<VortexROS> display ip routing-table vpn-instance BLUE
Route Flags: R - relay, D - download to fib, T - nexthop VPN instance, B - black hole route
-----------------------------------------------------------------------------------------------
Routing Table : BLUE
         Destinations : 4         Routes : 4

Destination/Mask   Proto   Pre  Cost    Flags  NextHop          Interface       VPN-Instance

     10.0.0.0/24   Direct  0    0         D    -                Ethernet0.100   BLUE
     10.0.0.1/32   Direct  0    0         D    -                Ethernet0.100   BLUE
   198.19.1.1/32   Direct  0    0         D    -                LoopBack100     BLUE
   198.19.1.2/32   Static  60   0         DR   10.0.0.2         Ethernet0.100   BLUE
```

```text
<VortexROS> display ipv6 routing-table vpn-instance BLUE
Routing Table : BLUE
         Destinations : 4         Routes : 4

Destination  : 2001:db8:1::1                           PrefixLength : 128
NextHop      : -                                       Preference   : 0
Cost         : 0                                       Protocol     : Direct
RelayNextHop : -                                       Flags        : D
Interface    : LoopBack100                             VPN-Instance : BLUE

Destination  : 2001:db8:1::2                           PrefixLength : 128
NextHop      : 2001:db8:100::2                         Preference   : 60
Cost         : 0                                       Protocol     : Static
RelayNextHop : 2001:db8:100::2                         Flags        : DR
Interface    : Ethernet0.100                           VPN-Instance : BLUE

Destination  : 2001:db8:100::                          PrefixLength : 64
NextHop      : -                                       Preference   : 0
Cost         : 0                                       Protocol     : Direct
RelayNextHop : -                                       Flags        : D
Interface    : Ethernet0.100                           VPN-Instance : BLUE

Destination  : 2001:db8:100::1                         PrefixLength : 128
NextHop      : -                                       Preference   : 0
Cost         : 0                                       Protocol     : Direct
RelayNextHop : -                                       Flags        : D
Interface    : Ethernet0.100                           VPN-Instance : BLUE
```

```text
<VortexROS> display ip fib vpn-instance BLUE
IPv4 Forwarding Information Base
--------------------------------------------------------------------------------
Routing Table : BLUE
         Destinations : 12        Paths : 12

Destination/Mask      Type      Pre    Weight    Flags    NextHop       Interface        Lookup-Table
0.0.0.0/0             drop      0      1         -        -             -                -
0.0.0.0/32            drop      0      1         -        -             -                -
10.0.0.0/24           normal    0      1         -        -             Ethernet0.100    -
10.0.0.0/32           drop      0      1         -        -             -                -
10.0.0.1/32           local     0      1         -        10.0.0.1      Ethernet0.100    -
10.0.0.2/32           normal    0      1         -        10.0.0.2      Ethernet0.100    -
10.0.0.255/32         local     0      1         -        -             Ethernet0.100    -
198.19.1.1/32         local     0      1         -        198.19.1.1    LoopBack100      -
198.19.1.2/32         normal    20     1         -        10.0.0.2      Ethernet0.100    -
224.0.0.0/4           drop      0      1         -        -             -                -
240.0.0.0/4           drop      0      1         -        -             -                -
255.255.255.255/32    local     0      1         -        -             local0           -
```

```text
<VortexROS> display ipv6 fib vpn-instance BLUE
Routing Table : BLUE
         Destinations : 7         Routes : 7

Destination  : ::                                      PrefixLength : 0
NextHop      : -                                       Preference   : 0
Weight       : 1                                       PathType     : drop
Interface    : -                                       Flags        : -
LookupTable  : -                                       VPN-Instance : BLUE

Destination  : 2001:db8:1::1                           PrefixLength : 128
NextHop      : 2001:db8:1::1                           Preference   : 0
Weight       : 1                                       PathType     : local
Interface    : LoopBack100                             Flags        : -
LookupTable  : -                                       VPN-Instance : BLUE

Destination  : 2001:db8:1::2                           PrefixLength : 128
NextHop      : 2001:db8:100::2                         Preference   : 20
Weight       : 1                                       PathType     : normal
Interface    : Ethernet0.100                           Flags        : -
LookupTable  : -                                       VPN-Instance : BLUE

Destination  : 2001:db8:100::                          PrefixLength : 64
NextHop      : -                                       Preference   : 0
Weight       : 1                                       PathType     : normal
Interface    : Ethernet0.100                           Flags        : -
LookupTable  : -                                       VPN-Instance : BLUE

Destination  : 2001:db8:100::1                         PrefixLength : 128
NextHop      : 2001:db8:100::1                         Preference   : 0
Weight       : 1                                       PathType     : local
---more---          Interface    : Ethernet0.100                           Flags        : -
LookupTable  : -                                       VPN-Instance : BLUE

Destination  : 2001:db8:100::2                         PrefixLength : 128
NextHop      : 2001:db8:100::2                         Preference   : 0
Weight       : 1                                       PathType     : normal
Interface    : Ethernet0.100                           Flags        : -
LookupTable  : -                                       VPN-Instance : BLUE

Destination  : fe80::                                  PrefixLength : 10
NextHop      : -                                       Preference   : 0
Weight       : 1                                       PathType     : normal
Interface    : -                                       Flags        : -
LookupTable  : -                                       VPN-Instance : BLUE
```

```text
<VortexROS> display ip routing-table vpn-instance RED
Route Flags: R - relay, D - download to fib, T - nexthop VPN instance, B - black hole route
-----------------------------------------------------------------------------------------------
Routing Table : RED
         Destinations : 4         Routes : 4

Destination/Mask   Proto   Pre  Cost    Flags  NextHop          Interface       VPN-Instance

     10.0.0.0/24   Direct  0    0         D    -                Ethernet0.200   RED
     10.0.0.1/32   Direct  0    0         D    -                Ethernet0.200   RED
   198.19.2.1/32   Direct  0    0         D    -                LoopBack200     RED
   198.19.2.2/32   Static  60   0         DR   10.0.0.2         Ethernet0.200   RED
```

```text
<VortexROS> display ipv6 routing-table vpn-instance RED
Routing Table : RED
         Destinations : 4         Routes : 4

Destination  : 2001:db8:2::1                           PrefixLength : 128
NextHop      : -                                       Preference   : 0
Cost         : 0                                       Protocol     : Direct
RelayNextHop : -                                       Flags        : D
Interface    : LoopBack200                             VPN-Instance : RED

Destination  : 2001:db8:2::2                           PrefixLength : 128
NextHop      : 2001:db8:100::2                         Preference   : 60
Cost         : 0                                       Protocol     : Static
RelayNextHop : 2001:db8:100::2                         Flags        : DR
Interface    : Ethernet0.200                           VPN-Instance : RED

Destination  : 2001:db8:100::                          PrefixLength : 64
NextHop      : -                                       Preference   : 0
Cost         : 0                                       Protocol     : Direct
RelayNextHop : -                                       Flags        : D
Interface    : Ethernet0.200                           VPN-Instance : RED

Destination  : 2001:db8:100::1                         PrefixLength : 128
NextHop      : -                                       Preference   : 0
Cost         : 0                                       Protocol     : Direct
RelayNextHop : -                                       Flags        : D
Interface    : Ethernet0.200                           VPN-Instance : RED
```

```text
<VortexROS> display ip fib vpn-instance RED
IPv4 Forwarding Information Base
--------------------------------------------------------------------------------
Routing Table : RED
         Destinations : 12        Paths : 12

Destination/Mask      Type      Pre    Weight    Flags    NextHop       Interface        Lookup-Table
0.0.0.0/0             drop      0      1         -        -             -                -
0.0.0.0/32            drop      0      1         -        -             -                -
10.0.0.0/24           normal    0      1         -        -             Ethernet0.200    -
10.0.0.0/32           drop      0      1         -        -             -                -
10.0.0.1/32           local     0      1         -        10.0.0.1      Ethernet0.200    -
10.0.0.2/32           normal    0      1         -        10.0.0.2      Ethernet0.200    -
10.0.0.255/32         local     0      1         -        -             Ethernet0.200    -
198.19.2.1/32         local     0      1         -        198.19.2.1    LoopBack200      -
198.19.2.2/32         normal    20     1         -        10.0.0.2      Ethernet0.200    -
224.0.0.0/4           drop      0      1         -        -             -                -
240.0.0.0/4           drop      0      1         -        -             -                -
255.255.255.255/32    local     0      1         -        -             local0           -
```

```text
<VortexROS> display ipv6 fib vpn-instance RED
Routing Table : RED
         Destinations : 7         Routes : 7

Destination  : ::                                      PrefixLength : 0
NextHop      : -                                       Preference   : 0
Weight       : 1                                       PathType     : drop
Interface    : -                                       Flags        : -
LookupTable  : -                                       VPN-Instance : RED

Destination  : 2001:db8:2::1                           PrefixLength : 128
NextHop      : 2001:db8:2::1                           Preference   : 0
Weight       : 1                                       PathType     : local
Interface    : LoopBack200                             Flags        : -
LookupTable  : -                                       VPN-Instance : RED

Destination  : 2001:db8:2::2                           PrefixLength : 128
NextHop      : 2001:db8:100::2                         Preference   : 20
Weight       : 1                                       PathType     : normal
Interface    : Ethernet0.200                           Flags        : -
LookupTable  : -                                       VPN-Instance : RED

Destination  : 2001:db8:100::                          PrefixLength : 64
NextHop      : -                                       Preference   : 0
Weight       : 1                                       PathType     : normal
Interface    : Ethernet0.200                           Flags        : -
LookupTable  : -                                       VPN-Instance : RED

Destination  : 2001:db8:100::1                         PrefixLength : 128
NextHop      : 2001:db8:100::1                         Preference   : 0
Weight       : 1                                       PathType     : local
---more---          Interface    : Ethernet0.200                           Flags        : -
LookupTable  : -                                       VPN-Instance : RED

Destination  : 2001:db8:100::2                         PrefixLength : 128
NextHop      : 2001:db8:100::2                         Preference   : 0
Weight       : 1                                       PathType     : normal
Interface    : Ethernet0.200                           Flags        : -
LookupTable  : -                                       VPN-Instance : RED

Destination  : fe80::                                  PrefixLength : 10
NextHop      : -                                       Preference   : 0
Weight       : 1                                       PathType     : normal
Interface    : -                                       Flags        : -
LookupTable  : -                                       VPN-Instance : RED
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
