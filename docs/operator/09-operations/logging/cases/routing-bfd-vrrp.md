# 路由、BFD 与双栈 VRRP 的状态日志

## 拓扑与配置条件

![路由、BFD 与双栈 VRRP 的状态日志](routing-bfd-vrrp.svg)

R1 与 R2 的 GE0/0/1 直连，同时建立 OSPF、OSPFv3、BFD 和双栈 VRRP，R1 优先级为 120，R2 为 100。两台设备各用独立控制台。本例通过关闭接口观察协议状态和日志。

## 完整配置与操作

**R1**：
```vortexros-config
bfd
ospf 1 router-id 192.0.2.1
 area 0.0.0.0
#
ospfv3 1 router-id 192.0.2.1
 area 0.0.0.0
#
interface GE0/0/1
 ip address 192.0.2.1 24
 ipv6 enable
 ipv6 address 2001:db8:10::1 64
 ospf enable 1 area 0.0.0.0
 ospf network-type p2p
 ospf bfd enable
 ospfv3 1 area 0.0.0.0
 ospfv3 network-type p2p
 ospfv3 bfd enable
 ospfv3 bfd min-tx-interval 300 min-rx-interval 300
 vrrp vrid 31 virtual-ip 192.0.2.254
 vrrp vrid 31 priority 120
 vrrp6 vrid 31 virtual-ip fe80::31
 vrrp6 vrid 31 virtual-ip 2001:db8:10::fe
 vrrp6 vrid 31 priority 120
#
return
```
**R2**：
```vortexros-config
bfd
ospf 1 router-id 192.0.2.2
 area 0.0.0.0
#
ospfv3 1 router-id 192.0.2.2
 area 0.0.0.0
#
interface GE0/0/1
 ip address 192.0.2.2 24
 ipv6 enable
 ipv6 address 2001:db8:10::2 64
 ospf enable 1 area 0.0.0.0
 ospf network-type p2p
 ospf bfd enable
 ospfv3 1 area 0.0.0.0
 ospfv3 network-type p2p
 ospfv3 bfd enable
 ospfv3 bfd min-tx-interval 300 min-rx-interval 300
 vrrp vrid 31 virtual-ip 192.0.2.254
 vrrp6 vrid 31 virtual-ip fe80::31
 vrrp6 vrid 31 virtual-ip 2001:db8:10::fe
#
return
```
分别提交。稳定后，在 R1 GE0/0/1 执行 `shutdown` 并提交，查询 R2 接管；随后 R1 `undo shutdown` 并提交，查询邻接与主设备恢复。

## 实测结果


### 协议稳定 · R1

OSPFv3 简表在 `Neighbor ID` 后显示 `State`。BFD 检测时间见 `display bfd session all` 的 `Detect(ms)`，控制报文收发数见 `display bfd statistics`。

```text
<VortexROS> display ospfv3 peer
OSPFv3 Process 1 with Router ID 192.0.2.1
 VPN-Instance : default
----------------------------------------------------------------------------------------------------
 Area Id         Pri   State Duration  Dead Time       Interface         Neighbor ID      State

 0.0.0.0         1     00:00:13        00:00:37        GE0/0/1           192.0.2.2        Full/PointToPoint
----------------------------------------------------------------------------------------------------
 Total Peer(s):     1
```

```text
<VortexROS> display bfd session all
BFD Session Brief Information
-------------------------------------------------------------------------------------------------------------------------------
Name     Peer                     Local       Remote      VPN      Interface  Mode        Tx(ms)    Rx(ms)    Detect(ms)  State
dynamic  192.0.2.2                1116328945  1116328945  default  GE0/0/1    Single-hop  1000      1000      3000        Up
dynamic  fe80::5054:ff:fe42:1100  4153259302  4153259302  default  GE0/0/1    Single-hop  300       300       900         Up
-------------------------------------------------------------------------------------------------------------------------------
Total session(s): 2
```

```text
<VortexROS> display vrrp6
Ethernet0 | Virtual Router 31
    State          : Master
    Version        : v3
    Virtual IP     : fe80::31, 2001:db8:10::fe
    Master IP      : fe80::282b:da2b:8979:a42a
    MasterPriority : 120
    PriorityRun    : 120
    PriorityConfig : 120
    Preempt        : YES   Delay Time : 0 s
    TimerRun       : 1 s
    TimerConfig    : 1 s
    Virtual MAC    : 0000-5e00-021f
    Config type    : normal-vrrp
    Gateway status : Ready
```

