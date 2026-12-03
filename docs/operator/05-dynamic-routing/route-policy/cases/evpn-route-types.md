---
nav_title: 按类型筛选 EVPN 路由
---

# 按类型筛选 EVPN 路由

在 EVPN 邻居或邻居组上应用路由策略，可以按 EVPN 路由类型控制接收或发送。每个策略节点匹配一种类型。为多种类型设置不同动作时使用多个节点。未命中允许节点的路由不会通过该策略。

| 参数 | 路由类型 |
| --- | --- |
| `evpn-ad` | Type-1 Ethernet Auto-Discovery |
| `evpn-mac` | Type-2 MAC/IP Advertisement |
| `evpn-inclusive` | Type-3 Inclusive Multicast Ethernet Tag |
| `evpn-es` | Type-4 Ethernet Segment |
| `evpn-prefix` | Type-5 IP Prefix |

## 拓扑和配置

```text
R1 发布网关 MAC/IP 和 IMET          R2 查询接收的 EVPN 路由
Ethernet0 198.18.222.1/30 --------- Ethernet0 198.18.222.2/30
             iBGP EVPN  AS 65222

R1 Bridge Domain 2222，VNI 12222
R1 Vbdif2222 网关 198.19.222.1/24
```

R1 配置底层接口、BGP EVPN 和用于产生两类路由的 VNI 网关。

```cfg
#
enable switch
evpn-overlay enable
vlan batch 2222
#
bridge-domain 2222
 l2 binding vlan 2222
 vxlan vni 12222
#
interface Ethernet0
 ip address 198.18.222.1 255.255.255.252
#
interface Vbdif2222
 mac-address 02:22:22:00:00:01
 ip address 198.19.222.1 255.255.255.0
 vxlan anycast-gateway enable
#
interface Nve1
 source 198.18.222.1
 vni 12222 head-end peer-list protocol bgp
#
bgp 65222
 router-id 198.18.222.1
 peer 198.18.222.2 as-number 65222
 #
 l2vpn-family evpn
  peer 198.18.222.2 enable
 #
#
return
```

R2 配置 EVPN 邻居。用两条路由表查询分别确认已收到一条 MAC/IP 路由和一条 Inclusive 路由。

```cfg
#
interface Ethernet0
 ip address 198.18.222.2 255.255.255.252
#
bgp 65222
 router-id 198.18.222.2
 peer 198.18.222.1 as-number 65222
 #
 l2vpn-family evpn
  peer 198.18.222.1 enable
 #
#
return
```

R1 增加出方向策略，只发出 Type-3。

```cfg
#
route-policy QA-EVPN-TYPES permit node 10
 if-match route-type evpn-inclusive
#
bgp 65222
 #
 l2vpn-family evpn
  peer 198.18.222.2 route-policy QA-EVPN-TYPES export
 #
#
return
```

## 验证

R2 执行 `display bgp evpn all routing-table mac-route`。应用策略后的实测回显如下。

```text
Local AS number : 65222
 BGP Local router ID is 198.18.222.2
 Status codes: * - valid, > - best, i - internal
 EVPN address family:

 Total Number of MAC Routes: 0
```

再执行 `display bgp evpn all routing-table inclusive-route`。实测仍收到了 R1 的 Type-3。以下摘录对应的路由与计数。

```text
 Route Distinguisher: 198.18.222.1:2
 *>i   0:32:198.18.222.1                                              198.18.222.1
 Total Number of Inclusive Routes: 1
```

在 R1 把节点的类型改为 `if-match route-type evpn-mac` 并提交。实测 R2 的两类计数随之变为 1 和 0，恢复的 MAC/IP 路由如下。

```text
 Route Distinguisher: 198.18.222.1:2
 *>i   0:48:0222-2200-0001:32:198.19.222.1                            198.18.222.1
 Total Number of MAC Routes: 1
```

在 R1 的 EVPN 地址族执行 `undo peer 198.18.222.2 route-policy QA-EVPN-TYPES export` 并提交，R2 两类各收到一条。在 R2 使用相同的 Type-3 策略并通过 `peer 198.18.222.1 route-policy QA-EVPN-TYPES import` 绑定时，R2 自己筛选接收路由。配置和绑定可保存并回放。
