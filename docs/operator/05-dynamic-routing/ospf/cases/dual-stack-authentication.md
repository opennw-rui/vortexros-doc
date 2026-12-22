---
nav_title: OSPF 双栈邻接认证
---

# OSPF 双栈邻接认证

## 拓扑与配置条件

![R1 与 R2 的 GE0/0/1 直连，运行 Area 0 的 IPv4 和 IPv6 OSPF](dual-stack-authentication.svg)

| 设备 | GE0/0/1 | LoopBack9 |
| --- | --- | --- |
| R1 | `198.18.9.1/30`、`2001:db8:9::1/64` | `198.19.9.1/32`、`2001:db8:19::1/128` |
| R2 | `198.18.9.2/30`、`2001:db8:9::2/64` | `198.19.9.2/32`、`2001:db8:19::2/128` |

两端的 OSPFv2 使用相同的区域简单认证密钥，OSPFv3 使用相同的 HMAC-SHA-256 密钥和 Key ID。简单认证会在报文中暴露口令，本例用它演示区域认证与接口覆盖。在需要保护报文的链路上使用双方支持的摘要认证。

## 配置两端

分别使用以下配置。替换两个密钥占位值。OSPFv2 简单认证密钥最多 8 字节。

**R1**

```vortexros-config
ospf 1 router-id 198.18.9.1
 area 0.0.0.0
  authentication-mode simple plain <OSPFV2-KEY>
#
ospfv3 1 router-id 198.18.9.1
 area 0.0.0.0
  authentication-mode hmac-sha-256 9 plain <OSPFV3-KEY>
#
interface GE0/0/1
 ip address 198.18.9.1 255.255.255.252
 ipv6 enable
 ipv6 address 2001:db8:9::1 64
 ospf enable 1 area 0.0.0.0
 ospf network-type p2p
 ospf timer hello 1
 ospf timer dead 4
 ospfv3 1 area 0.0.0.0
 ospfv3 network-type p2p
 ospfv3 timer hello 1
 ospfv3 timer dead 4
#
interface LoopBack9
 ip address 198.19.9.1 255.255.255.255
 ipv6 enable
 ipv6 address 2001:db8:19::1 128
 ospf enable 1 area 0.0.0.0
 ospfv3 1 area 0.0.0.0
#
return
```

**R2**

```vortexros-config
ospf 1 router-id 198.18.9.2
 area 0.0.0.0
  authentication-mode simple plain <OSPFV2-KEY>
#
ospfv3 1 router-id 198.18.9.2
 area 0.0.0.0
  authentication-mode hmac-sha-256 9 plain <OSPFV3-KEY>
#
interface GE0/0/1
 ip address 198.18.9.2 255.255.255.252
 ipv6 enable
 ipv6 address 2001:db8:9::2 64
 ospf enable 1 area 0.0.0.0
 ospf network-type p2p
 ospf timer hello 1
 ospf timer dead 4
 ospfv3 1 area 0.0.0.0
 ospfv3 network-type p2p
 ospfv3 timer hello 1
 ospfv3 timer dead 4
#
interface LoopBack9
 ip address 198.19.9.2 255.255.255.255
 ipv6 enable
 ipv6 address 2001:db8:19::2 128
 ospf enable 1 area 0.0.0.0
 ospfv3 1 area 0.0.0.0
#
return
```

在两台设备分别执行 `commit`。验证后执行 `save`，设备使用密文保存认证密钥。

## 验证配置

在 R1 执行 `display ospf peer` 和 `display ospfv3 peer`，两族邻居均达到 Full。

```text
<VortexROS> display ospf peer

         OSPF Process 1 with Router ID 198.18.9.1
                 Neighbors

 Area 0.0.0.0 interface 198.18.9.1(GE0/0/1)'s neighbors
 Router ID: 198.18.9.2         Address: 198.18.9.2
   State: Full  Priority: 1
   Dead timer due in 3.466s
   Neighbor is up for 11.535s

<VortexROS> display ospfv3 peer
OSPFv3 Process 1 with Router ID 198.18.9.1
 VPN-Instance : default
----------------------------------------------------------------------------------------------------
 Area Id         Pri   State Duration  Dead Time       Interface         Neighbor ID      State

 0.0.0.0         1     00:00:11        00:00:03        GE0/0/1           198.18.9.2       Full/PointToPoint
----------------------------------------------------------------------------------------------------
 Total Peer(s):     1
```

使用 `display ip routing-table 198.19.9.2 32` 和 `display ipv6 routing-table 2001:db8:19::2` 核对两条环回路由均从 GE0/0/1 安装。R1 探测 R2 的两个环回，R2 探测 R1 的两个环回，实测每组 3 发 3 收。

## 修改与撤销

可以在两端的 GE0/0/1 配置 `ospf authentication-mode md5 15 plain <OSPFV2-MD5-KEY>`，以接口 MD5 覆盖区域简单认证。两端同时使用相同的 ID 及密钥，MD5 密钥最多 16 字节。错配会断开 OSPFv2 邻接并撤销学习的路由。接口下执行 `undo ospf authentication-mode` 恢复区域认证。若要停用自动继承的认证，在对应的两个进程区域执行 `undo authentication-mode` 并重新核对邻居和转发。
