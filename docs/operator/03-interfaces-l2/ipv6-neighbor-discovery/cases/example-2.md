---
nav_title: 按 VPN 或接口定位邻居
---

# 按 VPN 或接口定位邻居

## 拓扑与配置条件

![按 VPN 或接口定位邻居的设备互联](example-2.svg)

R1的Ethernet0连接终端A，Ethernet1连接终端B或服务器。R1已按[数据面激活步骤](../../../../installation/05-vpp-startup.md)完成接口准备。两端使用Linux，下面的终端网卡名Ethernet0应按实际系统替换。地址、桥域与VPN须与既有业务分开。

## 完整配置

**R1**：在系统视图逐层录入后执行`commit`、`return`。确认实际业务后再`save`。

```vortexros-config
ip vpn-instance BLUE
 ipv4-family
 ipv6-family
#
interface Ethernet0
 ip binding vpn-instance BLUE
 ipv6 enable
 ip address 192.0.2.1 255.255.255.0
 ipv6 address 2001:db8:10::1 64
#
interface Ethernet1
 ipv6 enable
 ip address 198.51.100.1 255.255.255.0
 ipv6 address 2001:db8:20::1 64
#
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
<VortexROS> display ipv6 neighbors vpn-instance BLUE
-------------------------------------------------------------------------------
IPv6 Address : 2001:db8:10::2
Link-layer   : 5254-0056-0100                       State     : -
Interface    : Ethernet0                            Age       : 3
VLAN         : -                                    CEVLAN    : -
VPN name     : BLUE                                 Is Router : -
Secure FLAG  : -
-------------------------------------------------------------------------------
Total: 1        Dynamic: 1      Static: 0
```

```text
<VortexROS> display ipv6 neighbors interface Ethernet0
-------------------------------------------------------------------------------
IPv6 Address : 2001:db8:10::2
Link-layer   : 5254-0056-0100                       State     : -
Interface    : Ethernet0                            Age       : 3
VLAN         : -                                    CEVLAN    : -
VPN name     : BLUE                                 Is Router : -
Secure FLAG  : -
-------------------------------------------------------------------------------
Total: 1        Dynamic: 1      Static: 0
```

## 实际业务验证

在R1或对应终端执行的查询与业务结果：

```text
PING 2001:db8:10::2 (2001:db8:10::2) 56 data bytes
64 bytes from 2001:db8:10::2: icmp_seq=1 ttl=64 time=2.36 ms
64 bytes from 2001:db8:10::2: icmp_seq=2 ttl=64 time=0.798 ms
64 bytes from 2001:db8:10::2: icmp_seq=3 ttl=64 time=0.965 ms

--- 2001:db8:10::2 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2025ms
rtt min/avg/max/mdev = 0.798/1.375/2.362/0.701 ms
```

## 撤销与复查

用对应的`undo`命令撤销本例新增的功能配置并提交，重新查询相同对象及业务。删除桥域、VLAN或VPN之前，先解除接口和策略引用；不要删除仍被其他业务使用的对象。
