# RIP 与 RIPng 按策略引入路由

## 拓扑与配置条件

![RIP 与 RIPng 双栈引入策略拓扑](redistribution-policy.svg)

R1 与 R2 的 GE0/0/1 直接相连。R2 有两个双栈 LoopBack，策略最初只允许第一个前缀进入 RIP/RIPng 通告。接口已就绪，两端属于同一公共路由实例；本案例不使用 VPN 实例。

| 设备 | GE0/0/1 IPv4 | GE0/0/1 IPv6 | 业务前缀 |
| --- | --- | --- | --- |
| R1 | 198.18.220.1/24 | 2001:db8:220::1/64 | 接收 R2 的通告 |
| R2 | 198.18.220.254/24 | 2001:db8:220::fe/64 | LoopBack238：198.51.102.11/32、2001:db8:252::11/128；LoopBack237：198.51.102.12/32、2001:db8:252::12/128 |

RIP 与 RIPng 分别使用本族前缀列表和策略。它们的跳数与跨协议路由优先级是不同属性。引入策略允许的源路由还须在对端协议表及实际业务中核对，不能仅查看本机配置。

## 完整配置

分别加载并提交以下 CFG；`#` 是配置分节符。

**R1**

```vortexros-config
interface GE0/0/1
 ip address 198.18.220.1 255.255.255.0
 ipv6 enable
 ipv6 address 2001:db8:220::1 64
#
rip 1
 version 2
 network 198.18.220.0
#
ripng 1
 network 2001:db8:220::/64
#
return
```

**R2**

```vortexros-config
ip ip-prefix RIP4 index 10 permit 198.51.102.11 32
ip ipv6-prefix RIP6 index 10 permit 2001:db8:252::11 128
#
route-policy RIP_RED4 permit node 10
 if-match ip-prefix RIP4
#
route-policy RIP_RED6 permit node 10
 if-match ipv6 address prefix-list RIP6
#
interface GE0/0/1
 ip address 198.18.220.254 255.255.255.0
 ipv6 enable
 ipv6 address 2001:db8:220::fe 64
#
interface LoopBack238
 ip address 198.51.102.11 255.255.255.255
 ipv6 enable
 ipv6 address 2001:db8:252::11 128
#
interface LoopBack237
 ip address 198.51.102.12 255.255.255.255
 ipv6 enable
 ipv6 address 2001:db8:252::12 128
#
rip 1
 version 2
 network 198.18.220.0
 import-route direct route-policy RIP_RED4 cost 5
#
ripng 1
 network 2001:db8:220::/64
 import-route direct route-policy RIP_RED6 cost 5
#
return
```

## 初次通告与实际转发

R2 显式引入 cost 5，本组网中 R1 收到的路由 cost 为 6。以下输出来自上述策略实测，只有允许的第一个前缀。

```text
<VortexROS> display rip 1 route
RIP Process 1 Routing Table
Destination/Mask                            Cost  NextHop                                  Interface/Source       Tag  TimeLeft
198.51.102.11/32                            6     198.18.220.254                           198.18.220.254         0    02:52
Total Routes: 1
```

本例的历史回显中，`Ethernet0` 对应 `GE0/0/1`。

```text
<VortexROS> display ripng 1 route
RIPng Process 1 Routing Table
Destination/Mask                            Cost  NextHop                                  Interface/Source       Tag  TimeLeft
2001:db8:252::11/128                        6     fe80::5054:ff:fe56:100                   Ethernet0              0    02:57
Total Routes: 1
```

```text
<VortexROS> ping -c 3 198.51.102.11
PING 198.51.102.11 (198.51.102.11) 56(84) bytes of data.
64 bytes from 198.51.102.11: icmp_seq=1 ttl=64 time=1.20 ms
64 bytes from 198.51.102.11: icmp_seq=2 ttl=64 time=0.989 ms
64 bytes from 198.51.102.11: icmp_seq=3 ttl=64 time=0.863 ms

--- 198.51.102.11 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2003ms
rtt min/avg/max/mdev = 0.863/1.017/1.201/0.139 ms
```

```text
<VortexROS> ping ipv6 -c 3 2001:db8:252::11
PING 2001:db8:252::11 (2001:db8:252::11) 56 data bytes
64 bytes from 2001:db8:252::11: icmp_seq=1 ttl=64 time=0.855 ms
64 bytes from 2001:db8:252::11: icmp_seq=2 ttl=64 time=0.814 ms
64 bytes from 2001:db8:252::11: icmp_seq=3 ttl=64 time=0.880 ms

--- 2001:db8:252::11 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2056ms
rtt min/avg/max/mdev = 0.814/0.849/0.880/0.027 ms
```

