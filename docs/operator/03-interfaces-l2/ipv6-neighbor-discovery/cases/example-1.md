---
nav_title: 设置静态 IPv6 邻居与老化
---

# 设置静态 IPv6 邻居与老化

## 拓扑与配置条件

![设置静态 IPv6 邻居与老化的设备互联](example-1.svg)

R1的Ethernet0连接终端A，Ethernet1连接终端B或服务器。R1已按[数据面激活步骤](../../../../installation/05-vpp-startup.md)完成接口准备。两端使用Linux，下面的终端网卡名Ethernet0应按实际系统替换。地址、桥域与VPN须与既有业务分开。

## 完整配置

**R1**：在系统视图逐层录入后执行`commit`、`return`。确认实际业务后再`save`。

```vortexros-config
enable switch
vlan 100
#
interface Ethernet0
 portswitch
 port link-type access
 port default vlan 100
#
interface Ethernet1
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

静态表项使用本例终端MAC：A为`5254-0056-0100`，B为`5254-0056-0101`。在实际终端用`ip link show Ethernet0`查询MAC，并同步替换R1的静态配置，不能照抄一个不属于对端的MAC。

## Display实测结果

以下结果对应上面的配置和端口；运行计数、采样时间及接口状态会随实际设备变化。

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
IPv6 Address : 2001:db8:10::11
Link-layer   : 5254-0056-0100                       State     : -
Interface    : Vlanif100                            Age       : -
VLAN         : 100                                  CEVLAN    : -
VPN name     : default                              Is Router : -
Secure FLAG  : -
-------------------------------------------------------------------------------
Total: 1        Dynamic: 0      Static: 1
```

## 实际业务验证

在R1或对应终端执行的查询与业务结果：

```text
PING 192.0.2.22 (192.0.2.22) 56(84) bytes of data.
64 bytes from 192.0.2.22: icmp_seq=1 ttl=64 time=6.58 ms
64 bytes from 192.0.2.22: icmp_seq=2 ttl=64 time=0.782 ms
64 bytes from 192.0.2.22: icmp_seq=3 ttl=64 time=0.800 ms

--- 192.0.2.22 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2003ms
rtt min/avg/max/mdev = 0.782/2.721/6.583/2.730 ms
```

在R1或对应终端执行的查询与业务结果：

```text
PING 2001:db8:10::11 (2001:db8:10::11) 56 data bytes
64 bytes from 2001:db8:10::11: icmp_seq=1 ttl=64 time=1.76 ms
64 bytes from 2001:db8:10::11: icmp_seq=2 ttl=64 time=0.796 ms
64 bytes from 2001:db8:10::11: icmp_seq=3 ttl=64 time=0.708 ms

--- 2001:db8:10::11 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2038ms
rtt min/avg/max/mdev = 0.708/1.086/1.756/0.474 ms
```

## 撤销与复查

用对应的`undo`命令撤销本例新增的功能配置并提交，重新查询相同对象及业务。删除桥域、VLAN或VPN之前，先解除接口和策略引用；不要删除仍被其他业务使用的对象。
