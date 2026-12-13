# 双栈 BGP 筛选与策略热改

## 拓扑与配置条件

![R1 与 R2 的双栈 BGP 互联](bgp-filter-lifecycle.svg)

两端 Ethernet0 已完成三层数据面配置。R1 使用 AS 65022，R2 使用 AS 65023；IPv4 和 IPv6 使用各自的传输邻居。R2 发布两个 /32 和两个 /128，第一组携带 `65023:10`，第二组携带 `65023:20`，因此可区分命中与被排除的路由。

## 完整业务配置

以下为初始业务配置，先分别录入并提交两端。CFG 中的 `#` 是分节符，不是交互返回命令。R1 的 IMPORT 此时只定义、不绑定；后续步骤再挂到入方向，观察实际路由变化。

**R1**

```vortexros-config
ip as-path-filter EDGE index 10 deny ^65099$
ip as-path-filter EDGE index 20 permit ^65023$
ip as-path-filter MISS index 10 permit ^65099$
ip community-filter basic CUST index 10 permit 65023:10
ip community-filter advanced REG index 10 permit 65023:1[0-9]
ip ip-prefix ADV4 index 10 permit 198.51.100.11 32
ip ipv6-prefix ADV6 index 10 permit 2001:db8:250::11 128
#
route-policy IMPORT permit node 10
 if-match as-path-filter EDGE
 if-match community-filter CUST
 apply local-preference 200
#
interface Ethernet0
 ip address 198.18.220.1 255.255.255.0
 ipv6 enable
 ipv6 address 2001:db8:220::1 64
#
bgp 65022
 router-id 192.0.2.22
 peer 198.18.220.254 as-number 65023
 peer 2001:db8:220::fe as-number 65023
 #
 ipv4-family unicast
  peer 198.18.220.254 enable
  peer 198.18.220.254 keep-all-routes
  peer 198.18.220.254 advertise-community
 #
 ipv6-family unicast
  peer 2001:db8:220::fe enable
  peer 2001:db8:220::fe keep-all-routes
  peer 2001:db8:220::fe advertise-community
```

**R2**

```vortexros-config
route-policy MARK10 permit node 10
 apply community 65023:10
#
route-policy MARK20 permit node 10
 apply community 65023:20
#
interface Ethernet0
 ip address 198.18.220.254 255.255.255.0
 ipv6 enable
 ipv6 address 2001:db8:220::fe 64
#
interface LoopBack250
 ip address 198.51.100.11 255.255.255.255
 ipv6 enable
 ipv6 address 2001:db8:250::11 128
#
interface LoopBack251
 ip address 198.51.100.12 255.255.255.255
 ipv6 enable
 ipv6 address 2001:db8:250::12 128
#
bgp 65023
 router-id 192.0.2.23
 peer 198.18.220.1 as-number 65022
 peer 2001:db8:220::1 as-number 65022
 #
 ipv4-family unicast
  peer 198.18.220.1 enable
  peer 198.18.220.1 keep-all-routes
  peer 198.18.220.1 advertise-community
  network 198.51.100.11 32 route-policy MARK10
  network 198.51.100.12 32 route-policy MARK20
 #
 ipv6-family unicast
  peer 2001:db8:220::1 enable
  peer 2001:db8:220::1 keep-all-routes
  peer 2001:db8:220::1 advertise-community
  network 2001:db8:250::11 128 route-policy MARK10
  network 2001:db8:250::12 128 route-policy MARK20
```

## 路由查询实测

初始状态下，R1 收到两个 IPv4、两个 IPv6 前缀。CUST 与 REG 只选择第一组；EDGE 与 `^65023$` 选择两组；MISS 返回空结果，仍保留路由表样式。

```text
<VortexROS> display ip as-path-filter EDGE
ip as-path-filter EDGE index 10 deny ^65099$
ip as-path-filter EDGE index 20 permit ^65023$
```

```text
<VortexROS> display ip community-filter CUST
ip community-filter basic CUST index 10 permit 65023:10
```

```text
<VortexROS> display bgp routing-table community-filter CUST
BGP Local router ID is 192.0.2.22
 Status codes: * - valid, > - best, d - damped, x - best external, a - add path,
               h - history, i - internal, s - suppressed, S - stale
 Origin codes: i - IGP, e - EGP, ? - incomplete

     Network            NextHop             MED     LocPrf Path/Ogn
 *>  198.51.100.11/32   198.18.220.254        0            65023 i

 Total Number of Routes: 1
```

```text
<VortexROS> display bgp ipv6 routing-table community-filter REG
BGP Local router ID is 192.0.2.22
 Status codes: * - valid, > - best, d - damped, x - best external, a - add path,
               h - history, i - internal, s - suppressed, S - stale
 Origin codes: i - IGP, e - EGP, ? - incomplete

     Network                                      NextHop                                  MED     LocPrf Path/Ogn
 *>  2001:db8:250::11/128                        2001:db8:220::fe                              0            65023 i

 Total Number of Routes: 1
```

