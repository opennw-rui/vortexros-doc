---
nav_title: 双栈 uRPF 严格与宽松模式
---

# 双栈 uRPF 严格与宽松模式

## 拓扑与配置条件

![双栈终端经过 R1、R2](urpf-strict-loose.svg)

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

## 构造合法与反向接口不一致的源

先在 PC-A 追加两个专用测试源地址。在 R1 将这些源前缀的返回路径指向 Ethernet0；它们实际从 Ethernet1 进入，因此严格模式应丢弃，宽松模式仅要求路由存在。该组合专门用于对照，不是可用的对称业务回程。

```sh
sudo ip address add 198.18.1.11/32 dev Ethernet0
sudo ip -6 address add 2001:db8:bad::11/128 dev Ethernet0
```

**R1**：

```cfg
ip route-static 198.18.1.0 24 192.0.2.2
ipv6 route-static 2001:db8:bad:: 64 2001:db8:12::2
#
interface Ethernet 1
 ip urpf strict
 ipv6 urpf strict
#
return
```

先测试 strict，再把同一接口的两个模式改为 `loose` 并提交。每阶段在 PC-B 用下面的命令抓入站请求，PC-A 指定对应源进行三次探测：

```sh
# PC-B 分别观察 IPv4 和 IPv6
sudo tcpdump -i Ethernet0 -nn 'icmp and src host 198.18.1.11'
sudo tcpdump -i Ethernet0 -nn 'icmp6 and src host 2001:db8:bad::11'
# PC-A
ping -I 198.18.1.11 -c 3 -W 1 198.51.100.11
ping -6 -I 2001:db8:bad::11 -c 3 -W 1 2001:db8:102::11
```

判断依据是 PC-B 是否收到请求，不能要求这组非对称测试地址收到 Ping 回复。普通源地址仍应双向可达。

## Display 与业务实测结果

以下节选来自本页配置的当前版本实际记录；只整理命令提示符及行尾空格，未改动表项、计数或探测结果。邻居解析阶段与正式探测分开记录；正式探测要求三次全部收到。

### 严格模式

**R1**

```text
<VortexROS> display urpf
Interface  AF   Dir    Mode    Table
-------------------------------------------------------------------------------
Ethernet1  ip4  input  strict  0
Ethernet1  ip6  input  strict  0
-------------------------------------------------------------------------------
```

**R1**

```text
<VortexROS> display ipv6 urpf
Interface  AF   Dir    Mode    Table
-------------------------------------------------------------------------------
Ethernet1  ip6  input  strict  0
-------------------------------------------------------------------------------
```

**PC-A**

```text
$ ping -I 198.18.1.11 -c 3 -W 1 198.51.100.11
PING 198.51.100.11 (198.51.100.11) from 198.18.1.11 : 56(84) bytes of data.

--- 198.51.100.11 ping statistics ---
3 packets transmitted, 0 received, 100% packet loss, time 2067ms
```

**PC-B**

```text
$ tcpdump -i Ethernet0 -nn icmp and src host 198.18.1.11

tcpdump: verbose output suppressed, use -v[v]... for full protocol decode
listening on Ethernet0, link-type EN10MB (Ethernet), snapshot length 262144 bytes
0 packets captured
0 packets received by filter
0 packets dropped by kernel
```

**PC-A**

```text
$ ping -6 -I 2001:db8:bad::11 -c 3 -W 1 2001:db8:102::11
PING 2001:db8:102::11 (2001:db8:102::11) from 2001:db8:bad::11 : 56 data bytes

--- 2001:db8:102::11 ping statistics ---
3 packets transmitted, 0 received, 100% packet loss, time 2036ms
```

**PC-B**

```text
$ tcpdump -i Ethernet0 -nn icmp6 and src host 2001:db8:bad::11

tcpdump: verbose output suppressed, use -v[v]... for full protocol decode
listening on Ethernet0, link-type EN10MB (Ethernet), snapshot length 262144 bytes
0 packets captured
0 packets received by filter
0 packets dropped by kernel
```

**PC-A**

```text
$ ping -c 3 -W 1 198.51.100.11
PING 198.51.100.11 (198.51.100.11) 56(84) bytes of data.
64 bytes from 198.51.100.11: icmp_seq=1 ttl=62 time=0.755 ms
64 bytes from 198.51.100.11: icmp_seq=2 ttl=62 time=0.556 ms
64 bytes from 198.51.100.11: icmp_seq=3 ttl=62 time=0.922 ms

--- 198.51.100.11 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2060ms
rtt min/avg/max/mdev = 0.556/0.744/0.922/0.149 ms
```

**PC-A**

```text
$ ping -6 -c 3 -W 1 2001:db8:102::11
PING 2001:db8:102::11 (2001:db8:102::11) 56 data bytes
64 bytes from 2001:db8:102::11: icmp_seq=1 ttl=62 time=0.449 ms
64 bytes from 2001:db8:102::11: icmp_seq=2 ttl=62 time=0.572 ms
64 bytes from 2001:db8:102::11: icmp_seq=3 ttl=62 time=0.661 ms

--- 2001:db8:102::11 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2039ms
rtt min/avg/max/mdev = 0.449/0.560/0.661/0.086 ms
```

