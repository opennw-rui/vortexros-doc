---
nav_title: 在 VPN 实例内中继到指定服务器
---

# 在 VPN 实例内中继到指定服务器

## 拓扑与配置条件

![客户端经 R1 的 QARELAY6 访问 DHCPv6 服务器，默认表另接同地址对端](vpn-server-address.svg)

| 设备 | 接口或用途 | IPv6 地址 |
| --- | --- | --- |
| R1 | Ethernet1，客户端侧，QARELAY6 | 2001:db8:1810:1::1/64 |
| R1 | Ethernet2，服务器侧，QARELAY6 | 2001:db8:1810:2::1/64 |
| R1 | Ethernet3，对照网段，默认路由表 | 2001:db8:1810:2::1/64 |
| DHCPv6 服务器 | 与 Ethernet2 直连 | 2001:db8:1810:2::53/64 |
| 对照终端 | 与 Ethernet3 直连，只保留相同地址 | 2001:db8:1810:2::53/64 |
| Linux 客户端 | 与 Ethernet1 直连，通过 DHCPv6 获取地址 | 2001:db8:1810:1::100 至 2001:db8:1810:1::110 |

R1 使用 Linux 数据面。三个物理口分别接入独立的二层网段。Ethernet3 用于验证重叠地址下的 VPN 隔离，部署时可省去对照网段。DHCPv6 服务器须有经 `2001:db8:1810:2::1` 返回客户端网段的路由。

## 完整配置

在 R1 的系统视图按以下配置建立 VPN、地址和中继，再执行 `commit`。为接口绑定 VPN 后再配置 IPv6 地址。

```vortexros-config
ip vpn-instance QARELAY6
 ipv6-family
 #
#
interface Ethernet1
 ip binding vpn-instance QARELAY6
 ipv6 enable
 ipv6 address 2001:db8:1810:1::1 64
 dhcpv6 relay destination 2001:db8:1810:2::53
#
interface Ethernet2
 ip binding vpn-instance QARELAY6
 ipv6 enable
 ipv6 address 2001:db8:1810:2::1 64
#
interface Ethernet3
 ipv6 enable
 ipv6 address 2001:db8:1810:2::1 64
#
return
```

服务器使用 dnsmasq 提供地址池。以下为专用 Linux 服务器的接口及前台启动命令。各 Linux 端的 `eth0` 按实际接口名替换。

```sh
sudo ip link set eth0 up
sudo ip -6 address add 2001:db8:1810:2::53/64 dev eth0
sudo ip -6 route replace 2001:db8:1810:1::/64 via 2001:db8:1810:2::1 dev eth0
sudo dnsmasq --conf-file=/dev/null --keep-in-foreground --port=0 \
  --bind-interfaces --interface=eth0 --except-interface=lo \
  --dhcp-range=2001:db8:1810:1::100,2001:db8:1810:1::110,64,5m \
  --dhcp-option=option6:dns-server,[2001:db8:1810:2::54] --log-dhcp
```

对照终端只配置 `2001:db8:1810:2::53/64`，不开启 DHCPv6 服务器。在客户端启用 DHCPv6 有状态地址请求。在未配置 RA 的本例中，取得地址后添加到服务器网段的路由。

```sh
sudo ip link set eth0 up
sudo ip -6 route replace 2001:db8:1810:2::/64 via 2001:db8:1810:1::1 dev eth0
ip -6 address show dev eth0
ping -6 -c 2 2001:db8:1810:2::53
```

## Display 和业务实测结果

```text
<VortexROS> display dhcpv6 relay interface Ethernet 1
Interface  Address-Family  Role   Pool/Servers         VPN-Instance  State    Address  Delegated-Prefix
Ethernet1  IPv6            relay  2001:db8:1810:2::53  QARELAY6      running  -        -
```

同一次查询对应的客户端地址为 `2001:db8:1810:1::10b/64`。服务器回复带有同一地址、300 秒有效期和 DNS 地址 `2001:db8:1810:2::54`。Ethernet2 上观察到 Relay-forward 和 Relay-reply，Ethernet3 上没有 DHCPv6 包。客户端向服务器发出的两个探测均收到回复。

## 撤销与复查

进入 Ethernet1 视图，执行 `undo dhcpv6 relay destination 2001:db8:1810:2::53` 并提交。撤销后实测只剩查询表头，客户端重新请求时未取得新租约。恢复目的地址并提交后，客户端取得了新租约，两个探测再次通过。

```text
<VortexROS> display dhcpv6 relay interface Ethernet 1
Interface  Address-Family  Role  Pool/Servers  VPN-Instance  State  Address  Delegated-Prefix
```
