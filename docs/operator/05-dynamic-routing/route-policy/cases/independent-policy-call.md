---
nav_title: 使用独立策略筛选 BGP 入方向路由
---

# 使用独立策略筛选 BGP 入方向路由

R2 通告两个环回前缀。R3 的入策略统一设置 MED，再调用另一份策略决定接收哪个前缀并设置本地优先级。两台设备的 Ethernet1 直接相连。示例地址用于隔离的测试网络。

```text
R2 · AS 65271                                     R3 · AS 65272
Ethernet1 ────────────────────────────────────────── Ethernet1
198.18.227.1/30                                 198.18.227.2/30
```

| 设备 | BGP 角色 | 公告或策略 |
| --- | --- | --- |
| R2 | 发布端 | 通告 198.19.227.10/32 和 198.19.227.11/32 |
| R3 | 接收端 | 在来自 R2 的 IPv4 单播通告上调用子策略 |

## 配置 R2

```cfg
interface Ethernet1
 ip address 198.18.227.1 255.255.255.252
#
interface LoopBack227
 ip address 198.19.227.10 255.255.255.255
#
interface LoopBack228
 ip address 198.19.227.11 255.255.255.255
#
bgp 65271
 router-id 198.18.227.1
 peer 198.18.227.2 as-number 65272
 #
 ipv4-family unicast
  peer 198.18.227.2 enable
  network 198.19.227.10 255.255.255.255
  network 198.19.227.11 255.255.255.255
#
return
```

## 配置 R3

```cfg
interface Ethernet1
 ip address 198.18.227.2 255.255.255.252
#
ip ip-prefix QA-A14-BLOCK index 10 permit 198.19.227.11 32
#
route-policy QA-A14-Z-CHILD deny node 10
 if-match ip-prefix QA-A14-BLOCK
#
route-policy QA-A14-Z-CHILD permit node 20
 apply local-preference 191
#
route-policy QA-A14-A-PARENT permit node 10
 apply cost 77
 apply route-policy QA-A14-Z-CHILD
#
bgp 65272
 router-id 198.18.227.2
 peer 198.18.227.1 as-number 65271
 #
 ipv4-family unicast
  peer 198.18.227.1 enable
  peer 198.18.227.1 keep-all-routes
  peer 198.18.227.1 route-policy QA-A14-A-PARENT import
#
return
```

分别提交两台设备上的配置。R3 保留邻居收到的路由，便于变更入策略后重新匹配。

## 验证

R3 的实测节选显示父策略调用了子策略。BGP 表只保留 198.19.227.10/32，同时显示 MED 77 和本地优先级 191。对该目的发起的三个 ICMP 探测均收到应答。

```vortexros-cli
<VortexROS> display route-policy QA-A14-A-PARENT
Route-policy : QA-A14-A-PARENT
  permit : 10
    Apply clauses :
      apply cost 77
      apply route-policy QA-A14-Z-CHILD

<VortexROS> display bgp routing-table
     Network            NextHop             MED     LocPrf Path/Ogn
 *>  198.19.227.10/32   198.18.227.1         77        191 65271 i

 Total Number of Routes: 1
```

在 R3 将前缀列表的同一条目改为 `ip ip-prefix QA-A14-BLOCK index 10 permit 198.19.227.10 32` 并提交。实测 198.19.227.10/32 撤回，198.19.227.11/32 被接收，其 MED 与本地优先级保持相同，目的探测同样为 3/3。

## 撤销验证

在父策略节点执行 `undo apply route-policy` 并提交。实测两条前缀均恢复可见。父节点仍保留 MED 设置。需要移除子策略时，先撤销其他节点对它的引用。
