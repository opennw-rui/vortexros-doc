# 按路由策略发布 OSPF 缺省路由

R1 已向 R2 通告一条明细，另有一条本机静态缺省。使用不同的策略分别控制明细引入和缺省通告。只有本机缺省通过通告策略时，R2 才能经 R1 到达未单独通告的探测地址。

```text
LoopBack225、LoopBack226 ── R1 Ethernet1 ── Ethernet1 R2
                                   区域 0
```

| 设备与接口 | IPv4 地址 | 用途 |
| --- | --- | --- |
| R1 Ethernet1 | `198.18.226.1/24` | OSPF 邻接 |
| R2 Ethernet1 | `198.18.226.2/24` | OSPF 邻接 |
| R1 LoopBack225 | `192.0.2.226/32` | 通过缺省路由探测 |
| R1 LoopBack226 | `203.0.113.226/32` | 独立通告的明细 |

各接口使用三层模式。进入系统视图后按缩进配置，每台完成后执行 `commit`。本例在隔离网络用 `NULL 0` 生成一条静态缺省，探测目标是 R1 的本地环回。业务部署时，缺省下一跳应指向实际出口。

## 完整配置

R1 的明细引入和缺省通告最初都匹配 `203.0.113.226/32`，便于观察两种功能各自的结果。

```vortexros-config
ip ip-prefix OF4DETAIL index 10 permit 203.0.113.226 32
ip ip-prefix OF4CANDIDATE index 10 permit 203.0.113.226 32
#
route-policy OF4REDIST permit node 10
 if-match ip-prefix OF4DETAIL
#
route-policy OF4CANDIDATE permit node 10
 if-match ip-prefix OF4CANDIDATE
 apply cost 106
#
ospf 1 router-id 244.0.226.1
 import-route direct route-policy OF4REDIST
 default-route-advertise route-policy OF4CANDIDATE
#
interface Ethernet1
 ip address 198.18.226.1 255.255.255.0
 ospf enable 1 area 0
 ospf network-type p2p
 ospf timer hello 2
 ospf timer dead 8
#
interface LoopBack225
 ip address 192.0.2.226 255.255.255.255
#
interface LoopBack226
 ip address 203.0.113.226 255.255.255.255
#
ip route-static 0.0.0.0 0 NULL 0
#
```

R2 配置同一区域的点到点邻接。

```vortexros-config
ospf 1 router-id 244.0.226.2
#
interface Ethernet1
 ip address 198.18.226.2 255.255.255.0
 ospf enable 1 area 0
 ospf network-type p2p
 ospf timer hello 2
 ospf timer dead 8
#
```

## 验证默认路由和明细独立

在 R2 用 `display ospf peer` 确认邻接为 Full，用 `display ip routing-table 203.0.113.226 32` 查询明细。此时缺省未通过策略。实测回显如下。

```text
<VortexROS> display ip routing-table 0.0.0.0 0
Route Flags: R - relay, D - download to fib, T - nexthop VPN instance, B - black hole route
-----------------------------------------------------------------------------------------------
Routing Table : default
         Destinations : 0         Routes : 0

Destination/Mask   Proto   Pre  Cost    Flags  NextHop          Interface       VPN-Instance
```

在 R1 将缺省通告策略所引用的列表改为允许 `0.0.0.0/0`，然后提交。明细继续由原引入策略通告。

```vortexros-config
ip ip-prefix OF4CANDIDATE index 10 permit 0.0.0.0 0
#
```

在 R2 查询缺省。实测开销为 106，`D` 表示路由已下发到转发面。

```text
<VortexROS> display ip routing-table 0.0.0.0 0
Route Flags: R - relay, D - download to fib, T - nexthop VPN instance, B - black hole route
-----------------------------------------------------------------------------------------------
Routing Table : default
         Destinations : 1         Routes : 1

Destination/Mask   Proto   Pre  Cost    Flags  NextHop          Interface       VPN-Instance

      0.0.0.0/0    OSPF    150  106       D    198.18.226.1     Ethernet1       default
```

使用 R2 探测 R1 的 LoopBack225。实测收到三个应答。

```text
<VortexROS> ping -c 3 192.0.2.226
PING 192.0.2.226 (192.0.2.226) 56(84) bytes of data.
64 bytes from 192.0.2.226: icmp_seq=1 ttl=64 time=1.89 ms
64 bytes from 192.0.2.226: icmp_seq=2 ttl=64 time=1.56 ms
64 bytes from 192.0.2.226: icmp_seq=3 ttl=64 time=2.36 ms

--- 192.0.2.226 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2004ms
rtt min/avg/max/mdev = 1.559/1.933/2.355/0.326 ms
```

## 拒绝和撤销

在 R1 加入 `ip ip-prefix OF4CANDIDATE index 5 deny 0.0.0.0 0` 并提交。本地静态缺省继续存在，R2 收回缺省，但仍保留明细。执行 `undo ip ip-prefix OF4CANDIDATE index 5` 后提交可恢复发布。完全停止通告时，在 R1 的 OSPF 进程视图执行 `undo default-route-advertise` 并提交，再从 R2 验证。
