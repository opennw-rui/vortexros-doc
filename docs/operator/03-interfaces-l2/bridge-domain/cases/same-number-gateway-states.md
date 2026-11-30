# 同号 VLAN 与独立桥域的网关状态

## 拓扑与配置条件

![同号 VLAN 与独立桥域的网关状态](same-number-gateway-states.svg)

R1 Ethernet0 接 R2 Ethernet0，承载普通 VLAN100/Vlanif100；R1 Ethernet1 接 R2 Ethernet1，承载独立 BD100/Vbdif100。两组网关双栈地址不同，没有配置 VLAN100 到 BD100 的显式绑定。

## 完整配置与操作

**R1**：
```vortexros-config
enable switch
vlan 100
#
bridge-domain 100
#
interface Ethernet0
 portswitch
 port link-type access
 port default vlan 100
#
interface Ethernet1
 bridge-domain 100
#
interface Vlanif100
 ip address 192.0.2.1 24
 ipv6 enable
 ipv6 address 2001:db8:100::1 64
#
interface Vbdif100
 ip address 198.51.100.1 24
 ipv6 enable
 ipv6 address 2001:db8:200::1 64
#
return
```
**R2**：
```vortexros-config
interface Ethernet0
 ip address 192.0.2.2 24
 ipv6 enable
 ipv6 address 2001:db8:100::2 64
#
interface Ethernet1
 ip address 198.51.100.2 24
 ipv6 enable
 ipv6 address 2001:db8:200::2 64
#
return
```
两端提交，先从 R2 探测四个网关地址。再分别关闭 R1 Ethernet0、恢复，关闭 Ethernet1、恢复；每次都提交，查询两个网关和控制服务日志。

## 实测结果


### 两个独立网关 · R1

```text
<VortexROS> display interface Vlanif100
Vlanif100 current state : UP
Line protocol current state : UP
Description:
VLAN Port,The Maximum Transmit Unit is 1500
Internet Address is 192.0.2.1/24
IPv6 Address is 2001:db8:100::1/64
IPv6 Address is fe80::dce3:87ff:fe94:eee3/64 Sub
IP Sending Frames' Format is PKTFMT_ETHNT_2, Hardware address is dee3-8794-eee3
Last physical up time   : 2026-11-29 20:14:19 UTC+00:00
Last physical down time : -
Physical is BVI
VPN-Instance Name is default
Bridge-domain: 100 (bvi)
Current system time: 2026-11-29 20:14:46+00:00
Current input rate 0 bits/sec, 0 packets/sec
Current output rate 0 bits/sec, 0 packets/sec
Last 300 seconds input rate -- bits/sec, -- packets/sec
Last 300 seconds output rate -- bits/sec, -- packets/sec

Input:  24 packets, 2067 bytes
Output: 62 packets, 5556 bytes

    Input bandwidth utilization  : --
    Output bandwidth utilization : --

Dataplane statistics:
  Detailed counters     : disabled
  Flow steering         : disabled
  Dropped packets       : 13
  Punted packets        : 0
---more---            Receive errors        : 0
  Transmit errors       : 0
```

```text
<VortexROS> display interface Vbdif100
Vbdif100 current state : UP
Line protocol current state : UP
Description:
VLAN Port,The Maximum Transmit Unit is 1500
Internet Address is 198.51.100.1/24
IPv6 Address is 2001:db8:200::1/64
IPv6 Address is fe80::dce3:87ff:fe94:eee3/64 Sub
IP Sending Frames' Format is PKTFMT_ETHNT_2, Hardware address is dee3-8794-eee3
Last physical up time   : 2026-11-29 20:14:19 UTC+00:00
Last physical down time : -
Physical is BVI
VPN-Instance Name is default
Bridge-domain: 100 (bvi)
Current system time: 2026-11-29 20:14:47+00:00
Current input rate 0 bits/sec, 0 packets/sec
Current output rate 0 bits/sec, 0 packets/sec
Last 300 seconds input rate -- bits/sec, -- packets/sec
Last 300 seconds output rate -- bits/sec, -- packets/sec

Input:  22 packets, 1944 bytes
Output: 44 packets, 4704 bytes

    Input bandwidth utilization  : --
    Output bandwidth utilization : --

Dataplane statistics:
  Detailed counters     : disabled
  Flow steering         : disabled
  Dropped packets       : 13
  Punted packets        : 0
---more---            Receive errors        : 0
  Transmit errors       : 0
```

```text
<VortexROS> display vlan 100
----------------------------------------------------------------------
U: Up;         D: Down;         TG: Tagged;         UT: Untagged;
----------------------------------------------------------------------

VID    Type      Status    MAC-LRN    Description      Ports
----------------------------------------------------------------------
100    common    enable    enable     VLAN 100         UT:Ethernet0(U)
----------------------------------------------------------------------
```

```text
<VortexROS> display bridge-domain 100
Forwarding      : on    Unknown unicast flood : off    Learning      : on
ARP termination : off   ARP unicast forward   : off    MAC aging (s) : 0

BVI: Vbdif100

BDID        State       Flood       Description
-------------------------------------------------------------------------------
100         up          enable      --
-------------------------------------------------------------------------------

Ports      State  SHG
-------------------------------------------------------------------------------
Ethernet1  up     0
-------------------------------------------------------------------------------

VLANIDs  State
-------------------------------------------------------------------------------
--       --
-------------------------------------------------------------------------------
Total number of ports: 1
```

