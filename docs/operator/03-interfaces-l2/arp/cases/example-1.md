---
nav_title: 配置代理 ARP 地址范围
---

# 配置代理 ARP 地址范围

## 拓扑与配置条件

![配置代理 ARP 地址范围的设备互联](example-1.svg)

R1 的 GE0/0/1 连接终端 A，GE0/0/2 连接终端 B 或服务器。先按[数据面激活步骤](../../../../installation/05-vpp-startup.md)准备 R1 的端口。将两台 Linux 终端命令中的 `Ethernet0` 换成各自的网卡名。

## 完整配置

**R1** 在系统视图逐级录入配置，执行 `commit`、`return`，验证业务后再执行 `save`。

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
arp timeout 900
arp proxy 198.51.100.2 198.51.100.2 interface GE0/0/1
#
return
```

**终端A（Linux）**：

```sh
sudo ip link set Ethernet0 up
sudo ip address add 192.0.2.2/24 dev Ethernet0
sudo ip -6 address add 2001:db8:10::2/64 dev Ethernet0
sudo ip route replace default via 192.0.2.1
sudo ip -6 route replace default via 2001:db8:10::1
sudo ip route add 198.51.100.0/24 dev Ethernet0
```

**终端B / 服务器（Linux）**：

```sh
sudo ip link set Ethernet0 up
sudo ip address add 198.51.100.2/24 dev Ethernet0
sudo ip -6 address add 2001:db8:20::2/64 dev Ethernet0
sudo ip route replace default via 198.51.100.1
sudo ip -6 route replace default via 2001:db8:20::1
```

## Display实测结果

本例的历史回显中，`Ethernet0` 对应 `GE0/0/1`。

```text
<VortexROS> display arp proxy
-------------------------------------------------------------------------------
Start Address    End Address      Interface            State
-------------------------------------------------------------------------------
198.51.100.2     198.51.100.2     Ethernet0            active
-------------------------------------------------------------------------------
Total items displayed = 1
```

```vortexros-cli
display arp interface GE0/0/1
```

```text
ARP Entry Types: D - Dynamic, S - Static, I - Interface, RD - Redirect
AGE: Time since last update VLAN: VLAN or Bridge Domain

IP ADDRESS      MAC ADDRESS    AGE(M)   TYPE/VLAN    INTERFACE        VPN-INSTANCE
----------------------------------------------------------------------------------------
192.0.2.1       5254-0056-0000          I/-          Ethernet0        default
192.0.2.2       5254-0056-0100          D/-          Ethernet0        default
----------------------------------------------------------------------------------------
Total:2         Dynamic:1        Static:0     Interface:1
Redirect:0
```

## 实际业务验证

```text
PING 198.51.100.2 (198.51.100.2) 56(84) bytes of data.
64 bytes from 198.51.100.2: icmp_seq=1 ttl=63 time=653 ms
64 bytes from 198.51.100.2: icmp_seq=2 ttl=63 time=0.774 ms
64 bytes from 198.51.100.2: icmp_seq=3 ttl=63 time=0.738 ms

--- 198.51.100.2 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2027ms
rtt min/avg/max/mdev = 0.738/218.297/653.381/307.650 ms
```

## 撤销与复查

按配置的相反顺序，用 `undo` 撤销本例新增的配置并提交。
