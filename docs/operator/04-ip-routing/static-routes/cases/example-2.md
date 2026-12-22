---
nav_title: 双栈主机路由与回程
---


# 双栈主机路由与回程

## 拓扑

![R1、R2 的设备互联](example-2.svg)

## 配置条件

确认下一跳在正确的路由表内可达。使用跨 VPN 下一跳时先创建相应 VPN。

R1 与 R2 的 GE0/0/1 用 192.0.2.0/24 和 2001:db8:12::/64 对接。两端通过静态路由到达对方 LoopBack0 的 198.51.100.x/32 和 2001:db8:x::1/128。

## 配置步骤

两台设备分别在系统视图录入各自的配置片段，退出功能视图后提交。

**R1**

```vortexros-config
interface GE0/0/1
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
interface GE0/0/1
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

以下为两台设备的查询节选。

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

 198.51.100.2/32   Static  60   0         DR   192.0.2.2        GE0/0/1         default
```

**R1**

```text
<VortexROS> display ipv6 routing-table protocol static
Routing Table : default
         Destinations : 1        Routes : 1        Configured Routes : 1

Static routing table status : <Active>
         Destinations : 1        Routes : 1

Destination  : 2001:db8:2::1                            PrefixLength : 128
NextHop      : 2001:db8:12::2                           Preference   : 60
Cost         : 0                                        Protocol     : Static
RelayNextHop : 2001:db8:12::2                           Flags        : DR
Interface    : GE0/0/1                                  VPN-Instance : default
```

表头、路径标志和跨表字段见[静态路由查询](../../static-routes.md)。

**R1**

```text
<VortexROS> display ip fib
Route Flags: G - Gateway, H - Host, B - Black Hole
IPv4 FIB Table: default
Destinations: 11    Paths: 11

Destination/Mask    NextHop       Flag  Interface  PathType  Pre  Weight  Lookup-Table  PathFlags
0.0.0.0/0           -             B     -          drop      0    1       -             -
0.0.0.0/32          -             HB    -          drop      0    1       -             -
192.0.2.0/24        -             -     GE0/0/1    normal    0    1       -             -
192.0.2.1/32        192.0.2.1     H     GE0/0/1    local     0    1       -             -
192.0.2.2/32        192.0.2.2     GH    GE0/0/1    normal    0    1       -             -
192.0.2.255/32      -             H     GE0/0/1    local     0    1       -             -
198.51.100.1/32     198.51.100.1  H     LoopBack0  local     0    1       -             -
198.51.100.2/32     192.0.2.2     GH    GE0/0/1    normal    20   1       -             -
224.0.0.0/4         -             B     -          drop      0    1       -             -
240.0.0.0/4         -             B     -          drop      0    1       -             -
255.255.255.255/32  -             H     local0     local     0    1       -             -
```

**R1**

```text
<VortexROS> display ipv6 fib
Route Flags: G - Gateway, H - Host, B - Black Hole
IPv6 FIB Table: default
Destinations: 6    Paths: 6

Destination  : ::                                       PrefixLength : 0
NextHop      : -                                        Flag         : B
Interface    : -                                        PathType     : drop
Preference   : 0                                        Weight       : 1
LookupTable  : -                                        PathFlags    : -

Destination  : 2001:db8:1::1                            PrefixLength : 128
NextHop      : 2001:db8:1::1                            Flag         : H
Interface    : LoopBack0                                PathType     : local
Preference   : 0                                        Weight       : 1
LookupTable  : -                                        PathFlags    : -

Destination  : 2001:db8:2::1                            PrefixLength : 128
NextHop      : 2001:db8:12::2                           Flag         : GH
Interface    : GE0/0/1                                  PathType     : normal
Preference   : 20                                       Weight       : 1
LookupTable  : -                                        PathFlags    : -

Destination  : 2001:db8:12::                            PrefixLength : 64
NextHop      : -                                        Flag         : -
Interface    : GE0/0/1                                  PathType     : normal
Preference   : 0                                        Weight       : 1
LookupTable  : -                                        PathFlags    : -

Destination  : 2001:db8:12::1                           PrefixLength : 128
NextHop      : 2001:db8:12::1                           Flag         : H
Interface    : GE0/0/1                                  PathType     : local
Preference   : 0                                        Weight       : 1
LookupTable  : -                                        PathFlags    : -

Destination  : fe80::                                   PrefixLength : 10
NextHop      : -                                        Flag         : -
Interface    : -                                        PathType     : normal
Preference   : 0                                        Weight       : 1
LookupTable  : -                                        PathFlags    : -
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

 198.51.100.1/32   Static  60   0         DR   192.0.2.1        GE0/0/1         default
```

**R2**

