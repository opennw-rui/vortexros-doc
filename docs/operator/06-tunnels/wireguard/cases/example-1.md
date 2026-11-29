---
nav_title: 双端 WireGuard 与业务前缀
---

# 双端 WireGuard 与业务前缀

## 拓扑与配置条件

![R1、R2 的物理链路与加密隧道](example-1.svg)

R1 Ethernet0 为 192.0.2.1/24，R2 Ethernet0 为 192.0.2.2/24。两端以 UDP/51820 建立 Tunnel10，隧道内为 10.44.0.0/30、2001:db8:44::/64。各自的 LoopBack0 模拟远端业务，额外使用静态路由指向隧道。先完成数据面激活及底层连通，再配置加密隧道。

## 准备密钥

两端分别准备一对 WireGuard 格式密钥，私钥只留在相应设备，交换公钥。可在安装了 WireGuard 工具的安全管理终端执行：

```sh
umask 077
wg genkey > private.key
wg pubkey < private.key > public.key
```

分别保存 R1、R2 的密钥，替换下面所有 `<R1_PRIVATE_KEY>`、`<R2_PRIVATE_KEY>`、`<R1_PUBLIC_KEY>`、`<R2_PUBLIC_KEY>`。它们是占位符，不能原样输入。接口上的 `privatekey auto` 也可生成本机密钥，查询本机公钥后仍须将实际公钥交给对端。

## 完整配置

分别在系统视图录入，最后执行 `commit`、`return`。配置中的 `#` 是视图分节；逐行交互时用 `quit` 返回正确层级。

**R1**

```vortexros-config
interface Ethernet0
 ip address 192.0.2.1 255.255.255.0
#
interface LoopBack0
 ip address 198.51.100.1 32
 ipv6 enable
 ipv6 address 2001:db8:1::1 128
#
wireguard profile LINK
 peer REMOTE
  publickey <R2_PUBLIC_KEY>
  allowd-ip 10.44.0.0 30
  allowd-ip 2001:db8:44:: 64
  allowd-ip 198.51.100.2 32
  allowd-ip 2001:db8:2::1 128
  destination 192.0.2.2 port 51820
  keepalive 5
#
interface Tunnel10
 tunnel-protocol wireguard
 privatekey <R1_PRIVATE_KEY>
 source vpn-instance default
 source-port 51820
 wireguard-profile LINK
 mtu 1320
 ip address 10.44.0.1 255.255.255.252
 ipv6 enable
 ipv6 address 2001:db8:44::1 64
#
ip route-static 198.51.100.2 32 10.44.0.2 Tunnel10
ipv6 route-static 2001:db8:2::1 128 2001:db8:44::2 Tunnel10
#
return
```

**R2**

```vortexros-config
interface Ethernet0
 ip address 192.0.2.2 255.255.255.0
#
interface LoopBack0
 ip address 198.51.100.2 32
 ipv6 enable
 ipv6 address 2001:db8:2::1 128
#
wireguard profile LINK
 peer REMOTE
  publickey <R1_PUBLIC_KEY>
  allowd-ip 10.44.0.0 30
  allowd-ip 2001:db8:44:: 64
  allowd-ip 198.51.100.1 32
  allowd-ip 2001:db8:1::1 128
  destination 192.0.2.1 port 51820
  keepalive 5
#
interface Tunnel10
 tunnel-protocol wireguard
 privatekey <R2_PRIVATE_KEY>
 source vpn-instance default
 source-port 51820
 wireguard-profile LINK
 mtu 1320
 ip address 10.44.0.2 255.255.255.252
 ipv6 enable
 ipv6 address 2001:db8:44::2 64
#
ip route-static 198.51.100.1 32 10.44.0.1 Tunnel10
ipv6 route-static 2001:db8:1::1 128 2001:db8:44::1 Tunnel10
#
return
```

Allowed IP 包含隧道直连前缀与对端业务主机路由。它负责 Peer 的地址归属，不能替代到其他业务网段的系统路由。本例另配了双栈静态业务路由，并在对端提供反向配置。省略显式底层源地址时，设备按对端目的地址在相应底层 VPN 中选源。

## Display 与业务实测结果

