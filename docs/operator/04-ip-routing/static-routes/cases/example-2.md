---
nav_title: 双栈主机路由与回程
---


# 双栈主机路由与回程

## 拓扑

![R1、R2 的设备互联](example-2.svg)

## 配置条件

确认下一跳在正确的路由表内可达。使用跨 VPN 下一跳时先创建相应 VPN。

R1 与 R2 的 Ethernet0 用 192.0.2.0/24 和 2001:db8:12::/64 对接。两端通过静态路由到达对方 LoopBack0 的 198.51.100.x/32 和 2001:db8:x::1/128。

## 配置步骤

两台设备分别在系统视图录入各自的配置片段，退出功能视图后提交。

**R1**

```vortexros-config
interface Ethernet 0
 ip address 192.0.2.1 255.255.255.0
 ipv6 enable
 ipv6 address 2001:db8:12::1 64
#
interface LoopBack 0
 ip address 198.51.100.1 255.255.255.255
 ipv6 enable
 ipv6 address 2001:db8:1::1 128
#
ip route-static 198.51.100.2 255.255.255.255 192.0.2.2
#
ipv6 route-static 2001:db8:2::1 128 2001:db8:12::2
#
return
```

**R2**

```vortexros-config
interface Ethernet 0
 ip address 192.0.2.2 255.255.255.0
 ipv6 enable
 ipv6 address 2001:db8:12::2 64
#
interface LoopBack 0
 ip address 198.51.100.2 255.255.255.255
 ipv6 enable
 ipv6 address 2001:db8:2::1 128
#
ip route-static 198.51.100.1 255.255.255.255 192.0.2.1
#
ipv6 route-static 2001:db8:1::1 128 2001:db8:12::1
#
return
```

## 验证方法

```vortexros-cli
display ip routing-table protocol static
display ipv6 routing-table protocol static
display ip fib
display ipv6 fib
```

在 R1 应看到静态路由分别指向 192.0.2.2 和 2001:db8:12::2，R2 应看到对称结果。用源地址为环回的双向 ping 验证回程。FIB 查询适用于 DPDK，业务在 BLUE 时另查 `display ip fib vpn-instance BLUE` 与 `display ipv6 fib vpn-instance BLUE`。撤销静态路由后，远端环回应退出，互联地址继续可达。

## 对应配置的实测结果

以下节选对应上面两台设备的配置，使用 VortexROS 0.1.0-dev（当前版本）。地址与端口未作替换；时间、计数和动态学习结果会随实际环境变化。

**R1**

```text
<VortexROS> display ip routing-table protocol static
Route Flags: R - relay, D - download to fib, T - nexthop VPN instance, B - black hole route
-----------------------------------------------------------------------------------------------
Routing Table : default
         Destinations : 1        Routes : 1        Configured Routes : 1

Static routing table status : <Active>
         Destinations : 1        Routes : 1

Destination/Mask   Proto   Pre  Cost    Flags  NextHop          Interface       VPN-Instance

 198.51.100.2/32   Static  60   0         DR   192.0.2.2        Ethernet0       default
```

**R1**

```text
<VortexROS> display ipv6 routing-table protocol static
Routing Table : default
         Destinations : 1        Routes : 1        Configured Routes : 1

Static routing table status : <Active>
         Destinations : 1        Routes : 1

Destination  : 2001:db8:2::1                           PrefixLength : 128
NextHop      : 2001:db8:12::2                          Preference   : 60
Cost         : 0                                       Protocol     : Static
RelayNextHop : 2001:db8:12::2                          Flags        : DR
Interface    : Ethernet0                               VPN-Instance : default
```

下面的原始回显保留早期镜像的 FIB 列名。当前签名镜像的表头、路径标志和跨表字段见[静态路由查询](../../static-routes.md)。

**R1**

