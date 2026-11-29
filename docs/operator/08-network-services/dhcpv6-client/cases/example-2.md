---
nav_title: PD-only 前缀委派与下游地址
---

# PD-only 前缀委派与下游地址

## 拓扑与配置条件

![本例的设备与接口连接](example-2.svg)

R1 Ethernet0 与 R2 Ethernet0 直连，地址为2001:db8:20::1/64和::2/64。R1 从2001:db8:100::/56分配/64，R2 使用命名前缀 CPE-PREFIX 派生到 Ethernet1，PC 接这个下游接口。本例只申请 IA_PD，不申请 IA_NA。

## 完整配置

先完成数据面激活，分别在系统视图录入以下配置，再执行 `commit`、`return`。验证后 `save`。

**R1**

```vortexros-config
enable dhcp server
#
dhcpv6 pool PD
 prefix-delegation 2001:db8:100::/56 64 life-time 3600 1800
#
interface Ethernet0
 ipv6 enable
 ipv6 address 2001:db8:20::1 64
 dhcpv6 server PD
#
return
```

**R2**

```vortexros-config
interface Ethernet0
 ipv6 enable
 ipv6 address 2001:db8:20::2 64
 dhcpv6 client pd CPE-PREFIX
#
interface Ethernet1
 ipv6 enable
 ipv6 address dhcpv6-prefix CPE-PREFIX ::1/64
#
return
```

## 下游 PC

租约实际分配的/64见下面查询。使用该前缀为 PC 配置地址和网关，本轮为：

```sh
sudo ip -6 addr add 2001:db8:100:1::2/64 dev Ethernet0
sudo ip link set Ethernet0 up
sudo ip -6 route replace default via 2001:db8:100:1::1
```

DHCPv6 本身不分配默认路由。需要自动给 PC 配置默认路由时，另按[路由通告](../../../04-ip-routing/ipv6-router-advertisement.md)启用 RA；本例使用静态网关。

## Display 与业务实测结果

以下来自上述配置的 integrated-r20 实际输出。

**R2**

```text
<VortexROS> display dhcpv6 client prefix
Prefix-Name  Interface  Delegated-Prefix     VPN-Instance  State
CPE-PREFIX   Ethernet0  2001:db8:100:1::/64  default       running
```

**R2**

```text
<VortexROS> display ipv6 interface brief
*down: administratively down
^down: standby down
(s): spoofing

The number of interface that is UP in Physical is 2
The number of interface that is DOWN in Physical is 0
The number of interface that is UP in Protocol is 2
The number of interface that is DOWN in Protocol is 0

Interface               IPv6 Address/Mask        Physical  Protocol  VPN-Instance
Ethernet0               2001:db8:20::2/64        up        up        default
Ethernet1               2001:db8:100:1::1/64     up        up        default
```

**R2**

```text
<VortexROS> display ipv6 interface Ethernet1
Ethernet1 current state : UP
IPv6 protocol current state : UP
  IPv6 configured      : enabled
  VPN instance         : default
  IPv6 addresses (actual):
    2001:db8:100:1::1/64
    fe80::5054:ff:fe56:101/64
  SLAAC configured     : disabled
  RA default learning  : disabled
  Temporary addresses  : disabled
  RA sending configured: disabled
  RA flags configured  : M=false O=false
  RA router lifetime   : 1800 seconds
```

```text
$ ping -6 -c 3 -W 2 2001:db8:100:1::1
PING 2001:db8:100:1::1 (2001:db8:100:1::1) 56 data bytes
64 bytes from 2001:db8:100:1::1: icmp_seq=1 ttl=64 time=0.726 ms
64 bytes from 2001:db8:100:1::1: icmp_seq=2 ttl=64 time=0.343 ms
64 bytes from 2001:db8:100:1::1: icmp_seq=3 ttl=64 time=0.391 ms

--- 2001:db8:100:1::1 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2046ms
rtt min/avg/max/mdev = 0.343/0.486/0.726/0.170 ms

```

## 撤销与注意事项

先解除下游接口的命名前缀引用，再在上联执行 `undo dhcpv6 client pd CPE-PREFIX` 并提交。随后撤销服务器监听和未使用的池。前缀来自租约，重连后不保证仍分配同一子网；终端配置也应随实际前缀更新。续租或零有效期撤销后，应同时核对前缀记录与派生接口地址。
