---
nav_title: 双节点 OSPFv3 发布 IPv6 环回
---


# 双节点 OSPFv3 发布 IPv6 环回

## 拓扑

![R1、R2 的设备互联](example-2.svg)

## 配置条件

准备 IPv6 上联、非重复的 Router ID 和两端相同的区域。

R1 和 R2 以 Ethernet0 直连，分别使用 2001:db8:12::1/64 和 ::2/64。两端在同一区域发布不同的 IPv6 环回。

## 配置步骤

两台设备分别在系统视图录入各自的配置片段，退出功能视图后提交。

**R1**

```vortexros-config
ospfv3 1 router-id 198.51.100.1
 area 0.0.0.0
#
interface Ethernet 0
 ipv6 enable
 ipv6 address 2001:db8:12::1 64
 ospfv3 1 area 0.0.0.0
#
interface LoopBack 0
 ipv6 enable
 ipv6 address 2001:db8:1::1 128
 ospfv3 1 area 0.0.0.0
#
return
```

**R2**

```vortexros-config
ospfv3 1 router-id 198.51.100.2
 area 0.0.0.0
#
interface Ethernet 0
 ipv6 enable
 ipv6 address 2001:db8:12::2 64
 ospfv3 1 area 0.0.0.0
#
interface LoopBack 0
 ipv6 enable
 ipv6 address 2001:db8:2::1 128
 ospfv3 1 area 0.0.0.0
#
return
```

## 验证方法

```vortexros-cli
display ospfv3 1 peer brief
display ospfv3 1 routing
display ipv6 routing-table
```

两端均看到对方 Router ID，邻接为 Full。R1 应学到 2001:db8:2::1/128，下一跳通常为对端链路本地地址。用 IPv6 ping 验证远端环回。




## 对应配置的实测结果

以下是上述配置在当前版本上重新采集的稳定状态。CLI 节选只去除命令回显和提示符，动态计数、计时和会话编号以实际设备为准。

### 配置后

**R1**

```text
<VortexROS> display ospfv3 1 peer brief
OSPFv3 Process (1)

Neighbor ID     Pri  State          Dead Time  Interface
198.51.100.2    1    Full/DR        00:00:37   Ethernet0
```

**R1**

```text
<VortexROS> display ipv6 routing-table 2001:db8:2::1 128
Routing Table : default
         Destinations : 1         Routes : 1

Destination  : 2001:db8:2::1                           PrefixLength : 128
NextHop      : fe80::5054:ff:fe56:100                  Preference   : 10
Cost         : 20                                      Protocol     : OSPF
RelayNextHop : fe80::5054:ff:fe56:100                  Flags        : D
Interface    : Ethernet0                               VPN-Instance : default
```

**R1**

```text
<VortexROS> ping ipv6 -c 3 2001:db8:2::1
PING 2001:db8:2::1 (2001:db8:2::1) 56 data bytes
64 bytes from 2001:db8:2::1: icmp_seq=1 ttl=64 time=1.20 ms
64 bytes from 2001:db8:2::1: icmp_seq=2 ttl=64 time=0.682 ms
64 bytes from 2001:db8:2::1: icmp_seq=3 ttl=64 time=0.838 ms

--- 2001:db8:2::1 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2020ms
rtt min/avg/max/mdev = 0.682/0.906/1.199/0.216 ms
```

**R1**

```text
<VortexROS> display ospfv3 1 routing
OSPFv3 Process (1) Routing Table
Destination/Prefix                          Type         NextHop                                  Interface
2001:db8:1::1/128                           IA           ::                                       LoopBack0
2001:db8:2::1/128                           IA           fe80::5054:ff:fe56:100                   Ethernet0
2001:db8:12::/64                            IA           ::                                       Ethernet0
Total Routes: 3
```

**R2**

```text
<VortexROS> display ospfv3 1 peer brief
OSPFv3 Process (1)

Neighbor ID     Pri  State          Dead Time  Interface
198.51.100.1    1    Full/BDR       00:00:35   Ethernet0
```

**R2**

```text
<VortexROS> display ipv6 routing-table 2001:db8:1::1 128
Routing Table : default
         Destinations : 1         Routes : 1

Destination  : 2001:db8:1::1                           PrefixLength : 128
NextHop      : fe80::5054:ff:fe56:0                    Preference   : 10
Cost         : 20                                      Protocol     : OSPF
RelayNextHop : fe80::5054:ff:fe56:0                    Flags        : D
Interface    : Ethernet0                               VPN-Instance : default
```

**R2**

```text
<VortexROS> ping ipv6 -c 3 2001:db8:1::1
PING 2001:db8:1::1 (2001:db8:1::1) 56 data bytes
64 bytes from 2001:db8:1::1: icmp_seq=1 ttl=64 time=1.14 ms
64 bytes from 2001:db8:1::1: icmp_seq=2 ttl=64 time=0.724 ms
64 bytes from 2001:db8:1::1: icmp_seq=3 ttl=64 time=0.713 ms

--- 2001:db8:1::1 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2009ms
rtt min/avg/max/mdev = 0.713/0.858/1.137/0.197 ms
```

**R2**

```text
<VortexROS> display ospfv3 1 routing
OSPFv3 Process (1) Routing Table
Destination/Prefix                          Type         NextHop                                  Interface
2001:db8:1::1/128                           IA           fe80::5054:ff:fe56:0                     Ethernet0
2001:db8:2::1/128                           IA           ::                                       LoopBack0
2001:db8:12::/64                            IA           ::                                       Ethernet0
Total Routes: 3
```

## 撤销与复查

在同一拓扑撤销本例进程或接口上的协议引用后提交，重新查询远端路由与实际业务。需要保留连通性时先准备其他路由；接口或 VPN 仍被其他业务引用时，不随协议一起删除。
