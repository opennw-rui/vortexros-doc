---
nav_title: 两端的 802.1Q 三层子接口
---


# 两端的 802.1Q 三层子接口

## 拓扑

![R1、R2 的设备互联](example-2.svg)

## 配置条件

确保父接口按三层模式工作。对端须发送与相应子接口匹配的单标签或双标签。

将 R1 和 R2 的 Ethernet1 直连。VLAN 100 和 200 分别使用不同的 IPv4 子网。父接口保持三层模式。

## 配置步骤

两台设备分别在系统视图录入各自的配置片段，退出功能视图后提交。

**R1**

```vortexros-config
interface Ethernet 1.100
 vlan-type dot1q 100
 ip address 198.51.100.1 255.255.255.0
#
interface Ethernet 1.200
 vlan-type dot1q 200
 ip address 203.0.113.1 255.255.255.0
#
return
```

**R2**

```vortexros-config
interface Ethernet 1.100
 vlan-type dot1q 100
 ip address 198.51.100.2 255.255.255.0
#
interface Ethernet 1.200
 vlan-type dot1q 200
 ip address 203.0.113.2 255.255.255.0
#
return
```

## 验证方法

```vortexros-cli
display interface Ethernet 1.100
display interface Ethernet 1.200
display ip interface brief
```

两端的 1.100 与 1.200 均应为 up，各自 IP 正确。分别 ping 对端 198.51.100.x 与 203.0.113.x。两端标签不一致时，对应网络的流量无法由正确的子接口接收。

## 对应配置的实测结果

以下节选对应上面两台设备的配置，使用 VortexROS 0.1.0-dev（integrated-r20）。地址与端口未作替换；时间、计数和动态学习结果会随实际环境变化。

**R1**

```text
<VortexROS> display interface Ethernet 1.100
Ethernet1.100 current state : UP
Line protocol current state : UP
Description:
Route Port,The Maximum Transmit Unit is 1500
Internet Address is 198.51.100.1/24
IP Sending Frames' Format is PKTFMT_ETHNT_2, Hardware address is 5254-0056-0001
Last physical up time   : 2026-11-29 11:34:13 UTC+00:00
Last physical down time : -
Physical is 802.1Q sub-interface
VPN-Instance Name is default
Port BW: -, Duplex: FULL
Encapsulation is dot1q, VLAN 100
Current system time: 2026-11-29 11:34:24+00:00
Current input rate 0 bits/sec, 0 packets/sec
Current output rate 0 bits/sec, 0 packets/sec
Last 300 seconds input rate -- bits/sec, -- packets/sec
Last 300 seconds output rate -- bits/sec, -- packets/sec

Input:  3 packets, 318 bytes
Output: 2 packets, 204 bytes

    Input bandwidth utilization  : --
    Output bandwidth utilization : --

Dataplane statistics:
  Detailed counters     : disabled
  Flow steering         : disabled
  Dropped packets       : 3
  Punted packets        : 0
  Receive errors        : 0
```

**R1**

```text
<VortexROS> display interface Ethernet 1.200
Ethernet1.200 current state : UP
Line protocol current state : UP
Description:
Route Port,The Maximum Transmit Unit is 1500
Internet Address is 203.0.113.1/24
IP Sending Frames' Format is PKTFMT_ETHNT_2, Hardware address is 5254-0056-0001
Last physical up time   : 2026-11-29 11:34:13 UTC+00:00
Last physical down time : -
Physical is 802.1Q sub-interface
VPN-Instance Name is default
Port BW: -, Duplex: FULL
Encapsulation is dot1q, VLAN 200
Current system time: 2026-11-29 11:34:25+00:00
Current input rate 0 bits/sec, 0 packets/sec
Current output rate 0 bits/sec, 0 packets/sec
Last 300 seconds input rate -- bits/sec, -- packets/sec
Last 300 seconds output rate -- bits/sec, -- packets/sec

Input:  1 packets, 114 bytes
Output: 2 packets, 228 bytes

    Input bandwidth utilization  : --
    Output bandwidth utilization : --

Dataplane statistics:
  Detailed counters     : disabled
  Flow steering         : disabled
  Dropped packets       : 1
  Punted packets        : 0
  Receive errors        : 0
```

**R1**

```text
<VortexROS> display ip interface brief
*down: administratively down
^down: standby down
(s): spoofing

The number of interface that is UP in Physical is 4
The number of interface that is DOWN in Physical is 0
The number of interface that is UP in Protocol is 2
The number of interface that is DOWN in Protocol is 2

Interface               IP Address/Mask     Physical  Protocol  VPN-Instance
Ethernet0               unassigned          up        down      default
Ethernet1               unassigned          up        down      default
Ethernet1.100           198.51.100.1/24     up        up        default
Ethernet1.200           203.0.113.1/24      up        up        default
```

