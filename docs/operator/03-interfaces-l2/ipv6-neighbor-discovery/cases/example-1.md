---
nav_title: 设置静态 IPv6 邻居与老化
---

# 设置静态 IPv6 邻居与老化

## 拓扑与配置条件

![设置静态 IPv6 邻居与老化的设备互联](example-1.svg)

R1 的 GE0/0/1 连接终端 A，GE0/0/2 连接终端 B 或服务器。先按[数据面激活步骤](../../../../installation/05-vpp-startup.md)准备 R1 的端口。将两台 Linux 终端命令中的 `Ethernet0` 换成各自的网卡名。

## 完整配置

**R1** 在系统视图逐级录入配置，执行 `commit`、`return`，验证业务后再执行 `save`。

```vortexros-config
enable switch
vlan 100
#
interface GE0/0/1
 portswitch
 port link-type access
 port default vlan 100
#
interface GE0/0/2
 portswitch
 port link-type access
 port default vlan 100
#
interface Vlanif100
 ipv6 enable
 ipv6 address 2001:db8:10::1 64
#
ipv6 nd stale-timeout 1800
ipv6 nd max-number 65536
ipv6 nd recycle enable
ipv6 neighbor 2001:db8:10::11 5254-0056-0100 interface Vlanif100
#
return
```

**终端A（Linux）**：

```sh
sudo ip link set Ethernet0 up
sudo ip address add 192.0.2.11/24 dev Ethernet0
sudo ip -6 address add 2001:db8:10::11/64 dev Ethernet0
```

**终端B / 服务器（Linux）**：

```sh
sudo ip link set Ethernet0 up
sudo ip address add 192.0.2.22/24 dev Ethernet0
sudo ip -6 address add 2001:db8:10::22/64 dev Ethernet0
```

本例中，终端 A 和 B 的 MAC 地址分别是 `5254-0056-0100` 和 `5254-0056-0101`。在各自的 Linux 终端执行 `ip link show Ethernet0`，用实际 MAC 地址替换 R1 静态表项中的示例值。

## Display实测结果

```text
<VortexROS> display ipv6 nd
IPv6 Neighbor Discovery
-------------------------------------------------------------------------------
Maximum neighbors : 65536
Stale timeout     : 1800 seconds
Entry recycling   : enabled
```

```text
<VortexROS> display ipv6 neighbors static
-------------------------------------------------------------------------------
IPv6 Address : 2001:db8:10::11                          VPN-Instance : default
Link-layer   : 5254-0056-0100                           Interface    : Vlanif100
Type         : Static                                   State        : -
Age          : -                                        Is Router    : -
VLAN         : 100                                      CEVLAN       : -
Secure FLAG  : -
-------------------------------------------------------------------------------
Total: 1        Dynamic: 0      Static: 1
```

## 实际业务验证

```text
PING 192.0.2.22 (192.0.2.22) 56(84) bytes of data.
64 bytes from 192.0.2.22: icmp_seq=1 ttl=64 time=0.558 ms
64 bytes from 192.0.2.22: icmp_seq=2 ttl=64 time=0.361 ms
64 bytes from 192.0.2.22: icmp_seq=3 ttl=64 time=0.303 ms

--- 192.0.2.22 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2042ms
rtt min/avg/max/mdev = 0.303/0.407/0.558/0.109 ms
```

```text
<VortexROS> ping ipv6 -c 3 2001:db8:10::11
PING 2001:db8:10::11 (2001:db8:10::11) 56 data bytes
64 bytes from 2001:db8:10::11: icmp_seq=1 ttl=64 time=0.559 ms
64 bytes from 2001:db8:10::11: icmp_seq=2 ttl=64 time=0.519 ms
64 bytes from 2001:db8:10::11: icmp_seq=3 ttl=64 time=0.513 ms

--- 2001:db8:10::11 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2051ms
rtt min/avg/max/mdev = 0.513/0.530/0.559/0.020 ms
```

## 撤销与复查

按配置的相反顺序，用 `undo` 撤销本例新增的配置并提交。