### Vlanif100 最后成员关闭 · R1

```text
<VortexROS> display interface Vlanif100
Vlanif100 current state : DOWN
Line protocol current state : DOWN
Description:
VLAN Port,The Maximum Transmit Unit is 1500
Internet Address is 192.0.2.1/24
IPv6 Address is 2001:db8:100::1/64
IP Sending Frames' Format is PKTFMT_ETHNT_2, Hardware address is dee3-8794-eee3
Last physical up time   : 2026-11-29 20:14:19 UTC+00:00
Last physical down time : 2026-11-29 20:14:51 UTC+00:00
Physical is BVI
VPN-Instance Name is default
Bridge-domain: 100 (bvi)
Current system time: 2026-11-29 20:15:00+00:00
Current input rate 0 bits/sec, 0 packets/sec
Current output rate 0 bits/sec, 0 packets/sec
Last 300 seconds input rate -- bits/sec, -- packets/sec
Last 300 seconds output rate -- bits/sec, -- packets/sec

Input:  24 packets, 2067 bytes
Output: 62 packets, 5556 bytes

    Input bandwidth utilization  : --
    Output bandwidth utilization : --

Dataplane statistics:
  Detailed counters     : disabled
  Flow steering         : disabled
  Dropped packets       : 13
  Punted packets        : 0
  Receive errors        : 0
---more---            Transmit errors       : 0
```

```text
<VortexROS> display interface Vbdif100
Vbdif100 current state : UP
Line protocol current state : UP
Description:
VLAN Port,The Maximum Transmit Unit is 1500
Internet Address is 198.51.100.1/24
IPv6 Address is 2001:db8:200::1/64
IPv6 Address is fe80::dce3:87ff:fe94:eee3/64 Sub
IP Sending Frames' Format is PKTFMT_ETHNT_2, Hardware address is dee3-8794-eee3
Last physical up time   : 2026-11-29 20:14:19 UTC+00:00
Last physical down time : -
Physical is BVI
VPN-Instance Name is default
Bridge-domain: 100 (bvi)
Current system time: 2026-11-29 20:15:01+00:00
Current input rate 0 bits/sec, 0 packets/sec
Current output rate 0 bits/sec, 0 packets/sec
Last 300 seconds input rate -- bits/sec, -- packets/sec
Last 300 seconds output rate -- bits/sec, -- packets/sec

Input:  22 packets, 1944 bytes
Output: 44 packets, 4704 bytes

    Input bandwidth utilization  : --
    Output bandwidth utilization : --

Dataplane statistics:
  Detailed counters     : disabled
  Flow steering         : disabled
  Dropped packets       : 13
  Punted packets        : 0
---more---            Receive errors        : 0
  Transmit errors       : 0
```

