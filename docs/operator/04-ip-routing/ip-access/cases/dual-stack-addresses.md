---
nav_title: IPv4 主从地址与多个 IPv6 地址
---

# IPv4 主从地址与多个 IPv6 地址

## 拓扑与配置条件

![双栈终端经过 R1、R2](dual-stack-addresses.svg)

两台设备均使用当前版本的 DPDK 三层接口。PC-A、PC-B 是独立 Linux 终端，只通过图中的设备互通。使用独立 Console 管理设备；终端网卡名按实际替换。

## 完整基础配置

按 CFG 缩进及 `#` 在对应设备逐层录入，在系统视图执行 `commit`，验证后再 `save`。

**R1**

```vortexros-config
interface Ethernet 0
 ip address 192.0.2.1 24
 ipv6 enable
 ipv6 address 2001:db8:12::1 64
#
interface Ethernet 1
 ip address 203.0.113.1 24
 ipv6 enable
 ipv6 address 2001:db8:101::1 64
#
ip route-static 198.51.100.0 24 192.0.2.2
ipv6 route-static 2001:db8:102:: 64 2001:db8:12::2
#
return
```

**R2**

```vortexros-config
interface Ethernet 0
 ip address 192.0.2.2 24
 ipv6 enable
 ipv6 address 2001:db8:12::2 64
#
interface Ethernet 1
 ip address 198.51.100.1 24
 ipv6 enable
 ipv6 address 2001:db8:102::1 64
#
ip route-static 203.0.113.0 24 192.0.2.1
ipv6 route-static 2001:db8:101:: 64 2001:db8:12::1
#
return
```

**PC-A**

```sh
sudo ip link set Ethernet0 up
sudo ip address add 203.0.113.11/24 dev Ethernet0
sudo ip -6 address add 2001:db8:101::11/64 dev Ethernet0
sudo ip route replace default via 203.0.113.1
sudo ip -6 route replace default via 2001:db8:101::1
```

**PC-B**

```sh
sudo ip link set Ethernet0 up
sudo ip address add 198.51.100.11/24 dev Ethernet0
sudo ip -6 address add 2001:db8:102::11/64 dev Ethernet0
sudo ip route replace default via 198.51.100.1
sudo ip -6 route replace default via 2001:db8:102::1
```

## 添加和查询附加地址

两端 Ethernet0 已有主地址，再追加同一测试链路上的 IPv4 从地址和另一个 IPv6 地址。IPv6 不使用 `sub` 后缀。以下片段分别提交。

**R1**

```vortexros-config
interface Ethernet 0
 ip address 192.0.2.101 24 sub
 ipv6 address 2001:db8:12::101 64
#
return
```

**R2**

```vortexros-config
interface Ethernet 0
 ip address 192.0.2.102 24 sub
 ipv6 address 2001:db8:12::102 64
#
return
```

简表是每接口摘要，不把它显示的一条地址当作接口全部地址清单。双向探测下面新增的地址，同时检查端到端基础连通性。

## Display 与业务实测结果

以下节选来自本页配置的当前版本实际记录；只整理命令提示符及行尾空格，未改动表项、计数或探测结果。邻居解析阶段与正式探测分开记录；正式探测要求三次全部收到。

### 附加地址生效后

**R1**

```text
<VortexROS> display ip interface brief
*down: administratively down
^down: standby down
(s): spoofing

The number of interface that is UP in Physical is 2
The number of interface that is DOWN in Physical is 0
The number of interface that is UP in Protocol is 2
The number of interface that is DOWN in Protocol is 0

Interface               IP Address/Mask     Physical  Protocol  VPN-Instance
Ethernet0               192.0.2.1/24        up        up        default
Ethernet1               203.0.113.1/24      up        up        default
```

**R1**