```text
<VortexROS> display logbuffer service frr last 40
19:53:20.721+00:00 NOTICE frr/bfd BFD_SESSION_STATE -- Session-Change: [mhop:no peer:fe80::5054:ff:fe56:100 local:fe80::5054:ff:fe56:0 vrf:default ifname:Ethernet0] init -> up
19:53:19.501+00:00 NOTICE frr/bfd BFD_SESSION_STATE -- Session-Change: [mhop:no peer:192.0.2.2 local:192.0.2.1 vrf:default ifname:Ethernet0] init -> up
19:53:18.820+00:00 NOTICE frr/ospfv3 OSPF_NEIGHBOR_STATE -- AdjChg: Nbr 192.0.2.2(default) on 192.0.2.2%Ethernet0: ExChange -> Full (ExchangeDone)
19:52:53.632+00:00 NOTICE frr/bfd BFD_SESSION_STATE -- Session-Change: [mhop:no peer:192.0.2.2 local:192.0.2.1 vrf:default ifname:Ethernet0] up -> down reason:control-expired
19:52:52.843+00:00 WARN frr/vrrp SERVICE_MESSAGE -- [P485H-A79BW] [CORE] [VRID 31] [IPv6] Refusing to start Virtual Router: Already running
19:52:52.842+00:00 WARN frr/vrrp SERVICE_MESSAGE -- [P485H-A79BW] [CORE] [VRID 31] [IPv4] Refusing to start Virtual Router: Already running
19:52:52.274+00:00 ERR frr/vrrp SERVICE_MESSAGE -- [G8DMY-6AMS0] [CORE] [VRID 31] [IPv6] Failed to find address to bind on vr683f47eca1a2e
19:52:52.181+00:00 NOTICE frr/ospfv3 OSPF_NEIGHBOR_STATE -- AdjChg: Nbr 192.0.2.2(default) on 192.0.2.2%Ethernet0: Full -> Down (InactivityTimer)
19:52:52.180+00:00 NOTICE frr/bfd BFD_SESSION_STATE -- Session-Change: [mhop:no peer:fe80::5054:ff:fe56:100 local:fe80::5054:ff:fe56:0 vrf:default ifname:Ethernet0] up -> down reason:control-expired
19:52:51.482+00:00 WARN frr/vrrp SERVICE_MESSAGE -- [P485H-A79BW] [CORE] [VRID 31] [IPv6] Refusing to start Virtual Router: Already running
19:52:51.482+00:00 WARN frr/vrrp SERVICE_MESSAGE -- [P485H-A79BW] [CORE] [VRID 31] [IPv4] Refusing to start Virtual Router: Already running
19:52:51.482+00:00 WARN frr/vrrp SERVICE_MESSAGE -- [P485H-A79BW] [CORE] [VRID 31] [IPv6] Refusing to start Virtual Router: Already running
19:52:51.482+00:00 WARN frr/vrrp SERVICE_MESSAGE -- [P485H-A79BW] [CORE] [VRID 31] [IPv4] Refusing to start Virtual Router: Already running
19:52:51.482+00:00 ERR frr/vrrp SERVICE_MESSAGE -- [G8DMY-6AMS0] [CORE] [VRID 31] [IPv6] Failed to find address to bind on vr683f47eca1a2e
19:52:51.482+00:00 WARN frr/vrrp SERVICE_MESSAGE -- [P485H-A79BW] [CORE] [VRID 31] [IPv6] Refusing to start Virtual Router: Already running
19:52:51.482+00:00 WARN frr/vrrp SERVICE_MESSAGE -- [P485H-A79BW] [CORE] [VRID 31] [IPv4] Refusing to start Virtual Router: Already running
19:52:51.482+00:00 WARN frr/vrrp SERVICE_MESSAGE -- [P485H-A79BW] [CORE] [VRID 31] [IPv6] Refusing to start Virtual Router: Already running
19:52:51.482+00:00 WARN frr/vrrp SERVICE_MESSAGE -- [P485H-A79BW] [CORE] [VRID 31] [IPv4] Refusing to start Virtual Router: Already running
19:52:51.482+00:00 WARN frr/vrrp SERVICE_MESSAGE -- [P485H-A79BW] [CORE] [VRID 31] [IPv6] Refusing to start Virtual Router: Already running
19:52:51.482+00:00 WARN frr/vrrp SERVICE_MESSAGE -- [P485H-A79BW] [CORE] [VRID 31] [IPv4] Refusing to start Virtual Router: Already running
19:52:51.482+00:00 WARN frr/vrrp SERVICE_MESSAGE -- [P485H-A79BW] [CORE] [VRID 31] [IPv6] Refusing to start Virtual Router: Already running
19:52:51.482+00:00 WARN frr/vrrp SERVICE_MESSAGE -- [P485H-A79BW] [CORE] [VRID 31] [IPv4] Refusing to start Virtual Router: Already running
19:52:51.481+00:00 WARN frr/vrrp SERVICE_MESSAGE -- [P485H-A79BW] [CORE] [VRID 31] [IPv6] Refusing to start Virtual Router: Already running
19:52:51.481+00:00 WARN frr/vrrp SERVICE_MESSAGE -- [P485H-A79BW] [CORE] [VRID 31] [IPv4] Refusing to start Virtual Router: Already running
19:52:51.479+00:00 INFO frr/zebra SERVICE_MESSAGE -- [WQ6SQ-2NQYM] Setting protodown off - interface vr683f47eca1a2e (12): reason bitfield change from 0x8 --> 0x0
19:52:51.477+00:00 INFO frr/zebra SERVICE_MESSAGE -- [WQ6SQ-2NQYM] Setting protodown off - interface vr48eee7f1f4f9f (11): reason bitfield change from 0x8 --> 0x0
19:52:51.477+00:00 INFO frr/vrrp VRRP_STATE interface=Ethernet0 vrf=default vrid=31 family=IPv6 previous=Backup state=Master -- VRRP role changed
19:52:51.477+00:00 INFO frr/vrrp SERVICE_MESSAGE -- [SN55S-ESQ86] [CORE] [VRID 31] [IPv6] Master_Down_Timer expired
19:52:51.477+00:00 INFO frr/vrrp VRRP_STATE interface=Ethernet0 vrf=default vrid=31 family=IPv4 previous=Backup state=Master -- VRRP role changed
19:52:51.476+00:00 INFO frr/vrrp SERVICE_MESSAGE -- [SN55S-ESQ86] [CORE] [VRID 31] [IPv4] Master_Down_Timer expired
---more---          19:52:50.998+00:00 NOTICE frr/bfd BFD_SESSION_STATE -- Session-Change: [mhop:no peer:fe80::5054:ff:fe56:100 local:fe80::5054:ff:fe56:0 vrf:default ifname:Ethernet0] init -> up
19:52:49.208+00:00 NOTICE frr/ospfv3 OSPF_NEIGHBOR_STATE -- AdjChg: Nbr 192.0.2.2(default) on 192.0.2.2%Ethernet0: Loading -> Full (LoadingDone)
19:52:48.859+00:00 NOTICE frr/bfd BFD_SESSION_STATE -- Session-Change: [mhop:no peer:192.0.2.2 local:192.0.2.1 vrf:default ifname:Ethernet0] down -> up
19:52:48.810+00:00 WARN frr/vrrp SERVICE_MESSAGE -- [P485H-A79BW] [CORE] [VRID 31] [IPv6] Refusing to start Virtual Router: Already running
19:52:48.810+00:00 WARN frr/vrrp SERVICE_MESSAGE -- [P485H-A79BW] [CORE] [VRID 31] [IPv4] Refusing to start Virtual Router: Already running
19:52:48.618+00:00 WARN frr/vrrp SERVICE_MESSAGE -- [P485H-A79BW] [CORE] [VRID 31] [IPv6] Refusing to start Virtual Router: Already running
19:52:48.618+00:00 WARN frr/vrrp SERVICE_MESSAGE -- [P485H-A79BW] [CORE] [VRID 31] [IPv4] Refusing to start Virtual Router: Already running
19:52:47.952+00:00 ERR frr SERVICE_MESSAGE -- [VD0EC-3NZGB] FE-ADAPTER-CONN: mgmt_msg_read: got EOF/disconnect on fd 25
19:52:47.949+00:00 WARN frr/vrrp SERVICE_MESSAGE -- [P485H-A79BW] [CORE] [VRID 31] [IPv6] Refusing to start Virtual Router: Already running
19:52:47.949+00:00 WARN frr/vrrp SERVICE_MESSAGE -- [P485H-A79BW] [CORE] [VRID 31] [IPv4] Refusing to start Virtual Router: Already running
```