```text
<VortexROS> display logbuffer service control
20:14:52.392+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: event runtime-converged
20:14:52.381+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: event commit
20:14:52.381+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: event reconciled
20:14:52.381+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=commit result=ok
20:14:52.380+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=commit phase=ok generation=25
20:14:51.871+00:00 INFO control LINK_STATE interface=Vlanif100 kind=vlanif previous=UP state=DOWN reason=no-active-member -- Line protocol state changed
20:14:51.871+00:00 INFO control IF_STATE interface=Vlanif100 kind=vlanif previous=UP state=DOWN reason=no-active-member -- Interface state changed
20:14:51.871+00:00 INFO control LINK_STATE interface=Ethernet0 kind=physical previous=UP state=DOWN reason=administratively-down -- Line protocol state changed
20:14:51.844+00:00 INFO control IF_STATE interface=Ethernet0 kind=physical previous=UP state=DOWN reason=administratively-down -- Interface state changed
20:14:51.832+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=commit phase=accepted generation=25
20:14:51.828+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=rpc phase=admit op=commit uid=1000 gid=989 pid=509
20:14:51.144+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=patch-candidate result=ok
20:14:20.521+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: event reconciled
20:14:20.521+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: bootstrap: reconcile generation 24 complete
20:14:20.502+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: event commit
20:14:20.502+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: event reconciled
20:14:20.501+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=commit result=ok
20:14:20.501+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=commit phase=ok generation=24
20:14:19.817+00:00 INFO control LINK_STATE interface=Vbdif100 kind=vbdif previous=DOWN state=UP reason=state-restored -- Line protocol state changed
20:14:19.817+00:00 INFO control IF_STATE interface=Vbdif100 kind=vbdif previous=DOWN state=UP reason=state-restored -- Interface state changed
20:14:19.817+00:00 INFO control LINK_STATE interface=Vlanif100 kind=vlanif previous=DOWN state=UP reason=state-restored -- Line protocol state changed
20:14:19.817+00:00 INFO control IF_STATE interface=Vlanif100 kind=vlanif previous=DOWN state=UP reason=state-restored -- Interface state changed
20:14:19.168+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=commit phase=accepted generation=24
20:14:19.160+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=rpc phase=admit op=commit uid=1000 gid=989 pid=509
20:14:18.479+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=patch-candidate result=ok
20:14:17.774+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=patch-candidate result=ok
20:14:17.093+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=patch-candidate result=ok
20:14:16.393+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=patch-candidate result=ok
20:14:15.019+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=patch-candidate result=ok
20:14:14.333+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=patch-candidate result=ok
---more---          20:14:13.639+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=patch-candidate result=ok
20:14:12.946+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=patch-candidate result=ok
20:14:11.579+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=patch-candidate result=ok
20:14:10.882+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=patch-candidate result=ok
20:14:09.514+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=patch-candidate result=ok
20:14:08.820+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=patch-candidate result=ok
20:14:08.110+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=patch-candidate result=ok
20:14:07.425+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=patch-candidate result=ok
20:14:06.060+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=patch-candidate result=ok
20:14:04.715+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=patch-candidate result=ok
20:14:04.019+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=patch-candidate result=ok
20:13:57.682+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: event commit
20:13:57.680+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=commit result=ok
20:13:57.680+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: event reconciled
20:13:57.680+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=commit phase=ok generation=23
20:13:56.773+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=commit phase=accepted generation=23
20:13:56.773+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: event local-accounts-changed
20:13:56.769+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=rpc phase=admit op=commit uid=1000 gid=989 pid=509
20:13:56.084+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=load-named-candidate result=ok
20:13:56.053+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=rpc phase=admit op=load-named-candidate uid=1000 gid=989 pid=509
20:13:43.796+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=license-import result=ok
20:13:43.769+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=rpc phase=admit op=license-import uid=1000 gid=989 pid=509
20:01:07.897+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: event commit
20:01:07.897+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: event reconciled
20:01:07.897+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=commit result=ok
20:01:07.896+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=commit phase=ok generation=22
20:01:07.349+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=commit phase=accepted generation=22
20:01:07.349+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: event local-accounts-changed
20:01:07.346+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=rpc phase=admit op=commit uid=1000 gid=989 pid=509
20:01:06.650+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=patch-candidate result=ok
---more---          20:01:05.973+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=patch-candidate result=ok
20:01:05.267+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=patch-candidate result=ok
20:01:04.564+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=patch-candidate result=ok
20:01:03.221+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=patch-candidate result=ok
20:00:52.876+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: event commit
20:00:52.875+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=commit result=ok
20:00:52.875+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: event reconciled
20:00:52.875+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=commit phase=ok generation=21
20:00:52.576+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=commit phase=accepted generation=21
20:00:52.572+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=rpc phase=admit op=commit uid=1000 gid=989 pid=509
20:00:51.884+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=patch-candidate result=ok
20:00:50.509+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=patch-candidate result=ok
20:00:49.802+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=patch-candidate result=ok
20:00:49.112+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=patch-candidate result=ok
19:53:34.890+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: event commit
19:53:34.890+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=commit result=ok
19:53:34.890+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: event reconciled
19:53:34.888+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=commit phase=ok generation=20
19:53:34.230+00:00 INFO control LINK_STATE interface=Ethernet0 kind=physical previous=DOWN state=UP reason=state-restored -- Line protocol state changed
19:53:34.203+00:00 INFO control IF_STATE interface=Ethernet0 kind=physical previous=DOWN state=UP reason=state-restored -- Interface state changed
19:53:34.188+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=commit phase=accepted generation=20
19:53:34.183+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=rpc phase=admit op=commit uid=1000 gid=989 pid=509
19:53:33.495+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=patch-candidate result=ok
19:53:27.139+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: event commit
19:53:27.139+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: event reconciled
19:53:27.138+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=commit result=ok
19:53:27.138+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=commit phase=ok generation=19
19:53:26.449+00:00 INFO control LINK_STATE interface=Ethernet0 kind=physical previous=UP state=DOWN reason=administratively-down -- Line protocol state changed
19:53:26.422+00:00 INFO control IF_STATE interface=Ethernet0 kind=physical previous=UP state=DOWN reason=administratively-down -- Interface state changed
19:53:26.410+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=commit phase=accepted generation=19
---more---          19:53:26.406+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=rpc phase=admit op=commit uid=1000 gid=989 pid=509
19:53:25.723+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=patch-candidate result=ok
19:52:48.131+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: event commit
19:52:48.130+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=commit result=ok
19:52:48.130+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: event reconciled
19:52:48.129+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=commit phase=ok generation=18
19:52:47.012+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=commit phase=accepted generation=18
19:52:47.006+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=rpc phase=admit op=commit uid=1000 gid=989 pid=509
19:52:46.316+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=patch-candidate result=ok
19:52:45.622+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=patch-candidate result=ok
```

### Vlanif100 恢复 · R1

```text
<VortexROS> display interface Vlanif100
Vlanif100 current state : UP
Line protocol current state : UP
Description:
VLAN Port,The Maximum Transmit Unit is 1500
Internet Address is 192.0.2.1/24
IPv6 Address is 2001:db8:100::1/64
IPv6 Address is fe80::dce3:87ff:fe94:eee3/64 Sub
IP Sending Frames' Format is PKTFMT_ETHNT_2, Hardware address is dee3-8794-eee3
Last physical up time   : 2026-11-29 20:15:06 UTC+00:00
Last physical down time : 2026-11-29 20:14:51 UTC+00:00
Physical is BVI
VPN-Instance Name is default
Bridge-domain: 100 (bvi)
Current system time: 2026-11-29 20:15:15+00:00
Current input rate 0 bits/sec, 0 packets/sec
Current output rate 0 bits/sec, 0 packets/sec
Last 300 seconds input rate -- bits/sec, -- packets/sec
Last 300 seconds output rate -- bits/sec, -- packets/sec

Input:  24 packets, 2067 bytes
Output: 80 packets, 7800 bytes

    Input bandwidth utilization  : --
    Output bandwidth utilization : --

Dataplane statistics:
  Detailed counters     : disabled
  Flow steering         : disabled
  Dropped packets       : 13
  Punted packets        : 0
---more---            Receive errors        : 0
  Transmit errors       : 0
```

