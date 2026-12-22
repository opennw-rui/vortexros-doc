---
nav_title: 指定地址中继的完整租约案例
---

# 指定地址中继的完整租约案例

## 拓扑与配置条件

![服务器R1、中继R2与Linux客户端的三层连接](example-1.svg)

| 角色 | 接口与地址 | 用途 |
| --- | --- | --- |
| R1 服务器 | GE0/0/1：2001:db8:252:12::1/64 | 监听DHCPv6，向远端客户链路分配地址 |
| R2 中继上联 | GE0/0/1：2001:db8:252:12::2/64 | 到达显式配置的服务器地址 |
| R2 客户接口 | GE0/0/2：2001:db8:252:23::1/64 | 接收客户端消息，填入链路信息后中继 |
| PC 客户端 | GE0/0/1接R2 GE0/0/2 | 从2001:db8:252:23::/120取得IA_NA地址 |

所有接口都是三层接口。只有R1启用全局DHCP服务器；R2不需要启用服务器。R1地址池对应客户所在的23链路，不是服务器直连的12链路。R1显式配置到23链路的返回路由。通过独立Console配置，先提交R1，再提交R2，最后让PC申请租约。

## 完整配置

分别在系统视图录入并执行 `commit`、`return`；确认结果后 `save`。

**R1**

```vortexros-config
enable dhcp server
#
dhcpv6 pool RELAY6
 address prefix 2001:db8:252:23::/120 life-time 3600 1800
 excluded-address 2001:db8:252:23::1
#
interface GE0/0/1
 ipv6 enable
 ipv6 address 2001:db8:252:12::1 64
 dhcpv6 server RELAY6
#
ipv6 route-static 2001:db8:252:23:: 64 2001:db8:252:12::2 GE0/0/1
#
return
```

**R2**

```vortexros-config
interface GE0/0/1
 ipv6 enable
 ipv6 address 2001:db8:252:12::2 64
#
interface GE0/0/2
 ipv6 enable
 ipv6 address 2001:db8:252:23::1 64
 dhcpv6 relay destination 2001:db8:252:12::1
#
return
```

## Linux 客户端

本例用 BusyBox 的 `udhcpc6` 申请地址。客户端接口须启用 IPv6 并有链路本地地址，本例使用 `fe80::2`。实际配置时可使用系统自动生成的链路本地地址，确保同一链路内地址唯一。

```sh
sudo ip link set Ethernet0 up
sudo ip -6 addr add fe80::2/64 dev Ethernet0
ip -6 address show dev Ethernet0 scope link
```

在PC保存下面的 `dhcp6-address.sh`。它仅用于本例IA_NA地址赋值，不承担PD、RA或默认路由处理。

```sh
#!/bin/sh
case "$1" in
  bound|renew)
    ip -6 addr replace "${ipv6%/*}/128" dev "$interface"
    ip -6 route replace 2001:db8:252:23::/64 dev "$interface"
    ;;
esac
```

申请一份地址并退出前台客户端：

```sh
chmod +x dhcp6-address.sh
sudo busybox udhcpc6 -f -n -q -i Ethernet0 -s "$PWD/dhcp6-address.sh"
```

`-q` 表示取得租约后退出，适合本例的单次核验；这个简短脚本不维护持续续租和客户端地址到期，长期运行应使用操作系统的正常网络管理服务。DHCPv6不提供默认路由，本例仅添加客户链路路由以验证网关可达；需要外部网络时另配置RA或静态路由。

## Display 与租约实测结果

本例的历史回显中，`Ethernet0` 对应 `GE0/0/1`，`Ethernet1` 对应 `GE0/0/2`。

本例分配的地址为 `2001:db8:252:23::5`。设备的实际租约地址和 DUID 会变化。同一 DUID 可拥有不同 IAID 的租约，按客户端地址核对对应记录。`Used` 统计租约条目。

**R1**

```text
<VortexROS> display dhcp service verbose
Instance         Kind    Family  VPN-Instance  Interface  Running  Ready  Subnets
v6-219b290bbddb  server  ipv6    default                  true     true   1
```

**R1**