```text
<VortexROS> display bgp routing-table regular-expression ^65023$
BGP Local router ID is 192.0.2.22
 Status codes: * - valid, > - best, d - damped, x - best external, a - add path,
               h - history, i - internal, s - suppressed, S - stale
 Origin codes: i - IGP, e - EGP, ? - incomplete

     Network            NextHop             MED     LocPrf Path/Ogn
 *>  198.51.100.11/32   198.18.220.254        0            65023 i
 *>  198.51.100.12/32   198.18.220.254        0            65023 i

 Total Number of Routes: 2
```

```text
<VortexROS> display bgp routing-table as-path-filter MISS
BGP Local router ID is 192.0.2.22
 Status codes: * - valid, > - best, d - damped, x - best external, a - add path,
               h - history, i - internal, s - suppressed, S - stale
 Origin codes: i - IGP, e - EGP, ? - incomplete

     Network            NextHop             MED     LocPrf Path/Ogn

 Total Number of Routes: 0
```

## 挂载策略与原位修改

完成上述两端配置后，R1 绑定 IMPORT 的完整配置如下。提交后核对实际路由，R2 保持不变：

```vortexros-config
ip as-path-filter EDGE index 10 deny ^65099$
ip as-path-filter EDGE index 20 permit ^65023$
ip as-path-filter MISS index 10 permit ^65099$
ip community-filter basic CUST index 10 permit 65023:10
ip community-filter advanced REG index 10 permit 65023:1[0-9]
ip ip-prefix ADV4 index 10 permit 198.51.100.11 32
ip ipv6-prefix ADV6 index 10 permit 2001:db8:250::11 128
#
route-policy IMPORT permit node 10
 if-match as-path-filter EDGE
 if-match community-filter CUST
 apply local-preference 200
#
interface Ethernet0
 ip address 198.18.220.1 255.255.255.0
 ipv6 enable
 ipv6 address 2001:db8:220::1 64
#
bgp 65022
 router-id 192.0.2.22
 peer 198.18.220.254 as-number 65023
 peer 2001:db8:220::fe as-number 65023
 #
 ipv4-family unicast
  peer 198.18.220.254 enable
  peer 198.18.220.254 keep-all-routes
  peer 198.18.220.254 advertise-community
  peer 198.18.220.254 route-policy IMPORT import
 #
 ipv6-family unicast
  peer 2001:db8:220::fe enable
  peer 2001:db8:220::fe keep-all-routes
  peer 2001:db8:220::fe advertise-community
  peer 2001:db8:220::fe route-policy IMPORT import
```

此时只接收携带 `65023:10` 的第一组路由；同一节点要求 AS_Path 和团体条件同时匹配，其他路由没有后续 permit 节点，因此被拒绝。对列表的同一 index 原位改为：

```vortexros-config
ip community-filter basic CUST index 10 permit 65023:20
```

提交后第一组撤销，第二组被接收。两种变化均已实际验证。随后在各地址族分别解除入策略，再把列表恢复为 65023:10。解除时在对应地址族使用 `undo peer PEER route-policy IMPORT import`；恢复后的完整 R1 配置如下：

```vortexros-config
ip as-path-filter EDGE index 10 deny ^65099$
ip as-path-filter EDGE index 20 permit ^65023$
ip as-path-filter MISS index 10 permit ^65099$
ip community-filter basic CUST index 10 permit 65023:10
ip community-filter advanced REG index 10 permit 65023:1[0-9]
ip ip-prefix ADV4 index 10 permit 198.51.100.11 32
ip ipv6-prefix ADV6 index 10 permit 2001:db8:250::11 128
#
route-policy IMPORT permit node 10
 if-match as-path-filter EDGE
 if-match community-filter CUST
 apply local-preference 200
#
interface Ethernet0
 ip address 198.18.220.1 255.255.255.0
 ipv6 enable
 ipv6 address 2001:db8:220::1 64
#
bgp 65022
 router-id 192.0.2.22
 peer 198.18.220.254 as-number 65023
 peer 2001:db8:220::fe as-number 65023
 #
 ipv4-family unicast
  peer 198.18.220.254 enable
  peer 198.18.220.254 keep-all-routes
  peer 198.18.220.254 advertise-community
 #
 ipv6-family unicast
  peer 2001:db8:220::fe enable
  peer 2001:db8:220::fe keep-all-routes
  peer 2001:db8:220::fe advertise-community
```

再次提交，两个前缀组均恢复。初始状态下的双栈实际 Ping 各发送三包，均零丢包；保存配置后重新启动控制服务，列表和筛选结果保持正确。

## 注意事项

- 查询筛选不修改路由，绑定 route-policy 才会改变接收结果。
- `keep-all-routes` 保留策略前的路由副本，会增加内存占用；不应只为一次普通查询随意开启。本案例用它验证策略热改。
- 标准列表按属性值匹配；高级列表按字符串正则匹配，不能把普通 `community` 查询冒充所有正则或列表语义。
- 删除列表前先解除策略引用。撤销协议中的策略绑定和撤销节点里的 `if-match` 是不同操作。