```text
<VortexROS> display logbuffer service control
20:15:06.645+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: event commit
20:15:06.645+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: event reconciled
20:15:06.645+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=commit result=ok
20:15:06.644+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=commit phase=ok generation=26
20:15:06.134+00:00 INFO control LINK_STATE interface=Vlanif100 kind=vlanif previous=DOWN state=UP reason=state-restored -- Line protocol state changed
20:15:06.134+00:00 INFO control IF_STATE interface=Vlanif100 kind=vlanif previous=DOWN state=UP reason=state-restored -- Interface state changed
20:15:06.133+00:00 INFO control LINK_STATE interface=Ethernet0 kind=physical previous=DOWN state=UP reason=state-restored -- Line protocol state changed
20:15:06.107+00:00 INFO control IF_STATE interface=Ethernet0 kind=physical previous=DOWN state=UP reason=state-restored -- Interface state changed
20:15:06.092+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=commit phase=accepted generation=26
20:15:06.087+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=rpc phase=admit op=commit uid=1000 gid=989 pid=509
20:15:05.399+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=patch-candidate result=ok
20:14:52.392+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: event runtime-converged
20:14:52.381+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: event commit
20:14:52.381+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: event reconciled
20:14:52.381+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=commit result=ok
20:14:52.380+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=commit phase=ok generation=25
20:14:51.871+00:00 INFO control LINK_STATE interface=Vlanif100 kind=vlanif previous=UP state=DOWN reason=no-active-member -- Line protocol state changed
20:14:51.871+00:00 INFO control IF_STATE interface=Vlanif100 kind=vlanif previous=UP state=DOWN reason=no-active-member -- Interface state changed
20:14:51.871+00:00 INFO control LINK_STATE interface=Ethernet0 kind=physical previous=UP state=DOWN reason=administratively-down -- Line protocol state changed
20:14:51.844+00:00 INFO control IF_STATE interface=Ethernet0 kind=physical previous=UP state=DOWN reason=administratively-down -- Interface state changed
20:14:51.832+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=commit phase=accepted generation=25
20:14:51.828+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=rpc phase=admit op=commit uid=1000 gid=989 pid=509
20:14:51.144+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=patch-candidate result=ok
20:14:20.521+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: event reconciled
20:14:20.521+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: bootstrap: reconcile generation 24 complete
20:14:20.502+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: event commit
20:14:20.502+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: event reconciled
20:14:20.501+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=commit result=ok
20:14:20.501+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=commit phase=ok generation=24
20:14:19.817+00:00 INFO control LINK_STATE interface=Vbdif100 kind=vbdif previous=DOWN state=UP reason=state-restored -- Line protocol state changed
---more---          20:14:19.817+00:00 INFO control IF_STATE interface=Vbdif100 kind=vbdif previous=DOWN state=UP reason=state-restored -- Interface state changed
20:14:19.817+00:00 INFO control LINK_STATE interface=Vlanif100 kind=vlanif previous=DOWN state=UP reason=state-restored -- Line protocol state changed
20:14:19.817+00:00 INFO control IF_STATE interface=Vlanif100 kind=vlanif previous=DOWN state=UP reason=state-restored -- Interface state changed
20:14:19.168+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=commit phase=accepted generation=24
20:14:19.160+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=rpc phase=admit op=commit uid=1000 gid=989 pid=509
20:14:18.479+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=patch-candidate result=ok
20:14:17.774+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=patch-candidate result=ok
20:14:17.093+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=patch-candidate result=ok
20:14:16.393+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=patch-candidate result=ok
20:14:15.019+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=patch-candidate result=ok
20:14:14.333+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=patch-candidate result=ok
20:14:13.639+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=patch-candidate result=ok
20:14:12.946+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=patch-candidate result=ok
20:14:11.579+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=patch-candidate result=ok
20:14:10.882+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=patch-candidate result=ok
20:14:09.514+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=patch-candidate result=ok
20:14:08.820+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=patch-candidate result=ok
20:14:08.110+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=patch-candidate result=ok
20:14:07.425+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=patch-candidate result=ok
20:14:06.060+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=patch-candidate result=ok
20:14:04.715+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=patch-candidate result=ok
20:14:04.019+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=patch-candidate result=ok
20:13:57.682+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: event commit
20:13:57.680+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=commit result=ok
20:13:57.680+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: event reconciled
20:13:57.680+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=commit phase=ok generation=23
20:13:56.773+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=commit phase=accepted generation=23
20:13:56.773+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: event local-accounts-changed
20:13:56.769+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=rpc phase=admit op=commit uid=1000 gid=989 pid=509
20:13:56.084+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=load-named-candidate result=ok
---more---          20:13:56.053+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=rpc phase=admit op=load-named-candidate uid=1000 gid=989 pid=509
20:13:43.796+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=license-import result=ok
20:13:43.769+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=rpc phase=admit op=license-import uid=1000 gid=989 pid=509
20:01:07.897+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: event commit
20:01:07.897+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: event reconciled
20:01:07.897+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=commit result=ok
20:01:07.896+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=commit phase=ok generation=22
20:01:07.349+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=commit phase=accepted generation=22
20:01:07.349+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: event local-accounts-changed
20:01:07.346+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=rpc phase=admit op=commit uid=1000 gid=989 pid=509
20:01:06.650+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=patch-candidate result=ok
20:01:05.973+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=patch-candidate result=ok
20:01:05.267+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=patch-candidate result=ok
20:01:04.564+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=patch-candidate result=ok
20:01:03.221+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=patch-candidate result=ok
20:00:52.876+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: event commit
20:00:52.875+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=commit result=ok
20:00:52.875+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: event reconciled
20:00:52.875+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=commit phase=ok generation=21
20:00:52.576+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=commit phase=accepted generation=21
20:00:52.572+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=rpc phase=admit op=commit uid=1000 gid=989 pid=509
20:00:51.884+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=patch-candidate result=ok
20:00:50.509+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=patch-candidate result=ok
20:00:49.802+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=patch-candidate result=ok
20:00:49.112+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=patch-candidate result=ok
19:53:34.890+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: event commit
19:53:34.890+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=commit result=ok
19:53:34.890+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: event reconciled
19:53:34.888+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=commit phase=ok generation=20
19:53:34.230+00:00 INFO control LINK_STATE interface=Ethernet0 kind=physical previous=DOWN state=UP reason=state-restored -- Line protocol state changed
---more---          19:53:34.203+00:00 INFO control IF_STATE interface=Ethernet0 kind=physical previous=DOWN state=UP reason=state-restored -- Interface state changed
19:53:34.188+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=commit phase=accepted generation=20
19:53:34.183+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=rpc phase=admit op=commit uid=1000 gid=989 pid=509
19:53:33.495+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=patch-candidate result=ok
19:53:27.139+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: event commit
19:53:27.139+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: event reconciled
19:53:27.138+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=commit result=ok
19:53:27.138+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=commit phase=ok generation=19
19:53:26.449+00:00 INFO control LINK_STATE interface=Ethernet0 kind=physical previous=UP state=DOWN reason=administratively-down -- Line protocol state changed
19:53:26.422+00:00 INFO control IF_STATE interface=Ethernet0 kind=physical previous=UP state=DOWN reason=administratively-down -- Interface state changed
```

