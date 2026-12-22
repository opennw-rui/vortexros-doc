---
nav_title: IPv4 主从地址与多个 IPv6 地址
---

# IPv4 主从地址与多个 IPv6 地址

## 拓扑与配置条件

![双栈终端经过 R1、R2](dual-stack-addresses.svg)

两台设备均使用 DPDK 三层接口。PC-A、PC-B 是独立 Linux 终端，只通过图中的设备互通。使用独立 Console 管理设备；终端网卡名按实际替换。

## 完整基础配置

按 CFG 缩进及 `#` 在对应设备逐层录入，在系统视图执行 `commit`，验证后再 `save`。

**R1**

```vortexros-config
interface GE0/0/1
 ip address 192.0.2.1 24
 ipv6 enable
 ipv6 address 2001:db8:12::1 64
#
interface GE0/0/2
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
interface GE0/0/1
 ip address 192.0.2.2 24
 ipv6 enable
 ipv6 address 2001:db8:12::2 64
#
interface GE0/0/2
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

两端 GE0/0/1 已有主地址，再追加同一测试链路上的 IPv4 从地址和另一个 IPv6 地址。IPv6 不使用 `sub` 后缀。以下片段分别提交。

**R1**

```vortexros-config
interface GE0/0/1
 ip address 192.0.2.101 24 sub
 ipv6 enable
 ipv6 address 2001:db8:12::101 64
#
return
```

**R2**

```vortexros-config
interface GE0/0/1
 ip address 192.0.2.102 24 sub
 ipv6 enable
 ipv6 address 2001:db8:12::102 64
#
return
```

用 `display interface GE0/0/1` 核对两端接口的全部地址，再双向探测本例新增的地址。

## Display 与业务实测结果

下面是本例拓扑的查询和探测结果。邻居解析后，两端各发送三个探测请求。

### 附加地址生效后

**R1**

```text
<VortexROS> display ip interface brief
*down: administratively down
^down: standby down
(s): spoofing

The number of interface that is UP in Physical is 4
The number of interface that is DOWN in Physical is 0
The number of interface that is UP in Protocol is 2
The number of interface that is DOWN in Protocol is 2

Interface               IP Address/Mask     Physical  Protocol  VPN-Instance
GE0/0/1                 192.0.2.1/24        up        up        default
GE0/0/2                 203.0.113.1/24      up        up        default
GE0/0/3                 unassigned          up        down      default
GE0/0/4                 unassigned          up        down      default
```

**R1**

```text
<VortexROS> display ipv6 interface brief
*down: administratively down
^down: standby down
(s): spoofing

The number of interface that is UP in Physical is 4
The number of interface that is DOWN in Physical is 0
The number of interface that is UP in Protocol is 2
The number of interface that is DOWN in Protocol is 2

Interface                Physical  Protocol  VPN-Instance
GE0/0/1                  up        up        default
[IPv6 Address] 2001:db8:12::1/64
[IPv6 Address] 2001:db8:12::101/64

GE0/0/2                  up        up        default
[IPv6 Address] 2001:db8:101::1/64

GE0/0/3                  up        down      default
[IPv6 Address] Unassigned

GE0/0/4                  up        down      default
[IPv6 Address] Unassigned
```

**R2**

```text
<VortexROS> display ip interface brief
*down: administratively down
^down: standby down
(s): spoofing

The number of interface that is UP in Physical is 4
The number of interface that is DOWN in Physical is 0
The number of interface that is UP in Protocol is 2
The number of interface that is DOWN in Protocol is 2

Interface               IP Address/Mask     Physical  Protocol  VPN-Instance
GE0/0/1                 192.0.2.102/24      up        up        default
GE0/0/2                 198.51.100.1/24     up        up        default
GE0/0/3                 unassigned          up        down      default
GE0/0/4                 unassigned          up        down      default
```

**R2**

```text
<VortexROS> display ipv6 interface brief
*down: administratively down
^down: standby down
(s): spoofing

The number of interface that is UP in Physical is 4
The number of interface that is DOWN in Physical is 0
The number of interface that is UP in Protocol is 2
The number of interface that is DOWN in Protocol is 2

Interface                Physical  Protocol  VPN-Instance
GE0/0/1                  up        up        default
[IPv6 Address] 2001:db8:12::102/64
[IPv6 Address] 2001:db8:12::2/64

GE0/0/2                  up        up        default
[IPv6 Address] 2001:db8:102::1/64

GE0/0/3                  up        down      default
[IPv6 Address] Unassigned

GE0/0/4                  up        down      default
[IPv6 Address] Unassigned
```

**R1**

```text
<VortexROS> ping -c 3 192.0.2.102
PING 192.0.2.102 (192.0.2.102) 56(84) bytes of data.
64 bytes from 192.0.2.102: icmp_seq=1 ttl=64 time=1.38 ms
64 bytes from 192.0.2.102: icmp_seq=2 ttl=64 time=0.894 ms
64 bytes from 192.0.2.102: icmp_seq=3 ttl=64 time=0.855 ms

--- 192.0.2.102 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2003ms
rtt min/avg/max/mdev = 0.855/1.042/1.377/0.237 ms
```

**R1**

```text
<VortexROS> ping ipv6 -c 3 2001:db8:12::102
PING 2001:db8:12::102 (2001:db8:12::102) 56 data bytes
64 bytes from 2001:db8:12::102: icmp_seq=1 ttl=64 time=3.12 ms
64 bytes from 2001:db8:12::102: icmp_seq=2 ttl=64 time=0.813 ms
64 bytes from 2001:db8:12::102: icmp_seq=3 ttl=64 time=0.799 ms

--- 2001:db8:12::102 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2009ms
rtt min/avg/max/mdev = 0.799/1.576/3.116/1.088 ms
```

**R2**

```text
<VortexROS> ping -c 3 192.0.2.101
PING 192.0.2.101 (192.0.2.101) 56(84) bytes of data.
64 bytes from 192.0.2.101: icmp_seq=1 ttl=64 time=1.21 ms
64 bytes from 192.0.2.101: icmp_seq=2 ttl=64 time=0.799 ms
64 bytes from 192.0.2.101: icmp_seq=3 ttl=64 time=0.823 ms

--- 192.0.2.101 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2054ms
rtt min/avg/max/mdev = 0.799/0.943/1.209/0.187 ms
```

**R2**

```text
<VortexROS> ping ipv6 -c 3 2001:db8:12::101
PING 2001:db8:12::101 (2001:db8:12::101) 56 data bytes
64 bytes from 2001:db8:12::101: icmp_seq=1 ttl=64 time=0.684 ms
64 bytes from 2001:db8:12::101: icmp_seq=2 ttl=64 time=0.792 ms
64 bytes from 2001:db8:12::101: icmp_seq=3 ttl=64 time=1.07 ms

--- 2001:db8:12::101 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2072ms
rtt min/avg/max/mdev = 0.684/0.847/1.066/0.160 ms
```

## 撤销与注意事项

在对应设备接口视图用 `undo ip address 192.0.2.101 24` 和 `undo ipv6 address 2001:db8:12::101 64` 删除 R1 附加地址；R2 改用 `.102` 与 `::102`。提交后复查地址与直连路由，勿删除仍用于管理或路由下一跳的主地址。本页实际采样覆盖添加与双向连通，删除步骤为操作指导。
