# VPN 路由的 RT 与大团体组合筛选

## 拓扑与配置条件

![R1 与 R2 通过 Ethernet0 建立 MP-BGP](vpn-route-filters.svg)

R1 的 AS 为 65022、Ethernet0 为 198.18.220.1/24；R2 的 AS 为 65023、Ethernet0 为 198.18.220.254/24。两端 BLUE 的 RT 都为 65000:1，RD 分别为 65000:22 和 65000:23。R2 发布两条 VPNv4 路由，分别携带不同的大团体。

本案例检查协议路由筛选、修改和撤销。跨骨干业务转发还需要相应的 MPLS 或隧道配置；不能用本例 RIB 结果证明业务转发已配置。

## 完整配置

接口的基础数据面已经就绪。先配置 R2，再配置 R1 并提交。

R2：

```vortexros-config
route-policy MARK10 permit node 10
 apply community 65023:10
 apply large-community 65023:10:1 65023:0:1
#
route-policy MARK20 permit node 10
 apply community 65023:20
 apply large-community 65023:20:1
#
ip vpn-instance BLUE
 ipv4-family
  route-distinguisher 65000:23
  vpn-target 65000:1 export-extcommunity
  vpn-target 65000:1 import-extcommunity
 #
#
interface Ethernet0
 ip address 198.18.220.254 24
#
interface LoopBack240
 ip binding vpn-instance BLUE
 ip address 198.51.101.11 32
#
interface LoopBack239
 ip binding vpn-instance BLUE
 ip address 198.51.101.12 32
#
bgp 65023
 router-id 192.0.2.23
 peer 198.18.220.1 as-number 65022
 #
 ipv4-family vpnv4
  peer 198.18.220.1 enable
  peer 198.18.220.1 advertise-community
  peer 198.18.220.1 advertise-large-community
 #
 ipv4-family vpn-instance BLUE
  network 198.51.101.11 32 route-policy MARK10
  network 198.51.101.12 32 route-policy MARK20
 #
#
return
```

R1 的初始配置先只使用大团体条件：

```vortexros-config
ip community-filter basic SAME index 10 permit 65023:10
ip extcommunity-filter basic SAME index 10 permit rt 65000:99 rt 65000:1
ip large-community-filter basic SAME index 10 permit 65023:10:1
#
route-policy LCIN permit node 10
 if-match large-community-filter SAME
#
ip vpn-instance BLUE
 ipv4-family
  route-distinguisher 65000:22
  vpn-target 65000:1 export-extcommunity
  vpn-target 65000:1 import-extcommunity
 #
#
interface Ethernet0
 ip address 198.18.220.1 24
#
bgp 65022
 router-id 192.0.2.22
 peer 198.18.220.254 as-number 65023
 #
 ipv4-family vpnv4
  peer 198.18.220.254 enable
  peer 198.18.220.254 route-policy LCIN import
 #
 ipv4-family vpn-instance BLUE
 #
#
return
```

三个类别的 SAME 是独立对象。查询实测为：

```text
<VortexROS> display ip community-filter SAME
ip community-filter basic SAME index 10 permit 65023:10

<VortexROS> display ip extcommunity-filter SAME
ip extcommunity-filter basic SAME index 10 permit rt 65000:1 rt 65000:99

<VortexROS> display ip large-community-filter SAME
ip large-community-filter basic SAME index 10 permit 65023:10:1
```

## 实际路由与热改

初始大团体列表匹配第一条路由，不匹配第二条：

```text
<VortexROS> display bgp vpnv4 all routing-table
BGP Local router ID is 192.0.2.22
 Status codes: * - valid, > - best, d - damped, x - best external, a - add path,
               h - history, i - internal, s - suppressed, S - stale
 Origin codes: i - IGP, e - EGP, ? - incomplete

     Route Distinguisher  Network            NextHop             MED     LocPrf Path/Ogn
 *>  65000:23             198.51.101.11/32   198.18.220.254        0            65023 i

 Total Number of Routes: 1
```

把大团体列表的 index 10 改为 `permit 65023:20:1` 并提交，实测只保留 198.51.101.12/32。改回 65023:10:1 后，在 LCIN 下加 `whole-match`：

```cfg
ip large-community-filter basic SAME index 10 permit 65023:10:1
#
route-policy LCIN permit node 10
 if-match large-community-filter SAME whole-match
#
return
```

第一条路由还携带 65023:0:1，完整集合不同，因此实测路由数为零。将列表改成 `permit 65023:10:1 65023:0:1` 后恢复第一条路由。

## RT 与大团体同时匹配

先解除大团体完整集合条件，改用正则列表，再加入 RT 条件：

```cfg
ip large-community-filter advanced LCREG index 10 permit 65023:10:1
#
route-policy LCIN permit node 10
 undo if-match large-community-filter SAME
 if-match large-community-filter LCREG
 if-match extcommunity-filter SAME
#
return
```

组合实测中，扩展基本列表的 65000:1 命中后，路由数保持 1；将其改为只允许 RT 65000:99 后，路由数变为零。随后切换到以下扩展正则列表，路由数再次为 1；保存、加载和单独重启控制服务后，结果保持一致。

```cfg
ip extcommunity-filter advanced RTREG index 10 permit RT:65000:1
#
route-policy LCIN permit node 10
 undo if-match extcommunity-filter SAME
 if-match extcommunity-filter RTREG
#
return
```

这里 RT 与大团体是不同条件，必须同时匹配；一条扩展基本列表规则中的多个 RT 为任选一个匹配。不要把两个层次的 AND、OR 混为一谈。

## 撤销与注意事项

先在 VPNv4 地址族解除邻居的入策略，再删除节点引用和列表：

```cfg
bgp 65022
 ipv4-family vpnv4
  undo peer 198.18.220.254 route-policy LCIN import
 #
#
undo route-policy LCIN
undo ip extcommunity-filter SAME
undo ip extcommunity-filter RTREG
undo ip large-community-filter SAME
undo ip large-community-filter LCREG
#
return
```

实测解除入策略后恢复两条 VPNv4 路由，删除扩展和大团体对象不影响同名标准团体对象。basic 和 advanced 在同一类别内不能同时使用相同名称；高级正则列表不支持 whole-match。当前扩展基本列表仅匹配 RT，不是 SOO 或 RD 过滤器。
