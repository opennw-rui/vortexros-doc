# 按区域、发布者和类型查询 OSPFv3 LSDB

## 拓扑与条件

![两台路由器通过 Ethernet0 建立点对点邻接](lsdb-selectors.svg)

两台设备的 Ethernet0 使用三层模式，在 Area 0 建立点对点邻接。两端各有一个参加 OSPFv3 的环回接口。默认 VPN 使用进程 1。Router ID 是协议的 32 位标识，与 IPv6 地址分别配置。

## 完整配置

以下为两端的 OSPFv3 业务配置。已有接口地址时不重复添加。将配置通过实际 CLI 或配置加载入口应用，分别执行 `commit`，需要重启后保留时执行 `save`。

R1：

```cfg
ospfv3 1
 router-id 73.0.0.1
#
interface Ethernet0
 ipv6 enable
 ipv6 address 2001:db8:220::1 64
 ospfv3 1 area 0
 ospfv3 network-type p2p
#
interface LoopBack248
 ipv6 enable
 ipv6 address 2001:db8:73::1 128
 ospfv3 1 area 0
#
return
```

R2：

```cfg
ospfv3 1
 router-id 73.0.0.2
#
interface Ethernet0
 ipv6 enable
 ipv6 address 2001:db8:220::fe 64
 ospfv3 1 area 0
 ospfv3 network-type p2p
#
interface LoopBack248
 ipv6 enable
 ipv6 address 2001:db8:73::2 128
 ospfv3 1 area 0
#
return
```

## 实际查询

先用 `display ospfv3 1 peer` 确认对端达到 Full，再检查双方的 Router LSA。邻接和 LSDB 分别查看，不把一条状态回显代替全部协议对象已经就绪。

以下为 R1 的真实查询节选。区域、发布者、类型及 Link State ID 同时限定对象：

```text
<VortexROS> display ospfv3 1 lsdb area 0 originate-router 73.0.0.2 router 0.0.0.0
OSPFv3 Process (1) Link State Database

Area: 0.0.0.0
Type       Link State ID   Adv Router      Age   Sequence
Rtr        0.0.0.0         73.0.0.2        9     0x80000002
Total LSAs: 1
```

改为 self-originate 后只显示本端发布的 Router LSA：

```text
<VortexROS> display ospfv3 1 lsdb area 0.0.0.0 self-originate router 0.0.0.0
OSPFv3 Process (1) Link State Database

Area: 0.0.0.0
Type       Link State ID   Adv Router      Age   Sequence
Rtr        0.0.0.0         73.0.0.1        9     0x80000002
Total LSAs: 1
```

本例没有 Area 7，查询准确返回空结果，不显示其他区域的对象：

```text
<VortexROS> display ospfv3 1 lsdb area 7 router
OSPFv3 Process (1) Link State Database
Total LSAs: 0
```

本例到对端环回地址的实测结果：

```text
<VortexROS> ping ipv6 -c 3 2001:db8:73::2
PING 2001:db8:73::2 (2001:db8:73::2) 56 data bytes
64 bytes from 2001:db8:73::2: icmp_seq=1 ttl=64 time=1.43 ms
64 bytes from 2001:db8:73::2: icmp_seq=2 ttl=64 time=0.840 ms
64 bytes from 2001:db8:73::2: icmp_seq=3 ttl=64 time=0.913 ms

--- 2001:db8:73::2 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2062ms
rtt min/avg/max/mdev = 0.840/1.059/1.426/0.260 ms
```

## 撤销与注意事项

LSDB 查询只读，无需执行 undo。撤销本例协议时，在 Ethernet0 和 LoopBack248 下执行 `undo ospfv3 1 area 0`，提交后复查邻居和远端前缀；若进程没有其他业务，再在系统视图执行 `undo ospfv3 1`。保留被其他业务引用的接口和地址。

`external` 选择 AS 作用域的外部 LSA，不与 area 组合。`nssa` 选择区域作用域的 Type-7；两者用途不同。Link State ID 是 IPv4 格式的标识，不能填 IPv6 目的地址。实测两轮查询均区分命中、排除和空结果，帮助与 Tab 也按相同作用域选择后续参数。
