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

以下是上述配置在当前版本上重新采集的稳定状态。CLI 节选只去除命令回显和提示符，动态计数、计时和会话编号以实际设备为准。

### 操作前

**R1**

```text
<VortexROS> display bgp peer
BGP local router ID : 198.51.100.1
 Local AS number : 64512
 Total number of peers : 1                 Peers in established state : 1

  Peer            V          AS  MsgRcvd  MsgSent  OutQ  Up/Down       State       PrefRcv
  192.0.2.2       4       64513        5        5     0  00:00:01      Established       1
```

**R1**

```text
<VortexROS> display health
Health state              : ready
Running/Actual generation : 7/7
Reconcile state           : in-sync
VPP API state             : connected
Interface dataplane owner : vpp
Takeover phase            : complete
Active alarms             : 0
Foundation recovery       : ready
Routing recovery          : ready
Services recovery         : ready
```

**R2**

```text
<VortexROS> display bgp peer
BGP local router ID : 198.51.100.2
 Local AS number : 64513
 Total number of peers : 1                 Peers in established state : 1

  Peer            V          AS  MsgRcvd  MsgSent  OutQ  Up/Down       State       PrefRcv
  192.0.2.1       4       64512        5        5     0  00:00:02      Established       1
```

**R2**

```text
<VortexROS> display health
Health state              : ready
Running/Actual generation : 6/6
Reconcile state           : in-sync
VPP API state             : connected
Interface dataplane owner : vpp
Takeover phase            : complete
Active alarms             : 0
Foundation recovery       : ready
Routing recovery          : ready
Services recovery         : ready
```

**R1**

```text
<VortexROS> ping -c 3 198.51.100.2
PING 198.51.100.2 (198.51.100.2) 56(84) bytes of data.
64 bytes from 198.51.100.2: icmp_seq=1 ttl=64 time=1.03 ms
64 bytes from 198.51.100.2: icmp_seq=2 ttl=64 time=1.01 ms
64 bytes from 198.51.100.2: icmp_seq=3 ttl=64 time=0.661 ms

--- 198.51.100.2 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2003ms
rtt min/avg/max/mdev = 0.661/0.901/1.032/0.170 ms
```

### 恢复后

**R1**

```text
<VortexROS> reset service bgp
Warning: The BGP routing service will restart and all BGP sessions will be reset. Continue? [Y/N]:
```

**R1**

```text
<VortexROS> y
Info: bgp routing service restarted; Running configuration re-applied and verified.
```

**R1**

```text
<VortexROS> display bgp peer
BGP local router ID : 198.51.100.1
 Local AS number : 64512
 Total number of peers : 1                 Peers in established state : 1

  Peer            V          AS  MsgRcvd  MsgSent  OutQ  Up/Down       State       PrefRcv
  192.0.2.2       4       64513        5        5     0  00:00:03      Established       1
```

**R1**

```text
<VortexROS> display health
Health state              : ready
Running/Actual generation : 7/7
Reconcile state           : in-sync
VPP API state             : connected
Interface dataplane owner : vpp
Takeover phase            : complete
Active alarms             : 0
Foundation recovery       : ready
Routing recovery          : ready
Services recovery         : ready
```

**R1**