```text
<VortexROS> display ip fib
IPv4 Forwarding Information Base
--------------------------------------------------------------------------------
Routing Table : default
         Destinations : 12        Paths : 12

Destination/Mask      Type      Pre    Weight    Flags    NextHop         Interface    Lookup-Table
0.0.0.0/0             drop      0      1         -        -               -            -
0.0.0.0/32            drop      0      1         -        -               -            -
192.0.2.0/24          normal    0      1         -        -               Ethernet0    -
192.0.2.0/32          drop      0      1         -        -               -            -
192.0.2.1/32          local     0      1         -        192.0.2.1       Ethernet0    -
192.0.2.2/32          normal    0      1         -        192.0.2.2       Ethernet0    -
192.0.2.255/32        local     0      1         -        -               Ethernet0    -
198.51.100.1/32       local     0      1         -        198.51.100.1    LoopBack0    -
198.51.100.2/32       normal    20     1         -        192.0.2.2       Ethernet0    -
224.0.0.0/4           drop      0      1         -        -               -            -
240.0.0.0/4           drop      0      1         -        -               -            -
255.255.255.255/32    local     0      1         -        -               local0       -
```

**R1**

```text
<VortexROS> display ipv6 fib
Routing Table : default
         Destinations : 7         Routes : 7

Destination  : ::                                      PrefixLength : 0
NextHop      : -                                       Preference   : 0
Weight       : 1                                       PathType     : drop
Interface    : -                                       Flags        : -
LookupTable  : -                                       VPN-Instance : default

Destination  : 2001:db8:1::1                           PrefixLength : 128
NextHop      : 2001:db8:1::1                           Preference   : 0
Weight       : 1                                       PathType     : local
Interface    : LoopBack0                               Flags        : -
LookupTable  : -                                       VPN-Instance : default

Destination  : 2001:db8:2::1                           PrefixLength : 128
NextHop      : 2001:db8:12::2                          Preference   : 20
Weight       : 1                                       PathType     : normal
Interface    : Ethernet0                               Flags        : -
LookupTable  : -                                       VPN-Instance : default

Destination  : 2001:db8:12::                           PrefixLength : 64
NextHop      : -                                       Preference   : 0
Weight       : 1                                       PathType     : normal
Interface    : Ethernet0                               Flags        : -
LookupTable  : -                                       VPN-Instance : default

Destination  : 2001:db8:12::1                          PrefixLength : 128
NextHop      : 2001:db8:12::1                          Preference   : 0
Weight       : 1                                       PathType     : local
LookupTable  : -                                       VPN-Instance : default

Destination  : 2001:db8:12::2                          PrefixLength : 128
NextHop      : 2001:db8:12::2                          Preference   : 0
Weight       : 1                                       PathType     : normal
Interface    : Ethernet0                               Flags        : -
LookupTable  : -                                       VPN-Instance : default

Destination  : fe80::                                  PrefixLength : 10
NextHop      : -                                       Preference   : 0
Weight       : 1                                       PathType     : normal
Interface    : -                                       Flags        : -
LookupTable  : -                                       VPN-Instance : default
```

**R2**

```text
<VortexROS> display ip routing-table protocol static
Route Flags: R - relay, D - download to fib, T - nexthop VPN instance, B - black hole route
-----------------------------------------------------------------------------------------------
Routing Table : default
         Destinations : 1        Routes : 1        Configured Routes : 1

Static routing table status : <Active>
         Destinations : 1        Routes : 1

Destination/Mask   Proto   Pre  Cost    Flags  NextHop          Interface       VPN-Instance

 198.51.100.1/32   Static  60   0         DR   192.0.2.1        Ethernet0       default
```

**R2**

```text
<VortexROS> display ipv6 routing-table protocol static
Routing Table : default
         Destinations : 1        Routes : 1        Configured Routes : 1

Static routing table status : <Active>
         Destinations : 1        Routes : 1

Destination  : 2001:db8:1::1                           PrefixLength : 128
NextHop      : 2001:db8:12::1                          Preference   : 60
Cost         : 0                                       Protocol     : Static
RelayNextHop : 2001:db8:12::1                          Flags        : DR
Interface    : Ethernet0                               VPN-Instance : default
```

**R2**

