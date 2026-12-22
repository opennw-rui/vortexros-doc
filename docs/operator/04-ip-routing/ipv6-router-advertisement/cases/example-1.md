---
nav_title: 接收 RA 并取得 SLAAC 地址
---

# 接收 RA 并取得 SLAAC 地址

## 拓扑与配置条件

![R1 与 R2 的设备互联](example-1.svg)

R1 在 GE0/0/1 通告 2001:db8:12::/64 和默认路由；R2 从同一链路接收通告。SLAAC 地址的接口标识部分由实际接口生成。已完成[数据面激活](../../../../installation/05-vpp-startup.md)，两端使用独立 Console 管理；不要把正在使用的管理接口加入本例聚合或桥域。

## 完整配置

分别在系统视图录入以下配置，执行 `commit`、`return`，验证后再 `save`。

**R1**

```vortexros-config
interface GE0/0/1
 ipv6 enable
 ipv6 address 2001:db8:12::1 64
 undo ipv6 nd ra halt
#
return
```

**R2**

```vortexros-config
interface GE0/0/1
 ipv6 enable
 ipv6 address auto global default
#
return
```

## Display 与业务实测结果

以下为查询节选。

**R2**

```text
<VortexROS> ping ipv6 -c 3 2001:db8:12::1
PING 2001:db8:12::1 (2001:db8:12::1) 56 data bytes
64 bytes from 2001:db8:12::1: icmp_seq=1 ttl=64 time=1.37 ms
64 bytes from 2001:db8:12::1: icmp_seq=2 ttl=64 time=0.908 ms
64 bytes from 2001:db8:12::1: icmp_seq=3 ttl=64 time=0.753 ms

--- 2001:db8:12::1 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2003ms
rtt min/avg/max/mdev = 0.753/1.010/1.369/0.261 ms
```

**R1**

```text
<VortexROS> display ipv6 interface brief
*down: administratively down
^down: standby down
(s): spoofing

The number of interface that is UP in Physical is 4
The number of interface that is DOWN in Physical is 0
The number of interface that is UP in Protocol is 1
The number of interface that is DOWN in Protocol is 3

Interface                Physical  Protocol  VPN-Instance
GE0/0/1                  up        up        default
[IPv6 Address] 2001:db8:12::1/64

GE0/0/2                  up        down      default
[IPv6 Address] Unassigned

GE0/0/3                  up        down      default
[IPv6 Address] Unassigned

GE0/0/4                  up        down      default
[IPv6 Address] Unassigned
```

**R1**

```text
<VortexROS> display ipv6 routing-table
Routing Table : default
         Destinations : 3         Routes : 3

Destination  : 2001:db8:12::                            PrefixLength : 64
NextHop      : -                                        Preference   : 0
Cost         : 0                                        Protocol     : Direct
RelayNextHop : -                                        Flags        : D
Interface    : GE0/0/1                                  VPN-Instance : default

Destination  : 2001:db8:12::1                           PrefixLength : 128
NextHop      : -                                        Preference   : 0
Cost         : 0                                        Protocol     : Direct
RelayNextHop : -                                        Flags        : D
Interface    : GE0/0/1                                  VPN-Instance : default

Destination  : fe80::                                   PrefixLength : 64
NextHop      : -                                        Preference   : 0
Cost         : 0                                        Protocol     : Direct
RelayNextHop : -                                        Flags        : D
Interface    : GE0/0/1                                  VPN-Instance : default
```

**R2**

```text
<VortexROS> display ipv6 interface brief
*down: administratively down
^down: standby down
(s): spoofing

The number of interface that is UP in Physical is 4
The number of interface that is DOWN in Physical is 0
The number of interface that is UP in Protocol is 1
The number of interface that is DOWN in Protocol is 3

Interface                Physical  Protocol  VPN-Instance
GE0/0/1                  up        up        default
[IPv6 Address] 2001:db8:12:0:5054:ff:fe42:1100/64

GE0/0/2                  up        down      default
[IPv6 Address] Unassigned

GE0/0/3                  up        down      default
[IPv6 Address] Unassigned

GE0/0/4                  up        down      default
[IPv6 Address] Unassigned
```

**R2**

```text
<VortexROS> display ipv6 routing-table
Routing Table : default
         Destinations : 4         Routes : 4

Destination  : ::                                       PrefixLength : 0
NextHop      : fe80::5054:ff:fe42:1000                  Preference   : 0
Cost         : 1024                                     Protocol     : Kernel
RelayNextHop : fe80::5054:ff:fe42:1000                  Flags        : D
Interface    : GE0/0/1                                  VPN-Instance : default

Destination  : 2001:db8:12::                            PrefixLength : 64
NextHop      : -                                        Preference   : 0
Cost         : 0                                        Protocol     : Direct
RelayNextHop : -                                        Flags        : D
Interface    : GE0/0/1                                  VPN-Instance : default

Destination  : 2001:db8:12:0:5054:ff:fe42:1100          PrefixLength : 128
NextHop      : -                                        Preference   : 0
Cost         : 0                                        Protocol     : Direct
RelayNextHop : -                                        Flags        : D
Interface    : GE0/0/1                                  VPN-Instance : default

Destination  : fe80::                                   PrefixLength : 64
NextHop      : -                                        Preference   : 0
Cost         : 0                                        Protocol     : Direct
RelayNextHop : -                                        Flags        : D
Interface    : GE0/0/1                                  VPN-Instance : default
```

## 撤销与注意事项

撤销本例协议或接口功能后提交，重新查询同一邻居、路由或地址。先解除仍在引用的对象，再删除接口或 VPN。不要用进程已运行替代路由和实际业务验证。
