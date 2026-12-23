---
nav_title: 两端的 802.1Q 三层子接口
---


# 两端的 802.1Q 三层子接口

## 拓扑

![R1、R2 的设备互联](example-2.svg)

## 配置条件

将 R1 和 R2 的 GE0/0/2 直连。VLAN 100 和 200 分别使用不同的 IPv4 子网。父接口保持三层模式。

## 配置步骤

下列配置以 PCI 设备 `0000:04:00.0` 对应 `GE0/0/2` 为例。按本机映射替换 PCI 地址和接口名。端口已在 DPDK 模式下工作时，沿用原有的 `dataplane` 配置。首次切换模式请先[保存并重启设备](/installation/05-vpp-startup.md)。

两台设备分别在系统视图录入各自的配置片段，退出功能视图后提交。

**R1**

```vortexros-config
dataplane
 device 0000:04:00.0 name GE0/0/2
  mode dpdk
 #
#
interface GE0/0/2.100
 vlan-type dot1q 100
 ip address 198.51.100.1 255.255.255.0
#
interface GE0/0/2.200
 vlan-type dot1q 200
 ip address 203.0.113.1 255.255.255.0
#
return
```

**R2**

```vortexros-config
dataplane
 device 0000:04:00.0 name GE0/0/2
  mode dpdk
 #
#
interface GE0/0/2.100
 vlan-type dot1q 100
 ip address 198.51.100.2 255.255.255.0
#
interface GE0/0/2.200
 vlan-type dot1q 200
 ip address 203.0.113.2 255.255.255.0
#
return
```

## 验证方法

当前三层接口的 MTU 以字节为单位，见 `The Maximum Transmit Unit`。

```vortexros-cli
display interface GE0/0/2.100
display interface GE0/0/2.200
display ip interface brief
```

两端的 `GE0/0/2.100` 与 `GE0/0/2.200` 均应为 up，各自 IP 正确。分别 ping 对端 198.51.100.x 与 203.0.113.x。两端标签不一致时，对应网络的流量无法由正确的子接口接收。

## 对应配置的实测结果

本例保留旧版接口详情。当前版本只在物理口显示 `Flow steering`。

以下为两台设备的查询节选。

**R1**

```vortexros-cli
display interface GE0/0/2.100
```

```text
GE0/0/2.100 current state : UP
Line protocol current state : UP
Description:
Route Port, The Maximum Transmit Unit is 1500 bytes
Internet Address is 198.51.100.1/24
Hardware address : 5254-0042-1001
Last physical up time   : 2026-12-22 09:33:05 UTC+00:00
Physical is 802.1Q sub-interface
VPN-Instance Name is default
Encapsulation is dot1q, VLAN 100
Current system time: 2026-12-22 09:33:37 UTC+00:00
Current input rate 1631 bits/sec, 1 packets/sec
Current output rate 1631 bits/sec, 1 packets/sec

Input:  14 packets, 1316 bytes
Output: 17 packets, 1566 bytes

Dataplane statistics:
  Detailed counters     : disabled
  Flow steering         : disabled
  Punted packets        : 0
  Receive errors        : 0
  Transmit errors       : 0
```

**R1**

```vortexros-cli
display interface GE0/0/2.200
```

```text
GE0/0/2.200 current state : UP
Line protocol current state : UP
Description:
Route Port, The Maximum Transmit Unit is 1500 bytes
Internet Address is 203.0.113.1/24
Hardware address : 5254-0042-1001
Last physical up time   : 2026-12-22 09:33:05 UTC+00:00
Physical is 802.1Q sub-interface
VPN-Instance Name is default
Encapsulation is dot1q, VLAN 200
Current system time: 2026-12-22 09:33:37 UTC+00:00
Current input rate 0 bits/sec, 0 packets/sec
Current output rate 0 bits/sec, 0 packets/sec

Input:  8 packets, 704 bytes
Output: 11 packets, 1022 bytes

Dataplane statistics:
  Detailed counters     : disabled
  Flow steering         : disabled
  Punted packets        : 0
  Receive errors        : 0
  Transmit errors       : 0
```

**R1**

