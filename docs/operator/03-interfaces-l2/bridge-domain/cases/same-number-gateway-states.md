# 同号 VLAN 与独立桥域的网关状态

## 拓扑与配置条件

![同号 VLAN 与独立桥域的网关状态](same-number-gateway-states.svg)

R1 GE0/0/1 接 R2 GE0/0/1，承载普通 VLAN100/Vlanif100；R1 GE0/0/2 接 R2 GE0/0/2，承载独立 BD100/Vbdif100。两组网关双栈地址不同，没有配置 VLAN100 到 BD100 的显式绑定。

## 完整配置与操作

**R1**：
```vortexros-config
enable switch
vlan 100
#
bridge-domain 100
#
interface GE0/0/1
 portswitch
 port link-type access
 port default vlan 100
#
interface GE0/0/2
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
interface GE0/0/1
 ip address 192.0.2.2 24
 ipv6 enable
 ipv6 address 2001:db8:100::2 64
#
interface GE0/0/2
 ip address 198.51.100.2 24
 ipv6 enable
 ipv6 address 2001:db8:200::2 64
#
return
```
两端提交，先从 R2 探测四个网关地址。再分别关闭 R1 GE0/0/1、恢复，关闭 GE0/0/2、恢复；每次都提交，查询两个网关和控制服务日志。

## 实测结果

本例保留旧版接口详情。当前版本只在物理口显示 `Flow steering`。IPv6 地址不再标记 `Sub`，链路本地地址单独列出。

控制服务日志按时间倒序排列。每次操作只节选本次状态变化的记录。

### 两个独立网关 · R1

```text
<VortexROS> display interface Vlanif100
Vlanif100 current state : UP
Line protocol current state : UP
Description:
VLAN Port, The Maximum Transmit Unit is 1500 bytes
Internet Address is 192.0.2.1/24
IPv6 Address is 2001:db8:100::1/64
IPv6 Address is fe80::40d7:5aff:fef8:e9f2/64 Sub
Hardware address : 42d7-5af8-e9f2
Last physical up time   : 2026-12-22 09:35:52 UTC+00:00
Physical is BVI
VPN-Instance Name is default
Bridge-domain: 100 (bvi)
Current system time: 2026-12-22 09:36:06 UTC+00:00
Current input rate 0 bits/sec, 0 packets/sec
Current output rate 0 bits/sec, 0 packets/sec

Input:  10 packets, 768 bytes
Output: 44 packets, 4640 bytes

Dataplane statistics:
  Detailed counters     : disabled
  Flow steering         : disabled
  Punted packets        : 0
  Receive errors        : 0
  Transmit errors       : 0
```

```text
<VortexROS> display interface Vbdif100
Vbdif100 current state : UP
Line protocol current state : UP
Description:
VLAN Port, The Maximum Transmit Unit is 1500 bytes
Internet Address is 198.51.100.1/24
IPv6 Address is 2001:db8:200::1/64
IPv6 Address is fe80::40d7:5aff:fef8:e9f2/64 Sub
Hardware address : 42d7-5af8-e9f2
Last physical up time   : 2026-12-22 09:35:52 UTC+00:00
Physical is BVI
VPN-Instance Name is default
Bridge-domain: 100 (bvi)
Current system time: 2026-12-22 09:36:06 UTC+00:00
Current input rate 1056 bits/sec, 2 packets/sec
Current output rate 2562 bits/sec, 4 packets/sec

Input:  17 packets, 1532 bytes
Output: 40 packets, 4360 bytes

Dataplane statistics:
  Detailed counters     : disabled
  Flow steering         : disabled
  Punted packets        : 0
  Receive errors        : 0
  Transmit errors       : 0
```