### Vbdif100 最后成员关闭 · R1

```text
<VortexROS> display interface Vbdif100
Vbdif100 current state : DOWN
Line protocol current state : DOWN
Description:
VLAN Port,The Maximum Transmit Unit is 1500
Internet Address is 198.51.100.1/24
IPv6 Address is 2001:db8:200::1/64
IP Sending Frames' Format is PKTFMT_ETHNT_2, Hardware address is dee3-8794-eee3
Last physical up time   : 2026-11-29 20:14:19 UTC+00:00
Last physical down time : 2026-11-29 20:15:19 UTC+00:00
Physical is BVI
VPN-Instance Name is default
Bridge-domain: 100 (bvi)
Current system time: 2026-11-29 20:15:28+00:00
Current input rate 0 bits/sec, 0 packets/sec
Current output rate 0 bits/sec, 0 packets/sec
Last 300 seconds input rate -- bits/sec, -- packets/sec
Last 300 seconds output rate -- bits/sec, -- packets/sec

Input:  22 packets, 1944 bytes
Output: 44 packets, 4704 bytes

    Input bandwidth utilization  : --
    Output bandwidth utilization : --

Dataplane statistics:
  Detailed counters     : disabled
  Flow steering         : disabled
  Dropped packets       : 13
  Punted packets        : 0
  Receive errors        : 0
---more---            Transmit errors       : 0
```

```text
<VortexROS> display interface Vlanif100
Vlanif100 current state : UP
Line protocol current state : UP
Description:
VLAN Port,The Maximum Transmit Unit is 1500
Internet Address is 192.0.2.1/24
IPv6 Address is 2001:db8:100::1/64
IPv6 Address is fe80::dce3:87ff:fe94:eee3/64 Sub
IP Sending Frames' Format is PKTFMT_ETHNT_2, Hardware address is dee3-8794-eee3
Last physical up time   : 2026-11-29 20:15:06 UTC+00:00
Last physical down time : 2026-11-29 20:14:51 UTC+00:00
Physical is BVI
VPN-Instance Name is default
Bridge-domain: 100 (bvi)
Current system time: 2026-11-29 20:15:29+00:00
Current input rate 0 bits/sec, 0 packets/sec
Current output rate 0 bits/sec, 0 packets/sec
Last 300 seconds input rate -- bits/sec, -- packets/sec
Last 300 seconds output rate -- bits/sec, -- packets/sec

Input:  24 packets, 2067 bytes
Output: 80 packets, 7800 bytes

    Input bandwidth utilization  : --
    Output bandwidth utilization : --

Dataplane statistics:
  Detailed counters     : disabled
  Flow steering         : disabled
  Dropped packets       : 13
  Punted packets        : 0
---more---            Receive errors        : 0
  Transmit errors       : 0
```

