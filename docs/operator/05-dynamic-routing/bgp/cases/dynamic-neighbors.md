---
nav_title: 配置双栈动态 BGP 邻居
---

# 配置双栈动态 BGP 邻居

动态邻居适合从指定网段接入一组路由器。监听端根据连接来源选择邻居组，由组统一约束远端 AS 和路由策略。发起端将监听端配置为普通 BGP 邻居。监听网段按来源地址选择，地址族的启用和路由发布由对应的单播配置决定。

## 拓扑

```text
     R1 监听端                                R2 发起端
     AS 65219                                 AS 65220

    Ethernet1 ------------------------------- Ethernet1
    198.18.219.1/24                           198.18.219.2/24
    2001:db8:219::1/64                       2001:db8:219::2/64

    LoopBack219                              LoopBack219
    192.0.2.218/32                           192.0.2.219/32
    2001:db8:219:1::1/128                    2001:db8:219:2::2/128
```

## 配置

在 R1 配置两个来源网段及相同的远端 AS 65220。本例允许最多两个动态会话，分别承载来自 R2 的 IPv4、IPv6 TCP 连接。

```cfg
#
interface Ethernet1
 ip address 198.18.219.1 255.255.255.0
 ipv6 enable
 ipv6 address 2001:db8:219::1 64
#
interface LoopBack219
 ip address 192.0.2.218 255.255.255.255
 ipv6 enable
 ipv6 address 2001:db8:219:1::1 128
#
bgp 65219
 router-id 198.18.219.1
 group QA-BGP4 external
 peer QA-BGP4 as-number 65220
 group QA-BGP6 external
 peer QA-BGP6 as-number 65220
 bgp dynamic-session-limit 2
 peer QA-BGP4 listen-net 198.18.219.0 29
 peer QA-BGP6 listen-net 2001:db8:219:: 124
 #
 ipv4-family unicast
  peer QA-BGP4 enable
  undo peer QA-BGP6 enable
  network 192.0.2.218 32
 #
 ipv6-family unicast
  peer QA-BGP6 enable
  network 2001:db8:219:1::1 128
 #
#
return
```

在 R2 配置两条发起连接和需要向 R1 发布的地址。

```cfg
#
interface Ethernet1
 ip address 198.18.219.2 255.255.255.0
 ipv6 enable
 ipv6 address 2001:db8:219::2 64
#
interface LoopBack219
 ip address 192.0.2.219 255.255.255.255
 ipv6 enable
 ipv6 address 2001:db8:219:2::2 128
#
bgp 65220
 router-id 198.18.219.2
 peer 198.18.219.1 as-number 65219
 peer 2001:db8:219::1 as-number 65219
 peer 198.18.219.1 timer connect-retry 3
 peer 2001:db8:219::1 timer connect-retry 3
 #
 ipv4-family unicast
  peer 198.18.219.1 enable
  network 192.0.2.219 32
 #
 ipv6-family unicast
  peer 2001:db8:219::1 enable
  network 2001:db8:219:2::2 128
 #
#
return
```

分别提交配置，等候两条会话建立。在 R1 运行 `display bgp group`。实测回显如下。

```text
BGP Peer-group Information
Peer-group       Type       Remote AS    Members  Address Family
QA-BGP4          external   65220        1        IPv4 Unicast, IPv6 Unicast
  Listen-net     198.18.219.0/29
  198.18.219.2   Established  Dynamic
QA-BGP6          external   65220        1        IPv6 Unicast
  Listen-net     2001:db8:219::/124
  2001:db8:219::2 Established  Dynamic
```

用路由表确认实际收到了对端 LoopBack 路由。下表列出查询命令和实测输出中的对应字段。

| 设备 | 命令 | 匹配前缀 | NextHop | AS Path |
| --- | --- | --- | --- | --- |
| R1 | `display bgp routing-table 192.0.2.219 32 verbose` | `192.0.2.219/32` | `198.18.219.2` | `65220` |
| R1 | `display bgp ipv6 routing-table 2001:db8:219:2::2 128 verbose` | `2001:db8:219:2::2/128` | `2001:db8:219::2` | `65220` |
| R2 | `display bgp routing-table 192.0.2.218 32 verbose` | `192.0.2.218/32` | `198.18.219.1` | `65219` |
| R2 | `display bgp ipv6 routing-table 2001:db8:219:1::1 128 verbose` | `2001:db8:219:1::1/128` | `2001:db8:219::1` | `65219` |

在两端分别用 `ping -c 3` 和 `ping ipv6 -c 3` 探测表中对应前缀的主机地址，四组均收到 3 个响应。

## 撤销与注意事项

在 R1 的 BGP 视图执行 `undo peer QA-BGP4 listen-net 198.18.219.0 29` 并提交。IPv4 邻居与 IPv4 LoopBack 路由撤销，IPv6 邻居与路由继续有效。此时 `display bgp tcp-protection` 的实测回显如下。

```text
BGP TCP Listener Protection
----------------------------------------
Mode           : strict
Configured     : true
State          : installed/verified
Monitor        : subscribed
IPv4 peers     : 0
IPv6 peers     : 0
IPv4 listen-net: 0
IPv6 listen-net: 1
Dropped packets: 1
```

不同邻居组的监听网段应互不重叠。删除邻居组前先撤销其监听网段。动态会话上限适用于整个公网 BGP 进程，取值 1 至 65535。使用 `undo bgp dynamic-session-limit` 恢复默认值 100。
