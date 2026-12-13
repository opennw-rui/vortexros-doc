---
nav_title: 流量工程与 SR-MPLS
---

# IS-IS 流量工程和 SR-MPLS

IS-IS 流量工程扩展在链路状态报文中携带链路参数。设备把收到的参数放入流量工程数据库，供运维查询。SR-MPLS 通过 IS-IS 通告段路由标签，沿 IP 路径安装相应的 MPLS 转发表项。两项能力可以在同一 IS-IS 进程运行，分别配置和撤销。

在公网、启用 MPLS 的环境中使用宽开销。`traffic-eng` 的级别与 IS-IS 进程级别一致。SRGB 默认为 `16000–23999`，Prefix SID 的索引须落在该标签块内，并在同一 IGP 域保持唯一。为 LoopBack 接口配置主 IPv4 `/32` 地址并启用 IS-IS，再配置 Prefix SID。默认由倒数第二跳弹出标签。应用需要把标签保留到末跳时，使用 `no-php`。

## 拓扑与配置条件

![R1 和 R2 的 Level-2 IS-IS 互联](traffic-engineering-segment-routing.svg)

两台设备使用 Linux MPLS 数据面。两端链路直连，运行同一 Level-2 IS-IS 域，并在各自的 LoopBack188 接口通告节点 SID。

| 设备 | 互联接口 | 互联地址 | LoopBack188 | Prefix SID |
| --- | --- | --- | --- | --- |
| R1 | Ethernet2 | `198.19.188.1/30` | `198.19.188.11/32` | `16101` |
| R2 | Ethernet0 | `198.19.188.2/30` | `198.19.188.44/32` | `16104` |

## 配置两端

R1 配置。

```vortexros-config
mpls lsr-id 198.19.188.11
mpls
#
isis 88
 network-entity 49.0001.0000.0000.0181.00
 is-level level-2
 cost-style wide
 traffic-eng level-2
 segment-routing mpls
 segment-routing global-block 16000 24100
#
interface LoopBack188
 ip address 198.19.188.11 255.255.255.255
 isis enable 88
 isis prefix-sid index 101 no-php
#
interface Ethernet2
 ip address 198.19.188.1 255.255.255.252
 isis enable 88
 isis circuit-type p2p
 mpls
 mpls te
#
return
```

R2 配置。

```vortexros-config
mpls lsr-id 198.19.188.44
mpls
#
isis 88
 network-entity 49.0001.0000.0000.0184.00
 is-level level-2
 cost-style wide
 traffic-eng level-2
 segment-routing mpls
 segment-routing global-block 16000 24100
#
interface LoopBack188
 ip address 198.19.188.44 255.255.255.255
 isis enable 88
 isis prefix-sid index 104 no-php
#
interface Ethernet0
 ip address 198.19.188.2 255.255.255.252
 isis enable 88
 isis circuit-type p2p
 mpls
 mpls te
#
return
```

在两端分别执行 `commit` 和 `save`。

## 验证配置

在 R2 执行 `display isis 88 traffic-eng database`，检查数据库包含对端 Router ID `198.19.188.11`、本端 `198.19.188.44` 和 Level-2 链路。以下为 R2 的 `display mpls forwarding-table` 实测结果。

```text
Table  Incoming label  Bottom of stack  Forwarding action
-------------------------------------------------------------------------------
0      15000           -                Pop
0      16101           -                Swap to 16101
0      16104           -                Pop
-------------------------------------------------------------------------------
Total: 3
```

`16104` 是 R2 本地 Prefix SID。在报文验证中，R1 通过单独的 Linux 探测路由向 R2 送入带标签 `16104` 的报文，R2 收到报文并弹出标签，IPv4 探测收到 3 个回复。R2 的 LoopBack188 执行 `undo isis prefix-sid` 并提交后，该标签从转发表消失，普通 IS-IS 路由仍可用。撤销进程的 `traffic-eng` 会撤回 TE 通告，SR-MPLS 保持运行。常规 IPv4 业务仍按 IGP 的 SPF 结果选路。