**R2**

```text
<VortexROS> display interface Ethernet 1.100
Ethernet1.100 current state : UP
Line protocol current state : UP
Description:
Route Port,The Maximum Transmit Unit is 1500
Internet Address is 198.51.100.2/24
IP Sending Frames' Format is PKTFMT_ETHNT_2, Hardware address is 5254-0056-0101
Last physical up time   : 2026-11-29 11:34:13 UTC+00:00
Last physical down time : -
Physical is 802.1Q sub-interface
VPN-Instance Name is default
Port BW: -, Duplex: FULL
Encapsulation is dot1q, VLAN 100
Current system time: 2026-11-29 11:34:26+00:00
Current input rate 0 bits/sec, 0 packets/sec
Current output rate 0 bits/sec, 0 packets/sec
Last 300 seconds input rate -- bits/sec, -- packets/sec
Last 300 seconds output rate -- bits/sec, -- packets/sec

Input:  0 packets, 0 bytes
Output: 3 packets, 318 bytes

    Input bandwidth utilization  : --
    Output bandwidth utilization : --

Dataplane statistics:
  Detailed counters     : disabled
  Flow steering         : disabled
  Dropped packets       : 0
  Punted packets        : 0
  Receive errors        : 0
```

**R2**

```text
<VortexROS> display interface Ethernet 1.200
Ethernet1.200 current state : UP
Line protocol current state : UP
Description:
Route Port,The Maximum Transmit Unit is 1500
Internet Address is 203.0.113.2/24
IP Sending Frames' Format is PKTFMT_ETHNT_2, Hardware address is 5254-0056-0101
Last physical up time   : 2026-11-29 11:34:13 UTC+00:00
Last physical down time : -
Physical is 802.1Q sub-interface
VPN-Instance Name is default
Port BW: -, Duplex: FULL
Encapsulation is dot1q, VLAN 200
Current system time: 2026-11-29 11:34:27+00:00
Current input rate 0 bits/sec, 0 packets/sec
Current output rate 0 bits/sec, 0 packets/sec
Last 300 seconds input rate -- bits/sec, -- packets/sec
Last 300 seconds output rate -- bits/sec, -- packets/sec

Input:  1 packets, 114 bytes
Output: 1 packets, 114 bytes

    Input bandwidth utilization  : --
    Output bandwidth utilization : --

Dataplane statistics:
  Detailed counters     : disabled
  Flow steering         : disabled
  Dropped packets       : 1
  Punted packets        : 0
  Receive errors        : 0
```

**R2**

```text
<VortexROS> display ip interface brief
*down: administratively down
^down: standby down
(s): spoofing

The number of interface that is UP in Physical is 4
The number of interface that is DOWN in Physical is 0
The number of interface that is UP in Protocol is 2
The number of interface that is DOWN in Protocol is 2

Interface               IP Address/Mask     Physical  Protocol  VPN-Instance
Ethernet0               unassigned          up        down      default
Ethernet1               unassigned          up        down      default
Ethernet1.100           198.51.100.2/24     up        up        default
Ethernet1.200           203.0.113.2/24      up        up        default
```

**R1**

```text
<VortexROS> ping -c 3 198.51.100.2
PING 198.51.100.2 (198.51.100.2) 56(84) bytes of data.
64 bytes from 198.51.100.2: icmp_seq=1 ttl=64 time=3.40 ms
64 bytes from 198.51.100.2: icmp_seq=2 ttl=64 time=0.717 ms
64 bytes from 198.51.100.2: icmp_seq=3 ttl=64 time=0.613 ms

--- 198.51.100.2 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2052ms
rtt min/avg/max/mdev = 0.613/1.575/3.395/1.287 ms
```

**R2**

```text
<VortexROS> ping -c 3 198.51.100.1
PING 198.51.100.1 (198.51.100.1) 56(84) bytes of data.
64 bytes from 198.51.100.1: icmp_seq=1 ttl=64 time=0.675 ms
64 bytes from 198.51.100.1: icmp_seq=2 ttl=64 time=0.633 ms
64 bytes from 198.51.100.1: icmp_seq=3 ttl=64 time=0.643 ms

--- 198.51.100.1 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2077ms
rtt min/avg/max/mdev = 0.633/0.650/0.675/0.017 ms
```
