---
nav_title: 双链路接口前缀过滤
---

# 双链路接口前缀过滤

## 拓扑与配置条件

![R1 与 R2 分别通过 GE0/0/1、GE0/0/2 互联](interface-prefix-filter.svg)

两条链路均启用 IPv6 并加入 RIPng 进程 1。R1 通告两个环回地址，过滤目标为 `2001:db8:248:100::1/128`，另一个环回地址用于确认其他路由仍可通告。

| 设备 | GE0/0/1 | GE0/0/2 | 业务环回 |
| --- | --- | --- | --- |
| R1 | `2001:db8:248::1/64` | `2001:db8:248:1::1/64` | `2001:db8:248:100::1/128`、`2001:db8:248:100::2/128` |
| R2 | `2001:db8:248::2/64` | `2001:db8:248:1::2/64` | `2001:db8:248:200::1/128` |

## 配置 RIPng

在两台设备的系统视图分别录入对应配置并提交。示例缩短了更新和超时计时器，便于观察路径收敛。

**R1**

```vortexros-config
interface GE0/0/1
 ipv6 enable
 ipv6 address 2001:db8:248::1 64
#
interface GE0/0/2
 ipv6 enable
 ipv6 address 2001:db8:248:1::1 64
#
interface LoopBack241
 ipv6 enable
 ipv6 address 2001:db8:248:100::1 128
 ipv6 address 2001:db8:248:100::2 128
#
ip ipv6-prefix RI08-DENY index 10 deny 2001:db8:248:100::1 128
ip ipv6-prefix RI08-DENY index 20 permit :: 0 less-equal 128
#
ripng 1
 maximum load-balancing 2
 network 2001:db8:248::/64
 network 2001:db8:248:1::/64
 import-route direct
 timers rip 3 20 10
#
return
```

**R2**

```vortexros-config
interface GE0/0/1
 ipv6 enable
 ipv6 address 2001:db8:248::2 64
#
interface GE0/0/2
 ipv6 enable
 ipv6 address 2001:db8:248:1::2 64
#
interface LoopBack242
 ipv6 enable
 ipv6 address 2001:db8:248:200::1 128
#
ip ipv6-prefix RI08-DENY index 10 deny 2001:db8:248:100::1 128
ip ipv6-prefix RI08-DENY index 20 permit :: 0 less-equal 128
#
ripng 1
 maximum load-balancing 2
 network 2001:db8:248::/64
 network 2001:db8:248:1::/64
 import-route direct
 timers rip 3 20 10
#
return
```

## 限制 R1 的通告接口

提交上文 R1 的完整配置后，在 R1 的 RIPng 视图添加出方向策略并提交。以下增量复用 R1 上的 `RI08-DENY` 前缀列表。

```cfg
ripng 1
 filter-policy ipv6-prefix RI08-DENY export GE0/0/1
#
return
```

在 R2 等待旧路径老化，验证目标经 GE0/0/2 学习且可以转发。

```vortexros-cli
display ripng 1 route 2001:db8:248:100::1/128
ping ipv6 -c 3 2001:db8:248:100::1
```

R2 实测只保留从 GE0/0/2 学到的路径，探测收到 3 个应答。

```text
<VortexROS> display ripng 1 route 2001:db8:248:100::1/128
RIPng Process 1 Routing Table
Destination/Mask                            Cost  NextHop                                  Interface/Source       Tag  TimeLeft
2001:db8:248:100::1/128                     2     fe80::5054:ff:fe42:1001                  GE0/0/2                0    00:19
Total Routes: 1
```

以下为同次探测的统计节选。

```text
--- 2001:db8:248:100::1 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2042ms
rtt min/avg/max/mdev = 0.657/0.873/1.291/0.295 ms
```

## 限制 R2 的接收接口

在 R1 的 RIPng 视图执行 `undo filter-policy ipv6-prefix RI08-DENY export GE0/0/1` 并提交。等待两条链路重新通告，再在已提交完整配置的 R2 上添加入方向策略并提交。以下增量复用 R2 上的 `RI08-DENY` 前缀列表。

```cfg
ripng 1
 filter-policy ipv6-prefix RI08-DENY import GE0/0/1
#
return
```

验证目标仍从 GE0/0/2 学习。临时关闭 R2 的 GE0/0/2 后，重复查询目标，待旧路径超时后应查不到该前缀。从 R2 探测 `2001:db8:248:100::2`，确认 GE0/0/1 仍接收其他路由并正常转发。

R2 关闭 GE0/0/2 后的实测回显如下。目标从路由表消失，另一个前缀仍从 GE0/0/1 学到，探测收到 3 个应答。

```text
<VortexROS> display ipv6 routing-table 2001:db8:248:100::1
Routing Table : default
         Destinations : 0         Routes : 0
```

```text
<VortexROS> display ripng 1 route 2001:db8:248:100::2/128
RIPng Process 1 Routing Table
Destination/Mask                            Cost  NextHop                                  Interface/Source       Tag  TimeLeft
2001:db8:248:100::2/128                     2     fe80::5054:ff:fe42:1000                  GE0/0/1                0    00:18
Total Routes: 1
```

## 撤销与恢复

在 R2 的 RIPng 视图执行 `undo filter-policy ipv6-prefix RI08-DENY import GE0/0/1` 并提交。待更新到达后，目标应从 GE0/0/1 重新学到。用上述路由查询和探测确认恢复，最后恢复 R2 的 GE0/0/2。

撤销后的 R2 实测回显显示新下一跳和 GE0/0/1 出接口。

```text
<VortexROS> display ripng 1 route 2001:db8:248:100::1/128
RIPng Process 1 Routing Table
Destination/Mask                            Cost  NextHop                                  Interface/Source       Tag  TimeLeft
2001:db8:248:100::1/128                     2     fe80::5054:ff:fe42:1000                  GE0/0/1                0    00:16
Total Routes: 1
```
