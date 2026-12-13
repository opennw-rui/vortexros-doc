---
nav_title: 跨 VPN 指定双栈静态路由下一跳
---

# 跨 VPN 指定双栈静态路由下一跳

## 拓扑与配置条件

![R1 和 R3 分别通过 QALEFT、QARIGHT 接入 R2](cross-vpn-next-hop.svg)

R2 在 QALEFT、QARIGHT 中各连接一台路由器。每个 VPN 只配置到另一侧业务环回的主机路由，下一跳由对端 VPN 解析。R1、R3 上的静态路由为对侧环回提供回程。

| 设备 | 接口 | VPN | IPv4 | IPv6 |
| --- | --- | --- | --- | --- |
| R1 | Ethernet0 | default | 192.0.2.2/24 | 2001:db8:641::2/64 |
| R1 | LoopBack163 | default | 198.18.63.2/32 | 2001:db8:643::2/128 |
| R2 | Ethernet0 | QALEFT | 192.0.2.1/24 | 2001:db8:641::1/64 |
| R2 | Ethernet1 | QARIGHT | 198.51.100.1/24 | 2001:db8:642::1/64 |
| R3 | Ethernet0 | default | 198.51.100.2/24 | 2001:db8:642::2/64 |
| R3 | LoopBack164 | default | 198.18.64.2/32 | 2001:db8:644::2/128 |

## 完整配置

分别在三台设备的系统视图录入对应配置并提交。复查业务后执行 `save`。

**R1**

```vortexros-config
interface Ethernet0
 ip address 192.0.2.2 255.255.255.0
 ipv6 enable
 ipv6 address 2001:db8:641::2 64
#
interface LoopBack163
 ip address 198.18.63.2 255.255.255.255
 ipv6 enable
 ipv6 address 2001:db8:643::2 128
#
ip route-static 198.18.64.2 32 192.0.2.1
ipv6 route-static 2001:db8:644::2 128 2001:db8:641::1
#
return
```

**R2**

```vortexros-config
ip vpn-instance QALEFT
 ipv4-family
 ipv6-family
#
ip vpn-instance QARIGHT
 ipv4-family
 ipv6-family
#
interface Ethernet0
 ip binding vpn-instance QALEFT
 ip address 192.0.2.1 255.255.255.0
 ipv6 enable
 ipv6 address 2001:db8:641::1 64
#
interface Ethernet1
 ip binding vpn-instance QARIGHT
 ip address 198.51.100.1 255.255.255.0
 ipv6 enable
 ipv6 address 2001:db8:642::1 64
#
ip route-static vpn-instance QALEFT 198.18.64.2 32 vpn-instance QARIGHT 198.51.100.2
ip route-static vpn-instance QARIGHT 198.18.63.2 32 vpn-instance QALEFT 192.0.2.2
ipv6 route-static vpn-instance QALEFT 2001:db8:644::2 128 vpn-instance QARIGHT 2001:db8:642::2
ipv6 route-static vpn-instance QARIGHT 2001:db8:643::2 128 vpn-instance QALEFT 2001:db8:641::2
#
return
```

**R3**

```vortexros-config
interface Ethernet0
 ip address 198.51.100.2 255.255.255.0
 ipv6 enable
 ipv6 address 2001:db8:642::2 64
#
interface LoopBack164
 ip address 198.18.64.2 255.255.255.255
 ipv6 enable
 ipv6 address 2001:db8:644::2 128
#
ip route-static 198.18.63.2 32 198.51.100.1
ipv6 route-static 2001:db8:643::2 128 2001:db8:642::1
#
return
```

## Display 实测结果

在 R2 查询。表头的 `QALEFT` 是目的路由所在的表，静态路由行的 `QARIGHT` 是解析下一跳的 VPN。标志 `T` 表示指定了下一跳 VPN。以下只保留目标静态表项。

```text
<VortexROS> display ip routing-table vpn-instance QALEFT
Route Flags: R - relay, D - download to fib, T - nexthop VPN instance, B - black hole route
-----------------------------------------------------------------------------------------------
Routing Table : QALEFT
         Destinations : 3         Routes : 3

Destination/Mask   Proto   Pre  Cost    Flags  NextHop          Interface       VPN-Instance

  198.18.64.2/32   Static  60   0         DRT  198.51.100.2     Ethernet1       QARIGHT
```

```text
<VortexROS> display ipv6 routing-table vpn-instance QALEFT
Routing Table : QALEFT
         Destinations : 3         Routes : 3

Destination  : 2001:db8:644::2                          PrefixLength : 128
NextHop      : 2001:db8:642::2                          Preference   : 60
Cost         : 0                                        Protocol     : Static
RelayNextHop : 2001:db8:642::2                          Flags        : DRT
Interface    : Ethernet1                                VPN-Instance : QARIGHT
```

反向查 `display ip routing-table vpn-instance QARIGHT` 和 `display ipv6 routing-table vpn-instance QARIGHT`。到 R1 的 IPv4、IPv6 主机路由经 Ethernet0，下一跳 VPN 为 QALEFT。

## 实际业务与撤销

在 R1 使用自己的环回地址作为源地址。

```vortexros-cli
ping -a 198.18.63.2 -c 3 -t 1000 198.18.64.2
ping ipv6 -a 2001:db8:643::2 -c 3 2001:db8:644::2
```

在 R3 使用自己的环回地址反向探测。

```vortexros-cli
ping -a 198.18.64.2 -c 3 -t 1000 198.18.63.2
ping ipv6 -a 2001:db8:644::2 -c 3 2001:db8:643::2
```

| 状态 | IPv4 双向 | IPv6 双向 |
| --- | --- | --- |
| 双向路由完整 | 每方向收到 3/3 | 每方向收到 3/3 |
| 仅撤销 QALEFT 至 R3 的 IPv6 路由 | 每方向收到 3/3 | 每方向收到 0/3 |
| 恢复该 IPv6 路由 | 两侧 IPv4 路由继续存在 | 每方向收到 3/3 |

撤销对照由 R2 在系统视图执行 `undo ipv6 route-static vpn-instance QALEFT 2001:db8:644::2 128 vpn-instance QARIGHT 2001:db8:642::2` 后提交。回到 QALEFT 的 IPv6 路由表确认目标前缀已撤回，QARIGHT 中对应的回程路由仍在。按原配置重加并提交后复查两侧。