```text
<VortexROS> display ip interface brief
*down: administratively down
^down: standby down
(s): spoofing

The number of interface that is UP in Physical is 6
The number of interface that is DOWN in Physical is 0
The number of interface that is UP in Protocol is 2
The number of interface that is DOWN in Protocol is 4

Interface               IP Address/Mask     Physical  Protocol  VPN-Instance
GE0/0/1                 unassigned          up        down      default
GE0/0/2                 unassigned          up        down      default
GE0/0/2.100             198.51.100.1/24     up        up        default
GE0/0/2.200             203.0.113.1/24      up        up        default
GE0/0/3                 unassigned          up        down      default
GE0/0/4                 unassigned          up        down      default
```

**R2**

```vortexros-cli
display interface GE0/0/2.100
```

```text
GE0/0/2.100 current state : UP
Line protocol current state : UP
Description:
Route Port, The Maximum Transmit Unit is 1500 bytes
Internet Address is 198.51.100.2/24
Hardware address : 5254-0042-1101
Last physical up time   : 2026-12-22 09:33:05 UTC+00:00
Physical is 802.1Q sub-interface
VPN-Instance Name is default
Encapsulation is dot1q, VLAN 100
Current system time: 2026-12-22 09:33:37 UTC+00:00
Current input rate 1632 bits/sec, 2 packets/sec
Current output rate 1632 bits/sec, 2 packets/sec

Input:  17 packets, 1566 bytes
Output: 17 packets, 1634 bytes

Dataplane statistics:
  Detailed counters     : disabled
  Flow steering         : disabled
  Punted packets        : 0
  Receive errors        : 0
  Transmit errors       : 0
```

**R2**

```vortexros-cli
display interface GE0/0/2.200
```

```text
GE0/0/2.200 current state : UP
Line protocol current state : UP
Description:
Route Port, The Maximum Transmit Unit is 1500 bytes
Internet Address is 203.0.113.2/24
Hardware address : 5254-0042-1101
Last physical up time   : 2026-12-22 09:33:05 UTC+00:00
Physical is 802.1Q sub-interface
VPN-Instance Name is default
Encapsulation is dot1q, VLAN 200
Current system time: 2026-12-22 09:33:37 UTC+00:00
Current input rate 0 bits/sec, 0 packets/sec
Current output rate 0 bits/sec, 0 packets/sec

Input:  11 packets, 1022 bytes
Output: 10 packets, 932 bytes

Dataplane statistics:
  Detailed counters     : disabled
  Flow steering         : disabled
  Punted packets        : 0
  Receive errors        : 0
  Transmit errors       : 0
```

**R2**

```text
<VortexROS> display ip interface brief
*down: administratively down
^down: standby down
(s): spoofing

The number of interface that is UP in Physical is 6
The number of interface that is DOWN in Physical is 0
The number of interface that is UP in Protocol is 2
The number of interface that is DOWN in Protocol is 4

Interface               IP Address/Mask     Physical  Protocol  VPN-Instance
GE0/0/1                 unassigned          up        down      default
GE0/0/2                 unassigned          up        down      default
GE0/0/2.100             198.51.100.2/24     up        up        default
GE0/0/2.200             203.0.113.2/24      up        up        default
GE0/0/3                 unassigned          up        down      default
GE0/0/4                 unassigned          up        down      default
```

**R1**

```text
<VortexROS> ping -c 3 198.51.100.2
PING 198.51.100.2 (198.51.100.2) 56(84) bytes of data.
64 bytes from 198.51.100.2: icmp_seq=1 ttl=64 time=0.563 ms
64 bytes from 198.51.100.2: icmp_seq=2 ttl=64 time=0.545 ms
64 bytes from 198.51.100.2: icmp_seq=3 ttl=64 time=0.663 ms

--- 198.51.100.2 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2040ms
rtt min/avg/max/mdev = 0.545/0.590/0.663/0.051 ms
```

**R2**

```text
<VortexROS> ping -c 3 198.51.100.1
PING 198.51.100.1 (198.51.100.1) 56(84) bytes of data.
64 bytes from 198.51.100.1: icmp_seq=1 ttl=64 time=0.361 ms
64 bytes from 198.51.100.1: icmp_seq=2 ttl=64 time=1.19 ms
64 bytes from 198.51.100.1: icmp_seq=3 ttl=64 time=0.663 ms

--- 198.51.100.1 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2003ms
rtt min/avg/max/mdev = 0.361/0.739/1.194/0.344 ms
```