```text
<VortexROS> display vlan 100
--------------------------------------------------------------------------------------------
U: Up;         D: Down;         TG: Tagged;         UT: Untagged;         ST: VLAN Stacking;
--------------------------------------------------------------------------------------------

VID    Statistics    Description      Ports
--------------------------------------------------------------------------------------------
100    disable       VLAN 100         UT:GE0/0/1(U)
--------------------------------------------------------------------------------------------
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

Ports    State  SHG
-------------------------------------------------------------------------------
GE0/0/2  up     0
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
VLAN Port, The Maximum Transmit Unit is 1500 bytes
Internet Address is 192.0.2.1/24
IPv6 Address is 2001:db8:100::1/64
Hardware address : 42d7-5af8-e9f2
Last physical up time   : 2026-12-22 09:35:52 UTC+00:00
Last physical down time : 2026-12-22 09:36:08 UTC+00:00
Physical is BVI
VPN-Instance Name is default
Bridge-domain: 100 (bvi)
Current system time: 2026-12-22 09:36:13 UTC+00:00
Current input rate 0 bits/sec, 0 packets/sec
Current output rate 0 bits/sec, 0 packets/sec

Input:  11 packets, 832 bytes
Output: 46 packets, 4812 bytes

Dataplane statistics:
  Detailed counters     : disabled
  Flow steering         : disabled
  Punted packets        : 0
  Receive errors        : 0
  Transmit errors       : 0
```

```text
<VortexROS> display interface Vbdif100
Vbdif100 current state : UP
Line protocol current state : UP
Description:
VLAN Port, The Maximum Transmit Unit is 1500 bytes
Internet Address is 198.51.100.1/24
IPv6 Address is 2001:db8:200::1/64
IPv6 Address is fe80::40d7:5aff:fef8:e9f2/64 Sub
Hardware address : 42d7-5af8-e9f2
Last physical up time   : 2026-12-22 09:35:52 UTC+00:00
Physical is BVI
VPN-Instance Name is default
Bridge-domain: 100 (bvi)
Current system time: 2026-12-22 09:36:13 UTC+00:00
Current input rate 0 bits/sec, 0 packets/sec
Current output rate 0 bits/sec, 0 packets/sec

Input:  18 packets, 1596 bytes
Output: 42 packets, 4532 bytes

Dataplane statistics:
  Detailed counters     : disabled
  Flow steering         : disabled
  Punted packets        : 0
  Receive errors        : 0
  Transmit errors       : 0
```

```text
<VortexROS> display logbuffer service control
09:36:08.398+00:00 INFO IFNET/LINK_CHANGE: Line protocol on GE0/0/1 changed from UP to DOWN, administratively down
09:36:08.398+00:00 INFO IFNET/IF_CHANGE: Interface GE0/0/1 changed from UP to DOWN, administratively down
09:36:08.398+00:00 INFO IFNET/LINK_CHANGE: Line protocol on Vlanif100 changed from UP to DOWN, no active member
09:36:08.398+00:00 INFO IFNET/IF_CHANGE: Interface Vlanif100 changed from UP to DOWN, no active member
```

### Vlanif100 恢复 · R1

```text
<VortexROS> display interface Vlanif100
Vlanif100 current state : UP
Line protocol current state : UP
Description:
VLAN Port, The Maximum Transmit Unit is 1500 bytes
Internet Address is 192.0.2.1/24
IPv6 Address is 2001:db8:100::1/64
IPv6 Address is fe80::40d7:5aff:fef8:e9f2/64 Sub
Hardware address : 42d7-5af8-e9f2
Last physical up time   : 2026-12-22 09:36:14 UTC+00:00
Last physical down time : 2026-12-22 09:36:08 UTC+00:00
Physical is BVI
VPN-Instance Name is default
Bridge-domain: 100 (bvi)
Current system time: 2026-12-22 09:36:19 UTC+00:00
Current input rate 0 bits/sec, 0 packets/sec
Current output rate 0 bits/sec, 0 packets/sec

Input:  12 packets, 904 bytes
Output: 64 packets, 7056 bytes

Dataplane statistics:
  Detailed counters     : disabled
  Flow steering         : disabled
  Punted packets        : 0
  Receive errors        : 0
  Transmit errors       : 0
```

```text
<VortexROS> display logbuffer service control
09:36:14.864+00:00 INFO IFNET/LINK_CHANGE: Line protocol on Vlanif100 changed from DOWN to UP
09:36:14.864+00:00 INFO IFNET/IF_CHANGE: Interface Vlanif100 changed from DOWN to UP
```

### Vbdif100 最后成员关闭 · R1

