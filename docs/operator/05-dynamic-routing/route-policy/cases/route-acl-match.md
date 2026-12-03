---
nav_title: 使用 ACL 筛选双栈 BGP 路由
---

# 使用 ACL 筛选双栈 BGP 路由

R2 从两个环回发布双栈前缀。R3 用 IPv4 编号 ACL 和 IPv6 具名 ACL 筛选接收的前缀。两台设备的 Ethernet1 直接相连，使用隔离的测试网络。

```text
R2 · AS 65281                                     R3 · AS 65282
Ethernet1 ────────────────────────────────────────── Ethernet1
198.18.228.1/30                                 198.18.228.2/30
2001:db8:228::1/64                            2001:db8:228::2/64
```

## 配置 R2

```cfg
interface Ethernet1
 ip address 198.18.228.1 255.255.255.252
 ipv6 enable
 ipv6 address 2001:db8:228::1 64
#
interface LoopBack229
 ip address 198.19.228.10 255.255.255.255
 ipv6 enable
 ipv6 address 2001:db8:228:1::10 128
#
interface LoopBack230
 ip address 198.19.228.11 255.255.255.255
 ipv6 enable
 ipv6 address 2001:db8:228:1::11 128
#
bgp 65281
 router-id 198.18.228.1
 peer 198.18.228.2 as-number 65282
 peer 2001:db8:228::2 as-number 65282
 #
 ipv4-family unicast
  peer 198.18.228.2 enable
  network 198.19.228.10 32
  network 198.19.228.11 32
 #
 ipv6-family unicast
  peer 2001:db8:228::2 enable
  network 2001:db8:228:1::10 128
  network 2001:db8:228:1::11 128
#
return
```

## 配置 R3

```cfg
interface Ethernet1
 ip address 198.18.228.2 255.255.255.252
 ipv6 enable
 ipv6 address 2001:db8:228::2 64
#
acl name 2998 advance
 rule 10 permit ip source 198.19.228.10 0
#
acl ipv6 name QA-A09-V6 advance
 rule 10 permit ipv6 source 2001:db8:228:1::10/128
#
route-policy QA-A09-V4-POLICY permit node 10
 if-match acl 2998
#
route-policy QA-A09-V6-POLICY permit node 10
 if-match ipv6 acl name QA-A09-V6
#
bgp 65282
 router-id 198.18.228.2
 peer 198.18.228.1 as-number 65281
 peer 2001:db8:228::1 as-number 65281
 #
 ipv4-family unicast
  peer 198.18.228.1 enable
  peer 198.18.228.1 keep-all-routes
  peer 198.18.228.1 route-policy QA-A09-V4-POLICY import
 #
 ipv6-family unicast
  peer 2001:db8:228::1 enable
  peer 2001:db8:228::1 keep-all-routes
  peer 2001:db8:228::1 route-policy QA-A09-V6-POLICY import
#
return
```

分别提交两台设备上的配置。初始验证中，R3 仅接收 198.19.228.10/32 和 2001:db8:228:1::10/128，两个目的各收到 3 个探测响应。

## 修改规则并验证

在 R3 的 ACL 2998 视图改写规则 10 为 `rule 10 permit ip source 198.19.228.11 0` 并提交。实测 IPv4 改为接收 198.19.228.11/32，IPv6 保持原前缀。两个获准目的仍可达。

```vortexros-cli
<VortexROS> display bgp routing-table
     Network            NextHop             MED     LocPrf Path/Ogn
 *>  198.19.228.11/32   198.18.228.1          0            65281 i

 Total Number of Routes: 1

<VortexROS> display bgp ipv6 routing-table
     Network                                      NextHop                                  MED     LocPrf Path/Ogn
 *>  2001:db8:228:1::10/128                      2001:db8:228::1                               0            65281 i

 Total Number of Routes: 1
```

## 撤销

在 IPv4 策略节点执行 `undo if-match acl` 并提交。本例的许可节点此时没有其他匹配条件，实测两条 IPv4 路由均恢复，IPv6 仍只接收原前缀。若要保留原有过滤，先设置新的匹配条件再提交。删除 ACL 前先移除策略中的引用。
