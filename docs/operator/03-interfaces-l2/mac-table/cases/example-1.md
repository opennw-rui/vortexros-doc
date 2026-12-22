---
nav_title: 调整动态 MAC 老化时间
---

# 调整动态 MAC 老化时间

## 拓扑与配置条件

![调整动态 MAC 老化时间的设备互联](example-1.svg)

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
mac-address aging-time 900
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

## Display实测结果

本例的历史回显中，`Ethernet0` 对应 `GE0/0/1`，`Ethernet1` 对应 `GE0/0/2`。

```text
<VortexROS> display mac-address
-------------------------------------------------------------------------------
MAC Address       VLAN/VSI/BD                    Learned-From        Type
-------------------------------------------------------------------------------
5254-0056-0100    100/-/-                        Ethernet0           dynamic
5254-0056-0101    100/-/-                        Ethernet1           dynamic
-------------------------------------------------------------------------------
Total items displayed = 2
```

```text
<VortexROS> display current-configuration | include mac-address aging-time
mac-address aging-time 900
```

## 实际业务验证

```text
PING 192.0.2.22 (192.0.2.22) 56(84) bytes of data.
64 bytes from 192.0.2.22: icmp_seq=1 ttl=64 time=1.60 ms
64 bytes from 192.0.2.22: icmp_seq=2 ttl=64 time=0.814 ms
64 bytes from 192.0.2.22: icmp_seq=3 ttl=64 time=0.991 ms

--- 192.0.2.22 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2016ms
rtt min/avg/max/mdev = 0.814/1.133/1.595/0.334 ms
```

## 撤销与复查

按配置的相反顺序，用 `undo` 撤销本例新增的配置并提交。
