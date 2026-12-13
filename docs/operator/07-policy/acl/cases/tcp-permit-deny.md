---
nav_title: 按 TCP 端口允许与拒绝访问
---

# 按 TCP 端口允许与拒绝访问

## 拓扑与配置条件

![客户端、R1 与服务器的设备互联](tcp-permit-deny.svg)

客户端通过 R1 Ethernet0 访问 Ethernet1 后面的服务器。R1 已完成数据面激活，使用独立 Console 配置。两端 Linux 终端的网卡名为 Ethernet0；实际系统的名称不同时相应替换。需要吞吐或 TCP 握手验证时，两端提前安装 iperf3，服务器安装 tcpdump。

## 完整配置

**R1**，在系统视图录入，最后 `commit`、`return`：

```vortexros-config
interface Ethernet0
 ipv6 enable
 ip address 192.0.2.1 255.255.255.0
 ipv6 address 2001:db8:10::1 64
#
interface Ethernet1
 ipv6 enable
 ip address 198.51.100.1 255.255.255.0
 ipv6 address 2001:db8:20::1 64
#
acl name WEB-IN advance
 rule 10 permit tcp destination 0.0.0.0 255.255.255.255 destination-port eq 5201
 rule 20 deny ip
#
interface Ethernet0
 traffic-filter inbound acl WEB-IN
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

服务器执行 `iperf3 -s -p 5201`。另开一个终端执行 `iperf3 -s -p 5202`，作为拒绝端口的对照。客户端依次测试两个端口。

```sh
iperf3 -c 198.51.100.2 -p 5201 -t 8
timeout 3 iperf3 -c 198.51.100.2 -p 5202 -t 1
```

## Display 实测结果

以下节选来自旧版实测。本页配置使用当前语法，显式填写全匹配的 IPv4 目的地址。

```text
<VortexROS> display acl name WEB-IN
acl name WEB-IN advance
 rule 10 permit tcp destination-port eq 5201
 rule 20 deny ip
```

```text
<VortexROS> display interface Ethernet0
Ethernet0 current state : UP
Line protocol current state : UP
Description:
Route Port,The Maximum Transmit Unit is 1500
Internet Address is 192.0.2.1/24
IPv6 Address is 2001:db8:10::1/64
IPv6 Address is fe80::5054:ff:fe56:0/64 Sub
IP Sending Frames' Format is PKTFMT_ETHNT_2, Hardware address is 5254-0056-0000
Last physical up time   : 2026-11-29 12:07:46 UTC+00:00
Last physical down time : 2026-11-29 12:07:44 UTC+00:00
Port Mode: COMMON VIRTUAL
Speed : -,    Loopback: NONE
Duplex: FULL
Physical is DPDK virtual interface
VPN-Instance Name is default
Port BW: -, Duplex: FULL
Traffic-filter: inbound acl WEB-IN
Current system time: 2026-11-29 12:17:29+00:00
Current input rate 0 bits/sec, 0 packets/sec
Current output rate 0 bits/sec, 0 packets/sec
Last 300 seconds input rate 14236531 bits/sec, 1175 packets/sec
Last 300 seconds output rate 79820 bits/sec, 151 packets/sec

Input:  846535 packets, 1278481332 bytes
  Unicast:                        -    Multicast:                      -
  Broadcast:                      -    Discard:                        0
  Total Error:                    0    CRC:                           --

Output: 99562 packets, 6578124 bytes
  Unicast:                        -    Multicast:                      -

    Input bandwidth utilization  : --
    Output bandwidth utilization : --

Dataplane statistics:
  Detailed counters     : disabled
  Flow steering         : disabled
  Dropped packets       : 27807
  Punted packets        : 0
  Receive errors        : 0
  Transmit errors       : 218
```

## 实际业务结果

允许的 TCP/5201 会话在接收端收到 **519045120 字节**。TCP/5202 在三秒观察窗口未建立连接。绑定前确认两个服务均运行，避免把未监听误认为 ACL 拒绝。

## 撤销与注意事项

在 Ethernet0 下执行 `undo traffic-filter inbound`，提交后用同样的流量重新验证。删除 ACL 或流量对象之前先解除引用；不要从正在受限制的远程管理链路修改其唯一放行条件。确认实际业务后再保存。
