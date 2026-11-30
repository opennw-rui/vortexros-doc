---
nav_title: 限制本机 ICMP 应答并保留过境转发
---

# 限制本机 ICMP 应答并保留过境转发

## 拓扑与配置条件

![双栈终端经过 R1、R2](icmp-local-reply.svg)

两台设备均使用当前版本的 DPDK 三层接口。PC-A、PC-B 是独立 Linux 终端，只通过图中的设备互通。使用独立 Console 管理设备；终端网卡名按实际替换。

## 完整基础配置

按 CFG 缩进及 `#` 在对应设备逐层录入，在系统视图执行 `commit`，验证后再 `save`。

**R1**

```vortexros-config
interface Ethernet 0
 ip address 192.0.2.1 24
 ipv6 enable
 ipv6 address 2001:db8:12::1 64
#
interface Ethernet 1
 ip address 203.0.113.1 24
 ipv6 enable
 ipv6 address 2001:db8:101::1 64
#
ip route-static 198.51.100.0 24 192.0.2.2
ipv6 route-static 2001:db8:102:: 64 2001:db8:12::2
#
return
```

**R2**

```vortexros-config
interface Ethernet 0
 ip address 192.0.2.2 24
 ipv6 enable
 ipv6 address 2001:db8:12::2 64
#
interface Ethernet 1
 ip address 198.51.100.1 24
 ipv6 enable
 ipv6 address 2001:db8:102::1 64
#
ip route-static 203.0.113.0 24 192.0.2.1
ipv6 route-static 2001:db8:101:: 64 2001:db8:12::1
#
return
```

**PC-A**

```sh
sudo ip link set Ethernet0 up
sudo ip address add 203.0.113.11/24 dev Ethernet0
sudo ip -6 address add 2001:db8:101::11/64 dev Ethernet0
sudo ip route replace default via 203.0.113.1
sudo ip -6 route replace default via 2001:db8:101::1
```

**PC-B**

```sh
sudo ip link set Ethernet0 up
sudo ip address add 198.51.100.11/24 dev Ethernet0
sudo ip -6 address add 2001:db8:102::11/64 dev Ethernet0
sudo ip route replace default via 198.51.100.1
sudo ip -6 route replace default via 2001:db8:102::1
```

## 禁止本机应答并恢复

正向命令表示允许该类型发送；`undo` 表示禁止。R1 向 PC-A 发应答的实际出接口是 Ethernet1。

```vortexros-config
interface Ethernet 1
 undo icmp name echo-reply
#
return
```

提交后从 PC-A Ping `203.0.113.1`，再 Ping 远端 `198.51.100.11` 作过境对照。恢复本机应答使用：

```vortexros-config
interface Ethernet 1
 icmp name echo-reply
#
return
```

两个阶段都执行 `commit` 后再测试。此功能只限制设备本机产生的 IPv4 ICMP，不覆盖过境 ICMP 或 ICMPv6。

## Display 与业务实测结果

以下节选来自本页配置的当前版本实际记录；只整理命令提示符及行尾空格，未改动表项、计数或探测结果。邻居解析阶段与正式探测分开记录；正式探测要求三次全部收到。

### 配置前

**PC-A**

```text
$ ping -c 3 -W 1 203.0.113.1
PING 203.0.113.1 (203.0.113.1) 56(84) bytes of data.
64 bytes from 203.0.113.1: icmp_seq=1 ttl=64 time=0.486 ms
64 bytes from 203.0.113.1: icmp_seq=2 ttl=64 time=0.392 ms
64 bytes from 203.0.113.1: icmp_seq=3 ttl=64 time=0.380 ms

--- 203.0.113.1 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2081ms
rtt min/avg/max/mdev = 0.380/0.419/0.486/0.047 ms
```

### 禁止本机应答

**R1**

```text
<VortexROS> display icmp interface Ethernet 1
Interface: Ethernet1
IPv4 ICMP send policy: egress, locally generated only
Scope: locally generated IPv4 ICMP, including MPLS return paths, and Linux local output.
Rule                               Configured   VPP          Linux
name echo-reply                    deny         installed    installed
```

**PC-A**

```text
$ ping -c 3 -W 1 203.0.113.1
PING 203.0.113.1 (203.0.113.1) 56(84) bytes of data.

--- 203.0.113.1 ping statistics ---
3 packets transmitted, 0 received, 100% packet loss, time 2036ms
```

**PC-A**

```text
$ ping -c 3 -W 1 198.51.100.11
PING 198.51.100.11 (198.51.100.11) 56(84) bytes of data.
64 bytes from 198.51.100.11: icmp_seq=1 ttl=62 time=0.913 ms
64 bytes from 198.51.100.11: icmp_seq=2 ttl=62 time=0.480 ms
64 bytes from 198.51.100.11: icmp_seq=3 ttl=62 time=0.502 ms

--- 198.51.100.11 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2065ms
rtt min/avg/max/mdev = 0.480/0.631/0.913/0.199 ms
```

### 恢复应答

**R1**

```text
<VortexROS> display icmp interface Ethernet 1
Interface: Ethernet1
IPv4 ICMP send policy: egress, locally generated only
Scope: locally generated IPv4 ICMP, including MPLS return paths, and Linux local output.
No ICMP send suppression configured or installed.
```

**PC-A**

```text
$ ping -c 3 -W 1 203.0.113.1
PING 203.0.113.1 (203.0.113.1) 56(84) bytes of data.
64 bytes from 203.0.113.1: icmp_seq=1 ttl=64 time=0.354 ms
64 bytes from 203.0.113.1: icmp_seq=2 ttl=64 time=0.364 ms
64 bytes from 203.0.113.1: icmp_seq=3 ttl=64 time=0.394 ms

--- 203.0.113.1 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2082ms
rtt min/avg/max/mdev = 0.354/0.370/0.394/0.017 ms
```

## 撤销与注意事项

恢复命令是 `icmp name echo-reply`，不是再次执行 `undo`。限制其他 ICMP 类型前确认对 MTU 探测和错误反馈的影响。管理入口依赖 Ping 时先准备其他独立接入。