```text
<VortexROS> display ipv6 routing-table protocol static
Routing Table : default
         Destinations : 1        Routes : 1        Configured Routes : 1

Static routing table status : <Active>
         Destinations : 1        Routes : 1

Destination  : 2001:db8:1::1                            PrefixLength : 128
NextHop      : 2001:db8:12::1                           Preference   : 60
Cost         : 0                                        Protocol     : Static
RelayNextHop : 2001:db8:12::1                           Flags        : DR
Interface    : GE0/0/1                                  VPN-Instance : default
```

**R2**

```text
<VortexROS> display ip fib
Route Flags: G - Gateway, H - Host, B - Black Hole
IPv4 FIB Table: default
Destinations: 11    Paths: 11

Destination/Mask    NextHop       Flag  Interface  PathType  Pre  Weight  Lookup-Table  PathFlags
0.0.0.0/0           -             B     -          drop      0    1       -             -
0.0.0.0/32          -             HB    -          drop      0    1       -             -
192.0.2.0/24        -             -     GE0/0/1    normal    0    1       -             -
192.0.2.1/32        192.0.2.1     GH    GE0/0/1    normal    0    1       -             -
192.0.2.2/32        192.0.2.2     H     GE0/0/1    local     0    1       -             -
192.0.2.255/32      -             H     GE0/0/1    local     0    1       -             -
198.51.100.1/32     192.0.2.1     GH    GE0/0/1    normal    20   1       -             -
198.51.100.2/32     198.51.100.2  H     LoopBack0  local     0    1       -             -
224.0.0.0/4         -             B     -          drop      0    1       -             -
240.0.0.0/4         -             B     -          drop      0    1       -             -
255.255.255.255/32  -             H     local0     local     0    1       -             -
```

**R2**

```text
<VortexROS> display ipv6 fib
Route Flags: G - Gateway, H - Host, B - Black Hole
IPv6 FIB Table: default
Destinations: 6    Paths: 6

Destination  : ::                                       PrefixLength : 0
NextHop      : -                                        Flag         : B
Interface    : -                                        PathType     : drop
Preference   : 0                                        Weight       : 1
LookupTable  : -                                        PathFlags    : -

Destination  : 2001:db8:1::1                            PrefixLength : 128
NextHop      : 2001:db8:12::1                           Flag         : GH
Interface    : GE0/0/1                                  PathType     : normal
Preference   : 20                                       Weight       : 1
LookupTable  : -                                        PathFlags    : -

Destination  : 2001:db8:2::1                            PrefixLength : 128
NextHop      : 2001:db8:2::1                            Flag         : H
Interface    : LoopBack0                                PathType     : local
Preference   : 0                                        Weight       : 1
LookupTable  : -                                        PathFlags    : -

Destination  : 2001:db8:12::                            PrefixLength : 64
NextHop      : -                                        Flag         : -
Interface    : GE0/0/1                                  PathType     : normal
Preference   : 0                                        Weight       : 1
LookupTable  : -                                        PathFlags    : -

Destination  : 2001:db8:12::2                           PrefixLength : 128
NextHop      : 2001:db8:12::2                           Flag         : H
Interface    : GE0/0/1                                  PathType     : local
Preference   : 0                                        Weight       : 1
LookupTable  : -                                        PathFlags    : -

Destination  : fe80::                                   PrefixLength : 10
NextHop      : -                                        Flag         : -
Interface    : -                                        PathType     : normal
Preference   : 0                                        Weight       : 1
LookupTable  : -                                        PathFlags    : -
```

**R1**

```text
<VortexROS> ping -c 3 198.51.100.2
PING 198.51.100.2 (198.51.100.2) 56(84) bytes of data.
64 bytes from 198.51.100.2: icmp_seq=1 ttl=64 time=0.949 ms
64 bytes from 198.51.100.2: icmp_seq=2 ttl=64 time=0.826 ms
64 bytes from 198.51.100.2: icmp_seq=3 ttl=64 time=0.717 ms

--- 198.51.100.2 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2010ms
rtt min/avg/max/mdev = 0.717/0.830/0.949/0.094 ms
```

**R2**

```text
<VortexROS> ping -c 3 198.51.100.1
PING 198.51.100.1 (198.51.100.1) 56(84) bytes of data.
64 bytes from 198.51.100.1: icmp_seq=1 ttl=64 time=0.732 ms
64 bytes from 198.51.100.1: icmp_seq=2 ttl=64 time=0.587 ms
64 bytes from 198.51.100.1: icmp_seq=3 ttl=64 time=0.638 ms

--- 198.51.100.1 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2065ms
rtt min/avg/max/mdev = 0.587/0.652/0.732/0.060 ms
```
