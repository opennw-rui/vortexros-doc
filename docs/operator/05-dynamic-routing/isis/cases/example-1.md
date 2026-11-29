---
nav_title: 在指定 VPN 启用双栈 IS-IS
---

# 在指定 VPN 启用双栈 IS-IS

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
isis 10 vpn-instance BLUE
 network-entity 49.0001.0100.0000.0001.00
 is-level level-2
 cost-style wide
#
interface Ethernet 0
 ip binding vpn-instance BLUE
 ip address 192.0.2.1 255.255.255.0
 ipv6 enable
 ipv6 address 2001:db8:12::1 64
 isis enable 10
 isis ipv6-enable 10
 isis circuit-type p2p
 isis circuit-level level-2
#
interface LoopBack 0
 ip binding vpn-instance BLUE
 ip address 198.51.100.1 255.255.255.255
 ipv6 enable
 ipv6 address 2001:db8:1::1 128
 isis enable 10
 isis ipv6-enable 10
#
return
```

**R2**

```vortexros-config
ip vpn-instance BLUE
 ipv4-family
 ipv6-family
#
isis 10 vpn-instance BLUE
 network-entity 49.0001.0100.0000.0002.00
 is-level level-2
 cost-style wide
#
interface Ethernet 0
 ip binding vpn-instance BLUE
 ip address 192.0.2.2 255.255.255.0
 ipv6 enable
 ipv6 address 2001:db8:12::2 64
 isis enable 10
 isis ipv6-enable 10
 isis circuit-type p2p
 isis circuit-level level-2
#
interface LoopBack 0
 ip binding vpn-instance BLUE
 ip address 198.51.100.2 255.255.255.255
 ipv6 enable
 ipv6 address 2001:db8:2::1 128
 isis enable 10
 isis ipv6-enable 10
#
return
```

## Display 与业务实测结果

以下节选来自上述配置的 integrated-r20 实测。端口与地址未替换，动态计时和计数以自己的设备为准。

**R1**

```text
<VortexROS> ping -vpn-instance BLUE -c 3 198.51.100.2
PING 198.51.100.2 (198.51.100.2) 56(84) bytes of data.
64 bytes from 198.51.100.2: icmp_seq=1 ttl=64 time=1.47 ms
64 bytes from 198.51.100.2: icmp_seq=2 ttl=64 time=0.628 ms
64 bytes from 198.51.100.2: icmp_seq=3 ttl=64 time=0.652 ms

--- 198.51.100.2 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2014ms
rtt min/avg/max/mdev = 0.628/0.915/1.466/0.389 ms
```

**R1**

```text
<VortexROS> ping ipv6 vpn-instance BLUE -c 3 2001:db8:2::1
PING 2001:db8:2::1 (2001:db8:2::1) 56 data bytes
64 bytes from 2001:db8:2::1: icmp_seq=1 ttl=64 time=1.16 ms
64 bytes from 2001:db8:2::1: icmp_seq=2 ttl=64 time=0.556 ms
64 bytes from 2001:db8:2::1: icmp_seq=3 ttl=64 time=0.627 ms

--- 2001:db8:2::1 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2036ms
rtt min/avg/max/mdev = 0.556/0.782/1.164/0.271 ms
```

**R2**

```text
<VortexROS> ping -vpn-instance BLUE -c 3 198.51.100.1
PING 198.51.100.1 (198.51.100.1) 56(84) bytes of data.
64 bytes from 198.51.100.1: icmp_seq=1 ttl=64 time=0.605 ms
64 bytes from 198.51.100.1: icmp_seq=2 ttl=64 time=0.617 ms
64 bytes from 198.51.100.1: icmp_seq=3 ttl=64 time=0.571 ms

--- 198.51.100.1 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2066ms
rtt min/avg/max/mdev = 0.571/0.597/0.617/0.019 ms
```

**R2**

```text
<VortexROS> ping ipv6 vpn-instance BLUE -c 3 2001:db8:1::1
PING 2001:db8:1::1 (2001:db8:1::1) 56 data bytes
64 bytes from 2001:db8:1::1: icmp_seq=1 ttl=64 time=1.14 ms
64 bytes from 2001:db8:1::1: icmp_seq=2 ttl=64 time=0.661 ms
64 bytes from 2001:db8:1::1: icmp_seq=3 ttl=64 time=0.659 ms

--- 2001:db8:1::1 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2062ms
rtt min/avg/max/mdev = 0.659/0.819/1.137/0.224 ms
```

**R1**

```text
<VortexROS> display isis 10 peer
Peer information for ISIS(10)
                          ------------------------------
 System Id        Interface       Circuit Id   State HoldTime Type PRI
 VortexROS        Ethernet0       2020.2020.2020 Up    29s      2    -
 Total Peer(s): 1
```

**R1**

```text
<VortexROS> display isis 10 interface
Interface information for ISIS(10)
                       -----------------------------------
 Interface       Id      IPV4.State IPV6.State   MTU  Type  DIS
 Ethernet0       0x0     Up         Up         1497 p2p   --
 LoopBack0       0x0     Up         Up         1497 lan   No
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
NextHop      : fe80::5054:ff:fe56:100                  Preference   : 15
Cost         : 20                                      Protocol     : ISIS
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
 198.51.100.2/32   ISIS    15   20        D    192.0.2.2        Ethernet0       BLUE
```

**R2**

```text
<VortexROS> display isis 10 peer
Peer information for ISIS(10)
                          ------------------------------
 System Id        Interface       Circuit Id   State HoldTime Type PRI
 VortexROS        Ethernet0       2020.2020.2020 Up    29s      2    -
 Total Peer(s): 1
```

**R2**

```text
<VortexROS> display isis 10 interface
Interface information for ISIS(10)
                       -----------------------------------
 Interface       Id      IPV4.State IPV6.State   MTU  Type  DIS
 Ethernet0       0x0     Up         Up         1497 p2p   --
 LoopBack0       0x0     Up         Up         1497 lan   No
```

**R2**

```text
<VortexROS> display ipv6 routing-table vpn-instance BLUE
Routing Table : BLUE
         Destinations : 4         Routes : 4

Destination  : 2001:db8:1::1                           PrefixLength : 128
NextHop      : fe80::5054:ff:fe56:0                    Preference   : 15
Cost         : 20                                      Protocol     : ISIS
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
 198.51.100.1/32   ISIS    15   20        D    192.0.2.1        Ethernet0       BLUE
 198.51.100.2/32   Direct  0    0         D    -                LoopBack0       BLUE
```

## 撤销与注意事项

撤销本例协议或接口功能后提交，重新查询同一邻居、路由或地址。先解除仍在引用的对象，再删除接口或 VPN。不要用进程已运行替代路由和实际业务验证。
