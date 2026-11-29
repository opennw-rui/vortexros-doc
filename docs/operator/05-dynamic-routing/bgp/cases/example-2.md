---
nav_title: 邻居组与 TCP MD5 认证
---

# 邻居组与 TCP MD5 认证

## 拓扑与配置条件

![R1 与 R2 的设备互联](example-2.svg)

Ethernet0 直连两个不同 AS。组配置认证，成员继承；双方的共享密钥必须一致。示例口令应替换。已完成[数据面激活](../../../../installation/05-vpp-startup.md)，两端使用独立 Console 管理；不要把正在使用的管理接口加入本例聚合或桥域。

## 完整配置

分别在系统视图录入以下配置，执行 `commit`、`return`，验证后再 `save`。

**R1**

```vortexros-config
interface Ethernet0
 ip address 192.0.2.1 255.255.255.0
 ipv6 enable
 ipv6 address 2001:db8:12::1 64
#
interface LoopBack0
 ip address 198.51.100.1 255.255.255.255
#
bgp 64512
 router-id 198.51.100.1
 group TRANSIT external
 peer TRANSIT as-number 64513
 peer TRANSIT password simple Example-BGP-2026
 peer 192.0.2.2 group TRANSIT
 ipv4-family unicast
  peer TRANSIT enable
  network 198.51.100.1 255.255.255.255
#
return
```

**R2**

```vortexros-config
interface Ethernet0
 ip address 192.0.2.2 255.255.255.0
 ipv6 enable
 ipv6 address 2001:db8:12::2 64
#
interface LoopBack0
 ip address 198.51.100.2 255.255.255.255
#
bgp 64513
 router-id 198.51.100.2
 group TRANSIT external
 peer TRANSIT as-number 64512
 peer TRANSIT password simple Example-BGP-2026
 peer 192.0.2.1 group TRANSIT
 ipv4-family unicast
  peer TRANSIT enable
  network 198.51.100.2 255.255.255.255
#
return
```

## Display 与业务实测结果

以下节选来自上述配置的 integrated-r20 实测。端口与地址未替换，动态计时和计数以自己的设备为准。

**R1**

```text
<VortexROS> ping -c 3 198.51.100.2
PING 198.51.100.2 (198.51.100.2) 56(84) bytes of data.
64 bytes from 198.51.100.2: icmp_seq=1 ttl=64 time=0.995 ms
64 bytes from 198.51.100.2: icmp_seq=2 ttl=64 time=0.717 ms
64 bytes from 198.51.100.2: icmp_seq=3 ttl=64 time=0.707 ms

--- 198.51.100.2 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2057ms
rtt min/avg/max/mdev = 0.707/0.806/0.995/0.133 ms
```

**R2**

```text
<VortexROS> ping -c 3 198.51.100.1
PING 198.51.100.1 (198.51.100.1) 56(84) bytes of data.
64 bytes from 198.51.100.1: icmp_seq=1 ttl=64 time=0.817 ms
64 bytes from 198.51.100.1: icmp_seq=2 ttl=64 time=0.624 ms
64 bytes from 198.51.100.1: icmp_seq=3 ttl=64 time=0.776 ms

--- 198.51.100.1 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2055ms
rtt min/avg/max/mdev = 0.624/0.739/0.817/0.083 ms
```

**R1**

```text
<VortexROS> display bgp group
BGP Peer-group Information
Peer-group       Type       Remote AS    Members  Address Family
TRANSIT          external   64513        1        IPv4 Unicast
  192.0.2.2      Established
```

**R1**

```text
<VortexROS> display bgp peer
BGP local router ID : 198.51.100.1
 Local AS number : 64512
 Total number of peers : 1                 Peers in established state : 1

  Peer            V          AS  MsgRcvd  MsgSent  OutQ  Up/Down       State       PrefRcv
  192.0.2.2       4       64513        5        5     0  00:00:19      Established       1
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

**R2**

```text
<VortexROS> display bgp group
BGP Peer-group Information
Peer-group       Type       Remote AS    Members  Address Family
TRANSIT          external   64512        1        IPv4 Unicast
  192.0.2.1      Established
```

**R2**

```text
<VortexROS> display bgp peer
BGP local router ID : 198.51.100.2
 Local AS number : 64513
 Total number of peers : 1                 Peers in established state : 1

  Peer            V          AS  MsgRcvd  MsgSent  OutQ  Up/Down       State       PrefRcv
  192.0.2.1       4       64512        5        5     0  00:00:22      Established       1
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

## 撤销与注意事项

撤销本例协议或接口功能后提交，重新查询同一邻居、路由或地址。先解除仍在引用的对象，再删除接口或 VPN。不要用进程已运行替代路由和实际业务验证。
