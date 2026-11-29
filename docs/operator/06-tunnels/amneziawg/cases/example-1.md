---
nav_title: 双端 AmneziaWG 2.0 参数与业务前缀
---

# 双端 AmneziaWG 2.0 参数与业务前缀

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
amneziawg profile LINK
 junk count 3
 junk size 16 48
 padding init 24
 padding response 28
 padding cookie 20
 padding transport 16
 header init 100 110
 header response 200 210
 header cookie 300 310
 header transport 400 410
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
 tunnel-protocol amneziawg
 privatekey <R1_PRIVATE_KEY>
 source vpn-instance default
 source-port 51820
 amneziawg-profile LINK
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
amneziawg profile LINK
 junk count 3
 junk size 16 48
 padding init 24
 padding response 28
 padding cookie 20
 padding transport 16
 header init 100 110
 header response 200 210
 header cookie 300 310
 header transport 400 410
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
 tunnel-protocol amneziawg
 privatekey <R2_PRIVATE_KEY>
 source vpn-instance default
 source-port 51820
 amneziawg-profile LINK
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

本例采用 2.0 的四类填充和范围 Header，未开启 3.x 专属机制。其他代际的配置差异与当前限制见[版本参数对照](../versions.md)。J 报文不承载用户数据；对端只需按它的角色配置发送参数，真正影响解析的 Header 与前置填充必须兼容。

## Display 与业务实测结果

以下为上述拓扑在 integrated-r20 上的实际节选，公钥来自本轮设备，不是通用部署凭据。`display amneziawg interface` 和 Profile/Peer 查询用于核对声明的配置；这些输出没有提供最近握手时间，不能当作握手运行状态。接口和双向业务另外核对。

**R1**

```text
<VortexROS> ping -c 3 10.44.0.2
PING 10.44.0.2 (10.44.0.2) 56(84) bytes of data.
64 bytes from 10.44.0.2: icmp_seq=1 ttl=64 time=0.778 ms
64 bytes from 10.44.0.2: icmp_seq=2 ttl=64 time=0.766 ms
64 bytes from 10.44.0.2: icmp_seq=3 ttl=64 time=0.967 ms

--- 10.44.0.2 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2038ms
rtt min/avg/max/mdev = 0.766/0.837/0.967/0.092 ms
```

**R1**

```text
<VortexROS> ping ipv6 -c 3 2001:db8:44::2
PING 2001:db8:44::2 (2001:db8:44::2) 56 data bytes
64 bytes from 2001:db8:44::2: icmp_seq=1 ttl=64 time=0.901 ms
64 bytes from 2001:db8:44::2: icmp_seq=2 ttl=64 time=0.852 ms
64 bytes from 2001:db8:44::2: icmp_seq=3 ttl=64 time=0.899 ms

--- 2001:db8:44::2 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2036ms
rtt min/avg/max/mdev = 0.852/0.884/0.901/0.022 ms
```

**R1**

```text
<VortexROS> ping -c 3 198.51.100.2
PING 198.51.100.2 (198.51.100.2) 56(84) bytes of data.
64 bytes from 198.51.100.2: icmp_seq=1 ttl=64 time=0.700 ms
64 bytes from 198.51.100.2: icmp_seq=2 ttl=64 time=0.852 ms
64 bytes from 198.51.100.2: icmp_seq=3 ttl=64 time=0.846 ms

--- 198.51.100.2 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2036ms
rtt min/avg/max/mdev = 0.700/0.799/0.852/0.070 ms
```

**R1**

```text
<VortexROS> ping ipv6 -c 3 2001:db8:2::1
PING 2001:db8:2::1 (2001:db8:2::1) 56 data bytes
64 bytes from 2001:db8:2::1: icmp_seq=1 ttl=64 time=0.792 ms
64 bytes from 2001:db8:2::1: icmp_seq=2 ttl=64 time=0.796 ms
64 bytes from 2001:db8:2::1: icmp_seq=3 ttl=64 time=0.756 ms

--- 2001:db8:2::1 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2082ms
rtt min/avg/max/mdev = 0.756/0.781/0.796/0.018 ms
```

**R1**

```text
<VortexROS> display amneziawg interface Tunnel10
Interface : Tunnel10
  Source :
  Underlay VPN : default
  Source Port : 51820
  Public Key : 7uPF7LJiLyq9qkaLyUwkOV4vTIutpImp/RSvo21Nmik=
  Profile : LINK
```

**R1**

```text
<VortexROS> display amneziawg peer LINK REMOTE
AmneziaWG Profile : LINK
  Junk : count 3, size 16-48
  Padding : init 24, response 28, cookie 20, transport 16, content 0-0
  Headers : init 100-110, response 200-210, cookie 300-310, transport 400-410
  Timing : rekey-after 0-0, rekey-timeout 0-0, reject-after 0-0, keepalive-timeout 0-0, handshake-attempts 0-0
  Header Protection : disabled
  Random Trailers : disabled
  Disable Cookies : disabled
  Peer : REMOTE
    Source :
    Destination : 192.0.2.2
    Underlay VPN : inherit
    Port : 51820
    Keepalive : 5
    Allowed-IP : 10.44.0.0/30,198.51.100.2/32,2001:db8:2::1/128,2001:db8:44::/64
```

