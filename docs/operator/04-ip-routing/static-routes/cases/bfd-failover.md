---
nav_title: 双栈静态路由的 BFD 主备切换
---

# 双栈静态路由的 BFD 主备切换

R1 到同一业务前缀配置主备下一跳。主路径优先级为 60，由单跳 BFD 跟踪。备用下一跳优先级为 80。示例把 R2 的主备地址放在同一链路，用于单独验证 BFD 超时引起的选路变化。需要同时应对物理链路故障时，主备下一跳应经不同链路到达。

![R1 通过 R2 的主备双栈地址到达 LoopBack202](bfd-failover.svg)

## 完整配置

确认两端 GE0/0/1 均为三层接口并已经接通。在两端录入各自的配置，提交后再执行查询。

### R1

```vortexros-config
interface GE0/0/1
 ip address 192.0.2.1 255.255.255.0
 ipv6 enable
 ipv6 address 2001:db8:12::1 64
#
bfd
#
bfd LAB4 bind peer-ip 192.0.2.2 source-ip 192.0.2.1 interface GE0/0/1
 min-tx-interval 200
 min-rx-interval 200
#
bfd LAB6 bind peer-ipv6 2001:db8:12::2 source-ip 2001:db8:12::1 interface GE0/0/1
 min-tx-interval 200
 min-rx-interval 200
#
ip route-static 203.0.113.202 32 192.0.2.2 GE0/0/1 track bfd-session LAB4
ip route-static 203.0.113.202 32 192.0.2.3 GE0/0/1 preference 80
ipv6 route-static 2001:db8:abcd::202 128 2001:db8:12::2 GE0/0/1 track bfd-session LAB6
ipv6 route-static 2001:db8:abcd::202 128 2001:db8:12::3 GE0/0/1 preference 80
#
return
```

### R2

```vortexros-config
interface GE0/0/1
 ip address 192.0.2.2 255.255.255.0
 ip address 192.0.2.3 255.255.255.0 sub
 ipv6 enable
 ipv6 address 2001:db8:12::2 64
 ipv6 address 2001:db8:12::3 64
#
interface LoopBack202
 ip address 203.0.113.202 255.255.255.255
 ipv6 enable
 ipv6 address 2001:db8:abcd::202 128
#
bfd
#
bfd LAB4 bind peer-ip 192.0.2.1 source-ip 192.0.2.2 interface GE0/0/1
 min-tx-interval 200
 min-rx-interval 200
#
bfd LAB6 bind peer-ipv6 2001:db8:12::1 source-ip 2001:db8:12::2 interface GE0/0/1
 min-tx-interval 200
 min-rx-interval 200
#
return
```

## 验证故障切换

在 R1 查询 `display bfd session all` 和双栈目的前缀，确认 BFD 为 Up、主下一跳优先级为 60。用隔离测试链路暂时阻断 R2 发向 R1 的单跳 BFD 报文，保持数据流和备用地址连通。等待 BFD 超时进入 Down 后，重复上述查询与双栈探测。手动关闭会话进入 AdminDown 与故障超时的处理不同。

在同一拓扑中只阻断 BFD 报文。以下为当时的查询节选。主路径撤回后两族均选中优先级 80 的备用路径，探测各收到 3 个应答。

本例的历史回显中，`Ethernet0` 对应 `GE0/0/1`。

```text
<VortexROS> display ip routing-table 203.0.113.202 32
Route Flags: R - relay, D - download to fib, T - nexthop VPN instance, B - black hole route
-----------------------------------------------------------------------------------------------
Routing Table : default
         Destinations : 1         Routes : 1

Destination/Mask   Proto   Pre  Cost    Flags  NextHop          Interface       VPN-Instance

203.0.113.202/32   Static  80   0         DR   192.0.2.3        Ethernet0       default
```

```text
<VortexROS> display ipv6 routing-table 2001:db8:abcd::202 128
Routing Table : default
         Destinations : 1         Routes : 1

Destination  : 2001:db8:abcd::202                       PrefixLength : 128
NextHop      : 2001:db8:12::3                           Preference   : 80
Cost         : 0                                        Protocol     : Static
RelayNextHop : 2001:db8:12::3                           Flags        : DR
Interface    : Ethernet0                                VPN-Instance : default
```

```text
<VortexROS> ping -c 3 203.0.113.202
PING 203.0.113.202 (203.0.113.202) 56(84) bytes of data.
64 bytes from 203.0.113.202: icmp_seq=1 ttl=64 time=0.503 ms
64 bytes from 203.0.113.202: icmp_seq=2 ttl=64 time=0.509 ms
64 bytes from 203.0.113.202: icmp_seq=3 ttl=64 time=0.848 ms

--- 203.0.113.202 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2070ms
rtt min/avg/max/mdev = 0.503/0.620/0.848/0.161 ms
```

```text
<VortexROS> ping ipv6 -c 3 2001:db8:abcd::202
PING 2001:db8:abcd::202 (2001:db8:abcd::202) 56 data bytes
64 bytes from 2001:db8:abcd::202: icmp_seq=1 ttl=64 time=0.566 ms
64 bytes from 2001:db8:abcd::202: icmp_seq=2 ttl=64 time=0.564 ms
64 bytes from 2001:db8:abcd::202: icmp_seq=3 ttl=64 time=0.804 ms

--- 2001:db8:abcd::202 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2074ms
rtt min/avg/max/mdev = 0.564/0.644/0.804/0.112 ms
```

## 恢复与撤销

放通 BFD 控制报文后，先查会话回到 Up，再确认 IPv4 与 IPv6 的优先级 60 主路径重新选中。撤销此配置时，先在 R1 用 `undo ip route-static` 与 `undo ipv6 route-static` 按目的前缀和下一跳依次撤销四条静态路由，提交后再在两端撤销 `LAB4`、`LAB6`。环回仅供本例时可最后删除。