```text
<VortexROS> display ip fib
IPv4 Forwarding Information Base
--------------------------------------------------------------------------------
Routing Table : default
         Destinations : 12        Paths : 12

Destination/Mask      Type      Pre    Weight    Flags    NextHop         Interface    Lookup-Table
0.0.0.0/0             drop      0      1         -        -               -            -
0.0.0.0/32            drop      0      1         -        -               -            -
192.0.2.0/24          normal    0      1         -        -               Ethernet0    -
192.0.2.0/32          drop      0      1         -        -               -            -
192.0.2.1/32          normal    0      1         -        192.0.2.1       Ethernet0    -
192.0.2.2/32          local     0      1         -        192.0.2.2       Ethernet0    -
192.0.2.255/32        local     0      1         -        -               Ethernet0    -
198.51.100.1/32       normal    20     1         -        192.0.2.1       Ethernet0    -
198.51.100.2/32       local     0      1         -        198.51.100.2    LoopBack0    -
224.0.0.0/4           drop      0      1         -        -               -            -
240.0.0.0/4           drop      0      1         -        -               -            -
255.255.255.255/32    local     0      1         -        -               local0       -
```

**R2**

```text
<VortexROS> display ipv6 fib
Routing Table : default
         Destinations : 7         Routes : 7

Destination  : ::                                      PrefixLength : 0
NextHop      : -                                       Preference   : 0
Weight       : 1                                       PathType     : drop
Interface    : -                                       Flags        : -
LookupTable  : -                                       VPN-Instance : default

Destination  : 2001:db8:1::1                           PrefixLength : 128
NextHop      : 2001:db8:12::1                          Preference   : 20
Weight       : 1                                       PathType     : normal
Interface    : Ethernet0                               Flags        : -
LookupTable  : -                                       VPN-Instance : default

Destination  : 2001:db8:2::1                           PrefixLength : 128
NextHop      : 2001:db8:2::1                           Preference   : 0
Weight       : 1                                       PathType     : local
Interface    : LoopBack0                               Flags        : -
LookupTable  : -                                       VPN-Instance : default

Destination  : 2001:db8:12::                           PrefixLength : 64
NextHop      : -                                       Preference   : 0
Weight       : 1                                       PathType     : normal
Interface    : Ethernet0                               Flags        : -
LookupTable  : -                                       VPN-Instance : default

Destination  : 2001:db8:12::1                          PrefixLength : 128
NextHop      : 2001:db8:12::1                          Preference   : 0
Weight       : 1                                       PathType     : normal
LookupTable  : -                                       VPN-Instance : default

Destination  : 2001:db8:12::2                          PrefixLength : 128
NextHop      : 2001:db8:12::2                          Preference   : 0
Weight       : 1                                       PathType     : local
Interface    : Ethernet0                               Flags        : -
LookupTable  : -                                       VPN-Instance : default

Destination  : fe80::                                  PrefixLength : 10
NextHop      : -                                       Preference   : 0
Weight       : 1                                       PathType     : normal
Interface    : -                                       Flags        : -
LookupTable  : -                                       VPN-Instance : default
```

**R1**

```text
<VortexROS> ping -c 3 198.51.100.2
PING 198.51.100.2 (198.51.100.2) 56(84) bytes of data.
64 bytes from 198.51.100.2: icmp_seq=1 ttl=64 time=1.80 ms
64 bytes from 198.51.100.2: icmp_seq=2 ttl=64 time=1.15 ms
64 bytes from 198.51.100.2: icmp_seq=3 ttl=64 time=0.683 ms

--- 198.51.100.2 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2002ms
rtt min/avg/max/mdev = 0.683/1.210/1.801/0.458 ms
```

**R2**

```text
<VortexROS> ping -c 3 198.51.100.1
PING 198.51.100.1 (198.51.100.1) 56(84) bytes of data.
64 bytes from 198.51.100.1: icmp_seq=1 ttl=64 time=0.901 ms
64 bytes from 198.51.100.1: icmp_seq=2 ttl=64 time=0.768 ms
64 bytes from 198.51.100.1: icmp_seq=3 ttl=64 time=0.661 ms

--- 198.51.100.1 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2058ms
rtt min/avg/max/mdev = 0.661/0.776/0.901/0.098 ms
```
