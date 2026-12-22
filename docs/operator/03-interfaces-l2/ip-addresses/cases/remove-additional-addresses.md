# 附加 IPv4、IPv6 地址的增加与撤销

## 拓扑与配置条件

![附加 IPv4、IPv6 地址的增加与撤销](remove-additional-addresses.svg)

R1 / R2 GE0/0/1 直连。主 IPv4 为 192.0.2.1/.2，IPv6 为 2001:db8:12::1/::2；附加 IPv4 为 198.18.10.1/.2，附加 IPv6 为 2001:db8:110::1/::2。

## 完整配置与操作

**R1**：
```vortexros-config
interface GE0/0/1
 ip address 192.0.2.1 24
 ip address 198.18.10.1 24 sub
 ipv6 enable
 ipv6 address 2001:db8:12::1 64
 ipv6 address 2001:db8:110::1 64
#
return
```
**R2**：
```vortexros-config
interface GE0/0/1
 ip address 192.0.2.2 24
 ip address 198.18.10.2 24 sub
 ipv6 enable
 ipv6 address 2001:db8:12::2 64
 ipv6 address 2001:db8:110::2 64
#
return
```
提交后从 R2 分别探测两个附加地址。随后只在 R1 GE0/0/1 下执行 `undo ip address 198.18.10.1 24` 和 `undo ipv6 address 2001:db8:110::1 64`，提交后再次查询、探测。

## 实测结果


### 附加地址已配置 · R2

```text
<VortexROS> ping -c 2 198.18.10.1
PING 198.18.10.1 (198.18.10.1) 56(84) bytes of data.
64 bytes from 198.18.10.1: icmp_seq=1 ttl=64 time=1.06 ms
64 bytes from 198.18.10.1: icmp_seq=2 ttl=64 time=0.497 ms

--- 198.18.10.1 ping statistics ---
2 packets transmitted, 2 received, 0% packet loss, time 1001ms
rtt min/avg/max/mdev = 0.497/0.779/1.062/0.282 ms
```

```text
<VortexROS> ping ipv6 -c 2 2001:db8:110::1
PING 2001:db8:110::1 (2001:db8:110::1) 56 data bytes
64 bytes from 2001:db8:110::1: icmp_seq=1 ttl=64 time=1.04 ms
64 bytes from 2001:db8:110::1: icmp_seq=2 ttl=64 time=0.552 ms

--- 2001:db8:110::1 ping statistics ---
2 packets transmitted, 2 received, 0% packet loss, time 1001ms
rtt min/avg/max/mdev = 0.552/0.797/1.043/0.245 ms
```

### 附加地址已配置 · R1

以下为旧版接口详情。当前物理口按方向显示 `Total Error`，接收方向的 `CRC` 单独列出，无法取得时显示 `-`。

```vortexros-cli
display interface GE0/0/1
```

```text
Ethernet0 current state : UP
Line protocol current state : UP
Description:
Route Port,The Maximum Transmit Unit is 1500
Internet Address is 192.0.2.1/24
Internet Address is 198.18.10.1/24 Sub
IPv6 Address is 2001:db8:110::1/64
IPv6 Address is 2001:db8:12::1/64 Sub
IPv6 Address is fe80::5054:ff:fe56:0/64 Sub
IP Sending Frames' Format is PKTFMT_ETHNT_2, Hardware address is 5254-0056-0000
Last physical up time   : 2026-11-29 19:25:12 UTC+00:00
Last physical down time : -
Port Mode: COMMON VIRTUAL
Speed : -,    Loopback: NONE
Duplex: FULL
Physical is DPDK virtual interface
VPN-Instance Name is default
Port BW: -, Duplex: FULL
Current system time: 2026-11-29 19:46:31+00:00
Current input rate 0 bits/sec, 0 packets/sec
Current output rate 0 bits/sec, 0 packets/sec
Last 300 seconds input rate 216 bits/sec, 0 packets/sec
Last 300 seconds output rate 209 bits/sec, 0 packets/sec

Input:  1590 packets, 2165040 bytes
  Unicast:                        -    Multicast:                      -
  Broadcast:                      -    Discard:                        0
  Total Error:                    0    CRC:                           --

Output: 631 packets, 135464 bytes
---more---            Unicast:                        -    Multicast:                      -
  Broadcast:                      -    Total Error:                    0

    Input bandwidth utilization  : --
    Output bandwidth utilization : --

Dataplane statistics:
  Detailed counters     : disabled
  Flow steering         : disabled
  Dropped packets       : 31
  Punted packets        : 0
  Receive errors        : 0
  Transmit errors       : 0
```