```text
<VortexROS> display interface Vbdif100
Vbdif100 current state : DOWN
Line protocol current state : DOWN
Description:
VLAN Port, The Maximum Transmit Unit is 1500 bytes
Internet Address is 198.51.100.1/24
IPv6 Address is 2001:db8:200::1/64
Hardware address : 42d7-5af8-e9f2
Last physical up time   : 2026-12-22 09:35:52 UTC+00:00
Last physical down time : 2026-12-22 09:36:21 UTC+00:00
Physical is BVI
VPN-Instance Name is default
Bridge-domain: 100 (bvi)
Current system time: 2026-12-22 09:36:26 UTC+00:00
Current input rate 0 bits/sec, 0 packets/sec
Current output rate 0 bits/sec, 0 packets/sec

Input:  20 packets, 1732 bytes
Output: 46 packets, 4860 bytes

Dataplane statistics:
  Detailed counters     : disabled
  Flow steering         : disabled
  Punted packets        : 0
  Receive errors        : 0
  Transmit errors       : 0
```

```text
<VortexROS> display interface Vlanif100
Vlanif100 current state : UP
Line protocol current state : UP
Description:
VLAN Port, The Maximum Transmit Unit is 1500 bytes
Internet Address is 192.0.2.1/24
IPv6 Address is 2001:db8:100::1/64
IPv6 Address is fe80::40d7:5aff:fef8:e9f2/64 Sub
Hardware address : 42d7-5af8-e9f2
Last physical up time   : 2026-12-22 09:36:14 UTC+00:00
Last physical down time : 2026-12-22 09:36:08 UTC+00:00
Physical is BVI
VPN-Instance Name is default
Bridge-domain: 100 (bvi)
Current system time: 2026-12-22 09:36:26 UTC+00:00
Current input rate 0 bits/sec, 0 packets/sec
Current output rate 0 bits/sec, 0 packets/sec

Input:  12 packets, 904 bytes
Output: 64 packets, 7056 bytes

Dataplane statistics:
  Detailed counters     : disabled
  Flow steering         : disabled
  Punted packets        : 0
  Receive errors        : 0
  Transmit errors       : 0
```

```text
<VortexROS> display logbuffer service control
09:36:21.193+00:00 INFO CONFIG/MESSAGE: event runtime-converged
09:36:21.188+00:00 INFO IFNET/LINK_CHANGE: Line protocol on GE0/0/2 changed from UP to DOWN, administratively down
09:36:21.188+00:00 INFO IFNET/IF_CHANGE: Interface GE0/0/2 changed from UP to DOWN, administratively down
09:36:21.188+00:00 INFO IFNET/LINK_CHANGE: Line protocol on Vbdif100 changed from UP to DOWN, no active member
09:36:21.188+00:00 INFO IFNET/IF_CHANGE: Interface Vbdif100 changed from UP to DOWN, no active member
```

### Vbdif100 恢复 · R1

```text
<VortexROS> display interface Vbdif100
Vbdif100 current state : UP
Line protocol current state : UP
Description:
VLAN Port, The Maximum Transmit Unit is 1500 bytes
Internet Address is 198.51.100.1/24
IPv6 Address is 2001:db8:200::1/64
IPv6 Address is fe80::40d7:5aff:fef8:e9f2/64 Sub
Hardware address : 42d7-5af8-e9f2
Last physical up time   : 2026-12-22 09:36:27 UTC+00:00
Last physical down time : 2026-12-22 09:36:21 UTC+00:00
Physical is BVI
VPN-Instance Name is default
Bridge-domain: 100 (bvi)
Current system time: 2026-12-22 09:36:32 UTC+00:00
Current input rate 0 bits/sec, 0 packets/sec
Current output rate 0 bits/sec, 0 packets/sec

Input:  20 packets, 1732 bytes
Output: 64 packets, 7104 bytes

Dataplane statistics:
  Detailed counters     : disabled
  Flow steering         : disabled
  Punted packets        : 0
  Receive errors        : 0
  Transmit errors       : 0
```

```text
<VortexROS> display logbuffer service control
09:36:27.564+00:00 INFO IFNET/LINK_CHANGE: Line protocol on Vbdif100 changed from DOWN to UP
09:36:27.564+00:00 INFO IFNET/IF_CHANGE: Interface Vbdif100 changed from DOWN to UP
```

## 撤销与注意事项

同号普通 VLAN 与独立 BD 不自动互联。最后一个有效成员关闭后，仅对应网关的协议状态 Down，另一网关仍 Up；恢复成员后对应协议状态 Up。日志按最新在前显示，结合接口字段定位。撤销先删除成员关联和网关地址，再删除网关及不再使用的 VLAN / BD。
