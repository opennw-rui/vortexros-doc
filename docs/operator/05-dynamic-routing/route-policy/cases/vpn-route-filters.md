# VPNv4 与 VPNv6 路由属性筛选

## 拓扑与配置条件

![双路由器的 VPNv4 与 VPNv6 查询拓扑](vpn-route-filters.svg)

R1 与 R2 通过 Ethernet0 建立 MP-BGP，分别使用 AS 65022、65023。两端 BLUE 使用不同 RD，共用导入/导出 RT 65000:1。R2 的两个 LoopBack 同时配置 IPv4、IPv6，第一个发布前缀携带 65023:10，另一个携带 65023:20。

本案例验证 VPN 路由交换和查询：`all` 查看全局 VPN RIB，`vpn-instance BLUE` 查看该实例单播 RIB，不能互换。业务跨骨干转发还需要相应隧道与标签配置，见 [MPLS L3VPN](/operator/10-mpls-l3vpn/l3vpn.md)；本案例不以查询表中有路由代替转发验证。

## 完整查询场景配置

两端接口的数据面已就绪，先分别配置并提交以下内容。`#` 为 CFG 分节符。路由过滤器只用于查询，不修改协议收到的路由。

**R1**

```vortexros-config
ip as-path-filter EDGE index 10 deny ^65099$
ip as-path-filter EDGE index 20 permit ^65023$
ip as-path-filter MISS index 10 permit ^65099$
ip community-filter basic CUST index 10 permit 65023:10
ip community-filter advanced REG index 10 permit 65023:1[0-9]
ip ip-prefix VPN4 index 10 permit 198.51.101.11 32
ip ipv6-prefix VPN6 index 10 permit 2001:db8:251::11 128
#
ip vpn-instance BLUE
 ipv4-family
  route-distinguisher 65000:22
  vpn-target 65000:1 export-extcommunity
  vpn-target 65000:1 import-extcommunity
 #
 ipv6-family
  route-distinguisher 65000:22
  vpn-target 65000:1 export-extcommunity
  vpn-target 65000:1 import-extcommunity
 #
#
interface Ethernet0
 ip address 198.18.220.1 255.255.255.0
#
bgp 65022
 router-id 192.0.2.22
 peer 198.18.220.254 as-number 65023
 #
 ipv4-family vpnv4
  peer 198.18.220.254 enable
 #
 ipv6-family vpnv6
  peer 198.18.220.254 enable
 #
 ipv4-family vpn-instance BLUE
 #
 ipv6-family vpn-instance BLUE
 #
```

**R2**

```vortexros-config
route-policy MARK10 permit node 10
 apply community 65023:10
#
route-policy MARK20 permit node 10
 apply community 65023:20
#
ip vpn-instance BLUE
 ipv4-family
  route-distinguisher 65000:23
  vpn-target 65000:1 export-extcommunity
  vpn-target 65000:1 import-extcommunity
 #
 ipv6-family
  route-distinguisher 65000:23
  vpn-target 65000:1 export-extcommunity
  vpn-target 65000:1 import-extcommunity
 #
#
interface Ethernet0
 ip address 198.18.220.254 255.255.255.0
#
interface LoopBack240
 ip binding vpn-instance BLUE
 ip address 198.51.101.11 255.255.255.255
 ipv6 enable
 ipv6 address 2001:db8:251::11 128
#
interface LoopBack239
 ip binding vpn-instance BLUE
 ip address 198.51.101.12 255.255.255.255
 ipv6 enable
 ipv6 address 2001:db8:251::12 128
#
bgp 65023
 router-id 192.0.2.23
 peer 198.18.220.1 as-number 65022
 #
 ipv4-family vpnv4
  peer 198.18.220.1 enable
 #
 ipv6-family vpnv6
  peer 198.18.220.1 enable
 #
 ipv4-family vpn-instance BLUE
  network 198.51.101.11 32 route-policy MARK10
  network 198.51.101.12 32 route-policy MARK20
 #
 ipv6-family vpn-instance BLUE
  network 2001:db8:251::11 128 route-policy MARK10
  network 2001:db8:251::12 128 route-policy MARK20
 #
```

## 实测结果

以下为同一组网的实际回显，未将预期结果补写为实测。

### VPNv4 会话与收路数量

```text
<VortexROS> display bgp vpnv4 all peer
BGP local router ID : 192.0.2.22
 Local AS number : 65022
 Total number of peers : 1                 Peers in established state : 1

  Peer            V          AS  MsgRcvd  MsgSent  OutQ  Up/Down       State       PrefRcv
  198.18.220.254  4       65023       37       39     0  00:00:04      Established       2
```

### 全局 VPNv4 表同时显示两条路由及 RD

