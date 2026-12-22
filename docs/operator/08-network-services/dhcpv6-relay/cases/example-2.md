---
nav_title: 上联接口模式与三节点租约
---

# 上联接口模式与三节点租约

## 拓扑与配置条件

![R1 GE0/0/1 — GE0/0/1 R2 GE0/0/2 — GE0/0/1 R3](example-2.svg)

R1 GE0/0/1 — GE0/0/1 R2 GE0/0/2 — GE0/0/1 R3。所有接口均为三层口。R1 提供地址池，R3 作为客户端，R2 在客户端链路接收请求并向服务端中继。先完成[接口准备和激活](../../../../installation/05-vpp-startup.md)，再按服务端、中继、客户端顺序提交。只有 R1 需要启用全局 DHCP 服务器；不要在二层接入口配置 DHCP 客户端或中继。

## 完整配置

**R1**，在系统视图录入，最后执行 `commit`、`return`：

```vortexros-config
enable dhcp server
#
dhcpv6 pool P123-RELAY6
 address prefix 2001:db8:252:23::/120 life-time 3600 1800
 excluded-address 2001:db8:252:23::1
#
interface GE0/0/1
 ipv6 enable
 ipv6 address 2001:db8:252:12::1 64
 dhcpv6 server P123-RELAY6
#
return
```

**R2**，在系统视图录入，最后执行 `commit`、`return`：

```vortexros-config
interface GE0/0/1
 ipv6 enable
 ipv6 address 2001:db8:252:12::2 64
#
interface GE0/0/2
 ipv6 enable
 ipv6 address 2001:db8:252:23::1 64
 dhcpv6 relay interface GE0/0/1
#
return
```

**R3**，在系统视图录入，最后执行 `commit`、`return`：

```vortexros-config
interface GE0/0/1
 ipv6 enable
 ipv6 address auto dhcp
#
ipv6 route-static 2001:db8:252:23:: 120 GE0/0/1
#
return
```

## Display 实测结果

本例的历史回显中，`Ethernet0` 对应 `GE0/0/1`。

下面是本例的租约回显。核对地址、租约类型、VPN 和状态。

在 R3 上查询。

```vortexros-cli
display dhcpv6 client interface GE0/0/1
```

```text
Interface   Address-Family  Role    Pool/Servers  VPN-Instance  State    Address                 Delegated-Prefix
Ethernet0  IPv6            client                default       running  2001:db8:252:23::3/128  -
```

`running` 及实际地址说明客户端已取得租约；还需检查服务器和链路。该组实测包含客户端到网关的 ICMP 探测、续租和撤销后的地址清理。按下面的命令在自己的部署复查：

```vortexros-cli
display dhcpv6 client interface GE0/0/1
ping ipv6 -n -c 3 -t 1000 2001:db8:252:23::1
```

## 撤销与注意事项

先在客户端撤销 `ipv6 address auto dhcp`，提交并确认地址消失，再撤销中继和服务端监听，最后删除不再引用的地址池。客户端的自动地址不会自动提供所有远端网段的路由；本例显式配置的链路路由或停用的 DHCP 路由选项应结合真实网络调整。保存前核对租约、网关和实际连通性。

本例 `dhcpv6 relay interface GE0/0/1` 使用服务器侧三层上联传递请求，不需要为二层口增加单独的 DHCPv6 路径。DHCPv6 分配地址，默认路由仍需 RA 或显式配置。
