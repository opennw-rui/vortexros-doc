---
nav_title: 双栈路由详情与统计
---

# 双栈路由详情与统计

## 拓扑与配置条件

![R1 与 R2 通过 GE0/0/1 建立双栈、双级别邻接](route-detail-statistics.svg)

两台设备的 GE0/0/1 直连，使用同一区域、不同 System ID。两端发布 IPv4 环回到 Level-2，发布 IPv6 环回到 Level-1。链路成本为 10，环回引入成本分别为 37 和 49。

| 设备 | GE0/0/1 | 环回接口 | IPv4 环回 | IPv6 环回 |
| --- | --- | --- | --- | --- |
| R1 | `198.18.246.1/24`、`2001:db8:246::1/64` | LoopBack246 | `192.0.2.246/32` | `2001:db8:246:1::1/128` |
| R2 | `198.18.246.2/24`、`2001:db8:246::2/64` | LoopBack247 | `192.0.2.247/32` | `2001:db8:246:1::2/128` |

## 配置两端

在两台设备的系统视图分别配置并提交。

**R1**

```vortexros-config
isis 1
 network-entity 49.0246.0000.0000.0241.00
 is-level level-1-2
 import-route direct cost 37 level-2
 ipv6 import-route direct cost 49 level-1
#
interface GE0/0/1
 ip address 198.18.246.1 255.255.255.0
 ipv6 enable
 ipv6 address 2001:db8:246::1 64
 isis enable 1
 isis ipv6-enable 1
#
interface LoopBack246
 ip address 192.0.2.246 255.255.255.255
 ipv6 enable
 ipv6 address 2001:db8:246:1::1 128
#
return
```

**R2**

```vortexros-config
isis 1
 network-entity 49.0246.0000.0000.0242.00
 is-level level-1-2
 import-route direct cost 37 level-2
 ipv6 import-route direct cost 49 level-1
#
interface GE0/0/1
 ip address 198.18.246.2 255.255.255.0
 ipv6 enable
 ipv6 address 2001:db8:246::2 64
 isis enable 1
 isis ipv6-enable 1
#
interface LoopBack247
 ip address 192.0.2.247 255.255.255.255
 ipv6 enable
 ipv6 address 2001:db8:246:1::2 128
#
return
```

## 查看明细与计数

在 R2 查询两个目标。IPv4 路由的表内成本为 47，IPv6 为 59。注意两条路由的级别和出接口。

```vortexros-cli
display isis 1 route ipv4 192.0.2.246 255.255.255.255 level-2 verbose
display isis 1 route ipv6 2001:db8:246:1::1 128 level-1 verbose
display isis 1 route ipv6 level-1 statistics
display isis 1 statistics
ping -c 3 192.0.2.246
ping ipv6 -c 3 2001:db8:246:1::1
```

### 实测回显

R2 的 IPv4 目标只出现在 Level-2，IPv6 目标在 Level-1 使用链路本地下一跳。两条路径均通过 GE0/0/1。

```text
<VortexROS> display isis 1 route ipv4 192.0.2.246 255.255.255.255 level-2 verbose
                         Route information for ISIS(1)
                         -------------------------------
                         ISIS(IPv4) Level-2 Forwarding Table

 Destination : 192.0.2.246/32
 Cost        : 47
 NextHop     : 198.18.246.1
 Interface   : GE0/0/1
 MPLS labels : -
 Total Prefixes: 1
 Next-hop Paths: 1

<VortexROS> display isis 1 route ipv6 2001:db8:246:1::1 128 level-1 verbose
                         Route information for ISIS(1)
                         -------------------------------
                         ISIS(IPv6) Level-1 Forwarding Table

 Destination : 2001:db8:246:1::1/128
 Cost        : 59
 NextHop     : fe80::5054:ff:fe42:1000
 Interface   : GE0/0/1
 MPLS labels : -
 Total Prefixes: 1
 Next-hop Paths: 1

<VortexROS> display isis 1 route ipv6 level-1 statistics
                         Route information for ISIS(1)
                         -------------------------------
                         ISIS(IPv6) Level-1 Forwarding Table
 Total Prefixes: 3
 Next-hop Paths: 1
```

原案例中，两个目的的探测各收到 3 个应答。以下是当前版本 R2 的报文统计。分别核对 Level-1 和 Level-2 的收发记录。

```text
<VortexROS> display isis 1 statistics
IS-IS(1) Protocol Statistics
 VPN-Instance: Public

 Area NET: 49.0246.0000.0000.0242.00
 Packet Type            Sent     Received
 Level-1 IIH              23           22
 Level-2 IIH              23           22
 P2P IIH                   0            2
 Level-1 LSP               3            2
 Level-2 LSP               4            2
 Level-1 CSNP              5            0
 Level-2 CSNP              5            0
 Level-1 PSNP              0            1
 Level-2 PSNP              0            1
 LSP retransmissions: 0

 Level      LSP regenerated   LSP purged      SPF status
 Level-1                  2            0      no pending
 Level-2                  2            0      no pending
```

## 撤销与恢复

在 R1 的 IS-IS 视图执行 `undo ipv6 import-route direct` 并提交。R2 重复 IPv6 查询，目标前缀的前缀数和下一跳数变为零。复查 IPv4 并探测，两级邻接仍存在。

在 R1 重新配置 `ipv6 import-route direct cost 52 level-1`。待 R2 收敛后，IPv6 路由详情显示成本为 62，探测应恢复。恢复示例初始成本时，将 52 改回 49。