### 主设备链路关闭 · R2

```text
<VortexROS> display vrrp
Ethernet0 | Virtual Router 31
    State          : Master
    Version        : v2
    Virtual IP     : 192.0.2.254
    Master IP      : 192.0.2.2
    MasterPriority : 100
    PriorityRun    : 100
    PriorityConfig : 100
    Preempt        : YES   Delay Time : 0 s
    TimerRun       : 1 s
    TimerConfig    : 1 s
    Virtual MAC    : 0000-5e00-011f
    Config type    : normal-vrrp
    Gateway status : Pending
```

```text
<VortexROS> display vrrp6
Ethernet0 | Virtual Router 31
    State          : Master
    Version        : v3
    Virtual IP     : fe80::31, 2001:db8:10::fe
    Master IP      : --
    MasterPriority : --
    PriorityRun    : 100
    PriorityConfig : 100
    Preempt        : YES   Delay Time : 0 s
    TimerRun       : 1 s
    TimerConfig    : 1 s
    Virtual MAC    : 0000-5e00-021f
    Config type    : normal-vrrp
    Gateway status : Pending
```

### 主设备链路关闭 · R1

```text
<VortexROS> display logbuffer service frr last 40
19:53:27.019+00:00 INFO frr/zebra SERVICE_MESSAGE -- [WQ6SQ-2NQYM] Setting protodown on - interface vr683f47eca1a2e (12): reason bitfield change from 0x0 --> 0x8
19:53:27.018+00:00 INFO frr/vrrp VRRP_STATE interface=Ethernet0 vrf=default vrid=31 family=IPv6 previous=Master state=Initialize -- VRRP role changed
19:53:27.018+00:00 INFO frr/vrrp SERVICE_MESSAGE -- [R3SM7-1JZFQ] [CORE] [VRID 31] [IPv6] 'Shutdown' event
19:53:27.018+00:00 INFO frr/vrrp SERVICE_MESSAGE -- [R3SM7-1JZFQ] [CORE] [VRID 31] [IPv4] 'Shutdown' event
19:53:26.428+00:00 WARN frr/vrrp SERVICE_MESSAGE -- [P485H-A79BW] [CORE] [VRID 31] [IPv6] Refusing to start Virtual Router: Already running
19:53:26.427+00:00 WARN frr/vrrp SERVICE_MESSAGE -- [P485H-A79BW] [CORE] [VRID 31] [IPv4] Refusing to start Virtual Router: No primary IPv4 address
19:53:26.427+00:00 WARN frr/vrrp SERVICE_MESSAGE -- [P485H-A79BW] [CORE] [VRID 31] [IPv6] Refusing to start Virtual Router: Already running
19:53:26.427+00:00 WARN frr/vrrp SERVICE_MESSAGE -- [P485H-A79BW] [CORE] [VRID 31] [IPv4] Refusing to start Virtual Router: No primary IPv4 address
19:53:26.427+00:00 WARN frr/vrrp SERVICE_MESSAGE -- [P485H-A79BW] [CORE] [VRID 31] [IPv6] Refusing to start Virtual Router: Already running
19:53:26.427+00:00 WARN frr/vrrp SERVICE_MESSAGE -- [P485H-A79BW] [CORE] [VRID 31] [IPv4] Refusing to start Virtual Router: No primary IPv4 address
19:53:26.427+00:00 INFO frr/vrrp VRRP_STATE interface=Ethernet0 vrf=default vrid=31 family=IPv4 previous=Backup state=Initialize -- VRRP role changed
19:53:26.427+00:00 INFO frr/vrrp SERVICE_MESSAGE -- [R3SM7-1JZFQ] [CORE] [VRID 31] [IPv4] 'Shutdown' event
19:53:26.426+00:00 ERR frr/zebra SERVICE_MESSAGE -- [SWQK6-6JY63][EC 4043309074] 0:254:2001:db8:10::2/128: Failed to enqueue dataplane install
19:53:26.421+00:00 WARN frr/vrrp SERVICE_MESSAGE -- [P485H-A79BW] [CORE] [VRID 31] [IPv6] Refusing to start Virtual Router: Already running
19:53:26.421+00:00 INFO frr/vrrp VRRP_STATE interface=Ethernet0 vrf=default vrid=31 family=IPv4 previous=Initialize state=Backup -- VRRP role changed
19:53:26.421+00:00 INFO frr/vrrp SERVICE_MESSAGE -- [R3SM7-1JZFQ] [CORE] [VRID 31] [IPv4] 'Startup' event
19:53:26.421+00:00 INFO frr/vrrp VRRP_STATE interface=Ethernet0 vrf=default vrid=31 family=IPv4 previous=Master state=Initialize -- VRRP role changed
19:53:26.421+00:00 INFO frr/vrrp SERVICE_MESSAGE -- [R3SM7-1JZFQ] [CORE] [VRID 31] [IPv4] 'Shutdown' event
19:53:26.420+00:00 NOTICE frr/ospfv3 OSPF_NEIGHBOR_STATE -- AdjChg: Nbr 192.0.2.2(default) on 192.0.2.2%Ethernet0: Full -> Down (KillNbr)
19:53:26.419+00:00 INFO frr/zebra SERVICE_MESSAGE -- [WQ6SQ-2NQYM] Setting protodown on - interface vr48eee7f1f4f9f (11): reason bitfield change from 0x0 --> 0x8
19:53:20.721+00:00 NOTICE frr/bfd BFD_SESSION_STATE -- Session-Change: [mhop:no peer:fe80::5054:ff:fe56:100 local:fe80::5054:ff:fe56:0 vrf:default ifname:Ethernet0] init -> up
19:53:19.501+00:00 NOTICE frr/bfd BFD_SESSION_STATE -- Session-Change: [mhop:no peer:192.0.2.2 local:192.0.2.1 vrf:default ifname:Ethernet0] init -> up
19:53:18.820+00:00 NOTICE frr/ospfv3 OSPF_NEIGHBOR_STATE -- AdjChg: Nbr 192.0.2.2(default) on 192.0.2.2%Ethernet0: ExChange -> Full (ExchangeDone)
19:52:53.632+00:00 NOTICE frr/bfd BFD_SESSION_STATE -- Session-Change: [mhop:no peer:192.0.2.2 local:192.0.2.1 vrf:default ifname:Ethernet0] up -> down reason:control-expired
19:52:52.843+00:00 WARN frr/vrrp SERVICE_MESSAGE -- [P485H-A79BW] [CORE] [VRID 31] [IPv6] Refusing to start Virtual Router: Already running
19:52:52.842+00:00 WARN frr/vrrp SERVICE_MESSAGE -- [P485H-A79BW] [CORE] [VRID 31] [IPv4] Refusing to start Virtual Router: Already running
19:52:52.274+00:00 ERR frr/vrrp SERVICE_MESSAGE -- [G8DMY-6AMS0] [CORE] [VRID 31] [IPv6] Failed to find address to bind on vr683f47eca1a2e
19:52:52.181+00:00 NOTICE frr/ospfv3 OSPF_NEIGHBOR_STATE -- AdjChg: Nbr 192.0.2.2(default) on 192.0.2.2%Ethernet0: Full -> Down (InactivityTimer)
19:52:52.180+00:00 NOTICE frr/bfd BFD_SESSION_STATE -- Session-Change: [mhop:no peer:fe80::5054:ff:fe56:100 local:fe80::5054:ff:fe56:0 vrf:default ifname:Ethernet0] up -> down reason:control-expired
19:52:51.482+00:00 WARN frr/vrrp SERVICE_MESSAGE -- [P485H-A79BW] [CORE] [VRID 31] [IPv6] Refusing to start Virtual Router: Already running
---more---          19:52:51.482+00:00 WARN frr/vrrp SERVICE_MESSAGE -- [P485H-A79BW] [CORE] [VRID 31] [IPv4] Refusing to start Virtual Router: Already running
19:52:51.482+00:00 WARN frr/vrrp SERVICE_MESSAGE -- [P485H-A79BW] [CORE] [VRID 31] [IPv6] Refusing to start Virtual Router: Already running
19:52:51.482+00:00 WARN frr/vrrp SERVICE_MESSAGE -- [P485H-A79BW] [CORE] [VRID 31] [IPv4] Refusing to start Virtual Router: Already running
19:52:51.482+00:00 ERR frr/vrrp SERVICE_MESSAGE -- [G8DMY-6AMS0] [CORE] [VRID 31] [IPv6] Failed to find address to bind on vr683f47eca1a2e
19:52:51.482+00:00 WARN frr/vrrp SERVICE_MESSAGE -- [P485H-A79BW] [CORE] [VRID 31] [IPv6] Refusing to start Virtual Router: Already running
19:52:51.482+00:00 WARN frr/vrrp SERVICE_MESSAGE -- [P485H-A79BW] [CORE] [VRID 31] [IPv4] Refusing to start Virtual Router: Already running
19:52:51.482+00:00 WARN frr/vrrp SERVICE_MESSAGE -- [P485H-A79BW] [CORE] [VRID 31] [IPv6] Refusing to start Virtual Router: Already running
19:52:51.482+00:00 WARN frr/vrrp SERVICE_MESSAGE -- [P485H-A79BW] [CORE] [VRID 31] [IPv4] Refusing to start Virtual Router: Already running
19:52:51.482+00:00 WARN frr/vrrp SERVICE_MESSAGE -- [P485H-A79BW] [CORE] [VRID 31] [IPv6] Refusing to start Virtual Router: Already running
19:52:51.482+00:00 WARN frr/vrrp SERVICE_MESSAGE -- [P485H-A79BW] [CORE] [VRID 31] [IPv4] Refusing to start Virtual Router: Already running
```

