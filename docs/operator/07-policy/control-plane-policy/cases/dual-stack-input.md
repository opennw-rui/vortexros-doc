---
nav_title: 双栈本机访问控制与过境转发
---

# 双栈本机访问控制与过境转发

## 拓扑与配置条件

![客户端、R1 与服务器的设备互联](dual-stack-input.svg)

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
control-plane policy ip
 chain input
  rule 10 name block-echo
   protocol icmp
   source address 192.0.2.2
   action drop
   statistic enable
#
control-plane policy ipv6
 chain input
  rule 10 name block-echo6
   protocol icmpv6
   source address 2001:db8:10::2
   action drop
   statistic enable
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

从客户端分别探测 R1 的 192.0.2.1 和 2001:db8:10::1，再探测远端服务器 198.51.100.2。本例只丢弃指定来源发往本机的 ICMP/ICMPv6，不限制 VPP 过境转发。

```sh
ping -c 3 -W 1 192.0.2.1
ping -6 -c 3 -W 1 2001:db8:10::1
ping -c 3 -W 1 198.51.100.2
```

## Display 实测结果

`display control-plane policy` 在 `Default` 后列出 `Conntrack`。`Enabled` 表示链首允许已建立连接及其相关流量，`-` 表示该链不适用。

```text
<VortexROS> display control-plane policy
Family   Chain        Status        Default         Conntrack     Rules Statistics
IPv4     input        Active        Permit          Disabled          1          1
IPv4     forward      Inactive      Permit          Disabled          0          0
IPv4     output       Inactive      Permit          Disabled          0          0
IPv4     prerouting   Inactive      No translation  -                 0          0
IPv4     postrouting  Inactive      No translation  -                 0          0
IPv6     input        Active        Permit          Disabled          1          1
IPv6     forward      Inactive      Permit          Disabled          0          0
IPv6     output       Inactive      Permit          Disabled          0          0
IPv6     prerouting   Inactive      No translation  -                 0          0
IPv6     postrouting  Inactive      No translation  -                 0          0
Link     ingress      Inactive      Permit          -                 0          0
Link     egress       Inactive      Permit          -                 0          0
```

```text
<VortexROS> display control-plane policy ip statistics chain input rule 10
Address family: IPv4  Chain: input
Rule: 10  Name: block-echo  Action: drop
Statistics: Enabled

Item                            Packets            Bytes
Matched                               3              252
```

```text
<VortexROS> display control-plane policy ipv6 statistics chain input rule 10
Address family: IPv6  Chain: input
Rule: 10  Name: block-echo6  Action: drop
Statistics: Enabled

Item                            Packets            Bytes
Matched                               3              312
```

## 实际业务结果

**本机 IPv4 访问被拒绝**

```text
PING 192.0.2.1 (192.0.2.1) 56(84) bytes of data.

--- 192.0.2.1 ping statistics ---
3 packets transmitted, 0 received, 100% packet loss, time 2080ms
```

**本机 IPv6 访问被拒绝**

```text
PING 2001:db8:10::1 (2001:db8:10::1) 56 data bytes

--- 2001:db8:10::1 ping statistics ---
3 packets transmitted, 0 received, 100% packet loss, time 2052ms
```

**过境转发正常**

```text
PING 198.51.100.2 (198.51.100.2) 56(84) bytes of data.
64 bytes from 198.51.100.2: icmp_seq=1 ttl=63 time=1.69 ms
64 bytes from 198.51.100.2: icmp_seq=2 ttl=63 time=0.687 ms
64 bytes from 198.51.100.2: icmp_seq=3 ttl=63 time=0.591 ms

--- 198.51.100.2 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2010ms
rtt min/avg/max/mdev = 0.591/0.989/1.691/0.497 ms
```

**撤销后本机 IPv4 恢复**

```text
PING 192.0.2.1 (192.0.2.1) 56(84) bytes of data.
64 bytes from 192.0.2.1: icmp_seq=1 ttl=64 time=4.91 ms
64 bytes from 192.0.2.1: icmp_seq=2 ttl=64 time=0.621 ms
64 bytes from 192.0.2.1: icmp_seq=3 ttl=64 time=0.712 ms

--- 192.0.2.1 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2056ms
rtt min/avg/max/mdev = 0.621/2.080/4.908/1.999 ms
```

**撤销后本机 IPv6 恢复**

```text
PING 2001:db8:10::1 (2001:db8:10::1) 56 data bytes
64 bytes from 2001:db8:10::1: icmp_seq=1 ttl=64 time=1.24 ms
64 bytes from 2001:db8:10::1: icmp_seq=2 ttl=64 time=0.739 ms
64 bytes from 2001:db8:10::1: icmp_seq=3 ttl=64 time=0.730 ms

--- 2001:db8:10::1 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2019ms
rtt min/avg/max/mdev = 0.730/0.902/1.239/0.237 ms
```

## 撤销与注意事项

在系统视图执行 `undo control-plane policy ip` 和 `undo control-plane policy ipv6`，提交后用同样的流量重新验证。删除 ACL 或流量对象之前先解除引用；不要从正在受限制的远程管理链路修改其唯一放行条件。确认实际业务后再保存。
