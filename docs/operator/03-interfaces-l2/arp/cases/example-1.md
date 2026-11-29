---
nav_title: 配置代理 ARP 地址范围
---

# 配置代理 ARP 地址范围

## 拓扑与配置条件

![配置代理 ARP 地址范围的设备互联](example-1.svg)

R1的Ethernet0连接终端A，Ethernet1连接终端B或服务器。R1已按[数据面激活步骤](../../../../installation/05-vpp-startup.md)完成接口准备。两端使用Linux，下面的终端网卡名Ethernet0应按实际系统替换。地址、桥域与VPN须与既有业务分开。

## 完整配置

**R1**：在系统视图逐层录入后执行`commit`、`return`。确认实际业务后再`save`。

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
arp timeout 900
arp proxy 198.51.100.2 198.51.100.2 interface Ethernet0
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

以下结果对应上面的配置和端口；运行计数、采样时间及接口状态会随实际设备变化。

```text
<VortexROS> display arp proxy
-------------------------------------------------------------------------------
Start Address    End Address      Interface            State
-------------------------------------------------------------------------------
198.51.100.2     198.51.100.2     Ethernet0            active
-------------------------------------------------------------------------------
Total items displayed = 1
```

```text
<VortexROS> display arp interface Ethernet0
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

在R1或对应终端执行的查询与业务结果：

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

用对应的`undo`命令撤销本例新增的功能配置并提交，重新查询相同对象及业务。删除桥域、VLAN或VPN之前，先解除接口和策略引用；不要删除仍被其他业务使用的对象。