```text
<VortexROS> display logbuffer service control last 20
19:53:27.139+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: event commit
19:53:27.139+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: event reconciled
19:53:27.138+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=commit result=ok
19:53:27.138+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=commit phase=ok generation=19
19:53:26.449+00:00 INFO control LINK_STATE interface=Ethernet0 kind=physical previous=UP state=DOWN reason=administratively-down -- Line protocol state changed
19:53:26.422+00:00 INFO control IF_STATE interface=Ethernet0 kind=physical previous=UP state=DOWN reason=administratively-down -- Interface state changed
19:53:26.410+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=commit phase=accepted generation=19
19:53:26.406+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=rpc phase=admit op=commit uid=1000 gid=989 pid=509
19:53:25.723+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=patch-candidate result=ok
19:52:48.131+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: event commit
19:52:48.130+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=commit result=ok
19:52:48.130+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: event reconciled
19:52:48.129+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=commit phase=ok generation=18
19:52:47.012+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=commit phase=accepted generation=18
19:52:47.006+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=rpc phase=admit op=commit uid=1000 gid=989 pid=509
19:52:46.316+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=patch-candidate result=ok
19:52:45.622+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=patch-candidate result=ok
19:52:44.928+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=patch-candidate result=ok
19:52:44.228+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=patch-candidate result=ok
19:52:43.534+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=patch-candidate result=ok
```