```vortexros-cli
display ipv6 interface GE0/0/1
```

```text
Ethernet0 current state : UP
IPv6 protocol current state : UP
  IPv6 configured      : enabled
  VPN instance         : default
  IPv6 addresses (actual):
    2001:db8:110::1/64
    2001:db8:12::1/64
    fe80::5054:ff:fe56:0/64
  SLAAC configured     : disabled
  RA default learning  : disabled
  Temporary addresses  : disabled
  RA sending configured: disabled
  RA flags configured  : M=false O=false
  RA router lifetime   : 1800 seconds
```

### 附加地址已删除 · R1

```vortexros-cli
display interface GE0/0/1
```

```text
Ethernet0 current state : UP
Line protocol current state : UP
Description:
Route Port,The Maximum Transmit Unit is 1500
Internet Address is 192.0.2.1/24
IPv6 Address is 2001:db8:12::1/64
IPv6 Address is fe80::5054:ff:fe56:0/64 Sub
IP Sending Frames' Format is PKTFMT_ETHNT_2, Hardware address is 5254-0056-0000
Last physical up time   : 2026-11-29 19:25:12 UTC+00:00
Last physical down time : -
Port Mode: COMMON VIRTUAL
Speed : -,    Loopback: NONE
Duplex: FULL
Physical is DPDK virtual interface
VPN-Instance Name is default
Port BW: -, Duplex: FULL
Current system time: 2026-11-29 19:46:37+00:00
Current input rate 0 bits/sec, 0 packets/sec
Current output rate 0 bits/sec, 0 packets/sec
Last 300 seconds input rate 216 bits/sec, 0 packets/sec
Last 300 seconds output rate 209 bits/sec, 0 packets/sec

Input:  1590 packets, 2165040 bytes
  Unicast:                        -    Multicast:                      -
  Broadcast:                      -    Discard:                        0
  Total Error:                    0    CRC:                           --

Output: 631 packets, 135464 bytes
  Unicast:                        -    Multicast:                      -
  Broadcast:                      -    Total Error:                    0
---more---
    Input bandwidth utilization  : --
    Output bandwidth utilization : --

Dataplane statistics:
  Detailed counters     : disabled
  Flow steering         : disabled
  Dropped packets       : 31
  Punted packets        : 0
  Receive errors        : 0
  Transmit errors       : 0
```

```vortexros-cli
display ipv6 interface GE0/0/1
```

```text
Ethernet0 current state : UP
IPv6 protocol current state : UP
  IPv6 configured      : enabled
  VPN instance         : default
  IPv6 addresses (actual):
    2001:db8:12::1/64
    fe80::5054:ff:fe56:0/64
  SLAAC configured     : disabled
  RA default learning  : disabled
  Temporary addresses  : disabled
  RA sending configured: disabled
  RA flags configured  : M=false O=false
  RA router lifetime   : 1800 seconds
```

### 附加地址已删除 · R2

```text
<VortexROS> ping -c 2 198.18.10.1
PING 198.18.10.1 (198.18.10.1) 56(84) bytes of data.

--- 198.18.10.1 ping statistics ---
2 packets transmitted, 0 received, 100% packet loss, time 1057ms
```

```text
<VortexROS> ping ipv6 -c 2 2001:db8:110::1
PING 2001:db8:110::1 (2001:db8:110::1) 56 data bytes

--- 2001:db8:110::1 ping statistics ---
2 packets transmitted, 0 received, 100% packet loss, time 1047ms
```

## 撤销与注意事项

IPv4 附加地址使用 `sub`，多个 IPv6 地址逐条使用 `ipv6 address` 配置。删除单条附加地址后，在接口详细信息中确认主地址、其他附加地址及 IPv6 链路本地地址仍在，再探测保留的地址。
