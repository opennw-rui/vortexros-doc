---
nav_title: 三节点 NSSA 与双栈外部路由
---

# 三节点 NSSA 与双栈外部路由

## 拓扑与配置条件

![EDGE 接入 NSSA，ABR 连接区域 1 与骨干，CORE 位于区域 0](example-3.svg)

| 链路或业务 | IPv4 | IPv6 |
| --- | --- | --- |
| EDGE Ethernet0 — ABR Ethernet0 | 198.18.60.2/30 — 198.18.60.1/30 | 2001:db8:60::2/64 — ::1/64 |
| ABR Ethernet1 — CORE Ethernet0 | 198.18.62.1/30 — 198.18.62.2/30 | 2001:db8:62::1/64 — ::2/64 |
| EDGE LoopBack61 | 198.19.61.2/32 | 2001:db8:61::2/128 |

EDGE 与 ABR 的区域1同时使用 IPv4 OSPF 和 IPv6 OSPFv3 NSSA；ABR 与 CORE 位于骨干区域0。EDGE 把环回业务作为外部路由导入，CORE 经 ABR 学习。本例接口使用三层模式，已完成数据面激活。

NSSA 允许区域内 ASBR 发布外部路由，以 Type-7 LSA 承载；ABR 负责向其他区域转换发布。Stub 不接收这种外部路由。两端区域类型必须一致，切换类型要先撤销原类型，不能直接叠加 `stub` 与 `nssa`。

## 完整配置

下面按 CFG 的缩进与 `#` 分节展示各设备配置，配置完成后在系统视图执行 `commit`。`#` 是配置文件分隔符，不是终端中的返回视图命令。

**EDGE（NSSA ASBR）**

```vortexros-config
ospf 1 router-id 192.0.2.2
#
ospfv3 1 router-id 192.0.2.2
#
ospf 1
 area 0.0.0.1
  nssa
#
ospfv3 1
 area 0.0.0.1
  nssa
#
interface Ethernet0
 ip address 198.18.60.2 30
 ipv6 enable
 ipv6 address 2001:db8:60::2 64
 ospf enable 1 area 0.0.0.1
 ospfv3 1 area 0.0.0.1
#
interface LoopBack61
 ip address 198.19.61.2 32
 ipv6 enable
 ipv6 address 2001:db8:61::2 128
#
ospf 1
 import-route direct
#
ospfv3 1
 import-route direct
#
return
```

```vortexros-cli
commit
return
```

**ABR**

```vortexros-config
ospf 1 router-id 192.0.2.1
#
ospfv3 1 router-id 192.0.2.1
#
ospf 1
 area 0.0.0.1
  nssa
#
ospfv3 1
 area 0.0.0.1
  nssa
#
interface Ethernet0
 ip address 198.18.60.1 30
 ipv6 enable
 ipv6 address 2001:db8:60::1 64
 ospf enable 1 area 0.0.0.1
 ospfv3 1 area 0.0.0.1
#
interface Ethernet1
 ip address 198.18.62.1 30
 ipv6 enable
 ipv6 address 2001:db8:62::1 64
 ospf enable 1 area 0.0.0.0
 ospfv3 1 area 0.0.0.0
#
return
```

```vortexros-cli
commit
return
```

**CORE（骨干）**

```vortexros-config
ospf 1 router-id 192.0.2.3
#
ospfv3 1 router-id 192.0.2.3
#
interface Ethernet0
 ip address 198.18.62.2 30
 ipv6 enable
 ipv6 address 2001:db8:62::2 64
 ospf enable 1 area 0.0.0.0
 ospfv3 1 area 0.0.0.0
#
return
```

```vortexros-cli
commit
return
```

## Display 与业务实测结果

以下节选来自上面的三节点配置，地址、端口及链路本地下一跳保留实测值。目标环回应作为外部路由到达骨干侧，不能只依据邻居 Full 判断完成。

**CORE**

```text
<VortexROS> display ip routing-table 198.19.61.2 32
Route Flags: R - relay, D - download to fib, T - nexthop VPN instance, B - black hole route
-----------------------------------------------------------------------------------------------
Routing Table : default
         Destinations : 1         Routes : 1

Destination/Mask   Proto   Pre  Cost    Flags  NextHop          Interface       VPN-Instance

  198.19.61.2/32   OSPF    150  20        D    198.18.62.1      Ethernet0       default
```

**CORE**

```text
<VortexROS> ping -c 3 198.19.61.2
PING 198.19.61.2 (198.19.61.2) 56(84) bytes of data.
64 bytes from 198.19.61.2: icmp_seq=1 ttl=63 time=3.85 ms
64 bytes from 198.19.61.2: icmp_seq=2 ttl=63 time=0.966 ms
64 bytes from 198.19.61.2: icmp_seq=3 ttl=63 time=0.924 ms

--- 198.19.61.2 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2003ms
rtt min/avg/max/mdev = 0.924/1.912/3.846/1.367 ms
```

**CORE**

```text
<VortexROS> display ipv6 routing-table 2001:db8:61::2
Routing Table : default
         Destinations : 1         Routes : 1

Destination  : 2001:db8:61::2                          PrefixLength : 128
NextHop      : fe80::5054:ff:fe56:1                    Preference   : 150
Cost         : 20                                      Protocol     : OSPF
RelayNextHop : fe80::5054:ff:fe56:1                    Flags        : D
Interface    : Ethernet0                               VPN-Instance : default
```

**CORE**

```text
<VortexROS> ping ipv6 -c 3 2001:db8:61::2
PING 2001:db8:61::2 (2001:db8:61::2) 56 data bytes
64 bytes from 2001:db8:61::2: icmp_seq=1 ttl=63 time=1.16 ms
64 bytes from 2001:db8:61::2: icmp_seq=2 ttl=63 time=1.08 ms
64 bytes from 2001:db8:61::2: icmp_seq=3 ttl=63 time=1.03 ms

--- 2001:db8:61::2 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2003ms
rtt min/avg/max/mdev = 1.034/1.090/1.157/0.050 ms
```

IPv4 路由的 Preference 150 与 IPv6 的 Protocol OSPF、Preference 150 对应本例外部路径。IPv6 下一跳为 ABR Ethernet1 的链路本地地址，并关联 CORE Ethernet0；链路本地地址必须与出接口一起解释。

## 路由策略热改与撤销

在 EDGE 用路由策略限制导入时，分别配置 IPv4 和 IPv6 的策略，并在各协议进程的 `import-route direct route-policy NAME` 引用。修改匹配条件后，在 CORE 重查上述精确前缀，同时探测实际业务。撤销 `import-route direct` 后，外部前缀应退出，接口所属区域和邻接仍保留。恢复导入后重新检查两族转发，不能用重启协议进程代替正常配置撤销。

## 注意事项

`no-summary` 控制向该区域发送的三类汇总路由，不等同于禁止区域内的外部路由。`abr-summary` 作用于区域汇总，是否通告由其 `not-advertise` 选项决定。部署前区分外部路由、区域内路由及区域间路由，避免用错误的 LSA 类型解释查询结果。