## 修改度量和筛选前缀

在 R2 修改两协议的引入 cost 为 8，并将相同序号的前缀条目改为第二个 LoopBack。提交后 R1 收到第二个前缀，cost 为 9。两个步骤可分别提交，以便区分度量变化和策略变化。

R2 修改后的完整配置如下，R1 保持原配置。

```vortexros-config
ip ip-prefix RIP4 index 10 permit 198.51.102.12 32
ip ipv6-prefix RIP6 index 10 permit 2001:db8:252::12 128
#
route-policy RIP_RED4 permit node 10
 if-match ip-prefix RIP4
#
route-policy RIP_RED6 permit node 10
 if-match ipv6 address prefix-list RIP6
#
interface GE0/0/1
 ip address 198.18.220.254 255.255.255.0
 ipv6 enable
 ipv6 address 2001:db8:220::fe 64
#
interface LoopBack238
 ip address 198.51.102.11 255.255.255.255
 ipv6 enable
 ipv6 address 2001:db8:252::11 128
#
interface LoopBack237
 ip address 198.51.102.12 255.255.255.255
 ipv6 enable
 ipv6 address 2001:db8:252::12 128
#
rip 1
 version 2
 network 198.18.220.0
 import-route direct route-policy RIP_RED4 cost 8
#
ripng 1
 network 2001:db8:220::/64
 import-route direct route-policy RIP_RED6 cost 8
#
return
```


策略排除旧前缀后，周期更新不再刷新它；本场景等待接收端将旧路由置为不可达后取得下面结果。metric 16 的条目仍可能保留在垃圾回收阶段，不能把它当成可用路由，也不能声称该表项已立即完全删除。

```text
<VortexROS> display rip 1 route
RIP Process 1 Routing Table
Destination/Mask                            Cost  NextHop                                  Interface/Source       Tag  TimeLeft
198.51.102.11/32                            16    198.18.220.254                           198.18.220.254         0    01:59
198.51.102.12/32                            9     198.18.220.254                           198.18.220.254         0    02:54
Total Routes: 2
```

```text
<VortexROS> display ripng 1 route
RIPng Process 1 Routing Table
Destination/Mask                            Cost  NextHop                                  Interface/Source       Tag  TimeLeft
2001:db8:252::11/128                        16    fe80::5054:ff:fe56:100                   Ethernet0              0    01:58
2001:db8:252::12/128                        9     fe80::5054:ff:fe56:100                   Ethernet0              0    02:50
Total Routes: 2
```

## 撤销与注意事项

分别在 RIP/RIPng 视图执行 `undo import-route direct` 并提交，即撤销对应协议的直连引入。不会删除接口的直连地址，也不应删除其他路由协议。撤销后复查对端协议路由；本场景最终查询的 cost 为 16，说明两条路由均不可达，条目仍处垃圾回收阶段。

```text
<VortexROS> display rip 1 route
RIP Process 1 Routing Table
Destination/Mask                            Cost  NextHop                                  Interface/Source       Tag  TimeLeft
198.51.102.11/32                            16    198.18.220.254                           198.18.220.254         0    01:32
198.51.102.12/32                            16    198.18.220.254                           198.18.220.254         0    01:58
Total Routes: 2
```

```text
<VortexROS> display ripng 1 route
RIPng Process 1 Routing Table
Destination/Mask                            Cost  NextHop                                  Interface/Source       Tag  TimeLeft
2001:db8:252::11/128                        16    fe80::5054:ff:fe56:100                   Ethernet0              0    01:34
2001:db8:252::12/128                        16    fe80::5054:ff:fe56:100                   Ethernet0              0    01:57
Total Routes: 2
```

- 引入策略应先创建，后引用；解除引用后再删除策略或前缀列表。
- `apply cost` 等策略动作受实际协议支持范围约束。AS_Path、community、local-preference 等 BGP 专有属性不能用于 RIP/RIPng 引入。
- metric 16 表示不可达，不能用来发布正常可达路由。不要把本机源路由存在与对端通告成功混为一谈。
- 保存当前完整配置后再重启。只保存到另一个具名 CFG，不会自动把该文件选为下次启动配置。
- 本案例另外完成了保存后控制层重启与撤销验证，原始记录中的现存 BGP 会话在 RIP/RIPng 撤销后仍保持建立。
