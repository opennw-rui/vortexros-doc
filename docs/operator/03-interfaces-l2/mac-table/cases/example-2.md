---
nav_title: 配置静态 MAC 表项
---

# 配置静态 MAC 表项

## 拓扑与配置条件

![配置静态 MAC 表项的设备互联](example-2.svg)

R1的Ethernet0连接终端A，Ethernet1连接终端B或服务器。R1已按[数据面激活步骤](../../../../installation/05-vpp-startup.md)完成接口准备。两端使用Linux，下面的终端网卡名Ethernet0应按实际系统替换。地址、桥域与VPN须与既有业务分开。

## 完整配置

**R1**：在系统视图逐层录入后执行`commit`、`return`。确认实际业务后再`save`。

```vortexros-config
enable switch
bridge-domain 100
#
interface Ethernet0
 bridge-domain 100
#
interface Ethernet1
 bridge-domain 100
#
mac-address static 5254-0056-0101 Ethernet1 bridge-domain 100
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
<VortexROS> display mac-address bridge-domain 100
-------------------------------------------------------------------------------
MAC Address       VLAN/VSI/BD                    Learned-From        Type
-------------------------------------------------------------------------------
5254-0056-0100    -/-/100                        Ethernet0           dynamic
5254-0056-0101    -/-/100                        Ethernet1           static
-------------------------------------------------------------------------------
Total items displayed = 2
```

```text
<VortexROS> display mac-address 5254-0056-0101
-------------------------------------------------------------------------------
MAC Address       VLAN/VSI/BD                    Learned-From        Type
-------------------------------------------------------------------------------
5254-0056-0101    -/-/100                        Ethernet1           static
-------------------------------------------------------------------------------
Total items displayed = 1
```

## 实际业务验证

在R1或对应终端执行的查询与业务结果：

```text
PING 192.0.2.22 (192.0.2.22) 56(84) bytes of data.
64 bytes from 192.0.2.22: icmp_seq=1 ttl=64 time=3.46 ms
64 bytes from 192.0.2.22: icmp_seq=2 ttl=64 time=0.786 ms
64 bytes from 192.0.2.22: icmp_seq=3 ttl=64 time=1.03 ms

--- 192.0.2.22 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2011ms
rtt min/avg/max/mdev = 0.786/1.761/3.464/1.208 ms
```

## 撤销与复查

用对应的`undo`命令撤销本例新增的功能配置并提交，重新查询相同对象及业务。删除桥域、VLAN或VPN之前，先解除接口和策略引用；不要删除仍被其他业务使用的对象。