```text
<VortexROS> display dhcpv6 pool name RELAY6 used
Pool name  VPN-Instance  Address-prefixes  PD-prefixes  DNS  Used
RELAY6     default       1                 0            0    2

Index  Pool    IPv6 Address/Prefix     Type   DUID/IAID                                 Lease  Status  Hostname  VPN-Instance
0      RELAY6  2001:db8:252:23::3/128  IA_NA  00:03:00:01:02:00:00:02:00:12/2005906999  3533s  used    -         default
1      RELAY6  2001:db8:252:23::5/128  IA_NA  00:03:00:01:02:00:00:02:00:12/461014036   3595s  used    -         default
Total: 2
```

**R2**

```text
<VortexROS> display dhcpv6 relay
Interface  Address-Family  Role   Pool/Servers        VPN-Instance  State    Address  Delegated-Prefix
Ethernet1  IPv6            relay  2001:db8:252:12::1  default       running  -        -
```

**R2**

```text
<VortexROS> display ipv6 routing-table
Routing Table : default
         Destinations : 4         Routes : 4

Destination  : 2001:db8:252:12::                       PrefixLength : 64
NextHop      : -                                       Preference   : 0
Cost         : 0                                       Protocol     : Direct
RelayNextHop : -                                       Flags        : D
Interface    : Ethernet0                               VPN-Instance : default

Destination  : 2001:db8:252:12::2                      PrefixLength : 128
NextHop      : -                                       Preference   : 0
Cost         : 0                                       Protocol     : Direct
RelayNextHop : -                                       Flags        : D
Interface    : Ethernet0                               VPN-Instance : default

Destination  : 2001:db8:252:23::                       PrefixLength : 64
NextHop      : -                                       Preference   : 0
Cost         : 0                                       Protocol     : Direct
RelayNextHop : -                                       Flags        : D
Interface    : Ethernet1                               VPN-Instance : default

Destination  : 2001:db8:252:23::1                      PrefixLength : 128
NextHop      : -                                       Preference   : 0
Cost         : 0                                       Protocol     : Direct
RelayNextHop : -                                       Flags        : D
Interface    : Ethernet1                               VPN-Instance : default
```

**PC取得租约时的实际输出**

```text
udhcpc6: started, v1.36.1
udhcpc6: sending discover
udhcpc6: sending select
udhcpc6: IPv6 obtained, lease time 3600
```

**PC上的实际地址与网关探测**

```text
$ ip -6 -o address show dev Ethernet0 scope global
2309: Ethernet0    inet6 2001:db8:252:23::5/128 scope global \       valid_lft forever preferred_lft forever
```

本例一次性赋值脚本没有把租期写入Linux地址有效期，因此此处的 `forever` 不表示服务器租约永久有效；服务器表中的剩余租期仍为有限秒数。长期部署应让网络管理服务负责续租和到期清理。

```text
$ ping -6 -c 3 -W 2 2001:db8:252:23::1
PING 2001:db8:252:23::1 (2001:db8:252:23::1) 56 data bytes
64 bytes from 2001:db8:252:23::1: icmp_seq=1 ttl=64 time=0.952 ms
64 bytes from 2001:db8:252:23::1: icmp_seq=2 ttl=64 time=0.375 ms
64 bytes from 2001:db8:252:23::1: icmp_seq=3 ttl=64 time=0.419 ms

--- 2001:db8:252:23::1 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2021ms
rtt min/avg/max/mdev = 0.375/0.582/0.952/0.262 ms
```

## 撤销与注意事项

在R2客户接口撤销显式目的地址并提交：

```vortexros-config
interface GE0/0/2
 undo dhcpv6 relay destination 2001:db8:252:12::1
#
return
```

```vortexros-cli
commit
return
display dhcpv6 relay
```

撤销后，用下列查询核对中继状态。

```text
<VortexROS> display dhcpv6 relay
Interface  Address-Family  Role  Pool/Servers  VPN-Instance  State  Address  Delegated-Prefix
```

撤销中继不会立即抹除客户端已经持有的租约。停止客户端或删除测试地址后，再按顺序撤销服务器监听、无引用的池和返回路由。不能将“客户端地址仍在”解释为中继仍在工作；应重新申请并检查中继配置、服务器租约和实际通信。
