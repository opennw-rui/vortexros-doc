---
nav_title: 桥域与 Vbdif 网关
---

# 桥域与 Vbdif 网关

## 拓扑与配置条件

![R1 与 R2 的设备互联](example-2.svg)

GE0/0/1 是桥域的二层成员，三层地址配置在同号 Vbdif。桥域不占用普通 VLAN ID；不为桥域配置 STP/MSTP。已完成[数据面激活](../../../../installation/05-vpp-startup.md)，两端使用独立 Console 管理；不要把正在使用的管理接口加入本例聚合或桥域。

## 完整配置

分别在系统视图录入以下配置，执行 `commit`、`return`，验证后再 `save`。

**R1**

```vortexros-config
enable switch
bridge-domain 65536
#
interface GE0/0/1
 bridge-domain 65536
#
interface Vbdif65536
 ip address 192.0.2.1 255.255.255.0
 ipv6 enable
 ipv6 address 2001:db8:12::1 64
#
return
```

**R2**

```vortexros-config
enable switch
bridge-domain 65536
#
interface GE0/0/1
 bridge-domain 65536
#
interface Vbdif65536
 ip address 192.0.2.2 255.255.255.0
 ipv6 enable
 ipv6 address 2001:db8:12::2 64
#
return
```

## Display 与业务实测结果

以下回显保留旧版格式。两端 Vbdif65536 的 MAC 地址必须不同。

以下为查询节选。

**R1**

```text
<VortexROS> ping -c 3 192.0.2.2
PING 192.0.2.2 (192.0.2.2) 56(84) bytes of data.
64 bytes from 192.0.2.2: icmp_seq=1 ttl=64 time=1.78 ms
64 bytes from 192.0.2.2: icmp_seq=2 ttl=64 time=0.745 ms
64 bytes from 192.0.2.2: icmp_seq=3 ttl=64 time=0.689 ms

--- 192.0.2.2 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2017ms
rtt min/avg/max/mdev = 0.689/1.070/1.776/0.499 ms
```

**R1**

```text
<VortexROS> ping ipv6 -c 3 2001:db8:12::2
PING 2001:db8:12::2 (2001:db8:12::2) 56 data bytes
64 bytes from 2001:db8:12::2: icmp_seq=1 ttl=64 time=1.85 ms
64 bytes from 2001:db8:12::2: icmp_seq=2 ttl=64 time=0.814 ms
64 bytes from 2001:db8:12::2: icmp_seq=3 ttl=64 time=0.711 ms

--- 2001:db8:12::2 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2005ms
rtt min/avg/max/mdev = 0.711/1.123/1.845/0.512 ms
```

**R2**

```text
<VortexROS> ping -c 3 192.0.2.1
PING 192.0.2.1 (192.0.2.1) 56(84) bytes of data.
64 bytes from 192.0.2.1: icmp_seq=1 ttl=64 time=0.704 ms
64 bytes from 192.0.2.1: icmp_seq=2 ttl=64 time=0.805 ms
64 bytes from 192.0.2.1: icmp_seq=3 ttl=64 time=1.35 ms

--- 192.0.2.1 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2026ms
rtt min/avg/max/mdev = 0.704/0.954/1.354/0.285 ms
```

**R2**

```text
<VortexROS> ping ipv6 -c 3 2001:db8:12::1
PING 2001:db8:12::1 (2001:db8:12::1) 56 data bytes
64 bytes from 2001:db8:12::1: icmp_seq=1 ttl=64 time=0.843 ms
64 bytes from 2001:db8:12::1: icmp_seq=2 ttl=64 time=0.988 ms
64 bytes from 2001:db8:12::1: icmp_seq=3 ttl=64 time=0.687 ms

--- 2001:db8:12::1 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2051ms
rtt min/avg/max/mdev = 0.687/0.839/0.988/0.122 ms
```

**R1**

```text
<VortexROS> display bridge-domain 65536
Forwarding      : on    Unknown unicast flood : off    Learning      : on
ARP termination : off   ARP unicast forward   : off    MAC aging (s) : 0

BVI: Vbdif65536

BDID        State       Flood       Description
-------------------------------------------------------------------------------
65536       up          enable      --
-------------------------------------------------------------------------------

Ports      State  SHG
-------------------------------------------------------------------------------
Ethernet0  up     0
-------------------------------------------------------------------------------

VLANIDs  State
-------------------------------------------------------------------------------
--       --
-------------------------------------------------------------------------------
Total number of ports: 1
```

