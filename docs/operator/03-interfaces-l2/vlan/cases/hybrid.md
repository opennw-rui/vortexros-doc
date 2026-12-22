---
nav_title: Hybrid 接口的带标签与无标签业务
---

# Hybrid 接口的带标签与无标签业务

## 拓扑与配置条件

![终端 A、R1 和终端 B 的设备互联](hybrid.svg)

终端 A 接 R1 GE0/0/1，终端 B 接 R1 GE0/0/2。R1 已完成数据面激活；两端使用支持 802.1Q 的 Linux 网卡，下文均记为 `Ethernet0`。对照标签层次创建终端子接口，不要把 R1 的业务子接口号当作线上标签的唯一依据。

终端 A 的无标签流量属于 VLAN681，终端 B 的无标签流量属于 VLAN682；另一侧对应业务使用带标签子接口。VLAN681 与 VLAN682 分别保持独立。

## 完整配置

**R1**，系统视图录入，最后执行 `commit`、`return`：

```vortexros-config
enable switch
vlan batch 681 682
#
interface GE0/0/1
 portswitch
 port link-type hybrid
 undo port hybrid untagged vlan 1
 port hybrid pvid vlan 681
 port hybrid untagged vlan 681
 port hybrid tagged vlan 682
#
interface GE0/0/2
 portswitch
 port link-type hybrid
 undo port hybrid untagged vlan 1
 port hybrid pvid vlan 682
 port hybrid tagged vlan 681
 port hybrid untagged vlan 682
#
return
```

**终端 A（Linux，使用干净测试接口）**：

```sh
sudo ip link set Ethernet0 up
sudo ip link add link Ethernet0 name Ethernet0.682 type vlan id 682
sudo ip link set Ethernet0.682 up
sudo ip addr add 192.0.2.11/24 dev Ethernet0
sudo ip addr add 198.51.100.11/24 dev Ethernet0.682
```

**终端 B（Linux，使用干净测试接口）**：

```sh
sudo ip link set Ethernet0 up
sudo ip link add link Ethernet0 name Ethernet0.681 type vlan id 681
sudo ip link set Ethernet0.681 up
sudo ip addr add 198.51.100.22/24 dev Ethernet0
sudo ip addr add 192.0.2.22/24 dev Ethernet0.681
```

## Display 实测结果

```text
<VortexROS> display vlan 681
--------------------------------------------------------------------------------------------
U: Up;         D: Down;         TG: Tagged;         UT: Untagged;         ST: VLAN Stacking;
--------------------------------------------------------------------------------------------

VID    Statistics    Description      Ports
--------------------------------------------------------------------------------------------
681    disable       VLAN 681         UT:GE0/0/1(U)
                                      TG:GE0/0/2(U)
--------------------------------------------------------------------------------------------
```

```text
<VortexROS> display vlan 682
--------------------------------------------------------------------------------------------
U: Up;         D: Down;         TG: Tagged;         UT: Untagged;         ST: VLAN Stacking;
--------------------------------------------------------------------------------------------

VID    Statistics    Description      Ports
--------------------------------------------------------------------------------------------
682    disable       VLAN 682         UT:GE0/0/2(U)
                                      TG:GE0/0/1(U)
--------------------------------------------------------------------------------------------
```

```text
<VortexROS> display mac-address
-------------------------------------------------------------------------------
MAC Address       VLAN/VSI/BD                    Learned-From        Type
-------------------------------------------------------------------------------
5254-0056-0100    681/-/-                        GE0/0/1             dynamic
5254-0056-0101    681/-/-                        GE0/0/2             dynamic
da44-5bcb-15ad    681/-/-                        GE0/0/1             dynamic
5254-0056-0100    682/-/-                        GE0/0/1             dynamic
5254-0056-0101    682/-/-                        GE0/0/2             dynamic
62fd-93c3-f23e    682/-/-                        GE0/0/2             dynamic
9651-6679-4a34    682/-/-                        GE0/0/2             dynamic
-------------------------------------------------------------------------------
Total items displayed = 7
```

## 终端业务实测

对应业务探测：

```text
PING 192.0.2.22 (192.0.2.22) 56(84) bytes of data.
64 bytes from 192.0.2.22: icmp_seq=1 ttl=64 time=0.569 ms
64 bytes from 192.0.2.22: icmp_seq=2 ttl=64 time=0.310 ms
64 bytes from 192.0.2.22: icmp_seq=3 ttl=64 time=0.306 ms

--- 192.0.2.22 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2050ms
rtt min/avg/max/mdev = 0.306/0.395/0.569/0.123 ms
```

对应业务探测：

```text
PING 198.51.100.22 (198.51.100.22) 56(84) bytes of data.
64 bytes from 198.51.100.22: icmp_seq=1 ttl=64 time=0.425 ms
64 bytes from 198.51.100.22: icmp_seq=2 ttl=64 time=0.294 ms
64 bytes from 198.51.100.22: icmp_seq=3 ttl=64 time=0.309 ms

--- 198.51.100.22 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2038ms
rtt min/avg/max/mdev = 0.294/0.342/0.425/0.058 ms
```

## 撤销与注意事项

先停用终端的测试流，撤销 R1 的子接口或 VLAN/BD 关联并提交，再删除未被其他业务引用的对象。终端上的 VLAN 子接口按内层、外层顺序删除。QinQ 的物理路径 MTU应容纳两层标签；`rewrite pop none`保留标签，并不表示把报文当作无标签三层流量处理。