```text
<VortexROS> display ipv6 interface brief
*down: administratively down
^down: standby down
(s): spoofing

The number of interface that is UP in Physical is 2
The number of interface that is DOWN in Physical is 0
The number of interface that is UP in Protocol is 2
The number of interface that is DOWN in Protocol is 0

Interface               IPv6 Address/Mask      Physical  Protocol  VPN-Instance
Ethernet0               2001:db8:12::1/64      up        up        default
Ethernet1               2001:db8:101::1/64     up        up        default
```

**R2**

```text
<VortexROS> display ip interface brief
*down: administratively down
^down: standby down
(s): spoofing

The number of interface that is UP in Physical is 2
The number of interface that is DOWN in Physical is 0
The number of interface that is UP in Protocol is 2
The number of interface that is DOWN in Protocol is 0

Interface               IP Address/Mask     Physical  Protocol  VPN-Instance
Ethernet0               192.0.2.102/24      up        up        default
Ethernet1               198.51.100.1/24     up        up        default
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

Interface               IPv6 Address/Mask       Physical  Protocol  VPN-Instance
Ethernet0               2001:db8:12::102/64     up        up        default
Ethernet1               2001:db8:102::1/64      up        up        default
```

**R1**

```text
<VortexROS> ping -c 3 192.0.2.102
PING 192.0.2.102 (192.0.2.102) 56(84) bytes of data.
64 bytes from 192.0.2.102: icmp_seq=1 ttl=64 time=1.27 ms
64 bytes from 192.0.2.102: icmp_seq=2 ttl=64 time=0.635 ms
64 bytes from 192.0.2.102: icmp_seq=3 ttl=64 time=0.630 ms

--- 192.0.2.102 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2013ms
rtt min/avg/max/mdev = 0.630/0.844/1.267/0.299 ms
```

**R1**

```text
<VortexROS> ping ipv6 -c 3 2001:db8:12::102
PING 2001:db8:12::102 (2001:db8:12::102) 56 data bytes
64 bytes from 2001:db8:12::102: icmp_seq=1 ttl=64 time=0.853 ms
64 bytes from 2001:db8:12::102: icmp_seq=2 ttl=64 time=1.10 ms
64 bytes from 2001:db8:12::102: icmp_seq=3 ttl=64 time=0.730 ms

--- 2001:db8:12::102 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2055ms
rtt min/avg/max/mdev = 0.730/0.895/1.102/0.154 ms
```

**R2**

```text
<VortexROS> ping -c 3 192.0.2.101
PING 192.0.2.101 (192.0.2.101) 56(84) bytes of data.
64 bytes from 192.0.2.101: icmp_seq=1 ttl=64 time=0.756 ms
64 bytes from 192.0.2.101: icmp_seq=2 ttl=64 time=0.671 ms
64 bytes from 192.0.2.101: icmp_seq=3 ttl=64 time=0.629 ms

--- 192.0.2.101 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2077ms
rtt min/avg/max/mdev = 0.629/0.685/0.756/0.052 ms
```

**R2**

```text
<VortexROS> ping ipv6 -c 3 2001:db8:12::101
PING 2001:db8:12::101 (2001:db8:12::101) 56 data bytes
64 bytes from 2001:db8:12::101: icmp_seq=1 ttl=64 time=0.811 ms
64 bytes from 2001:db8:12::101: icmp_seq=2 ttl=64 time=0.698 ms
64 bytes from 2001:db8:12::101: icmp_seq=3 ttl=64 time=0.692 ms

--- 2001:db8:12::101 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2055ms
rtt min/avg/max/mdev = 0.692/0.733/0.811/0.054 ms
```

## 撤销与注意事项

在对应设备接口视图用 `undo ip address 192.0.2.101 24` 和 `undo ipv6 address 2001:db8:12::101 64` 删除 R1 附加地址；R2 改用 `.102` 与 `::102`。提交后复查地址与直连路由，勿删除仍用于管理或路由下一跳的主地址。本页实际采样覆盖添加与双向连通，删除步骤为操作指导。
