---
nav_title: 双端 GRE 的 IPv4/IPv6 MSS 调整
---

# 双端 GRE 的 IPv4/IPv6 MSS 调整

## 拓扑与配置条件

![本例的设备与接口连接](example-2.svg)

PC-A — GE0/0/2 R1 GE0/0/1 — GE0/0/1 R2 GE0/0/2 — PC-B。两台路由器的物理底层为192.0.2.0/24；Tunnel10 承载10.44.0.0/30和2001:db8:44::/64。PC-A为10.10.1.2、2001:db8:101::2，PC-B为10.10.2.2、2001:db8:102::2。两端分别配置去远端网段的路由。

## 完整配置

先完成数据面激活，分别在系统视图录入以下配置，再执行 `commit`、`return`。验证后 `save`。

**R1**

```vortexros-config
interface GE0/0/1
 ip address 192.0.2.1 24
#
interface GE0/0/2
 ip address 10.10.1.1 24
 ipv6 enable
 ipv6 address 2001:db8:101::1 64
#
interface Tunnel10
 tunnel-protocol gre
 source 192.0.2.1
 destination 192.0.2.2
 mtu 1400
 tcp mss clamp
 ip address 10.44.0.1 30
 ipv6 enable
 ipv6 address 2001:db8:44::1 64
#
ip route-static 10.10.2.0 24 10.44.0.2 Tunnel10
ipv6 route-static 2001:db8:102:: 64 2001:db8:44::2 Tunnel10
#
return
```

**R2**

```vortexros-config
interface GE0/0/1
 ip address 192.0.2.2 24
#
interface GE0/0/2
 ip address 10.10.2.1 24
 ipv6 enable
 ipv6 address 2001:db8:102::1 64
#
interface Tunnel10
 tunnel-protocol gre
 source 192.0.2.2
 destination 192.0.2.1
 mtu 1400
 tcp mss clamp
 ip address 10.44.0.2 30
 ipv6 enable
 ipv6 address 2001:db8:44::2 64
#
ip route-static 10.10.1.0 24 10.44.0.1 Tunnel10
ipv6 route-static 2001:db8:101:: 64 2001:db8:44::1 Tunnel10
#
return
```

**PC-A**

```sh
sudo ip addr add 10.10.1.2/24 dev Ethernet0
sudo ip -6 addr add 2001:db8:101::2/64 dev Ethernet0
sudo ip link set Ethernet0 up
sudo ip route replace default via 10.10.1.1
sudo ip -6 route replace default via 2001:db8:101::1
```

**PC-B**

```sh
sudo ip addr add 10.10.2.2/24 dev Ethernet0
sudo ip -6 addr add 2001:db8:102::2/64 dev Ethernet0
sudo ip link set Ethernet0 up
sudo ip route replace default via 10.10.2.1
sudo ip -6 route replace default via 2001:db8:102::1
```

在 PC-B 启动 `iperf3 -s -p 45201`。另开终端用 `sudo tcpdump -i Ethernet0 -nn -v "tcp dst port 45201"` 捕获 SYN；PC-A 分别运行 `iperf3 -c 10.10.2.2 -p 45201 -t 2` 和 `iperf3 -c 2001:db8:102::2 -p 45201 -t 2`。抓包过滤仅选择测试连接，MSS 在 SYN 的 TCP options 中核对。

## Display 与业务实测结果

以下接口详情保留旧版格式。当前三层接口的 MTU 以字节为单位，见 `The Maximum Transmit Unit`。

**R1**

```text
<VortexROS> display interface Tunnel10
Tunnel10 current state : UP
Line protocol current state : UP
Description:
Route Port,The Maximum Transmit Unit is 1400
Internet Address is 10.44.0.1/30
IPv6 Address is 2001:db8:44::1/64
IPv6 Address is fe80::3bd6:72ab:8c53:fc69/64 Sub
IP Sending Frames' Format is PKTFMT_ETHNT_2, Hardware address is 0000-0000-0000
Last physical up time   : 2026-11-29 13:07:22 UTC+00:00
Last physical down time : -
Physical is GRE tunnel
VPN-Instance Name is default
Tunnel protocol: gre
Source: 192.0.2.1
Destination: 192.0.2.2
Current system time: 2026-11-29 13:07:33+00:00
Current input rate 17788174 bits/sec, 30918 packets/sec
Current output rate 712027379 bits/sec, 62508 packets/sec
Last 300 seconds input rate -- bits/sec, -- packets/sec
Last 300 seconds output rate -- bits/sec, -- packets/sec

Input:  134318 packets, 8362843 bytes
Output: 270517 packets, 385158530 bytes

    Input bandwidth utilization  : --
    Output bandwidth utilization : --

Dataplane statistics:
  Detailed counters     : disabled
  Flow steering         : disabled
  Punted packets        : 0
  Receive errors        : 0
  Transmit errors       : 0
```

