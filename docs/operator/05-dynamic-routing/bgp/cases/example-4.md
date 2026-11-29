---
nav_title: 直连 eBGP 双向发布环回地址
---


# 直连 eBGP 双向发布环回地址

## 拓扑

![R1、R2 的设备互联](example-4.svg)

## 配置条件

确保邻居地址可达，规划两端 AS、Router ID 以及要交换的前缀。部署应用策略前检查现有会话。

R1 AS 64512 和 R2 AS 64513 通过 Ethernet0 的 192.0.2.0/24 直连。各自只发布本机 LoopBack0 的 /32。

## 配置步骤

两台设备分别在系统视图录入各自的配置片段，退出功能视图后提交。

**R1**

```vortexros-config
interface Ethernet 0
 ip address 192.0.2.1 255.255.255.0
#
interface LoopBack 0
 ip address 198.51.100.1 255.255.255.255
#
bgp 64512
 router-id 198.51.100.1
 peer 192.0.2.2 as-number 64513
 ipv4-family unicast
  peer 192.0.2.2 enable
  network 198.51.100.1 255.255.255.255
#
return
```

**R2**

```vortexros-config
interface Ethernet 0
 ip address 192.0.2.2 255.255.255.0
#
interface LoopBack 0
 ip address 198.51.100.2 255.255.255.255
#
bgp 64513
 router-id 198.51.100.2
 peer 192.0.2.1 as-number 64512
 ipv4-family unicast
  peer 192.0.2.1 enable
  network 198.51.100.2 255.255.255.255
#
return
```

## 验证方法

```vortexros-cli
display bgp peer
display bgp routing-table
display ip routing-table protocol bgp
```

两端邻居均为 Established。R1 的远端 198.51.100.2/32 下一跳应为 192.0.2.2，AS 路径应含 64513。R2 可观察反向结果。各自从环回发起对端测试。

## 对应配置的实测结果

以下节选对应上面两台设备的配置，使用 VortexROS 0.1.0-dev（integrated-r20）。地址与端口未作替换；时间、计数和动态学习结果会随实际环境变化。

**R1**

```text
<VortexROS> display bgp peer
BGP local router ID : 198.51.100.1
 Local AS number : 64512
 Total number of peers : 1                 Peers in established state : 1

  Peer            V          AS  MsgRcvd  MsgSent  OutQ  Up/Down       State       PrefRcv
  192.0.2.2       4       64513        5        5     0  00:00:09      Established       1
```

**R1**

```text
<VortexROS> display bgp routing-table
BGP Local router ID is 198.51.100.1
 Status codes: * - valid, > - best, d - damped, x - best external, a - add path,
               h - history, i - internal, s - suppressed, S - stale
 Origin codes: i - IGP, e - EGP, ? - incomplete

     Network            NextHop             MED     LocPrf Path/Ogn
 *>  198.51.100.1/32    0.0.0.0               0            i
 *>  198.51.100.2/32    192.0.2.2             0            64513 i

 Total Number of Routes: 2
```

**R1**

```text
<VortexROS> display ip routing-table protocol bgp
Route Flags: R - relay, D - download to fib, T - nexthop VPN instance, B - black hole route
-----------------------------------------------------------------------------------------------
Routing Table : default
         Destinations : 1        Routes : 1        Configured Routes : 1

BGP routing table status : <Active>
         Destinations : 1        Routes : 1

Destination/Mask   Proto   Pre  Cost    Flags  NextHop          Interface       VPN-Instance

 198.51.100.2/32   BGP     254  0         D    192.0.2.2        Ethernet0       default
```

**R2**

```text
<VortexROS> display bgp peer
BGP local router ID : 198.51.100.2
 Local AS number : 64513
 Total number of peers : 1                 Peers in established state : 1

  Peer            V          AS  MsgRcvd  MsgSent  OutQ  Up/Down       State       PrefRcv
  192.0.2.1       4       64512        5        5     0  00:00:11      Established       1
```

**R2**

```text
<VortexROS> display bgp routing-table
BGP Local router ID is 198.51.100.2
 Status codes: * - valid, > - best, d - damped, x - best external, a - add path,
               h - history, i - internal, s - suppressed, S - stale
 Origin codes: i - IGP, e - EGP, ? - incomplete

     Network            NextHop             MED     LocPrf Path/Ogn
 *>  198.51.100.1/32    192.0.2.1             0            64512 i
 *>  198.51.100.2/32    0.0.0.0               0            i

 Total Number of Routes: 2
```

**R2**

```text
<VortexROS> display ip routing-table protocol bgp
Route Flags: R - relay, D - download to fib, T - nexthop VPN instance, B - black hole route
-----------------------------------------------------------------------------------------------
Routing Table : default
         Destinations : 1        Routes : 1        Configured Routes : 1

BGP routing table status : <Active>
         Destinations : 1        Routes : 1

Destination/Mask   Proto   Pre  Cost    Flags  NextHop          Interface       VPN-Instance

 198.51.100.1/32   BGP     254  0         D    192.0.2.1        Ethernet0       default
```

**R1**

```text
<VortexROS> ping -c 3 198.51.100.2
PING 198.51.100.2 (198.51.100.2) 56(84) bytes of data.
64 bytes from 198.51.100.2: icmp_seq=1 ttl=64 time=0.603 ms
64 bytes from 198.51.100.2: icmp_seq=2 ttl=64 time=0.787 ms
64 bytes from 198.51.100.2: icmp_seq=3 ttl=64 time=0.703 ms

--- 198.51.100.2 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2061ms
rtt min/avg/max/mdev = 0.603/0.697/0.787/0.075 ms
```

**R2**

```text
<VortexROS> ping -c 3 198.51.100.1
PING 198.51.100.1 (198.51.100.1) 56(84) bytes of data.
64 bytes from 198.51.100.1: icmp_seq=1 ttl=64 time=1.82 ms
64 bytes from 198.51.100.1: icmp_seq=2 ttl=64 time=0.955 ms
64 bytes from 198.51.100.1: icmp_seq=3 ttl=64 time=0.661 ms

--- 198.51.100.1 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2003ms
rtt min/avg/max/mdev = 0.661/1.144/1.816/0.490 ms
```