```text
<VortexROS> display bgp vpnv4 all routing-table
BGP Local router ID is 192.0.2.22
 Status codes: * - valid, > - best, d - damped, x - best external, a - add path,
               h - history, i - internal, s - suppressed, S - stale
 Origin codes: i - IGP, e - EGP, ? - incomplete

     Route Distinguisher  Network            NextHop             MED     LocPrf Path/Ogn
 *>  65000:23             198.51.101.11/32   198.18.220.254        0            65023 i
 *>  65000:23             198.51.101.12/32   198.18.220.254        0            65023 i

 Total Number of Routes: 2
```

### 标准团体筛选只留下第一条

```text
<VortexROS> display bgp vpnv4 all routing-table community-filter CUST
BGP Local router ID is 192.0.2.22
 Status codes: * - valid, > - best, d - damped, x - best external, a - add path,
               h - history, i - internal, s - suppressed, S - stale
 Origin codes: i - IGP, e - EGP, ? - incomplete

     Route Distinguisher  Network            NextHop             MED     LocPrf Path/Ogn
 *>  65000:23             198.51.101.11/32   198.18.220.254        0            65023 i

 Total Number of Routes: 1
```

### VPNv6 使用相同团体条件，保留 IPv6 下一跳

```text
<VortexROS> display bgp vpnv6 all routing-table community-filter CUST
BGP Local router ID is 192.0.2.22
 Status codes: * - valid, > - best, d - damped, x - best external, a - add path,
               h - history, i - internal, s - suppressed, S - stale
 Origin codes: i - IGP, e - EGP, ? - incomplete

     Route Distinguisher  Network                                      NextHop                                  MED     LocPrf Path/Ogn
 *>  65000:23             2001:db8:251::11/128                        ::ffff:198.18.220.254                         0            65023 i

 Total Number of Routes: 1
```

### 每 VPN 实例 IPv4 表的筛选结果

```text
<VortexROS> display bgp vpnv4 vpn-instance BLUE routing-table community-filter CUST
BGP Local router ID is 192.0.2.22
 Status codes: * - valid, > - best, d - damped, x - best external, a - add path,
               h - history, i - internal, s - suppressed, S - stale
 Origin codes: i - IGP, e - EGP, ? - incomplete

     Network            NextHop             MED     LocPrf Path/Ogn
     198.51.101.11/32   198.18.220.254        0            65023 i

 Total Number of Routes: 1
```

### 每 VPN 实例 IPv6 表的筛选结果

```text
<VortexROS> display bgp vpnv6 vpn-instance BLUE routing-table community-filter CUST
BGP Local router ID is 192.0.2.22
 Status codes: * - valid, > - best, d - damped, x - best external, a - add path,
               h - history, i - internal, s - suppressed, S - stale
 Origin codes: i - IGP, e - EGP, ? - incomplete

     Network                                      NextHop                                  MED     LocPrf Path/Ogn
     2001:db8:251::11/128                        ::ffff:198.18.220.254                         0            65023 i

 Total Number of Routes: 1
```

### AS_Path 不命中时返回有表头的空表

```text
<VortexROS> display bgp vpnv4 all routing-table as-path-filter MISS
BGP Local router ID is 192.0.2.22
 Status codes: * - valid, > - best, d - damped, x - best external, a - add path,
               h - history, i - internal, s - suppressed, S - stale
 Origin codes: i - IGP, e - EGP, ? - incomplete

     Route Distinguisher  Network            NextHop             MED     LocPrf Path/Ogn

 Total Number of Routes: 0
```

## 其他筛选及注意事项

| 条件 | 本场景实际结果 |
| --- | --- |
| `as-path-filter EDGE` 或 `regular-expression ^65023$` | 两条前缀均来自 AS 65023，均保留。 |
| `community 65023:10 whole-match` | 只保留携带该标准团体的第一条。 |
| `community-filter REG` | 正则选择 65023:10，不选择 65023:20。 |
| `ip-prefix VPN4` / `ipv6-prefix VPN6` | 只保留本族的第一条前缀。 |

以上条件在全局 VPNv4/VPNv6 和每 BLUE 实例共四组范围均实际查询。标准团体的 whole-match 不比较扩展团体 RT；高级正则列表不使用 whole-match。IPv6 VPN 的 IPv4 映射下一跳保留实际表示，不能改写为一个不存在的原生 IPv6 对端。

撤销查询过滤器前先核对是否有 route-policy 引用。仅用于本案例查询的 CUST、REG、EDGE、MISS、VPN4、VPN6 可通过相应 `undo ip ...` 删除；删除前缀发布或 VPN 实例会改变收到的路由，不是清理查询条件的必要步骤。
