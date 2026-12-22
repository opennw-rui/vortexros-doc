---
nav_title: 从直连服务器获取 IPv6 地址
---

# 从直连服务器获取 IPv6 地址

## 拓扑与配置条件

![R1 GE0/0/1 — GE0/0/1 R2](example-1.svg)

R1 GE0/0/1 — GE0/0/1 R2。所有接口均为三层口。R1 提供地址池，R2 作为客户端。先完成[接口准备和激活](../../../../installation/05-vpp-startup.md)，再按服务端、客户端顺序提交。只有 R1 需要启用全局 DHCP 服务器；不要在二层接入口配置 DHCP 客户端或中继。

## 完整配置

**R1**，在系统视图录入，最后执行 `commit`、`return`：

```vortexros-config
enable dhcp server
#
dhcpv6 pool P123-V6-DIRECT
 address prefix 2001:db8:252:10::/120 life-time 3600 1800
 excluded-address 2001:db8:252:10::1
#
interface GE0/0/1
 ipv6 enable
 ipv6 address 2001:db8:252:10::1 120
 dhcpv6 server P123-V6-DIRECT
#
return
```

**R2**，在系统视图录入，最后执行 `commit`、`return`：

```vortexros-config
interface GE0/0/1
 ipv6 enable
 ipv6 address auto dhcp
#
ipv6 route-static 2001:db8:252:10:: 120 GE0/0/1
#
return
```

## Display 实测结果

下面是本例的租约回显。核对地址、租约类型、VPN 和状态。

在 R2 上查询。

```vortexros-cli
display dhcpv6 client interface GE0/0/1
```

```text
Interface  Address-Family  Role    Pool/Servers  VPN-Instance  State    Address                 Delegated-Prefix
GE0/0/1    IPv6            client                default       running  2001:db8:252:10::3/128  -
```

`running` 及实际地址说明客户端已取得租约；还需检查服务器和链路。本次还从客户端探测了网关。原案例另有续租和撤销后地址清理的历史记录。可用以下命令复查。

```vortexros-cli
display dhcpv6 client interface GE0/0/1
ping ipv6 -n -c 3 -t 1000 2001:db8:252:10::1
```

## 撤销与注意事项

先在客户端撤销 `ipv6 address auto dhcp`，提交并确认地址消失，再撤销中继和服务端监听，最后删除不再引用的地址池。客户端的自动地址不会自动提供所有远端网段的路由；本例显式配置的链路路由或停用的 DHCP 路由选项应结合真实网络调整。保存前核对租约、网关和实际连通性。
