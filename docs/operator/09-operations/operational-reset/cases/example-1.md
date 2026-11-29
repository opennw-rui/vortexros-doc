---
nav_title: 恢复 BGP 并核对邻居和业务
---

# 恢复 BGP 并核对邻居和业务

## 拓扑与配置条件

![R1与R2直连并发布业务环回](example-1.svg)

先使用独立 Console 管理，确保重启服务不会失去唯一的操作入口。两端由Ethernet0直连，BGP发布各自的业务LoopBack0。恢复命令会中断对应服务，维护前确认当前配置已保存。

## 完整基线配置

分别在系统视图录入以下配置并提交。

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

## 操作与实测结果

以下是在 integrated-r20 中采集的实际结果。先确认初始邻居和业务正常，再执行最小范围的服务恢复操作。

### 操作前

```text
<VortexROS> display bgp peer
BGP local router ID : 198.51.100.1
 Local AS number : 64512
 Total number of peers : 1                 Peers in established state : 1

  Peer            V          AS  MsgRcvd  MsgSent  OutQ  Up/Down       State       PrefRcv
  192.0.2.2       4       64513        5        5     0  00:00:01      Established       1
```

```text
<VortexROS> display health
Health state              : not-ready
Running/Actual generation : 31/31
Reconcile state           : in-sync
VPP API state             : connected
Interface dataplane owner : vpp
Takeover phase            : complete
Active alarms             : 0
Foundation recovery       : ready
Routing recovery          : not-ready
Services recovery         : not-ready
```

```text
<VortexROS> ping -c 3 198.51.100.2
PING 198.51.100.2 (198.51.100.2) 56(84) bytes of data.
64 bytes from 198.51.100.2: icmp_seq=1 ttl=64 time=0.662 ms
64 bytes from 198.51.100.2: icmp_seq=2 ttl=64 time=0.516 ms
64 bytes from 198.51.100.2: icmp_seq=3 ttl=64 time=0.646 ms

--- 198.51.100.2 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2048ms
rtt min/avg/max/mdev = 0.516/0.608/0.662/0.065 ms
```

### 操作后

```text
<VortexROS> reset service bgp
Warning: The BGP routing service will restart and all BGP sessions will be reset. Continue? [Y/N]:
Info: bgp routing service restarted; Running configuration re-applied and verified.
```

```text
<VortexROS> display bgp peer
BGP local router ID : 198.51.100.1
 Local AS number : 64512
 Total number of peers : 1                 Peers in established state : 1

  Peer            V          AS  MsgRcvd  MsgSent  OutQ  Up/Down       State       PrefRcv
  192.0.2.2       4       64513        5        5     0  00:00:02      Established       1
```

```text
<VortexROS> display health
Health state              : not-ready
Running/Actual generation : 31/31
Reconcile state           : in-sync
VPP API state             : connected
Interface dataplane owner : vpp
Takeover phase            : complete
Active alarms             : 0
Foundation recovery       : ready
Routing recovery          : not-ready
Services recovery         : not-ready
```

```text
<VortexROS> ping -c 3 198.51.100.2
PING 198.51.100.2 (198.51.100.2) 56(84) bytes of data.
64 bytes from 198.51.100.2: icmp_seq=1 ttl=64 time=0.742 ms
64 bytes from 198.51.100.2: icmp_seq=2 ttl=64 time=0.646 ms
64 bytes from 198.51.100.2: icmp_seq=3 ttl=64 time=0.618 ms

--- 198.51.100.2 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2030ms
rtt min/avg/max/mdev = 0.618/0.668/0.742/0.053 ms
```

## 注意事项

服务启动不等于邻居和转发已经恢复。本例同时确认BGP重新 Established、健康状态和远端业务探测。真实维护还应重查设备实际使用的VPN、隧道或网关。不要把重启服务当作每次配置后必须执行的步骤。
