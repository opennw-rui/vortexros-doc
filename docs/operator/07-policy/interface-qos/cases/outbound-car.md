---
nav_title: 三层出口限速与撤销
---

# 三层出口限速与撤销

## 拓扑与配置条件

![客户端、R1 与服务器的设备互联](outbound-car.svg)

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
 qos lr outbound cir 10000 pir 10000 cbs 125000 pbs 125000 green pass yellow pass red discard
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

服务器执行 `iperf3 -s -p 5201`。客户端以高于限速的速率持续发送 UDP，比较服务器接收速率和撤销后的同方向结果。

```sh
iperf3 -c 198.51.100.2 -p 5201 -u -b 50M -t 8 -J
```

## Display 实测结果

以下为旧版接口详情。当前物理口按方向显示 `Total Error`，接收方向的 `CRC` 单独列出，无法取得时显示 `-`。

```vortexros-cli
display interface GE0/0/2
```

```text
Ethernet1 current state : UP
Line protocol current state : UP
Description:
Route Port,The Maximum Transmit Unit is 1500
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
Current system time: 2026-11-29 12:18:01+00:00
Current input rate 0 bits/sec, 0 packets/sec
Current output rate 0 bits/sec, 0 packets/sec
Last 300 seconds input rate 80379 bits/sec, 152 packets/sec
Last 300 seconds output rate 15956430 bits/sec, 1319 packets/sec

Input:  99559 packets, 6574726 bytes
  Unicast:                        -    Multicast:                      -
  Broadcast:                      -    Discard:                        0
  Total Error:                    0    CRC:                           --

Output: 860307 packets, 1298838202 bytes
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

| 同一方向与发送条件 | 接收端平均速率 |
| --- | ---: |
| 出方向 10 Mbit/s 限速 | 9.837 Mbit/s |
| 撤销出方向限速 | 49.994 Mbit/s |

## 撤销与注意事项

在 GE0/0/2 下执行 `undo qos lr outbound`，提交后用同样的流量重新验证。删除 ACL 或流量对象之前先解除引用；不要从正在受限制的远程管理链路修改其唯一放行条件。确认实际业务后再保存。