```text
<VortexROS> display service verbose
Managed service status:
  Name          Configured  Running  Ready  Converged  Version
  ------------  ----------  -------  -----  ---------  ----------------
  vpp           yes         yes      yes    yes        v26.10.11-release
    generation: 1  detail: API socket ready
    last restart: 2026-11-29 15:22:47 (supervisor recovery)
  frrouting     yes         yes      yes    yes        FRRouting 10.7.1
    generation: 7  detail: vortexros pathspace: base and dynamic protocol services ready
  watchfrr      yes         yes      yes    yes        FRRouting 10.7.1
    generation: 0  detail: managed FRR pathspace vortexros
  mgmtd         yes         yes      yes    yes        FRRouting 10.7.1
    generation: 0  detail: managed FRR pathspace vortexros
  zebra         yes         yes      yes    yes        FRRouting 10.7.1
    generation: 0  detail: managed FRR pathspace vortexros
  staticd       yes         yes      yes    yes        FRRouting 10.7.1
    generation: 0  detail: managed FRR pathspace vortexros
  bgpd          yes         yes      yes    yes        FRRouting 10.7.1
    generation: 0  detail: managed FRR pathspace vortexros
  bfdd          yes         yes      yes    yes        FRRouting 10.7.1
    generation: 0  detail: managed FRR pathspace vortexros
  ospfd         yes         yes      yes    yes        FRRouting 10.7.1
    generation: 0  detail: managed FRR pathspace vortexros
  ospf6d        yes         yes      yes    yes        FRRouting 10.7.1
    generation: 0  detail: managed FRR pathspace vortexros
  ripd          yes         yes      yes    yes        FRRouting 10.7.1
    generation: 0  detail: managed FRR pathspace vortexros
  ripngd        yes         yes      yes    yes        FRRouting 10.7.1
    generation: 0  detail: managed FRR pathspace vortexros
  isisd         yes         yes      yes    yes        FRRouting 10.7.1
    generation: 0  detail: managed FRR pathspace vortexros
---more---            ldpd          yes         yes      yes    yes        FRRouting 10.7.1
    generation: 0  detail: managed FRR pathspace vortexros
  vrrpd         yes         yes      yes    yes        FRRouting 10.7.1
    generation: 0  detail: managed FRR pathspace vortexros
  route-zapi    yes         yes      yes    yes        ZAPI/6
    generation: 0  detail: ready=yes connected=yes generation=1795965778811850177 routes=0 installed_routes=0 installed_events=0 removed_events=0 failed_events=0 suppressed_events=0 path_failures=0 repairs=0 add_ok=0 add_failed=0 delete_ok=0 delete_failed=0 route_failures=0 content_hash=0 static_routes=0 static_content_hash=7524134099419615347 group_routes=0 group_content_hash=7524134099419615347 delete_retry_queue=0 delete_retry_failed=0 delete_retry_dropped=0 failure_detail_limit=128 add_retry_queue=0 add_retry_inflight=0 owner_recovery=no owner_pending=0 owner_epoch=8 staged=no staged_confirmed=no staged_routes=0 staged_failures=0 staged_content_hash=7524134099419615347 publication_in_doubt=no result=success busy=no fib_ready=yes fib_generation=50 fib_routes=4 fib_state=ready fib_invalidations=0 fib_error=- error=-
  switchd       yes         yes      yes    yes        switchd/1
    generation: 0  detail: control socket ready

BGP TCP listener protection:
  Mode: strict  State: installed/verified  IPv4 peers: 1  IPv6 peers: 0  Dropped: 0

Daemon module readiness:
  bgp-guard-monitor        ready
  svcwatch                 ready
  device-secrets           ready
  linux-persistence        ready
  bootstrap                ready
  devicecaps               ready
  interface-events         ready
  ifsync                   ready
  route-group-refresh      ready
  reconcile                ready
  snmp-runtime             ready
  virtual-runtime-controller ready
  operstate                ready
  interface-rate-sampler   ready
  local-accounts           ready
  ntp                      ready
  rpc                      ready
---more---            vppwatch                 ready

Interface dataplane ownership: vpp (phase: complete)
```

**R2**

```text
<VortexROS> display bgp peer
BGP local router ID : 198.51.100.2
 Local AS number : 64513
 Total number of peers : 1                 Peers in established state : 1

  Peer            V          AS  MsgRcvd  MsgSent  OutQ  Up/Down       State       PrefRcv
  192.0.2.1       4       64512       10       11     0  00:00:05      Established       1
```

**R2**

```text
<VortexROS> display health
Health state              : ready
Running/Actual generation : 6/6
Reconcile state           : in-sync
VPP API state             : connected
Interface dataplane owner : vpp
Takeover phase            : complete
Active alarms             : 0
Foundation recovery       : ready
Routing recovery          : ready
Services recovery         : ready
```

**R2**

