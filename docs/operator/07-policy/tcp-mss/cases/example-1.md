---
nav_title: 自动与固定 TCP MSS
---

# 自动与固定 TCP MSS

## 拓扑与配置条件

![客户端、R1 与服务器的设备互联](example-1.svg)

客户端通过 R1 GE0/0/1 访问 GE0/0/2 后面的服务器。R1 已完成数据面激活，使用独立 Console 配置。两端 Linux 终端的网卡名为 Ethernet0；实际系统的名称不同时相应替换。需要吞吐或 TCP 握手验证时，两端提前安装 iperf3，服务器安装 tcpdump。

## 完整配置

**R1**，在系统视图录入，最后 `commit`、`return`：

```vortexros-config
interface GE0/0/1
 ipv6 enable
 ip address 192.0.2.1 255.255.255.0
 ipv6 address 2001:db8:10::1 64
#
interface GE0/0/2
 ipv6 enable
 ip address 198.51.100.1 255.255.255.0
 ipv6 address 2001:db8:20::1 64
#
interface GE0/0/2
 mtu 1400
 tcp mss clamp
#
return
```

**客户端（Linux）**：

```sh
sudo ip link set Ethernet0 up
sudo ip address add 192.0.2.2/24 dev Ethernet0
sudo ip -6 address add 2001:db8:10::2/64 dev Ethernet0
sudo ip route replace default via 192.0.2.1
sudo ip -6 route replace default via 2001:db8:10::1
```

**服务器（Linux）**：

```sh
sudo ip link set Ethernet0 up
sudo ip address add 198.51.100.2/24 dev Ethernet0
sudo ip -6 address add 2001:db8:20::2/64 dev Ethernet0
sudo ip route replace default via 198.51.100.1
sudo ip -6 route replace default via 2001:db8:20::1
```

服务器执行 `iperf3 -s -p 12345`。在服务器抓取新连接的 SYN，再从客户端分别用 IPv4、IPv6 建立连接。

```sh
sudo tcpdump -i Ethernet0 -nn -v "tcp dst port 12345 and tcp dst port 12345"
iperf3 -c 198.51.100.2 -p 12345 -t 8
iperf3 -c 2001:db8:20::2 -p 12345 -t 8
```

自动模式按出口 MTU 扣除各地址族的 IP/TCP 头部。本例 MTU 1400 对应 IPv4 MSS 1360、IPv6 MSS 1340；已有更小的 MSS 不会被提高。要对照固定值，在 R1 GE0/0/2 下改为 `tcp mss 1200` 并提交，再建立新的连接。

## Display 实测结果

以下为旧版接口详情。当前物理口按方向显示 `Total Error`，接收方向的 `CRC` 单独列出，无法取得时显示 `-`。

```vortexros-cli
display interface GE0/0/2
```

```text
Ethernet1 current state : UP
Line protocol current state : UP
Description:
Route Port,The Maximum Transmit Unit is 1400
Internet Address is 198.51.100.1/24
IPv6 Address is 2001:db8:20::1/64
IPv6 Address is fe80::5054:ff:fe56:1/64 Sub
IP Sending Frames' Format is PKTFMT_ETHNT_2, Hardware address is 5254-0056-0001
Last physical up time   : 2026-11-29 12:06:13 UTC+00:00
Last physical down time : 2026-11-29 12:06:11 UTC+00:00
Port Mode: COMMON VIRTUAL
Speed : -,    Loopback: NONE
Duplex: FULL
Physical is DPDK virtual interface
VPN-Instance Name is default
Port BW: -, Duplex: FULL
Current system time: 2026-11-29 12:19:07+00:00
Current input rate 0 bits/sec, 0 packets/sec
Current output rate 0 bits/sec, 0 packets/sec
Last 300 seconds input rate 269728 bits/sec, 481 packets/sec
Last 300 seconds output rate 56929248 bits/sec, 5104 packets/sec

Input:  198750 packets, 13712564 bytes
  Unicast:                        -    Multicast:                      -
  Broadcast:                      -    Discard:                        0
  Total Error:                    0    CRC:                           --

Output: 2001971 packets, 2843559373 bytes
  Unicast:                        -    Multicast:                      -
  Broadcast:                      -    Total Error:                    0
    Input bandwidth utilization  : --
    Output bandwidth utilization : --

Dataplane statistics:
  Detailed counters     : disabled
  Flow steering         : disabled
  Dropped packets       : 113
  Punted packets        : 0
  Receive errors        : 0
  Transmit errors       : 0
```

## 实际业务结果

**自动模式 IPv4 SYN**（抓包节选）

```text
reading from file /tmp/manual-mss4.pcap, link-type EN10MB (Ethernet), snapshot length 128
12:18:12.783997 IP (tos 0x0, ttl 63, id 14403, offset 0, flags [DF], proto TCP (6), length 60)
    192.0.2.2.40344 > 198.51.100.2.12345: Flags [S], cksum 0x38bf (correct), seq 2206250350, win 64240, options [mss 1360,sackOK,TS val 3494859113 ecr 0,nop,wscale 9], length 0
12:18:12.784698 IP (tos 0x0, ttl 63, id 14404, offset 0, flags [DF], proto TCP (6), length 52)
```

**自动模式 IPv6 SYN**（抓包节选）

```text
reading from file /tmp/manual-mss6.pcap, link-type EN10MB (Ethernet), snapshot length 128
12:18:33.040945 IP6 (flowlabel 0x06ac9, hlim 63, next-header TCP (6) payload length: 40) 2001:db8:10::2.53288 > 2001:db8:20::2.12345: Flags [S], cksum 0x2b52 (correct), seq 2503314314, win 64800, options [mss 1340,sackOK,TS val 2648769882 ecr 0,nop,wscale 9], length 0
12:18:33.042254 IP6 (flowlabel 0x06ac9, hlim 63, next-header TCP (6) payload length: 32) 2001:db8:10::2.53288 > 2001:db8:20::2.12345: Flags [.], cksum 0xdd98 (correct), ack 2540643145, win 127, options [nop,nop,TS val 2648769883 ecr 1805865540], length 0
```

**固定 1200 的 IPv4 SYN**（抓包节选）

```text
reading from file /tmp/manual-mss4.pcap, link-type EN10MB (Ethernet), snapshot length 128
12:18:53.706360 IP (tos 0x0, ttl 63, id 45381, offset 0, flags [DF], proto TCP (6), length 60)
    192.0.2.2.59524 > 198.51.100.2.12345: Flags [S], cksum 0x0ed6 (correct), seq 2993010582, win 64240, options [mss 1200,sackOK,TS val 1657826680 ecr 0,nop,wscale 9], length 0
12:18:53.707219 IP (tos 0x0, ttl 63, id 45382, offset 0, flags [DF], proto TCP (6), length 52)
```

## 撤销与注意事项

在 GE0/0/2 下执行 `undo tcp mss`；不再需要较小 MTU 时再恢复接口 MTU，提交后用同样的流量重新验证。删除 ACL 或流量对象之前先解除引用；不要从正在受限制的远程管理链路修改其唯一放行条件。确认实际业务后再保存。
