---
nav_title: OSPF 虚连接 MD5 认证
---

# OSPF 虚连接 MD5 认证

## 拓扑与配置条件

![R1 到 R2 使用 Area 0，R2 到 R3 使用过渡区域 Area 7](virtual-link-authentication.svg)

| 设备 | 连接 | 环回 |
| --- | --- | --- |
| R1 | GE0/0/1 `198.18.215.1/24`，Area 0 | `203.0.113.11/32`，Area 0 |
| R2 | GE0/0/1 `198.18.215.2/24`，Area 0。GE0/0/2 `198.18.216.2/24`，Area 7 | 无 |
| R3 | GE0/0/1 `198.18.216.3/24`，Area 7 | `203.0.113.33/32`，Area 8 |

Area 7 为普通过渡区域。R2 与 R3 在此区域分别指定对端 Router ID，建立属于 Area 0 的虚连接。两端都设置相同的 Key ID 和 MD5 密钥，密钥最多 16 字节。

## 配置三台设备

配置互联接口并确认 R2 与 R3 已经在 Area 7 建邻。再应用两端虚连接认证，替换相同的密钥占位值。

**R1**

```vortexros-config
ospf 1 router-id 198.19.215.11
#
interface GE0/0/1
 ip address 198.18.215.1 255.255.255.0
 ospf enable 1 area 0.0.0.0
 ospf network-type p2p
 ospf timer hello 1
 ospf timer dead 4
#
interface LoopBack215
 ip address 203.0.113.11 255.255.255.255
 ospf enable 1 area 0.0.0.0
#
return
```

**R2**

```vortexros-config
ospf 1 router-id 198.19.215.22
 area 0.0.0.7
  vlink-peer 198.19.215.33 authentication-mode md5 15 plain <VLINK-KEY>
#
interface GE0/0/1
 ip address 198.18.215.2 255.255.255.0
 ospf enable 1 area 0.0.0.0
 ospf network-type p2p
 ospf timer hello 1
 ospf timer dead 4
#
interface GE0/0/2
 ip address 198.18.216.2 255.255.255.0
 ospf enable 1 area 0.0.0.7
 ospf network-type p2p
 ospf timer hello 1
 ospf timer dead 4
#
return
```

**R3**

```vortexros-config
ospf 1 router-id 198.19.215.33
 area 0.0.0.7
  vlink-peer 198.19.215.22 authentication-mode md5 15 plain <VLINK-KEY>
#
interface GE0/0/1
 ip address 198.18.216.3 255.255.255.0
 ospf enable 1 area 0.0.0.7
 ospf network-type p2p
 ospf timer hello 1
 ospf timer dead 4
#
interface LoopBack215
 ip address 203.0.113.33 255.255.255.255
 ospf enable 1 area 0.0.0.8
#
return
```

在各设备执行 `commit`。验证成功后分别执行 `save`。

## 验证配置

在 R2 查询 `display ospf 1 peer brief`。实测同时显示两条物理邻接及 Area 0 的 VLINK0 邻接。

```text
<VortexROS> display ospf 1 peer brief
OSPF Process 1 with Router ID 198.19.215.22
 VPN-Instance : default
----------------------------------------------------------------------------------------------------
 Area Id         Pri   Last Progress   Dead Time       Interface         Neighbor ID      State

 0.0.0.0         1     54.856s         3.725s          GE0/0/1           198.19.215.11    Full
 0.0.0.0         1     49.797s         30.200s         VLINK0            198.19.215.33    Full
 0.0.0.7         1     54.854s         3.730s          GE0/0/2           198.19.215.33    Full
----------------------------------------------------------------------------------------------------
 Total Peer(s):     3
```

在 R1 用 `display ip routing-table 203.0.113.33 32` 查询 R3 环回。实测 RIB 摘录如下。

```text
<VortexROS> display ip routing-table 203.0.113.33 32
Route Flags: R - relay, D - download to fib, T - nexthop VPN instance, B - black hole route
-----------------------------------------------------------------------------------------------
Routing Table : default
         Destinations : 1         Routes : 1

Destination/Mask   Proto   Pre  Cost    Flags  NextHop          Interface       VPN-Instance

 203.0.113.33/32   OSPF    10   2         D    198.18.215.2     GE0/0/1         default
```

在 R1 探测 `203.0.113.33`，在 R3 探测 `203.0.113.11`。实测双向各 3 发 3 收。使用不同密钥时，Area 7 的物理邻接仍为 Full，VLINK0 和 R1 的远端环回路由随虚连接撤销。改回相同密钥后恢复。

## 撤销认证

分别在 R2 与 R3 的 Area 7 执行 `undo vlink-peer <对端Router-ID> authentication-mode`。虚连接继续使用骨干区域的认证配置，提交后检查 VLINK0 和双向业务。仅在不再需要虚连接时删除整个 `vlink-peer`。
