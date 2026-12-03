# 按路由策略发布 OSPFv3 缺省路由

R1 根据本机选中的 IPv6 缺省路由决定是否向 R3 发布缺省。R2 提供上联和探测目的。三台设备均加入骨干区域 0，R2 的探测地址仅供实际转发验证。

```text
上联 R2 Ethernet0 ── Ethernet0 R1 Ethernet1 ── Ethernet0 R3 分支
       LoopBack247
```

| 链路或用途 | 接口 | IPv6 地址 |
| --- | --- | --- |
| R1 到上联 | R1 Ethernet0 | `2001:db8:230::1/64` |
| R2 到 R1 | R2 Ethernet0 | `2001:db8:230::2/64` |
| R1 到分支 | R1 Ethernet1 | `2001:db8:231::1/64` |
| R3 到 R1 | R3 Ethernet0 | `2001:db8:231::3/64` |
| 上联探测目的 | R2 LoopBack247 | `2001:db8:244:7::2/128` |

各接口使用三层模式。进入系统视图后，按缩进进入各自的配置视图。每台完成后执行 `commit`。R2 的环回地址保持在 OSPFv3 之外，R3 必须经缺省路由访问它。

## 完整配置

R1 配置静态缺省，策略匹配 `::/0` 并指定外部开销 106。

```vortexros-config
ip ipv6-prefix OF6SOURCE index 10 permit :: 0
#
route-policy OF6SOURCE permit node 10
 if-match ipv6 address prefix-list OF6SOURCE
 apply cost 106
#
ospfv3 1 router-id 244.7.0.1
 default-route-advertise route-policy OF6SOURCE type 2
#
interface Ethernet0
 ipv6 enable
 ipv6 address 2001:db8:230::1 64
 ospfv3 1 area 0
 ospfv3 network-type p2p
 ospfv3 timer hello 2
 ospfv3 timer dead 8
#
interface Ethernet1
 ipv6 enable
 ipv6 address 2001:db8:231::1 64
 ospfv3 1 area 0
 ospfv3 network-type p2p
 ospfv3 timer hello 2
 ospfv3 timer dead 8
#
ipv6 route-static :: 0 2001:db8:230::2
#
```

R2 配置链路和探测地址。

```vortexros-config
ospfv3 1 router-id 244.7.0.2
#
interface Ethernet0
 ipv6 enable
 ipv6 address 2001:db8:230::2 64
 ospfv3 1 area 0
 ospfv3 network-type p2p
 ospfv3 timer hello 2
 ospfv3 timer dead 8
#
interface LoopBack247
 ipv6 enable
 ipv6 address 2001:db8:244:7::2 128
#
```

R3 只配置 OSPFv3 链路。

```vortexros-config
ospfv3 1 router-id 244.7.0.3
#
interface Ethernet0
 ipv6 enable
 ipv6 address 2001:db8:231::3 64
 ospfv3 1 area 0
 ospfv3 network-type p2p
 ospfv3 timer hello 2
 ospfv3 timer dead 8
#
```

## 验证发布与撤销

在 R1 使用 `display ospfv3 peer` 确认两侧邻接为 Full。在 R3 查询缺省路由，实测开销为 106，`D` 表示已下发到转发面。

```text
<VortexROS> display ipv6 routing-table :: 0
Routing Table : default
         Destinations : 1         Routes : 1

Destination  : ::                                      PrefixLength : 0
NextHop      : fe80::5054:ff:fe56:1                    Preference   : 150
Cost         : 106                                     Protocol     : OSPF
RelayNextHop : fe80::5054:ff:fe56:1                    Flags        : D
Interface    : Ethernet0                               VPN-Instance : default
```

从 R3 探测上联地址，实测收到三次应答。

```text
<VortexROS> ping ipv6 -c 3 2001:db8:244:7::2
PING 2001:db8:244:7::2 (2001:db8:244:7::2) 56 data bytes
64 bytes from 2001:db8:244:7::2: icmp_seq=1 ttl=63 time=1.30 ms
64 bytes from 2001:db8:244:7::2: icmp_seq=2 ttl=63 time=1.29 ms
64 bytes from 2001:db8:244:7::2: icmp_seq=3 ttl=63 time=1.30 ms

--- 2001:db8:244:7::2 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2003ms
rtt min/avg/max/mdev = 1.288/1.295/1.301/0.005 ms
```

保留 R1 的静态缺省，在 R1 系统视图插入序号更小的拒绝规则，然后提交。

```vortexros-config
ip ipv6-prefix OF6SOURCE index 5 deny :: 0
#
```

在 R1 查询 `display ipv6 routing-table :: 0` 仍可看到静态缺省。R3 实测路由表已撤销，重复探测时系统报告网络不可达。

```text
<VortexROS> display ipv6 routing-table :: 0
Routing Table : default
         Destinations : 0         Routes : 0
```

在 R1 执行 `undo ip ipv6-prefix OF6SOURCE index 5` 并提交。R3 重新装入开销 106 的缺省，探测恢复。完全停止发布时，在 R1 的 OSPFv3 进程视图执行 `undo default-route-advertise` 并提交，再检查接收端。有关缺省来源、无条件通告及度量选项，见 [OSPFv3](/operator/05-dynamic-routing/ospfv3.md) 的「发布缺省路由」。