```text
<VortexROS> display logbuffer service control
20:15:20.164+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: event reconciled
20:15:20.164+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: bootstrap: reconcile generation 27 complete
20:15:20.148+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: event runtime-converged
20:15:20.138+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: event commit
20:15:20.137+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=commit result=ok
20:15:20.137+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: event reconciled
20:15:20.137+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=commit phase=ok generation=27
20:15:19.633+00:00 INFO control LINK_STATE interface=Vbdif100 kind=vbdif previous=UP state=DOWN reason=no-active-member -- Line protocol state changed
20:15:19.633+00:00 INFO control IF_STATE interface=Vbdif100 kind=vbdif previous=UP state=DOWN reason=no-active-member -- Interface state changed
20:15:19.633+00:00 INFO control LINK_STATE interface=Ethernet1 kind=physical previous=UP state=DOWN reason=administratively-down -- Line protocol state changed
20:15:19.606+00:00 INFO control IF_STATE interface=Ethernet1 kind=physical previous=UP state=DOWN reason=administratively-down -- Interface state changed
20:15:19.597+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=commit phase=accepted generation=27
20:15:19.590+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=rpc phase=admit op=commit uid=1000 gid=989 pid=509
20:15:18.907+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=patch-candidate result=ok
20:15:18.217+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=patch-candidate result=ok
20:15:06.645+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: event commit
20:15:06.645+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: event reconciled
20:15:06.645+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=commit result=ok
20:15:06.644+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=commit phase=ok generation=26
20:15:06.134+00:00 INFO control LINK_STATE interface=Vlanif100 kind=vlanif previous=DOWN state=UP reason=state-restored -- Line protocol state changed
20:15:06.134+00:00 INFO control IF_STATE interface=Vlanif100 kind=vlanif previous=DOWN state=UP reason=state-restored -- Interface state changed
20:15:06.133+00:00 INFO control LINK_STATE interface=Ethernet0 kind=physical previous=DOWN state=UP reason=state-restored -- Line protocol state changed
20:15:06.107+00:00 INFO control IF_STATE interface=Ethernet0 kind=physical previous=DOWN state=UP reason=state-restored -- Interface state changed
20:15:06.092+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=commit phase=accepted generation=26
20:15:06.087+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=rpc phase=admit op=commit uid=1000 gid=989 pid=509
20:15:05.399+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=patch-candidate result=ok
20:14:52.392+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: event runtime-converged
20:14:52.381+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: event commit
20:14:52.381+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: event reconciled
20:14:52.381+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=commit result=ok
---more---          20:14:52.380+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=commit phase=ok generation=25
20:14:51.871+00:00 INFO control LINK_STATE interface=Vlanif100 kind=vlanif previous=UP state=DOWN reason=no-active-member -- Line protocol state changed
20:14:51.871+00:00 INFO control IF_STATE interface=Vlanif100 kind=vlanif previous=UP state=DOWN reason=no-active-member -- Interface state changed
20:14:51.871+00:00 INFO control LINK_STATE interface=Ethernet0 kind=physical previous=UP state=DOWN reason=administratively-down -- Line protocol state changed
20:14:51.844+00:00 INFO control IF_STATE interface=Ethernet0 kind=physical previous=UP state=DOWN reason=administratively-down -- Interface state changed
20:14:51.832+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=commit phase=accepted generation=25
20:14:51.828+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=rpc phase=admit op=commit uid=1000 gid=989 pid=509
20:14:51.144+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=patch-candidate result=ok
20:14:20.521+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: event reconciled
20:14:20.521+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: bootstrap: reconcile generation 24 complete
20:14:20.502+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: event commit
20:14:20.502+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: event reconciled
20:14:20.501+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=commit result=ok
20:14:20.501+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=commit phase=ok generation=24
20:14:19.817+00:00 INFO control LINK_STATE interface=Vbdif100 kind=vbdif previous=DOWN state=UP reason=state-restored -- Line protocol state changed
20:14:19.817+00:00 INFO control IF_STATE interface=Vbdif100 kind=vbdif previous=DOWN state=UP reason=state-restored -- Interface state changed
20:14:19.817+00:00 INFO control LINK_STATE interface=Vlanif100 kind=vlanif previous=DOWN state=UP reason=state-restored -- Line protocol state changed
20:14:19.817+00:00 INFO control IF_STATE interface=Vlanif100 kind=vlanif previous=DOWN state=UP reason=state-restored -- Interface state changed
20:14:19.168+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=commit phase=accepted generation=24
20:14:19.160+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=rpc phase=admit op=commit uid=1000 gid=989 pid=509
20:14:18.479+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=patch-candidate result=ok
20:14:17.774+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=patch-candidate result=ok
20:14:17.093+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=patch-candidate result=ok
20:14:16.393+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=patch-candidate result=ok
20:14:15.019+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=patch-candidate result=ok
20:14:14.333+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=patch-candidate result=ok
20:14:13.639+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=patch-candidate result=ok
20:14:12.946+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=patch-candidate result=ok
20:14:11.579+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=patch-candidate result=ok
20:14:10.882+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=patch-candidate result=ok
---more---          20:14:09.514+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=patch-candidate result=ok
20:14:08.820+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=patch-candidate result=ok
20:14:08.110+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=patch-candidate result=ok
20:14:07.425+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=patch-candidate result=ok
20:14:06.060+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=patch-candidate result=ok
20:14:04.715+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=patch-candidate result=ok
20:14:04.019+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=patch-candidate result=ok
20:13:57.682+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: event commit
20:13:57.680+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=commit result=ok
20:13:57.680+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: event reconciled
20:13:57.680+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=commit phase=ok generation=23
20:13:56.773+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=commit phase=accepted generation=23
20:13:56.773+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: event local-accounts-changed
20:13:56.769+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=rpc phase=admit op=commit uid=1000 gid=989 pid=509
20:13:56.084+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=load-named-candidate result=ok
20:13:56.053+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=rpc phase=admit op=load-named-candidate uid=1000 gid=989 pid=509
20:13:43.796+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=license-import result=ok
20:13:43.769+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=rpc phase=admit op=license-import uid=1000 gid=989 pid=509
20:01:07.897+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: event commit
20:01:07.897+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: event reconciled
20:01:07.897+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=commit result=ok
20:01:07.896+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=commit phase=ok generation=22
20:01:07.349+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=commit phase=accepted generation=22
20:01:07.349+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: event local-accounts-changed
20:01:07.346+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=rpc phase=admit op=commit uid=1000 gid=989 pid=509
20:01:06.650+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=patch-candidate result=ok
20:01:05.973+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=patch-candidate result=ok
20:01:05.267+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=patch-candidate result=ok
20:01:04.564+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=patch-candidate result=ok
20:01:03.221+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=patch-candidate result=ok
---more---          20:00:52.876+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: event commit
20:00:52.875+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=commit result=ok
20:00:52.875+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: event reconciled
20:00:52.875+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=commit phase=ok generation=21
20:00:52.576+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=commit phase=accepted generation=21
20:00:52.572+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=rpc phase=admit op=commit uid=1000 gid=989 pid=509
20:00:51.884+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=patch-candidate result=ok
20:00:50.509+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=patch-candidate result=ok
20:00:49.802+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=patch-candidate result=ok
20:00:49.112+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=patch-candidate result=ok
```

