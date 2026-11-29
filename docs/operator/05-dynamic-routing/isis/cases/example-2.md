---
nav_title: Level-2 双栈邻接与路由
---


# Level-2 双栈邻接与路由

## 拓扑

![R1、R2 的设备互联](example-2.svg)

## 配置条件

为每台设备分配唯一 NET 与 System ID，统一链路两端的 Level、计时和认证。

两台设备通过 Ethernet0 对接，使用 192.0.2.0/24 和 2001:db8:12::/64。每台设备具有独立的 NET 和双栈环回。

## 配置步骤

两台设备分别在系统视图录入各自的配置片段，退出功能视图后提交。

**R1**

```vortexros-config
isis 10
 network-entity 49.0001.0100.0000.0001.00
 is-level level-2
 cost-style wide
#
interface Ethernet 0
 ip address 192.0.2.1 255.255.255.0
 ipv6 enable
 ipv6 address 2001:db8:12::1 64
 isis enable 10
 isis ipv6-enable 10
 isis circuit-type p2p
 isis circuit-level level-2
#
interface LoopBack 0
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
isis 10
 network-entity 49.0001.0100.0000.0002.00
 is-level level-2
 cost-style wide
#
interface Ethernet 0
 ip address 192.0.2.2 255.255.255.0
 ipv6 enable
 ipv6 address 2001:db8:12::2 64
 isis enable 10
 isis ipv6-enable 10
 isis circuit-type p2p
 isis circuit-level level-2
#
interface LoopBack 0
 ip address 198.51.100.2 255.255.255.255
 ipv6 enable
 ipv6 address 2001:db8:2::1 128
 isis enable 10
 isis ipv6-enable 10
#
return
```

## 验证方法

```vortexros-cli
display isis 10 peer
display isis 10 interface
display ip routing-table protocol isis
display ipv6 routing-table protocol isis
```

邻居为 Level-2、Up，Ethernet0 的 IPv4 与 IPv6 均已启用。R1 应看到 198.51.100.2/32 与 2001:db8:2::1/128，R2 应看到对称的路由。

## 对应配置的实测结果

以下节选对应上面两台设备的配置，使用 VortexROS 0.1.0-dev（integrated-r20）。地址与端口未作替换；时间、计数和动态学习结果会随实际环境变化。

**R1**

```text
<VortexROS> ping -c 3 198.51.100.2
PING 198.51.100.2 (198.51.100.2) 56(84) bytes of data.
64 bytes from 198.51.100.2: icmp_seq=1 ttl=64 time=0.858 ms
64 bytes from 198.51.100.2: icmp_seq=2 ttl=64 time=0.664 ms
64 bytes from 198.51.100.2: icmp_seq=3 ttl=64 time=0.646 ms

--- 198.51.100.2 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2056ms
rtt min/avg/max/mdev = 0.646/0.722/0.858/0.095 ms
```

**R1**

```text
<VortexROS> ping ipv6 -c 3 2001:db8:2::1
PING 2001:db8:2::1 (2001:db8:2::1) 56 data bytes
64 bytes from 2001:db8:2::1: icmp_seq=1 ttl=64 time=1.64 ms
64 bytes from 2001:db8:2::1: icmp_seq=2 ttl=64 time=0.677 ms
64 bytes from 2001:db8:2::1: icmp_seq=3 ttl=64 time=0.641 ms

--- 2001:db8:2::1 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2035ms
rtt min/avg/max/mdev = 0.641/0.987/1.643/0.464 ms
```

**R2**

```text
<VortexROS> ping -c 3 198.51.100.1
PING 198.51.100.1 (198.51.100.1) 56(84) bytes of data.
64 bytes from 198.51.100.1: icmp_seq=1 ttl=64 time=0.595 ms
64 bytes from 198.51.100.1: icmp_seq=2 ttl=64 time=0.673 ms
64 bytes from 198.51.100.1: icmp_seq=3 ttl=64 time=0.672 ms

--- 198.51.100.1 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2071ms
rtt min/avg/max/mdev = 0.595/0.646/0.673/0.036 ms
```

**R2**

```text
<VortexROS> ping ipv6 -c 3 2001:db8:1::1
PING 2001:db8:1::1 (2001:db8:1::1) 56 data bytes
64 bytes from 2001:db8:1::1: icmp_seq=1 ttl=64 time=1.31 ms
64 bytes from 2001:db8:1::1: icmp_seq=2 ttl=64 time=0.773 ms
64 bytes from 2001:db8:1::1: icmp_seq=3 ttl=64 time=0.633 ms

--- 2001:db8:1::1 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2062ms
rtt min/avg/max/mdev = 0.633/0.906/1.314/0.293 ms
```

**R1**

```text
<VortexROS> display isis 10 peer
Peer information for ISIS(10)
                          ------------------------------
 System Id        Interface       Circuit Id   State HoldTime Type PRI
 VortexROS        Ethernet0       2020.2020.2020 Up    27s      2    -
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
<VortexROS> display ip routing-table protocol isis
Route Flags: R - relay, D - download to fib, T - nexthop VPN instance, B - black hole route
-----------------------------------------------------------------------------------------------
Routing Table : default
         Destinations : 1        Routes : 1        Configured Routes : 1

ISIS routing table status : <Active>
         Destinations : 1        Routes : 1

Destination/Mask   Proto   Pre  Cost    Flags  NextHop          Interface       VPN-Instance

 198.51.100.2/32   ISIS    15   20        D    192.0.2.2        Ethernet0       default
```

**R1**

```text
<VortexROS> display ipv6 routing-table protocol isis
Routing Table : default
         Destinations : 1        Routes : 1        Configured Routes : 1

ISIS routing table status : <Active>
         Destinations : 1        Routes : 1

Destination  : 2001:db8:2::1                           PrefixLength : 128
NextHop      : fe80::5054:ff:fe56:100                  Preference   : 15
Cost         : 20                                      Protocol     : ISIS
RelayNextHop : fe80::5054:ff:fe56:100                  Flags        : D
Interface    : Ethernet0                               VPN-Instance : default
```

**R2**

```text
<VortexROS> display isis 10 peer
Peer information for ISIS(10)
                          ------------------------------
 System Id        Interface       Circuit Id   State HoldTime Type PRI
 VortexROS        Ethernet0       2020.2020.2020 Up    30s      2    -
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
<VortexROS> display ip routing-table protocol isis
Route Flags: R - relay, D - download to fib, T - nexthop VPN instance, B - black hole route
-----------------------------------------------------------------------------------------------
Routing Table : default
         Destinations : 1        Routes : 1        Configured Routes : 1

ISIS routing table status : <Active>
         Destinations : 1        Routes : 1

Destination/Mask   Proto   Pre  Cost    Flags  NextHop          Interface       VPN-Instance

 198.51.100.1/32   ISIS    15   20        D    192.0.2.1        Ethernet0       default
```

**R2**

```text
<VortexROS> display ipv6 routing-table protocol isis
Routing Table : default
         Destinations : 1        Routes : 1        Configured Routes : 1

ISIS routing table status : <Active>
         Destinations : 1        Routes : 1

Destination  : 2001:db8:1::1                           PrefixLength : 128
NextHop      : fe80::5054:ff:fe56:0                    Preference   : 15
Cost         : 20                                      Protocol     : ISIS
RelayNextHop : fe80::5054:ff:fe56:0                    Flags        : D
Interface    : Ethernet0                               VPN-Instance : default
```