**R2**

```text
<VortexROS> display interface Tunnel10
Tunnel10 current state : UP
Line protocol current state : UP
Description:
Route Port,The Maximum Transmit Unit is 1400
Internet Address is 10.44.0.2/30
IPv6 Address is 2001:db8:44::2/64
IPv6 Address is fe80::efde:4bc6:76d1:c932/64 Sub
IP Sending Frames' Format is PKTFMT_ETHNT_2, Hardware address is 0000-0000-0000
Last physical up time   : 2026-11-29 13:07:22 UTC+00:00
Last physical down time : -
Physical is GRE tunnel
VPN-Instance Name is default
Tunnel protocol: gre
Source: 192.0.2.2
Destination: 192.0.2.1
Current system time: 2026-11-29 13:07:34+00:00
Current input rate 661204773 bits/sec, 59042 packets/sec
Current output rate 22362914 bits/sec, 29145 packets/sec
Last 300 seconds input rate -- bits/sec, -- packets/sec
Last 300 seconds output rate -- bits/sec, -- packets/sec

Input:  270512 packets, 378665742 bytes
Output: 134325 packets, 11587175 bytes

    Input bandwidth utilization  : --
    Output bandwidth utilization : --

Dataplane statistics:
  Detailed counters     : disabled
  Flow steering         : disabled
  Punted packets        : 0
  Receive errors        : 0
  Transmit errors       : 0
```

**ipv4 的 PC-B 线路抓包**

```text
tcpdump: listening on Ethernet0, link-type EN10MB (Ethernet), snapshot length 262144 bytes
21:07:27.725176 IP (tos 0x0, ttl 62, id 54719, offset 0, flags [DF], proto TCP (6), length 60)
    10.10.1.2.53874 > 10.10.2.2.45201: Flags [S], cksum 0xcbc4 (correct), seq 2659685280, win 42340, options [mss 1360,sackOK,TS val 239860902 ecr 0,nop,wscale 12], length 0
21:07:27.725480 IP (tos 0x0, ttl 62, id 54720, offset 0, flags [DF], proto TCP (6), length 52)
    10.10.1.2.53874 > 10.10.2.2.45201: Flags [.], cksum 0xfc9d (correct), ack 3649916288, win 11, options [nop,nop,TS val 239860902 ecr 3295328100], length 0
2 packets captured
2524 packets received by filter
1123 packets dropped by kernel
```

**ipv6 的 PC-B 线路抓包**

```text
tcpdump: listening on Ethernet0, link-type EN10MB (Ethernet), snapshot length 262144 bytes
21:07:31.501200 IP6 (flowlabel 0xdedd0, hlim 62, next-header TCP (6) payload length: 40) 2001:db8:101::2.60958 > 2001:db8:102::2.45201: Flags [S], cksum 0xa03d (correct), seq 1156976190, win 43200, options [mss 1340,sackOK,TS val 3084449854 ecr 0,nop,wscale 12], length 0
21:07:31.501613 IP6 (flowlabel 0xdedd0, hlim 62, next-header TCP (6) payload length: 32) 2001:db8:101::2.60958 > 2001:db8:102::2.45201: Flags [.], cksum 0x2eee (correct), ack 2106168885, win 11, options [nop,nop,TS val 3084449854 ecr 841024110], length 0
2 packets captured
200 packets received by filter
0 packets dropped by kernel
```

IPv4 SYN 的 MSS 为1360，IPv6为1340，对应本例 Tunnel MTU1400减去各自的标准 IP/TCP 头开销。已经更小的 MSS 不应被增大。撤销时两端在 Tunnel10 下执行 `undo tcp mss` 并提交，然后重建 TCP 连接检查；已有连接不会重新协商 MSS。需要删除隧道时，先撤销引用它的业务路由。