### Vbdif100 恢复 · R1

```text
<VortexROS> display interface Vbdif100
Vbdif100 current state : UP
Line protocol current state : UP
Description:
VLAN Port,The Maximum Transmit Unit is 1500
Internet Address is 198.51.100.1/24
IPv6 Address is 2001:db8:200::1/64
IPv6 Address is fe80::dce3:87ff:fe94:eee3/64 Sub
IP Sending Frames' Format is PKTFMT_ETHNT_2, Hardware address is dee3-8794-eee3
Last physical up time   : 2026-11-29 20:15:34 UTC+00:00
Last physical down time : 2026-11-29 20:15:19 UTC+00:00
Physical is BVI
VPN-Instance Name is default
Bridge-domain: 100 (bvi)
Current system time: 2026-11-29 20:15:42+00:00
Current input rate 0 bits/sec, 0 packets/sec
Current output rate 0 bits/sec, 0 packets/sec
Last 300 seconds input rate -- bits/sec, -- packets/sec
Last 300 seconds output rate -- bits/sec, -- packets/sec

Input:  22 packets, 1944 bytes
Output: 62 packets, 6948 bytes

    Input bandwidth utilization  : --
    Output bandwidth utilization : --

Dataplane statistics:
  Detailed counters     : disabled
  Flow steering         : disabled
  Dropped packets       : 13
  Punted packets        : 0
---more---            Receive errors        : 0
  Transmit errors       : 0
```

