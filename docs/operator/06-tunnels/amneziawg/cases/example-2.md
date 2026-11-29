---
nav_title: 主动端与自动学习端点的应答端
---

# 主动端与自动学习端点的应答端

## 拓扑与配置条件

![R1、R2 的物理链路与加密隧道](example-2.svg)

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

本例沿用相同物理地址和业务前缀。R1 为主动端，省略 `source-port`，使用动态源端口；R2 监听 UDP/51820，Peer 不配置 `destination`，从通过认证的主动端报文学习实际端点。两端仍需要公钥、Allowed IP 和业务路由。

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

## Display 与业务实测结果

以下是 integrated-r20 上按上述主动/应答配置采集的结果。应答端未声明目的地址，因此配置查询中的 Destination 为空，这是自动学习场景的配置含义；查询没有输出最近握手时间，不能用它判断握手是否完成。实际业务在主动端发起后从两侧测试。

**R1**

```text
<VortexROS> ping -c 3 198.51.100.2
PING 198.51.100.2 (198.51.100.2) 56(84) bytes of data.
64 bytes from 198.51.100.2: icmp_seq=1 ttl=64 time=0.923 ms
64 bytes from 198.51.100.2: icmp_seq=2 ttl=64 time=0.781 ms
64 bytes from 198.51.100.2: icmp_seq=3 ttl=64 time=0.805 ms

--- 198.51.100.2 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2014ms
rtt min/avg/max/mdev = 0.781/0.836/0.923/0.062 ms
```

**R1**

```text
<VortexROS> ping ipv6 -c 3 2001:db8:2::1
PING 2001:db8:2::1 (2001:db8:2::1) 56 data bytes
64 bytes from 2001:db8:2::1: icmp_seq=1 ttl=64 time=1.36 ms
64 bytes from 2001:db8:2::1: icmp_seq=2 ttl=64 time=1.63 ms
64 bytes from 2001:db8:2::1: icmp_seq=3 ttl=64 time=0.805 ms

--- 2001:db8:2::1 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2003ms
rtt min/avg/max/mdev = 0.805/1.267/1.633/0.344 ms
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

**R2**

```text
<VortexROS> ping -c 3 198.51.100.1
PING 198.51.100.1 (198.51.100.1) 56(84) bytes of data.
64 bytes from 198.51.100.1: icmp_seq=1 ttl=64 time=0.998 ms
64 bytes from 198.51.100.1: icmp_seq=2 ttl=64 time=1.12 ms
64 bytes from 198.51.100.1: icmp_seq=3 ttl=64 time=0.690 ms

--- 198.51.100.1 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2003ms
rtt min/avg/max/mdev = 0.690/0.934/1.115/0.179 ms
```

**R2**

```text
<VortexROS> ping ipv6 -c 3 2001:db8:1::1
PING 2001:db8:1::1 (2001:db8:1::1) 56 data bytes
64 bytes from 2001:db8:1::1: icmp_seq=1 ttl=64 time=0.873 ms
64 bytes from 2001:db8:1::1: icmp_seq=2 ttl=64 time=0.866 ms
64 bytes from 2001:db8:1::1: icmp_seq=3 ttl=64 time=0.758 ms

--- 2001:db8:1::1 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2079ms
rtt min/avg/max/mdev = 0.758/0.832/0.873/0.052 ms
```

**R2**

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
    Destination :
    Underlay VPN : inherit
    Port : 0
    Keepalive : 5
    Allowed-IP : 10.44.0.0/30,198.51.100.1/32,2001:db8:1::1/128,2001:db8:44::/64
```

## 注意事项

应答端无法在尚未收到认证报文时主动联系一个未知端点。主动端位于 NAT 后时按需要配置持久保活。`destination` 为空不表示允许任意公钥，Peer 身份和 Allowed IP 仍须匹配。私钥及其公钥的准备方式与固定端点案例相同。端点迁移后通过新的实际流量确认双向恢复，不以接口为 UP 代替认证和业务。