以下为上述拓扑在 integrated-r20 上的实际节选，公钥来自本轮设备，不是通用部署凭据。`display wireguard interface` 和 Profile/Peer 查询用于核对声明的配置；这些输出没有提供最近握手时间，不能当作握手运行状态。接口和双向业务另外核对。

**R1**

```text
<VortexROS> ping -c 3 10.44.0.2
PING 10.44.0.2 (10.44.0.2) 56(84) bytes of data.
64 bytes from 10.44.0.2: icmp_seq=1 ttl=64 time=0.845 ms
64 bytes from 10.44.0.2: icmp_seq=2 ttl=64 time=0.705 ms
64 bytes from 10.44.0.2: icmp_seq=3 ttl=64 time=0.713 ms

--- 10.44.0.2 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2071ms
rtt min/avg/max/mdev = 0.705/0.754/0.845/0.064 ms
```

**R1**

```text
<VortexROS> ping ipv6 -c 3 2001:db8:44::2
PING 2001:db8:44::2 (2001:db8:44::2) 56 data bytes
64 bytes from 2001:db8:44::2: icmp_seq=1 ttl=64 time=1.29 ms
64 bytes from 2001:db8:44::2: icmp_seq=2 ttl=64 time=0.717 ms
64 bytes from 2001:db8:44::2: icmp_seq=3 ttl=64 time=0.833 ms

--- 2001:db8:44::2 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2047ms
rtt min/avg/max/mdev = 0.717/0.945/1.286/0.245 ms
```

**R1**

```text
<VortexROS> ping -c 3 198.51.100.2
PING 198.51.100.2 (198.51.100.2) 56(84) bytes of data.
64 bytes from 198.51.100.2: icmp_seq=1 ttl=64 time=0.717 ms
64 bytes from 198.51.100.2: icmp_seq=2 ttl=64 time=0.867 ms
64 bytes from 198.51.100.2: icmp_seq=3 ttl=64 time=0.802 ms

--- 198.51.100.2 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2030ms
rtt min/avg/max/mdev = 0.717/0.795/0.867/0.061 ms
```

**R1**

```text
<VortexROS> ping ipv6 -c 3 2001:db8:2::1
PING 2001:db8:2::1 (2001:db8:2::1) 56 data bytes
64 bytes from 2001:db8:2::1: icmp_seq=1 ttl=64 time=0.811 ms
64 bytes from 2001:db8:2::1: icmp_seq=2 ttl=64 time=0.826 ms
64 bytes from 2001:db8:2::1: icmp_seq=3 ttl=64 time=0.842 ms

--- 2001:db8:2::1 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2057ms
rtt min/avg/max/mdev = 0.811/0.826/0.842/0.012 ms
```

**R1**

```text
<VortexROS> display wireguard interface
Interface : Tunnel10
  Source :
  Underlay VPN : default
  Source Port : 51820
  Public Key : 7uPF7LJiLyq9qkaLyUwkOV4vTIutpImp/RSvo21Nmik=
  Profile : LINK
```

**R1**

```text
<VortexROS> display interface Tunnel10
Tunnel10 current state : UP
Line protocol current state : UP
Description:
Route Port,The Maximum Transmit Unit is 1320
Internet Address is 10.44.0.1/30
IPv6 Address is 2001:db8:44::1/64
IPv6 Address is fe80::b499:a353:536e:c9e8/64 Sub
IP Sending Frames' Format is PKTFMT_ETHNT_2, Hardware address is 0000-0000-0000
Last physical up time   : 2026-11-29 12:29:09 UTC+00:00
Last physical down time : -
Physical is Tunnel
VPN-Instance Name is default
Tunnel protocol: wireguard
Current system time: 2026-11-29 12:29:24+00:00
Current input rate 0 bits/sec, 0 packets/sec
Current output rate 0 bits/sec, 0 packets/sec
Last 300 seconds input rate -- bits/sec, -- packets/sec
Last 300 seconds output rate -- bits/sec, -- packets/sec

Input:  13 packets, 1128 bytes
Output: 12 packets, 1848 bytes

    Input bandwidth utilization  : --
    Output bandwidth utilization : --

Dataplane statistics:
  Detailed counters     : disabled
  Flow steering         : disabled
  Dropped packets       : 0
  Punted packets        : 0
  Transmit errors       : 0
```

**R2**

