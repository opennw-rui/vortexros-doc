---
nav_title: OSPF 具名密钥链与轮换
---

# OSPF 具名密钥链与轮换

## 拓扑与配置条件

![R1 和 R2 的 GE0/0/1 直连，运行 Area 0 的 IPv4 和 IPv6 OSPF](dual-stack-authentication.svg)

| 设备 | GE0/0/1 | LoopBack9 |
| --- | --- | --- |
| R1 | `198.18.9.1/30`、`2001:db8:9::1/64` | `198.19.9.1/32`、`2001:db8:19::1/128` |
| R2 | `198.18.9.2/30`、`2001:db8:9::2/64` | `198.19.9.2/32`、`2001:db8:19::2/128` |

两端时钟要正确。绝对时间窗以 UTC 输入。算法、Key ID、密钥和收发窗口必须兼容。本例的同一条链用于 OSPFv2 的 GE0/0/1 接口和 OSPFv3 的 Area 0，在两台设备上使用相同密钥。

## 配置两端

替换 `<OSPF-KEY>` 为同一 HMAC-SHA-256 密钥。示例时间窗需要按部署时间调整，当前时间须落在接收窗口内。

**R1**

```vortexros-config
keychain of09-lab mode absolute
 key-id 19
  algorithm hmac-sha-256
  key-string plain <OSPF-KEY>
  send-time 2025-01-01T00:00:00 infinite
  receive-time 2025-01-01T00:00:00 to 2034-12-31T23:59:59
 #
#
ospf 1 router-id 198.18.9.1
#
ospfv3 1 router-id 198.18.9.1
 area 0.0.0.0
  authentication-mode keychain of09-lab
#
interface GE0/0/1
 ip address 198.18.9.1 255.255.255.252
 ipv6 enable
 ipv6 address 2001:db8:9::1 64
 ospf enable 1 area 0.0.0.0
 ospf network-type p2p
 ospf timer hello 1
 ospf timer dead 4
 ospf authentication-mode keychain of09-lab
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
keychain of09-lab mode absolute
 key-id 19
  algorithm hmac-sha-256
  key-string plain <OSPF-KEY>
  send-time 2025-01-01T00:00:00 infinite
  receive-time 2025-01-01T00:00:00 to 2034-12-31T23:59:59
 #
#
ospf 1 router-id 198.18.9.2
#
ospfv3 1 router-id 198.18.9.2
 area 0.0.0.0
  authentication-mode keychain of09-lab
#
interface GE0/0/1
 ip address 198.18.9.2 255.255.255.252
 ipv6 enable
 ipv6 address 2001:db8:9::2 64
 ospf enable 1 area 0.0.0.0
 ospf network-type p2p
 ospf timer hello 1
 ospf timer dead 4
 ospf authentication-mode keychain of09-lab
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

两端分别执行 `commit`。

## 验证配置

在 R1 执行 `display keychain of09-lab` 查看当前配置的算法和 Key ID。以下为实测节选。

```text
<VortexROS> display keychain of09-lab
Keychain of09-lab
  Mode: Absolute
  Time zone: UTC
  Key ID: 19    Algorithm: hmac-sha-256
    Send time: 2025-01-01T00:00:00 to infinite
    Receive time: 2025-01-01T00:00:00 to 2034-12-31T23:59:59
```

用 `display ospf peer` 和 `display ospfv3 peer` 验证两族邻居均为 Full。下面是 OSPFv3 的实际回显。

```text
<VortexROS> display ospfv3 peer
OSPFv3 Process 1 with Router ID 198.18.9.1
 VPN-Instance : default
----------------------------------------------------------------------------------------------------
 Area Id         Pri   State Duration  Dead Time       Interface         Neighbor ID      State

 0.0.0.0         1     00:00:54        00:00:03        GE0/0/1           198.18.9.2       Full/PointToPoint
----------------------------------------------------------------------------------------------------
 Total Peer(s):     1
```

在 R1 分别探测 `198.19.9.2` 与 `2001:db8:19::2`，实测每组 3 发 3 收。两端验证成功后执行 `save`。

## 轮换与撤销

在双方密钥链中先加入新的 Key ID 及密钥，安排新密钥的接收窗口覆盖切换前后一段时间。给新密钥设置将来的发送时间，再将旧密钥的发送窗口截止在切换时点。保留旧密钥的接收窗口，直至确认两端都已切换。实测两族发送报文使用的标识由 19 切换为 20，邻接保持 Full，双栈探测均为 3 发 3 收。

撤销前，在 OSPFv2 的接口视图执行 `undo ospf authentication-mode`，在 OSPFv3 的区域视图执行 `undo authentication-mode`。解除所有引用后可以执行 `undo keychain of09-lab` 并提交。双方应协同调整认证以避免中断邻接。
