---
nav_title: 全局地址池、三节点中继与回程
---

# 全局地址池、三节点中继与回程

## 拓扑与配置条件

![R1 Ethernet0 — Ethernet0 R2 Ethernet1 — Ethernet0 R3](example-2.svg)

R1 Ethernet0 — Ethernet0 R2 Ethernet1 — Ethernet0 R3。所有接口均为三层口。R1 提供地址池，R3 作为客户端，R2 在客户端链路接收请求并向服务端中继。先完成[接口准备和激活](../../../../installation/05-vpp-startup.md)，再按服务端、中继、客户端顺序提交。只有 R1 需要启用全局 DHCP 服务器；不要在二层接入口配置 DHCP 客户端或中继。

## 完整配置

**R1**，在系统视图录入，最后执行 `commit`、`return`：

```vortexros-config
enable dhcp server
#
ip pool P123-RELAY4
 network 10.252.23.0 mask 24
 gateway-list 10.252.23.1
 excluded-ip-address 10.252.23.1 10.252.23.20
#
interface Ethernet0
 ip address 10.252.23.254 255.255.255.0
 ip address 10.252.12.1 255.255.255.0 sub
 dhcp select global
#
ip route-static 10.252.23.0 255.255.255.0 10.252.12.2
#
return
```

**R2**，在系统视图录入，最后执行 `commit`、`return`：

```vortexros-config
interface Ethernet0
 ip address 10.252.12.2 255.255.255.0
#
interface Ethernet1
 ip address 10.252.23.1 255.255.255.0
 dhcp select relay
 dhcp relay server-ip 10.252.12.1
#
return
```

**R3**，在系统视图录入，最后执行 `commit`、`return`：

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
<R3> display dhcp client interface Ethernet0
Interface   Address-Family  Role    Pool/Servers  VPN-Instance  State    Address          Delegated-Prefix
Ethernet0  IPv4            client  -             default       running  10.252.23.21/24  -
```

`running` 及实际地址说明客户端已取得租约；还需检查服务器和链路。该组实测包含客户端到网关的 ICMP 探测、续租和撤销后的地址清理。按下面的命令在自己的部署复查：

```vortexros-cli
display dhcp client interface Ethernet0
ping -n -c 3 -t 1000 10.252.23.1
```

## 撤销与注意事项

先在客户端撤销 `ip address dhcp-alloc`，提交并确认地址消失，再撤销中继和服务端监听，最后删除不再引用的地址池。客户端的自动地址不会自动提供所有远端网段的路由；本例显式配置的链路路由或停用的 DHCP 路由选项应结合真实网络调整。保存前核对租约、网关和实际连通性。

服务端接口的主地址用于关联客户端网段的全局地址池，次地址用于与中继互联。服务端到中继下联的回程使用上联下一跳，不能只配置地址池而遗漏返回路径。
