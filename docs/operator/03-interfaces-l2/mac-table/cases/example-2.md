---
nav_title: 配置静态 MAC 表项
---

# 配置静态 MAC 表项

## 拓扑与配置条件

![配置静态 MAC 表项的设备互联](example-2.svg)

R1 的 GE0/0/1 连接终端 A，GE0/0/2 连接终端 B 或服务器。先按[数据面激活步骤](../../../../installation/05-vpp-startup.md)准备 R1 的端口。将两台 Linux 终端命令中的 `Ethernet0` 换成各自的网卡名。

## 完整配置

**R1** 在系统视图逐级录入配置，执行 `commit`、`return`，验证业务后再执行 `save`。

```vortexros-config
enable switch
bridge-domain 100
#
interface GE0/0/1
 bridge-domain 100
#
interface GE0/0/2
 bridge-domain 100
#
mac-address static 5254-0056-0101 GE0/0/2 bridge-domain 100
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

本例的历史回显中，`Ethernet0` 对应 `GE0/0/1`，`Ethernet1` 对应 `GE0/0/2`。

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

按配置的相反顺序，用 `undo` 撤销本例新增的配置并提交。