**R2**

```text
<VortexROS> ping -c 3 10.44.0.1
PING 10.44.0.1 (10.44.0.1) 56(84) bytes of data.
64 bytes from 10.44.0.1: icmp_seq=1 ttl=64 time=0.942 ms
64 bytes from 10.44.0.1: icmp_seq=2 ttl=64 time=0.845 ms
64 bytes from 10.44.0.1: icmp_seq=3 ttl=64 time=0.660 ms

--- 10.44.0.1 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2037ms
rtt min/avg/max/mdev = 0.660/0.815/0.942/0.116 ms
```

**R2**

```text
<VortexROS> ping ipv6 -c 3 2001:db8:44::1
PING 2001:db8:44::1 (2001:db8:44::1) 56 data bytes
64 bytes from 2001:db8:44::1: icmp_seq=1 ttl=64 time=0.731 ms
64 bytes from 2001:db8:44::1: icmp_seq=2 ttl=64 time=0.694 ms
64 bytes from 2001:db8:44::1: icmp_seq=3 ttl=64 time=0.857 ms

--- 2001:db8:44::1 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2032ms
rtt min/avg/max/mdev = 0.694/0.760/0.857/0.069 ms
```

**R2**

```text
<VortexROS> ping -c 3 198.51.100.1
PING 198.51.100.1 (198.51.100.1) 56(84) bytes of data.
64 bytes from 198.51.100.1: icmp_seq=1 ttl=64 time=0.777 ms
64 bytes from 198.51.100.1: icmp_seq=2 ttl=64 time=0.677 ms
64 bytes from 198.51.100.1: icmp_seq=3 ttl=64 time=0.710 ms

--- 198.51.100.1 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2084ms
rtt min/avg/max/mdev = 0.677/0.721/0.777/0.041 ms
```

**R2**

```text
<VortexROS> ping ipv6 -c 3 2001:db8:1::1
PING 2001:db8:1::1 (2001:db8:1::1) 56 data bytes
64 bytes from 2001:db8:1::1: icmp_seq=1 ttl=64 time=0.923 ms
64 bytes from 2001:db8:1::1: icmp_seq=2 ttl=64 time=0.771 ms
64 bytes from 2001:db8:1::1: icmp_seq=3 ttl=64 time=0.735 ms

--- 2001:db8:1::1 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2088ms
rtt min/avg/max/mdev = 0.735/0.809/0.923/0.081 ms
```

**R2**

```text
<VortexROS> display amneziawg interface Tunnel10
Interface : Tunnel10
  Source :
  Underlay VPN : default
  Source Port : 51820
  Public Key : ri69qnRnmrqEEab6ulPLYytkedP/qxXej5WSTuoV9wg=
  Profile : LINK
```

**R2**

```text
<VortexROS> display amneziawg peer LINK REMOTE
AmneziaWG Profile : LINK
  Junk : count 3, size 16-48
  Padding : init 24, response 28, cookie 20, transport 16, content 0-0
  Headers : init 100-110, response 200-210, cookie 300-310, transport 400-410
  Timing : rekey-after 0-0, rekey-timeout 0-0, reject-after 0-0, keepalive-timeout 0-0, handshake-attempts 0-0
  Header Protection : disabled
  Random Trailers : disabled
  Disable Cookies : disabled
  Peer : REMOTE
    Source :
    Destination : 192.0.2.1
    Underlay VPN : inherit
    Port : 51820
    Keepalive : 5
    Allowed-IP : 10.44.0.0/30,198.51.100.1/32,2001:db8:1::1/128,2001:db8:44::/64
```

**R1**

```text
<VortexROS> display amneziawg profile LINK
AmneziaWG Profile : LINK
  Junk : count 3, size 16-48
  Padding : init 24, response 28, cookie 20, transport 16, content 0-0
  Headers : init 100-110, response 200-210, cookie 300-310, transport 400-410
  Timing : rekey-after 0-0, rekey-timeout 0-0, reject-after 0-0, keepalive-timeout 0-0, handshake-attempts 0-0
  Header Protection : disabled
  Random Trailers : disabled
  Disable Cookies : disabled
  Peer : REMOTE
    Source :
    Destination : 192.0.2.2
    Underlay VPN : inherit
    Port : 51820
    Keepalive : 5
    Allowed-IP : 10.44.0.0/30,198.51.100.2/32,2001:db8:2::1/128,2001:db8:44::/64
```

## 撤销与注意事项

先撤销指向 Tunnel10 的业务静态路由，再从接口解除 Profile 引用或删除 Tunnel10，最后删除已无引用的 Profile。重新应用后用新流量验证双方可达。MTU 1320 是本例选择，生产值应按底层路径及封装开销确定。PHY/Protocol 为 UP 不能替代 Peer 已认证及实际转发；维护后仍须重测两族业务。
