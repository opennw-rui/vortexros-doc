---
nav_title: 按出接口引入 OSPF 路由
---

# 按出接口引入 OSPF 路由

R2 的两个环回各有一条 IPv4 直连路由。R2 的 OSPF 重分发策略只发布指定环回的直连路由。R1 为接收端。两台设备的 Ethernet0 直接相连，建立骨干区邻接。

```text
R1 · 接收端                         R2 · 引入直连路由
Ethernet0 ───────────────────────── Ethernet0
198.18.229.1/30                    198.18.229.2/30
                                    LoopBack233  198.19.229.10/32
                                    LoopBack234  198.19.229.11/32
```

## 配置 R1

```cfg
ospf 1 router-id 198.18.229.1
#
interface Ethernet0
 ip address 198.18.229.1 255.255.255.252
 ospf enable 1 area 0.0.0.0
 ospf network-type p2p
#
return
```

## 配置 R2

```cfg
interface LoopBack233
 ip address 198.19.229.10 255.255.255.255
#
interface LoopBack234
 ip address 198.19.229.11 255.255.255.255
#
route-policy QA-A09-EGRESS permit node 10
 if-match interface LoopBack233
#
ospf 1 router-id 198.18.229.2
 import-route direct route-policy QA-A09-EGRESS
#
interface Ethernet0
 ip address 198.18.229.2 255.255.255.252
 ospf enable 1 area 0.0.0.0
 ospf network-type p2p
#
return
```

提交两台设备上的配置。R2 的环回接口作为直连路由来源，只有设备间 Ethernet0 启用 OSPF。

## 验证

R1 运行 `display ip routing-table`，实测只从 OSPF 收到 LoopBack233 的前缀。标志 D 表示已安装到转发表。三个 ICMP 探测均收到应答。

```vortexros-cli
<VortexROS> display ip routing-table
Routing Table : default
         Destinations : 3         Routes : 3

Destination/Mask   Proto   Pre  Cost    Flags  NextHop          Interface       VPN-Instance

 198.18.229.0/30   Direct  0    0         D    -                Ethernet0       default
 198.18.229.1/32   Direct  0    0         D    -                Ethernet0       default
198.19.229.10/32   OSPF    150  20        D    198.18.229.2     Ethernet0       default
```

在 R2 将策略改为 `if-match interface LoopBack234` 并提交。R1 的实测结果变为撤回 198.19.229.10/32，安装 198.19.229.11/32。对新目的探测 3/3。

## 撤销

在 R2 的策略节点执行 `undo if-match interface` 并提交。节点应用于所有可引入的直连路由，本例的两条环回前缀均恢复。若要停止重分发，在 OSPF 进程撤销 `import-route direct`。
