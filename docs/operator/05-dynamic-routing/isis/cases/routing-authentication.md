---
nav_title: 链路与区域认证
---

# IS-IS 链路与区域认证

IS-IS 的接口认证校验 Hello 报文，决定对端能否建立邻接。区域认证校验 Level-1 的链路状态报文，域认证校验 Level-2 的链路状态报文。区域或域认证错配时，邻居仍可能显示 `Up`，需同时检查相应层级的路由是否已学习。

在 IS-IS 进程和三层接口中分别配置 `simple` 或 `md5`。`plain` 用于输入密钥，配置保存为设备密文。简单认证会在协议报文中发送明文。下面在同一条链路启用 Hello 和 Level-2 认证，两端分别替换 `HELLO-KEY`、`DOMAIN-KEY`，每一用途的两端密钥必须一致。

## 拓扑与配置条件

![R1 GE0/0/3 连接 R2 GE0/0/1](routing-authentication.svg)

| 设备 | 互联端口 | 互联地址 | LoopBack190 |
| --- | --- | --- | --- |
| R1 | GE0/0/3 | `198.19.199.1/30` | `198.19.199.11/32` |
| R2 | GE0/0/1 | `198.19.199.2/30` | `198.19.199.44/32` |

## 配置两端

R1 配置。

```vortexros-config
isis 89
 network-entity 49.0001.0000.0000.0191.00
 is-level level-2
 cost-style wide
 domain-authentication-mode md5 plain <DOMAIN-KEY>
#
interface LoopBack190
 ip address 198.19.199.11 255.255.255.255
 isis enable 89
#
interface GE0/0/3
 ip address 198.19.199.1 255.255.255.252
 isis enable 89
 isis circuit-type p2p
 isis authentication-mode md5 plain <HELLO-KEY>
#
return
```

R2 配置。

```vortexros-config
isis 89
 network-entity 49.0001.0000.0000.0194.00
 is-level level-2
 cost-style wide
 domain-authentication-mode md5 plain <DOMAIN-KEY>
#
interface LoopBack190
 ip address 198.19.199.44 255.255.255.255
 isis enable 89
#
interface GE0/0/1
 ip address 198.19.199.2 255.255.255.252
 isis enable 89
 isis circuit-type p2p
 isis authentication-mode md5 plain <HELLO-KEY>
#
return
```

在两端执行 `commit`。

## 验证配置

R1 使用 `display isis 89 peer` 确认邻接，再执行 `display ip routing-table 198.19.199.44`。实测表项如下。

本例的历史回显中，`Ethernet2` 对应 `GE0/0/3`。

```text
Destination/Mask   Proto   Pre  Cost    Flags  NextHop          Interface       VPN-Instance

 198.19.199.44/32   ISIS    15   20        D    198.19.199.2     Ethernet2       default
```

R1 探测远端环回，实测 3 发 3 收。确认后在两端执行 `save`。

## 修改与撤销

两端需要保护 Level-1 链路状态时，在 IS-IS 进程使用 `area-authentication-mode md5 plain AREA-KEY`。撤销某个作用域时，两端执行对应的 `undo isis authentication-mode`、`undo area-authentication-mode` 或 `undo domain-authentication-mode`，再确认邻居、路由和探测结果。