### 主设备链路恢复 · R1

```text
<VortexROS> display ospf peer

```

```text
<VortexROS> display ospf peer

```

```text
<VortexROS> display ospf peer

```

```text
<VortexROS> display ospf peer
OSPF Process 1 with Router ID 192.0.2.1
                 Neighbors

 Area 0.0.0.0 interface 192.0.2.1(Ethernet0)'s neighbors
 Router ID: 192.0.2.2          Address: 192.0.2.2
   State: Full  Priority: 1
   Dead timer due in 37.893s
   Neighbor is up for 2.103s
```

```text
<VortexROS> display vrrp
Ethernet0 | Virtual Router 31
    State          : Master
    Version        : v2
    Virtual IP     : 192.0.2.254
    Master IP      : 192.0.2.1
    MasterPriority : 120
    PriorityRun    : 120
    PriorityConfig : 120
    Preempt        : YES   Delay Time : 0 s
    TimerRun       : 1 s
    TimerConfig    : 1 s
    Virtual MAC    : 0000-5e00-011f
    Config type    : normal-vrrp
    Gateway status : Ready
```

```text
<VortexROS> display vrrp6
Ethernet0 | Virtual Router 31
    State          : Master
    Version        : v3
    Virtual IP     : fe80::31, 2001:db8:10::fe
    Master IP      : fe80::282b:da2b:8979:a42a
    MasterPriority : 120
    PriorityRun    : 120
    PriorityConfig : 120
    Preempt        : YES   Delay Time : 0 s
    TimerRun       : 1 s
    TimerConfig    : 1 s
    Virtual MAC    : 0000-5e00-021f
    Config type    : normal-vrrp
    Gateway status : Ready
```