```text
<VortexROS> display logbuffer service control
20:15:34.549+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: event commit
20:15:34.549+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: event reconciled
20:15:34.548+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=commit result=ok
20:15:34.548+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=commit phase=ok generation=28
20:15:34.039+00:00 INFO control LINK_STATE interface=Ethernet1 kind=physical previous=DOWN state=UP reason=state-restored -- Line protocol state changed
20:15:34.039+00:00 INFO control LINK_STATE interface=Vbdif100 kind=vbdif previous=DOWN state=UP reason=state-restored -- Line protocol state changed
20:15:34.039+00:00 INFO control IF_STATE interface=Vbdif100 kind=vbdif previous=DOWN state=UP reason=state-restored -- Interface state changed
20:15:34.012+00:00 INFO control IF_STATE interface=Ethernet1 kind=physical previous=DOWN state=UP reason=state-restored -- Interface state changed
20:15:33.998+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=commit phase=accepted generation=28
20:15:33.993+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=rpc phase=admit op=commit uid=1000 gid=989 pid=509
20:15:33.313+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=patch-candidate result=ok
20:15:20.164+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: event reconciled
20:15:20.164+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: bootstrap: reconcile generation 27 complete
20:15:20.148+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: event runtime-converged
20:15:20.138+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: event commit
20:15:20.137+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=commit result=ok
20:15:20.137+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: event reconciled
20:15:20.137+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=commit phase=ok generation=27
20:15:19.633+00:00 INFO control LINK_STATE interface=Vbdif100 kind=vbdif previous=UP state=DOWN reason=no-active-member -- Line protocol state changed
20:15:19.633+00:00 INFO control IF_STATE interface=Vbdif100 kind=vbdif previous=UP state=DOWN reason=no-active-member -- Interface state changed
20:15:19.633+00:00 INFO control LINK_STATE interface=Ethernet1 kind=physical previous=UP state=DOWN reason=administratively-down -- Line protocol state changed
20:15:19.606+00:00 INFO control IF_STATE interface=Ethernet1 kind=physical previous=UP state=DOWN reason=administratively-down -- Interface state changed
20:15:19.597+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=commit phase=accepted generation=27
20:15:19.590+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=rpc phase=admit op=commit uid=1000 gid=989 pid=509
20:15:18.907+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=patch-candidate result=ok
20:15:18.217+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=patch-candidate result=ok
20:15:06.645+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: event commit
20:15:06.645+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: event reconciled
20:15:06.645+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=commit result=ok
20:15:06.644+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=commit phase=ok generation=26
---more---          20:15:06.134+00:00 INFO control LINK_STATE interface=Vlanif100 kind=vlanif previous=DOWN state=UP reason=state-restored -- Line protocol state changed
20:15:06.134+00:00 INFO control IF_STATE interface=Vlanif100 kind=vlanif previous=DOWN state=UP reason=state-restored -- Interface state changed
20:15:06.133+00:00 INFO control LINK_STATE interface=Ethernet0 kind=physical previous=DOWN state=UP reason=state-restored -- Line protocol state changed
20:15:06.107+00:00 INFO control IF_STATE interface=Ethernet0 kind=physical previous=DOWN state=UP reason=state-restored -- Interface state changed
20:15:06.092+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=commit phase=accepted generation=26
20:15:06.087+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=rpc phase=admit op=commit uid=1000 gid=989 pid=509
20:15:05.399+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=patch-candidate result=ok
20:14:52.392+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: event runtime-converged
20:14:52.381+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: event commit
20:14:52.381+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: event reconciled
20:14:52.381+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=commit result=ok
20:14:52.380+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=commit phase=ok generation=25
20:14:51.871+00:00 INFO control LINK_STATE interface=Vlanif100 kind=vlanif previous=UP state=DOWN reason=no-active-member -- Line protocol state changed
20:14:51.871+00:00 INFO control IF_STATE interface=Vlanif100 kind=vlanif previous=UP state=DOWN reason=no-active-member -- Interface state changed
20:14:51.871+00:00 INFO control LINK_STATE interface=Ethernet0 kind=physical previous=UP state=DOWN reason=administratively-down -- Line protocol state changed
20:14:51.844+00:00 INFO control IF_STATE interface=Ethernet0 kind=physical previous=UP state=DOWN reason=administratively-down -- Interface state changed
20:14:51.832+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=commit phase=accepted generation=25
20:14:51.828+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=rpc phase=admit op=commit uid=1000 gid=989 pid=509
20:14:51.144+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=patch-candidate result=ok
20:14:20.521+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: event reconciled
20:14:20.521+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: bootstrap: reconcile generation 24 complete
20:14:20.502+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: event commit
20:14:20.502+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: event reconciled
20:14:20.501+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=commit result=ok
20:14:20.501+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=commit phase=ok generation=24
20:14:19.817+00:00 INFO control LINK_STATE interface=Vbdif100 kind=vbdif previous=DOWN state=UP reason=state-restored -- Line protocol state changed
20:14:19.817+00:00 INFO control IF_STATE interface=Vbdif100 kind=vbdif previous=DOWN state=UP reason=state-restored -- Interface state changed
20:14:19.817+00:00 INFO control LINK_STATE interface=Vlanif100 kind=vlanif previous=DOWN state=UP reason=state-restored -- Line protocol state changed
20:14:19.817+00:00 INFO control IF_STATE interface=Vlanif100 kind=vlanif previous=DOWN state=UP reason=state-restored -- Interface state changed
20:14:19.168+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=commit phase=accepted generation=24
---more---          20:14:19.160+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=rpc phase=admit op=commit uid=1000 gid=989 pid=509
20:14:18.479+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=patch-candidate result=ok
20:14:17.774+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=patch-candidate result=ok
20:14:17.093+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=patch-candidate result=ok
20:14:16.393+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=patch-candidate result=ok
20:14:15.019+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=patch-candidate result=ok
20:14:14.333+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=patch-candidate result=ok
20:14:13.639+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=patch-candidate result=ok
20:14:12.946+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=patch-candidate result=ok
20:14:11.579+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=patch-candidate result=ok
20:14:10.882+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=patch-candidate result=ok
20:14:09.514+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=patch-candidate result=ok
20:14:08.820+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=patch-candidate result=ok
20:14:08.110+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=patch-candidate result=ok
20:14:07.425+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=patch-candidate result=ok
20:14:06.060+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=patch-candidate result=ok
20:14:04.715+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=patch-candidate result=ok
20:14:04.019+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=patch-candidate result=ok
20:13:57.682+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: event commit
20:13:57.680+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=commit result=ok
20:13:57.680+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: event reconciled
20:13:57.680+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=commit phase=ok generation=23
20:13:56.773+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=commit phase=accepted generation=23
20:13:56.773+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: event local-accounts-changed
20:13:56.769+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=rpc phase=admit op=commit uid=1000 gid=989 pid=509
20:13:56.084+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=load-named-candidate result=ok
20:13:56.053+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=rpc phase=admit op=load-named-candidate uid=1000 gid=989 pid=509
20:13:43.796+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=license-import result=ok
20:13:43.769+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=rpc phase=admit op=license-import uid=1000 gid=989 pid=509
20:01:07.897+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: event commit
---more---          20:01:07.897+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: event reconciled
20:01:07.897+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=commit result=ok
20:01:07.896+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=commit phase=ok generation=22
20:01:07.349+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=commit phase=accepted generation=22
20:01:07.349+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: event local-accounts-changed
20:01:07.346+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=rpc phase=admit op=commit uid=1000 gid=989 pid=509
20:01:06.650+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=patch-candidate result=ok
20:01:05.973+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=patch-candidate result=ok
20:01:05.267+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=patch-candidate result=ok
20:01:04.564+00:00 INFO control SERVICE_MESSAGE -- vortexros-daemon: op=audit actor=vortexros uid=1000 gid=989 pid=509 op=patch-candidate result=ok
```

## 撤销与注意事项

同号普通 VLAN 与独立 BD 不自动互联。最后一个有效成员关闭后，仅对应网关的协议状态 Down，另一网关仍 Up；恢复成员后对应协议状态 Up。日志按最新在前显示，结合接口字段定位。撤销先删除成员关联和网关地址，再删除网关及不再使用的 VLAN / BD。