### 宽松模式

**R1**

```text
<VortexROS> display urpf
Interface  AF   Dir    Mode   Table
-------------------------------------------------------------------------------
Ethernet1  ip4  input  loose  0
Ethernet1  ip6  input  loose  0
-------------------------------------------------------------------------------
```

**R1**

```text
<VortexROS> display ipv6 urpf
Interface  AF   Dir    Mode   Table
-------------------------------------------------------------------------------
Ethernet1  ip6  input  loose  0
-------------------------------------------------------------------------------
```

**PC-A**

```text
$ ping -I 198.18.1.11 -c 3 -W 1 198.51.100.11
PING 198.51.100.11 (198.51.100.11) from 198.18.1.11 : 56(84) bytes of data.

--- 198.51.100.11 ping statistics ---
3 packets transmitted, 0 received, 100% packet loss, time 2070ms
```

**PC-B**

```text
$ tcpdump -i Ethernet0 -nn icmp and src host 198.18.1.11
00:06:35.693665 IP 198.18.1.11 > 198.51.100.11: ICMP echo request, id 45608, seq 1, length 64
00:06:36.739683 IP 198.18.1.11 > 198.51.100.11: ICMP echo request, id 45608, seq 2, length 64
00:06:37.763621 IP 198.18.1.11 > 198.51.100.11: ICMP echo request, id 45608, seq 3, length 64

tcpdump: verbose output suppressed, use -v[v]... for full protocol decode
listening on Ethernet0, link-type EN10MB (Ethernet), snapshot length 262144 bytes
3 packets captured
3 packets received by filter
0 packets dropped by kernel
```

**PC-A**

```text
$ ping -6 -I 2001:db8:bad::11 -c 3 -W 1 2001:db8:102::11
PING 2001:db8:102::11 (2001:db8:102::11) from 2001:db8:bad::11 : 56 data bytes

--- 2001:db8:102::11 ping statistics ---
3 packets transmitted, 0 received, 100% packet loss, time 2038ms
```

**PC-B**

```text
$ tcpdump -i Ethernet0 -nn icmp6 and src host 2001:db8:bad::11
00:06:40.717370 IP6 2001:db8:bad::11 > 2001:db8:102::11: ICMP6, echo request, id 45630, seq 1, length 64
00:06:41.731715 IP6 2001:db8:bad::11 > 2001:db8:102::11: ICMP6, echo request, id 45630, seq 2, length 64
00:06:42.755698 IP6 2001:db8:bad::11 > 2001:db8:102::11: ICMP6, echo request, id 45630, seq 3, length 64

tcpdump: verbose output suppressed, use -v[v]... for full protocol decode
listening on Ethernet0, link-type EN10MB (Ethernet), snapshot length 262144 bytes
3 packets captured
3 packets received by filter
0 packets dropped by kernel
```

**PC-A**

```text
$ ping -c 3 -W 1 198.51.100.11
PING 198.51.100.11 (198.51.100.11) 56(84) bytes of data.
64 bytes from 198.51.100.11: icmp_seq=1 ttl=62 time=0.573 ms
64 bytes from 198.51.100.11: icmp_seq=2 ttl=62 time=0.549 ms
64 bytes from 198.51.100.11: icmp_seq=3 ttl=62 time=0.566 ms

--- 198.51.100.11 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2055ms
rtt min/avg/max/mdev = 0.549/0.562/0.573/0.010 ms
```

**PC-A**

```text
$ ping -6 -c 3 -W 1 2001:db8:102::11
PING 2001:db8:102::11 (2001:db8:102::11) 56 data bytes
64 bytes from 2001:db8:102::11: icmp_seq=1 ttl=62 time=0.439 ms
64 bytes from 2001:db8:102::11: icmp_seq=2 ttl=62 time=0.581 ms
64 bytes from 2001:db8:102::11: icmp_seq=3 ttl=62 time=0.654 ms

--- 2001:db8:102::11 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2039ms
rtt min/avg/max/mdev = 0.439/0.558/0.654/0.089 ms
```

### 撤销检查

**R1**

```text
<VortexROS> display urpf
Interface  AF  Dir  Mode  Table
-------------------------------------------------------------------------------
-------------------------------------------------------------------------------
```

**R1**

```text
<VortexROS> display ipv6 urpf
Interface  AF  Dir  Mode  Table
-------------------------------------------------------------------------------
-------------------------------------------------------------------------------
```

## 撤销与注意事项

在 R1 Ethernet1 撤销 `undo ip urpf` 与 `undo ipv6 urpf`，提交后已采集查询。再撤销两条测试源静态路由和终端附加地址。真实非对称网络不能直接套用 strict；先核对源前缀的返回接口。抓包无请求与 Ping 无回复含义不同。

本页的增量与撤销片段依赖前文已创建的接口、对象和功能，按所述视图追加并提交；它们不代表空设备的完整配置文件。