```text
<VortexROS> display logbuffer service frr last 60
19:53:44.964+00:00 NOTICE frr/bfd BFD_SESSION_STATE -- Session-Change: [mhop:no peer:fe80::5054:ff:fe56:100 local:fe80::5054:ff:fe56:0 vrf:default ifname:Ethernet0] init -> up
19:53:44.034+00:00 NOTICE frr/bfd BFD_SESSION_STATE -- Session-Change: [mhop:no peer:192.0.2.2 local:192.0.2.1 vrf:default ifname:Ethernet0] init -> up
19:53:43.074+00:00 NOTICE frr/ospfv3 OSPF_NEIGHBOR_STATE -- AdjChg: Nbr 192.0.2.2(default) on 192.0.2.2%Ethernet0: Loading -> Full (LoadingDone)
19:53:38.310+00:00 WARN frr/vrrp SERVICE_MESSAGE -- [P485H-A79BW] [CORE] [VRID 31] [IPv6] Refusing to start Virtual Router: Already running
19:53:38.310+00:00 WARN frr/vrrp SERVICE_MESSAGE -- [P485H-A79BW] [CORE] [VRID 31] [IPv4] Refusing to start Virtual Router: Already running
19:53:38.310+00:00 WARN frr/vrrp SERVICE_MESSAGE -- [P485H-A79BW] [CORE] [VRID 31] [IPv6] Refusing to start Virtual Router: Already running
19:53:38.310+00:00 WARN frr/vrrp SERVICE_MESSAGE -- [P485H-A79BW] [CORE] [VRID 31] [IPv4] Refusing to start Virtual Router: Already running
19:53:38.310+00:00 WARN frr/vrrp SERVICE_MESSAGE -- [P485H-A79BW] [CORE] [VRID 31] [IPv6] Refusing to start Virtual Router: Already running
19:53:38.310+00:00 WARN frr/vrrp SERVICE_MESSAGE -- [P485H-A79BW] [CORE] [VRID 31] [IPv4] Refusing to start Virtual Router: Already running
19:53:38.310+00:00 ERR frr/vrrp SERVICE_MESSAGE -- [G8DMY-6AMS0] [CORE] [VRID 31] [IPv6] Failed to find address to bind on vr683f47eca1a2e
19:53:38.310+00:00 WARN frr/vrrp SERVICE_MESSAGE -- [P485H-A79BW] [CORE] [VRID 31] [IPv6] Refusing to start Virtual Router: Already running
19:53:38.310+00:00 WARN frr/vrrp SERVICE_MESSAGE -- [P485H-A79BW] [CORE] [VRID 31] [IPv4] Refusing to start Virtual Router: Already running
19:53:38.308+00:00 WARN frr/vrrp SERVICE_MESSAGE -- [P485H-A79BW] [CORE] [VRID 31] [IPv6] Refusing to start Virtual Router: Already running
19:53:38.308+00:00 WARN frr/vrrp SERVICE_MESSAGE -- [P485H-A79BW] [CORE] [VRID 31] [IPv4] Refusing to start Virtual Router: Already running
19:53:38.308+00:00 WARN frr/vrrp SERVICE_MESSAGE -- [P485H-A79BW] [CORE] [VRID 31] [IPv6] Refusing to start Virtual Router: Already running
19:53:38.308+00:00 WARN frr/vrrp SERVICE_MESSAGE -- [P485H-A79BW] [CORE] [VRID 31] [IPv4] Refusing to start Virtual Router: Already running
19:53:38.305+00:00 WARN frr/vrrp SERVICE_MESSAGE -- [P485H-A79BW] [CORE] [VRID 31] [IPv6] Refusing to start Virtual Router: Already running
19:53:38.304+00:00 WARN frr/vrrp SERVICE_MESSAGE -- [P485H-A79BW] [CORE] [VRID 31] [IPv4] Refusing to start Virtual Router: Already running
19:53:38.303+00:00 WARN frr/vrrp SERVICE_MESSAGE -- [P485H-A79BW] [CORE] [VRID 31] [IPv6] Refusing to start Virtual Router: Already running
19:53:38.303+00:00 WARN frr/vrrp SERVICE_MESSAGE -- [P485H-A79BW] [CORE] [VRID 31] [IPv4] Refusing to start Virtual Router: Already running
19:53:38.302+00:00 INFO frr/zebra SERVICE_MESSAGE -- [WQ6SQ-2NQYM] Setting protodown off - interface vr683f47eca1a2e (12): reason bitfield change from 0x8 --> 0x0
19:53:38.302+00:00 INFO frr/zebra SERVICE_MESSAGE -- [WQ6SQ-2NQYM] Setting protodown off - interface vr48eee7f1f4f9f (11): reason bitfield change from 0x8 --> 0x0
19:53:38.301+00:00 INFO frr/vrrp VRRP_STATE interface=Ethernet0 vrf=default vrid=31 family=IPv6 previous=Backup state=Master -- VRRP role changed
19:53:38.301+00:00 INFO frr/vrrp SERVICE_MESSAGE -- [SN55S-ESQ86] [CORE] [VRID 31] [IPv6] Master_Down_Timer expired
19:53:38.301+00:00 INFO frr/vrrp VRRP_STATE interface=Ethernet0 vrf=default vrid=31 family=IPv4 previous=Backup state=Master -- VRRP role changed
19:53:38.301+00:00 INFO frr/vrrp SERVICE_MESSAGE -- [SN55S-ESQ86] [CORE] [VRID 31] [IPv4] Master_Down_Timer expired
19:53:36.107+00:00 WARN frr/vrrp SERVICE_MESSAGE -- [P485H-A79BW] [CORE] [VRID 31] [IPv6] Refusing to start Virtual Router: Already running
19:53:36.107+00:00 WARN frr/vrrp SERVICE_MESSAGE -- [P485H-A79BW] [CORE] [VRID 31] [IPv4] Refusing to start Virtual Router: Already running
19:53:34.770+00:00 INFO frr/vrrp VRRP_STATE interface=Ethernet0 vrf=default vrid=31 family=IPv6 previous=Initialize state=Backup -- VRRP role changed
19:53:34.770+00:00 INFO frr/vrrp SERVICE_MESSAGE -- [R3SM7-1JZFQ] [CORE] [VRID 31] [IPv6] 'Startup' event
---more---          19:53:34.770+00:00 INFO frr/vrrp VRRP_STATE interface=Ethernet0 vrf=default vrid=31 family=IPv4 previous=Initialize state=Backup -- VRRP role changed
19:53:34.770+00:00 INFO frr/vrrp SERVICE_MESSAGE -- [R3SM7-1JZFQ] [CORE] [VRID 31] [IPv4] 'Startup' event
19:53:27.019+00:00 INFO frr/zebra SERVICE_MESSAGE -- [WQ6SQ-2NQYM] Setting protodown on - interface vr683f47eca1a2e (12): reason bitfield change from 0x0 --> 0x8
19:53:27.018+00:00 INFO frr/vrrp VRRP_STATE interface=Ethernet0 vrf=default vrid=31 family=IPv6 previous=Master state=Initialize -- VRRP role changed
19:53:27.018+00:00 INFO frr/vrrp SERVICE_MESSAGE -- [R3SM7-1JZFQ] [CORE] [VRID 31] [IPv6] 'Shutdown' event
19:53:27.018+00:00 INFO frr/vrrp SERVICE_MESSAGE -- [R3SM7-1JZFQ] [CORE] [VRID 31] [IPv4] 'Shutdown' event
19:53:26.428+00:00 WARN frr/vrrp SERVICE_MESSAGE -- [P485H-A79BW] [CORE] [VRID 31] [IPv6] Refusing to start Virtual Router: Already running
19:53:26.427+00:00 WARN frr/vrrp SERVICE_MESSAGE -- [P485H-A79BW] [CORE] [VRID 31] [IPv4] Refusing to start Virtual Router: No primary IPv4 address
19:53:26.427+00:00 WARN frr/vrrp SERVICE_MESSAGE -- [P485H-A79BW] [CORE] [VRID 31] [IPv6] Refusing to start Virtual Router: Already running
19:53:26.427+00:00 WARN frr/vrrp SERVICE_MESSAGE -- [P485H-A79BW] [CORE] [VRID 31] [IPv4] Refusing to start Virtual Router: No primary IPv4 address
19:53:26.427+00:00 WARN frr/vrrp SERVICE_MESSAGE -- [P485H-A79BW] [CORE] [VRID 31] [IPv6] Refusing to start Virtual Router: Already running
19:53:26.427+00:00 WARN frr/vrrp SERVICE_MESSAGE -- [P485H-A79BW] [CORE] [VRID 31] [IPv4] Refusing to start Virtual Router: No primary IPv4 address
19:53:26.427+00:00 INFO frr/vrrp VRRP_STATE interface=Ethernet0 vrf=default vrid=31 family=IPv4 previous=Backup state=Initialize -- VRRP role changed
19:53:26.427+00:00 INFO frr/vrrp SERVICE_MESSAGE -- [R3SM7-1JZFQ] [CORE] [VRID 31] [IPv4] 'Shutdown' event
19:53:26.426+00:00 ERR frr/zebra SERVICE_MESSAGE -- [SWQK6-6JY63][EC 4043309074] 0:254:2001:db8:10::2/128: Failed to enqueue dataplane install
19:53:26.421+00:00 WARN frr/vrrp SERVICE_MESSAGE -- [P485H-A79BW] [CORE] [VRID 31] [IPv6] Refusing to start Virtual Router: Already running
19:53:26.421+00:00 INFO frr/vrrp VRRP_STATE interface=Ethernet0 vrf=default vrid=31 family=IPv4 previous=Initialize state=Backup -- VRRP role changed
19:53:26.421+00:00 INFO frr/vrrp SERVICE_MESSAGE -- [R3SM7-1JZFQ] [CORE] [VRID 31] [IPv4] 'Startup' event
19:53:26.421+00:00 INFO frr/vrrp VRRP_STATE interface=Ethernet0 vrf=default vrid=31 family=IPv4 previous=Master state=Initialize -- VRRP role changed
19:53:26.421+00:00 INFO frr/vrrp SERVICE_MESSAGE -- [R3SM7-1JZFQ] [CORE] [VRID 31] [IPv4] 'Shutdown' event
19:53:26.420+00:00 NOTICE frr/ospfv3 OSPF_NEIGHBOR_STATE -- AdjChg: Nbr 192.0.2.2(default) on 192.0.2.2%Ethernet0: Full -> Down (KillNbr)
19:53:26.419+00:00 INFO frr/zebra SERVICE_MESSAGE -- [WQ6SQ-2NQYM] Setting protodown on - interface vr48eee7f1f4f9f (11): reason bitfield change from 0x0 --> 0x8
19:53:20.721+00:00 NOTICE frr/bfd BFD_SESSION_STATE -- Session-Change: [mhop:no peer:fe80::5054:ff:fe56:100 local:fe80::5054:ff:fe56:0 vrf:default ifname:Ethernet0] init -> up
19:53:19.501+00:00 NOTICE frr/bfd BFD_SESSION_STATE -- Session-Change: [mhop:no peer:192.0.2.2 local:192.0.2.1 vrf:default ifname:Ethernet0] init -> up
19:53:18.820+00:00 NOTICE frr/ospfv3 OSPF_NEIGHBOR_STATE -- AdjChg: Nbr 192.0.2.2(default) on 192.0.2.2%Ethernet0: ExChange -> Full (ExchangeDone)
19:52:53.632+00:00 NOTICE frr/bfd BFD_SESSION_STATE -- Session-Change: [mhop:no peer:192.0.2.2 local:192.0.2.1 vrf:default ifname:Ethernet0] up -> down reason:control-expired
19:52:52.843+00:00 WARN frr/vrrp SERVICE_MESSAGE -- [P485H-A79BW] [CORE] [VRID 31] [IPv6] Refusing to start Virtual Router: Already running
19:52:52.842+00:00 WARN frr/vrrp SERVICE_MESSAGE -- [P485H-A79BW] [CORE] [VRID 31] [IPv4] Refusing to start Virtual Router: Already running
19:52:52.274+00:00 ERR frr/vrrp SERVICE_MESSAGE -- [G8DMY-6AMS0] [CORE] [VRID 31] [IPv6] Failed to find address to bind on vr683f47eca1a2e
19:52:52.181+00:00 NOTICE frr/ospfv3 OSPF_NEIGHBOR_STATE -- AdjChg: Nbr 192.0.2.2(default) on 192.0.2.2%Ethernet0: Full -> Down (InactivityTimer)
```

## 撤销与注意事项

日志默认最新在前，同一时间附近可能有多个相关协议事件；以事件字段和协议状态对应，不能以行数推断切换次数。VRRP6 需要链路本地虚拟地址。撤销时先删除接口的协议绑定及 VRRP 组，再删除不再使用的协议进程；不能删除其他业务使用的 BFD 全局配置。

未显式写 priority 的组使用默认优先级 100；主设备保留本例显式的较高优先级。