```text
<VortexROS> ping -c 3 10.44.0.1
PING 10.44.0.1 (10.44.0.1) 56(84) bytes of data.
64 bytes from 10.44.0.1: icmp_seq=1 ttl=64 time=2.20 ms
64 bytes from 10.44.0.1: icmp_seq=2 ttl=64 time=0.821 ms
64 bytes from 10.44.0.1: icmp_seq=3 ttl=64 time=0.748 ms

--- 10.44.0.1 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2017ms
rtt min/avg/max/mdev = 0.748/1.256/2.200/0.667 ms
```

**R2**

```text
<VortexROS> ping ipv6 -c 3 2001:db8:44::1
PING 2001:db8:44::1 (2001:db8:44::1) 56 data bytes
64 bytes from 2001:db8:44::1: icmp_seq=1 ttl=64 time=0.830 ms
64 bytes from 2001:db8:44::1: icmp_seq=2 ttl=64 time=0.807 ms
64 bytes from 2001:db8:44::1: icmp_seq=3 ttl=64 time=0.743 ms

--- 2001:db8:44::1 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2084ms
rtt min/avg/max/mdev = 0.743/0.793/0.830/0.036 ms
```

**R2**

```text
<VortexROS> ping -c 3 198.51.100.1
PING 198.51.100.1 (198.51.100.1) 56(84) bytes of data.
64 bytes from 198.51.100.1: icmp_seq=1 ttl=64 time=0.873 ms
64 bytes from 198.51.100.1: icmp_seq=2 ttl=64 time=0.739 ms
64 bytes from 198.51.100.1: icmp_seq=3 ttl=64 time=0.741 ms

--- 198.51.100.1 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2045ms
rtt min/avg/max/mdev = 0.739/0.784/0.873/0.062 ms
```

**R2**

```text
<VortexROS> ping ipv6 -c 3 2001:db8:1::1
PING 2001:db8:1::1 (2001:db8:1::1) 56 data bytes
64 bytes from 2001:db8:1::1: icmp_seq=1 ttl=64 time=0.808 ms
64 bytes from 2001:db8:1::1: icmp_seq=2 ttl=64 time=0.811 ms
64 bytes from 2001:db8:1::1: icmp_seq=3 ttl=64 time=0.763 ms

--- 2001:db8:1::1 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2045ms
rtt min/avg/max/mdev = 0.763/0.794/0.811/0.021 ms
```

**R2**

```text
<VortexROS> display wireguard interface
Interface : Tunnel10
  Source :
  Underlay VPN : default
  Source Port : 51820
  Public Key : ri69qnRnmrqEEab6ulPLYytkedP/qxXej5WSTuoV9wg=
  Profile : LINK
```

**R2**

```text
<VortexROS> display interface Tunnel10
Tunnel10 current state : UP
Line protocol current state : UP
Description:
Route Port,The Maximum Transmit Unit is 1320
Internet Address is 10.44.0.2/30
IPv6 Address is 2001:db8:44::2/64
IPv6 Address is fe80::2795:7d4b:49e0:9535/64 Sub
IP Sending Frames' Format is PKTFMT_ETHNT_2, Hardware address is 0000-0000-0000
Last physical up time   : 2026-11-29 12:29:09 UTC+00:00
Last physical down time : -
Physical is Tunnel
VPN-Instance Name is default
Tunnel protocol: wireguard
Current system time: 2026-11-29 12:29:37+00:00
Current input rate 0 bits/sec, 0 packets/sec
Current output rate 0 bits/sec, 0 packets/sec
Last 300 seconds input rate -- bits/sec, -- packets/sec
Last 300 seconds output rate -- bits/sec, -- packets/sec

Input:  25 packets, 2256 bytes
Output: 24 packets, 3696 bytes

    Input bandwidth utilization  : --
    Output bandwidth utilization : --

Dataplane statistics:
  Detailed counters     : disabled
  Flow steering         : disabled
  Dropped packets       : 0
  Punted packets        : 0
  Transmit errors       : 0
```

## 撤销与注意事项

先撤销指向 Tunnel10 的业务静态路由，再从接口解除 Profile 引用或删除 Tunnel10，最后删除已无引用的 Profile。重新应用后用新流量验证双方可达。MTU 1320 是本例选择，生产值应按底层路径及封装开销确定。PHY/Protocol 为 UP 不能替代 Peer 已认证及实际转发；维护后仍须重测两族业务。
