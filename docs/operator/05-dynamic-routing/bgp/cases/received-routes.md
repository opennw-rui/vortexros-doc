---
nav_title: 保留并查询双栈邻居接收路由
---

# 保留并查询双栈邻居接收路由

## 拓扑与配置条件

![双栈 BGP 设备互联](received-routes.svg)

R1 与 R2 已完成接口激活，Ethernet0 直接相连。两端分别使用 AS 65022、65023，R2 发布两个 LoopBack 的双栈主机路由。先核对现有 BGP AS，避免与已有进程冲突；管理账号沿用安装时设置的凭据。

`received-routes` 查看邻居原始接收记录，必须在对应地址族配置 `keep-all-routes`。保留记录会额外占用内存；普通 BGP 路由表与原始接收记录不是同一个查询范围。

## 完整配置

**R1**：

```cfg
interface Ethernet0
 ip address 198.18.220.1 255.255.255.0
 ipv6 enable
 ipv6 address 2001:db8:220::1 64
#
bgp 65022
 router-id 198.18.220.1
 peer 198.18.220.254 as-number 65023
 peer 2001:db8:220::fe as-number 65023
 ipv4-family unicast
  peer 198.18.220.254 enable
  peer 198.18.220.254 keep-all-routes
 #
 ipv6-family unicast
  peer 2001:db8:220::fe enable
  peer 2001:db8:220::fe keep-all-routes
 #
#
return
```

**R2**：

```cfg
interface Ethernet0
 ip address 198.18.220.254 255.255.255.0
 ipv6 enable
 ipv6 address 2001:db8:220::fe 64
#
interface LoopBack22
 ip address 198.19.22.2 255.255.255.255
 ipv6 enable
 ipv6 address 2001:db8:22::2 128
#
interface LoopBack23
 ip address 198.19.23.2 255.255.255.255
 ipv6 enable
 ipv6 address 2001:db8:23::2 128
#
bgp 65023
 router-id 198.18.220.254
 peer 198.18.220.1 as-number 65022
 peer 2001:db8:220::1 as-number 65022
 ipv4-family unicast
  peer 198.18.220.1 enable
  network 198.19.22.2 32
  network 198.19.23.2 32
 #
 ipv6-family unicast
  peer 2001:db8:220::1 enable
  network 2001:db8:22::2 128
  network 2001:db8:23::2 128
 #
#
return
```

分别提交。`#` 表示 CFG 分节；交互输入时按相应视图配置。

```vortexros-cli
commit
return
```

## 实测结果

### 未开启保留时的提示

实测先建立会话，再查询尚未开启保留的地址族。下面是实际错误正文；只显示一次错误，下一条提示符前留空行。

```text
<VortexROS> display bgp routing-table peer 198.18.220.254 received-routes
Error: received routes are not retained (inbound soft reconfiguration is disabled); configure peer <PEER> keep-all-routes in the corresponding BGP address-family view and commit before querying received-routes

```

### 开启后查询接收记录

启用保留并提交后，让 R2 发布 LoopBack23 的新路由，再查询。以下 IPv4、IPv6 输出均为实际结果；不把开启前的历史路由记录当作必然可立即恢复。

```text
<VortexROS> display bgp routing-table peer 198.18.220.254 received-routes
BGP Local router ID is 198.18.220.1
 Status codes: * - valid, > - best, d - damped, x - best external, a - add path,
               h - history, i - internal, s - suppressed, S - stale
 Origin codes: i - IGP, e - EGP, ? - incomplete

     Network            NextHop             MED     LocPrf Path/Ogn
 *>  198.19.22.2/32     198.18.220.254        0            65023 i
 *>  198.19.23.2/32     198.18.220.254        0            65023 i

 Total Number of Routes: 2
```

```text
<VortexROS> display bgp ipv6 routing-table peer 2001:db8:220::fe received-routes
BGP Local router ID is 198.18.220.1
 Status codes: * - valid, > - best, d - damped, x - best external, a - add path,
               h - history, i - internal, s - suppressed, S - stale
 Origin codes: i - IGP, e - EGP, ? - incomplete

     Network                                      NextHop                                  MED     LocPrf Path/Ogn
 *>  2001:db8:22::2/128                          2001:db8:220::fe                              0            65023 i
 *>  2001:db8:23::2/128                          2001:db8:220::fe                              0            65023 i

 Total Number of Routes: 2
```

两张表分别包含 LoopBack22、LoopBack23 的主机前缀，下一跳指向 R2，路由总数为 2。

## 撤销与复查

在 R1 删除对应地址族的保留设置并提交：

```cfg
bgp 65022
 ipv4-family unicast
  undo peer 198.18.220.254 keep-all-routes
 #
 ipv6-family unicast
  undo peer 2001:db8:220::fe keep-all-routes
 #
#
return
```

```vortexros-cli
commit
display bgp peer
display bgp ipv6 peer
```

本例撤销后两种接收记录查询均重新提示未保留，邻居仍处于 Established。撤销路由保留不等于删除邻居或重置会话。
