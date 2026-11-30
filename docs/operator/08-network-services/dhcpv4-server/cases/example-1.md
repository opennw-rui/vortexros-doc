---
nav_title: 接口地址池与直连客户端
---

# 接口地址池与直连客户端

## 拓扑与配置条件

![R1 Ethernet0 — Ethernet0 R2](example-1.svg)

R1 Ethernet0 — Ethernet0 R2。所有接口均为三层口。R1 提供地址池，R2 作为客户端。先完成[接口准备和激活](../../../../installation/05-vpp-startup.md)，再按服务端、客户端顺序提交。只有 R1 需要启用全局 DHCP 服务器；不要在二层接入口配置 DHCP 客户端或中继。

## 完整配置

**R1**，在系统视图录入，最后执行 `commit`、`return`：

```vortexros-config
enable dhcp server
#
interface Ethernet0
 ip address 10.252.10.1 255.255.255.0
 dhcp select interface
 dhcp server gateway-list 10.252.10.1
 dhcp server excluded-ip-address 10.252.10.1 10.252.10.20
#
return
```

**R2**，在系统视图录入，最后执行 `commit`、`return`：

```vortexros-config
interface Ethernet0
 ip address dhcp-alloc
 undo dhcp client default-route enable
 undo dhcp client classless-route enable
#
return
```

## Display 实测结果

以下为该组配置的实际租约回显。物理端口名统一整理为上图的 EthernetX，地址、租约类型、VPN 和状态保留原始值。记录使用与当前版本相同的 DHCP 配置语义；不把另一套地址规划的结果拼入本例。

```text
<R2> display dhcp client interface Ethernet0
Interface   Address-Family  Role    Pool/Servers  VPN-Instance  State    Address          Delegated-Prefix
Ethernet0  IPv4            client  -             default       running  10.252.10.21/24  -
```

`running` 及实际地址说明客户端已取得租约；还需检查服务器和链路。该组实测包含客户端到网关的 ICMP 探测、续租和撤销后的地址清理。按下面的命令在自己的部署复查：

```vortexros-cli
display dhcp client interface Ethernet0
ping -n -c 3 -t 1000 10.252.10.1
```

## 撤销与注意事项

先在客户端撤销 `ip address dhcp-alloc`，提交并确认地址消失，再撤销中继和服务端监听，最后删除不再引用的地址池。客户端的自动地址不会自动提供所有远端网段的路由；本例显式配置的链路路由或停用的 DHCP 路由选项应结合真实网络调整。保存前核对租约、网关和实际连通性。
