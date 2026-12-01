---
nav_title: 双栈自动成本与逻辑带宽
---

# 双栈自动成本与逻辑带宽

## 拓扑与配置条件

![两台路由器通过 Ethernet0 建立双栈邻接](bandwidth-cost.svg)

R1、R2 的 Ethernet0 直接互联，运行 OSPF 和 OSPFv3。两端发布各自 LoopBack246 的双栈地址。R1 配置逻辑带宽 40 Mbit/s，两种协议都启用配置带宽参与计算，参考带宽均为默认 100 Mbit/s。

逻辑带宽只参与协议计算，不限制吞吐量，不改变网卡协商速率。先确认链路双栈互通，域内参考带宽保持一致。

## 完整配置

R1：

```vortexros-config
ospf 1
 router-id 74.0.0.1
 bandwidth-config enable
#
ospfv3 1
 router-id 74.0.0.1
 bandwidth-config enable
#
interface Ethernet0
 ip address 198.18.220.1 255.255.255.0
 ipv6 enable
 ipv6 address 2001:db8:220::1/64
 bandwidth 40
 ospf enable 1 area 0.0.0.0
 ospf network-type p2p
 ospfv3 1 area 0.0.0.0
 ospfv3 network-type p2p
#
interface LoopBack246
 ip address 198.19.246.1 255.255.255.255
 ipv6 enable
 ipv6 address 2001:db8:246::1/128
 ospf enable 1 area 0.0.0.0
 ospfv3 1 area 0.0.0.0
#
return
```

R2：

```vortexros-config
ospf 1
 router-id 74.0.0.2
 area 0.0.0.0
  network 198.18.220.0 0.0.0.255
  network 198.19.246.2 0.0.0.0
#
ospfv3 1
 router-id 74.0.0.2
#
interface Ethernet0
 ip address 198.18.220.254 255.255.255.0
 ipv6 enable
 ipv6 address 2001:db8:220::fe/64
 ospf network-type p2p
 ospfv3 1 area 0.0.0.0
 ospfv3 network-type p2p
#
interface LoopBack246
 ip address 198.19.246.2 255.255.255.255
 ipv6 enable
 ipv6 address 2001:db8:246::2/128
 ospfv3 1 area 0.0.0.0
#
return
```

分别提交并保存配置：

```vortexros-cli
commit
save
```

## 实测结果

以下为本拓扑的实际查询和报文结果。100 除以 40 取整数部分，Ethernet0 的成本为 2；LoopBack246 自动成本为 0，因此 R1 到 R2 LoopBack246 的总成本为 2。

```text
<VortexROS> display ospf 1 interface
OSPF Process 1 with Router ID 74.0.0.1

 Interface: 198.18.220.1 (Ethernet0)
   Area: 0.0.0.0         Cost: 2        State: Point-To-Point
   Type: POINTOPOINT     Priority: 1     MTU: 1500
   Timers: Hello 10s, Dead 40s, Retransmit 5s
   Neighbor Count: 1, Adjacent Neighbor Count: 1

 Interface: 198.19.246.1 (LoopBack246)
   Area: 0.0.0.0         Cost: 0        State: Loopback
   Type: LOOPBACK        Priority: 0     MTU: 1500
   Timers: Hello 10s, Dead 40s, Retransmit 5s
   Neighbor Count: 0, Adjacent Neighbor Count: 0
```

```text
<VortexROS> display ospfv3 1 interface
OSPFv3 Process (1)
Area        Interface                 State       Type          Cost  Pri  MTU
0.0.0.0     Ethernet0                 PointToPoint POINTOPOINT   2     1    1500
0.0.0.0     LoopBack246               DR          BROADCAST     0     1    1500
```

```text
<VortexROS> display ip routing-table 198.19.246.2
Route Flags: R - relay, D - download to fib, T - nexthop VPN instance, B - black hole route
-----------------------------------------------------------------------------------------------
Routing Table : default
         Destinations : 1         Routes : 1

Destination/Mask   Proto   Pre  Cost    Flags  NextHop           Interface       VPN-Instance

 198.19.246.2/32   OSPF    10   2         D    198.18.220.254    Ethernet0       default
```

```text
<VortexROS> display ipv6 routing-table 2001:db8:246::2
Routing Table : default
         Destinations : 1         Routes : 1

Destination  : 2001:db8:246::2                         PrefixLength : 128
NextHop      : fe80::5054:ff:fe56:100                  Preference   : 10
Cost         : 2                                       Protocol     : OSPF
RelayNextHop : fe80::5054:ff:fe56:100                  Flags        : D
Interface    : Ethernet0                               VPN-Instance : default
```

```text
<VortexROS> ping -c 3 198.19.246.2
PING 198.19.246.2 (198.19.246.2) 56(84) bytes of data.
64 bytes from 198.19.246.2: icmp_seq=1 ttl=64 time=0.373 ms
64 bytes from 198.19.246.2: icmp_seq=2 ttl=64 time=0.682 ms
64 bytes from 198.19.246.2: icmp_seq=3 ttl=64 time=0.729 ms

--- 198.19.246.2 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2046ms
rtt min/avg/max/mdev = 0.373/0.594/0.729/0.157 ms
```

```text
<VortexROS> ping ipv6 -c 3 2001:db8:246::2
PING 2001:db8:246::2 (2001:db8:246::2) 56 data bytes
64 bytes from 2001:db8:246::2: icmp_seq=1 ttl=64 time=0.591 ms
64 bytes from 2001:db8:246::2: icmp_seq=2 ttl=64 time=1.12 ms
64 bytes from 2001:db8:246::2: icmp_seq=3 ttl=64 time=0.617 ms

--- 2001:db8:246::2 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2056ms
rtt min/avg/max/mdev = 0.591/0.774/1.115/0.241 ms
```

## 修改、撤销与注意事项

| 操作 | 作用与复查 |
| --- | --- |
| R1 接口改为 `bandwidth 60` | 默认参考带宽下，两种协议自动 Cost 都为 1。重新查看接口、远端路由并发送双栈报文。 |
| OSPF 与 OSPFv3 分别配置 `bandwidth-reference 10000` | 60 Mbit/s 的自动 Cost 为 166。两种协议的进程配置分别管理。 |
| 接口配置 `ospf cost 17`、`ospfv3 cost 19` | 手工成本优先，修改带宽不覆盖这两个值。 |
| 接口执行 `undo ospf cost`、`undo ospfv3 cost` | 恢复各协议的有效自动来源。 |
| 进程执行 `undo bandwidth-config enable` | 恢复按实际链路速率计算，逻辑带宽配置仍保留。 |
| 接口执行 `undo bandwidth` | 删除逻辑带宽。未配置有效逻辑带宽时使用实际速率。 |
| 进程执行 `undo bandwidth-reference` | 恢复默认参考带宽 100 Mbit/s。 |

网络类型只决定邻接和通告方式，不用来伪造物理速率。未知实际速率不能作为容量保证；需要固定路径开销时明确配置手工成本。修改后同时检查接口、路由和实际业务，不能只依据配置已提交判断生效。