```text
<VortexROS> display service verbose
Managed service status:
  Name          Configured  Running  Ready  Converged  Version
  ------------  ----------  -------  -----  ---------  ----------------
  vpp           yes         yes      yes    yes        v26.10.11-release
    generation: 1  detail: API socket ready
    last restart: 2026-11-29 15:22:47 (supervisor recovery)
  frrouting     yes         yes      yes    yes        FRRouting 10.7.1
    generation: 6  detail: vortexros pathspace: base and dynamic protocol services ready
  watchfrr      yes         yes      yes    yes        FRRouting 10.7.1
    generation: 0  detail: managed FRR pathspace vortexros
  mgmtd         yes         yes      yes    yes        FRRouting 10.7.1
    generation: 0  detail: managed FRR pathspace vortexros
  zebra         yes         yes      yes    yes        FRRouting 10.7.1
    generation: 0  detail: managed FRR pathspace vortexros
  staticd       yes         yes      yes    yes        FRRouting 10.7.1
    generation: 0  detail: managed FRR pathspace vortexros
  bgpd          yes         yes      yes    yes        FRRouting 10.7.1
    generation: 0  detail: managed FRR pathspace vortexros
  bfdd          yes         yes      yes    yes        FRRouting 10.7.1
    generation: 0  detail: managed FRR pathspace vortexros
  ospfd         yes         yes      yes    yes        FRRouting 10.7.1
    generation: 0  detail: managed FRR pathspace vortexros
  ospf6d        yes         yes      yes    yes        FRRouting 10.7.1
    generation: 0  detail: managed FRR pathspace vortexros
  ripd          yes         yes      yes    yes        FRRouting 10.7.1
    generation: 0  detail: managed FRR pathspace vortexros
  ripngd        yes         yes      yes    yes        FRRouting 10.7.1
    generation: 0  detail: managed FRR pathspace vortexros
  isisd         yes         yes      yes    yes        FRRouting 10.7.1
    generation: 0  detail: managed FRR pathspace vortexros
---more---            ldpd          yes         yes      yes    yes        FRRouting 10.7.1
    generation: 0  detail: managed FRR pathspace vortexros
  vrrpd         yes         yes      yes    yes        FRRouting 10.7.1
    generation: 0  detail: managed FRR pathspace vortexros
  route-zapi    yes         yes      yes    yes        ZAPI/6
    generation: 0  detail: ready=yes connected=yes generation=1795965779662441717 routes=0 installed_routes=0 installed_events=0 removed_events=0 failed_events=0 suppressed_events=0 path_failures=0 repairs=0 add_ok=0 add_failed=0 delete_ok=0 delete_failed=0 route_failures=0 content_hash=0 static_routes=0 static_content_hash=7524134099419615347 group_routes=0 group_content_hash=7524134099419615347 delete_retry_queue=0 delete_retry_failed=0 delete_retry_dropped=0 failure_detail_limit=128 add_retry_queue=0 add_retry_inflight=0 owner_recovery=no owner_pending=0 owner_epoch=8 staged=no staged_confirmed=no staged_routes=0 staged_failures=0 staged_content_hash=7524134099419615347 publication_in_doubt=no result=success busy=no fib_ready=yes fib_generation=49 fib_routes=4 fib_state=ready fib_invalidations=0 fib_error=- error=-
  switchd       yes         yes      yes    yes        switchd/1
    generation: 0  detail: control socket ready

BGP TCP listener protection:
  Mode: strict  State: installed/verified  IPv4 peers: 1  IPv6 peers: 0  Dropped: 0

Daemon module readiness:
  bgp-guard-monitor        ready
  svcwatch                 ready
  device-secrets           ready
  linux-persistence        ready
  bootstrap                ready
  devicecaps               ready
  interface-events         ready
  ifsync                   ready
  route-group-refresh      ready
  reconcile                ready
  snmp-runtime             ready
  virtual-runtime-controller ready
  operstate                ready
  interface-rate-sampler   ready
  local-accounts           ready
  ntp                      ready
  rpc                      ready
---more---            vppwatch                 ready

Interface dataplane ownership: vpp (phase: complete)
```

**R1**

```text
<VortexROS> ping -c 3 198.51.100.2
PING 198.51.100.2 (198.51.100.2) 56(84) bytes of data.
64 bytes from 198.51.100.2: icmp_seq=1 ttl=64 time=0.719 ms
64 bytes from 198.51.100.2: icmp_seq=2 ttl=64 time=0.791 ms
64 bytes from 198.51.100.2: icmp_seq=3 ttl=64 time=0.782 ms

--- 198.51.100.2 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2027ms
rtt min/avg/max/mdev = 0.719/0.764/0.791/0.032 ms
```

**R2**

```text
<VortexROS> ping -c 3 198.51.100.1
PING 198.51.100.1 (198.51.100.1) 56(84) bytes of data.
64 bytes from 198.51.100.1: icmp_seq=1 ttl=64 time=0.721 ms
64 bytes from 198.51.100.1: icmp_seq=2 ttl=64 time=0.772 ms
64 bytes from 198.51.100.1: icmp_seq=3 ttl=64 time=0.634 ms

--- 198.51.100.1 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2044ms
rtt min/avg/max/mdev = 0.634/0.709/0.772/0.056 ms
```

## 注意事项

本次结果同时包含两端 Established、整机 Health ready 与双向业务探测。真实维护还要核对实际使用的 VPN、隧道和网关；服务恢复会中断相关会话，不作为每次提交配置后的例行动作。