逻辑接口的 `Input` 和 `Output` 分别汇总接收和发送的报文数、字节数。

**R1**

```text
<VortexROS> display interface Vbdif65536
Vbdif65536 current state : UP
Line protocol current state : UP
Description:
VLAN Port,The Maximum Transmit Unit is 1500
Internet Address is 192.0.2.1/24
IPv6 Address is 2001:db8:12::1/64
IPv6 Address is fe80::bcb5:27ff:fee2:f4b1/64 Sub
IP Sending Frames' Format is PKTFMT_ETHNT_2, Hardware address is beb5-27e2-f4b1
Last physical up time   : 2026-11-29 12:03:54 UTC+00:00
Last physical down time : -
Physical is BVI
VPN-Instance Name is default
Bridge-domain: 65536 (bvi)
Current system time: 2026-11-29 12:04:21+00:00
Current input rate 832 bits/sec, 1 packets/sec
Current output rate 1888 bits/sec, 2 packets/sec
Last 300 seconds input rate -- bits/sec, -- packets/sec
Last 300 seconds output rate -- bits/sec, -- packets/sec

Input:  25 packets, 2308 bytes
Output: 52 packets, 5528 bytes

    Input bandwidth utilization  : --
    Output bandwidth utilization : --

Dataplane statistics:
  Detailed counters     : disabled
  Flow steering         : disabled
  Dropped packets       : 13
  Punted packets        : 0
  Transmit errors       : 0
```

**R1**

```text
<VortexROS> display mac-address bridge-domain 65536
-------------------------------------------------------------------------------
MAC Address       VLAN/VSI/BD                    Learned-From        Type
-------------------------------------------------------------------------------
5254-0056-0100    -/-/65536                      Ethernet0           dynamic
aeea-513b-e88c    -/-/65536                      Ethernet0           dynamic
-------------------------------------------------------------------------------
Total items displayed = 2
```

**R2**

```text
<VortexROS> display bridge-domain 65536
Forwarding      : on    Unknown unicast flood : off    Learning      : on
ARP termination : off   ARP unicast forward   : off    MAC aging (s) : 0

BVI: Vbdif65536

BDID        State       Flood       Description
-------------------------------------------------------------------------------
65536       up          enable      --
-------------------------------------------------------------------------------

Ports      State  SHG
-------------------------------------------------------------------------------
Ethernet0  up     0
-------------------------------------------------------------------------------

VLANIDs  State
-------------------------------------------------------------------------------
--       --
-------------------------------------------------------------------------------
Total number of ports: 1
```

**R2**

```text
<VortexROS> display interface Vbdif65536
Vbdif65536 current state : UP
Line protocol current state : UP
Description:
VLAN Port,The Maximum Transmit Unit is 1500
Internet Address is 192.0.2.2/24
IPv6 Address is 2001:db8:12::2/64
IPv6 Address is fe80::acea:51ff:fe3b:e88c/64 Sub
IP Sending Frames' Format is PKTFMT_ETHNT_2, Hardware address is aeea-513b-e88c
Last physical up time   : 2026-11-29 12:03:54 UTC+00:00
Last physical down time : -
Physical is BVI
VPN-Instance Name is default
Bridge-domain: 65536 (bvi)
Current system time: 2026-11-29 12:04:23+00:00
Current input rate 0 bits/sec, 0 packets/sec
Current output rate 0 bits/sec, 0 packets/sec
Last 300 seconds input rate -- bits/sec, -- packets/sec
Last 300 seconds output rate -- bits/sec, -- packets/sec

Input:  23 packets, 2136 bytes
Output: 52 packets, 5528 bytes

    Input bandwidth utilization  : --
    Output bandwidth utilization : --

Dataplane statistics:
  Detailed counters     : disabled
  Flow steering         : disabled
  Dropped packets       : 10
  Punted packets        : 0
  Transmit errors       : 0
```

**R2**

```text
<VortexROS> display mac-address bridge-domain 65536
-------------------------------------------------------------------------------
MAC Address       VLAN/VSI/BD                    Learned-From        Type
-------------------------------------------------------------------------------
beb5-27e2-f4b1    -/-/65536                      Ethernet0           dynamic
-------------------------------------------------------------------------------
Total items displayed = 1
```

## 撤销与注意事项

撤销本例协议或接口功能后提交，重新查询同一邻居、路由或地址。先解除仍在引用的对象，再删除接口或 VPN。不要用进程已运行替代路由和实际业务验证。
