# 真实 Packet Too Big 与路径 MTU 学习

## 拓扑与配置条件

![真实 Packet Too Big 与路径 MTU 学习](packet-too-big.svg)

Linux 客户端 Ethernet0：2001:db8:12::2/64，接 R1 Ethernet0：2001:db8:12::1/64。R1 Ethernet1：2001:db8:20::1/64、MTU 1280，接服务器 Ethernet0：2001:db8:20::2/64、MTU 1280。两个网段通过 R1 路由，不能让客户端直接拥有目的地址。

## 完整配置与操作

**R1**：
```vortexros-config
interface Ethernet0
 ipv6 enable
 ipv6 address 2001:db8:12::1 64
#
interface Ethernet1
 mtu 1280
 ipv6 enable
 ipv6 address 2001:db8:20::1 64
#
return
```
**Linux 客户端（使用 VortexROS Linux 接口配置）**：
```vortexros-config
interface Ethernet0
 ipv6 enable
 ipv6 address 2001:db8:12::2 64
#
ipv6 route-static 2001:db8:20:: 64 2001:db8:12::1
#
return
```
**Linux 服务器**：

```sh
sudo ip link set Ethernet0 mtu 1280 up
sudo ip -6 address add 2001:db8:20::2/64 dev Ethernet0
sudo ip -6 route replace default via 2001:db8:20::1
```

提交客户端和 R1 配置后，先确认小报文和邻居正常，再从客户端发送 1400 字节负载，然后改为 1200 字节。

## 实测结果


### 收到 Packet Too Big · R2

```text
<VortexROS> ping ipv6 -c 2 -s 1400 2001:db8:20::2
PING 2001:db8:20::2 (2001:db8:20::2) 1400 data bytes
From 2001:db8:12::1 icmp_seq=1 Packet too big: mtu=1280
1408 bytes from 2001:db8:20::2: icmp_seq=2 ttl=63 time=0.697 ms

--- 2001:db8:20::2 ping statistics ---
2 packets transmitted, 1 received, +1 errors, 50% packet loss, time 1039ms
rtt min/avg/max/mdev = 0.697/0.697/0.697/0.000 ms
```

```text
<VortexROS> display ipv6 pathmtu
IPv6 Address    Path MTU  VPN-Instance  Table ID
2001:db8:20::2  1280      default       254
```

### 减小负载后 · R2

```text
<VortexROS> ping ipv6 -c 3 -s 1200 2001:db8:20::2
PING 2001:db8:20::2 (2001:db8:20::2) 1200 data bytes
1208 bytes from 2001:db8:20::2: icmp_seq=1 ttl=63 time=0.622 ms
1208 bytes from 2001:db8:20::2: icmp_seq=2 ttl=63 time=0.721 ms
1208 bytes from 2001:db8:20::2: icmp_seq=3 ttl=63 time=0.630 ms

--- 2001:db8:20::2 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2068ms
rtt min/avg/max/mdev = 0.622/0.657/0.721/0.044 ms
```

## 撤销与注意事项

IPv6 路由器不分片过境大包，返回 Packet Too Big，客户端学习 MTU 1280。`-s` 指 ICMP 负载而非整个 IPv6 包长。不能阻止必需的 ICMPv6 错误消息，否则会出现小包可达、大包不通。撤销测试后恢复接口 MTU 和静态路由。
