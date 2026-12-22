# GRE 内层多流的软件 Flow Steering

## 拓扑与配置条件

![GRE 内层多流的软件 Flow Steering](gre-inner-flow.svg)

R1 GE0/0/1 198.18.240.1/30，Linux 对端 Ethernet0 198.18.240.2/30，建立 GRE。内层 R1 Tunnel1 198.19.240.1/30、2001:db8:241::1/64，对端 gre1 为 .2 / ::2。R1 有 main CPU 1、worker 2-3，两端物理接口各一个 RX/TX 队列。CPU 编号只是此设备示例，不能直接复制到核心数不同的机器。

## 完整配置与操作


```vortexros-config
dataplane
 cpu main-core 1
 cpu worker-cores 2-3
 cpu isolation enable
 memory hugepages size 2M count 128
 iommu enable
#
 device 0000:00:10.0 name GE0/0/1
  mode dpdk
  queues rx 1 tx 1
 #
 device 0000:00:11.0 name GE0/0/2
  mode dpdk
  queues rx 1 tx 1
 #
interface GE0/0/1
 ip address 198.18.240.1 30
 ipv6 enable
 ipv6 address 2001:db8:240::1 64
 flow-steering enable
#
interface Tunnel1
 tunnel-protocol gre
 source 198.18.240.1
 destination 198.18.240.2
 ip address 198.19.240.1 30
 ipv6 enable
 ipv6 address 2001:db8:241::1 64
#
return
```
数据面 CPU 和队列变更提交并保存后，在维护窗口重启设备，之后再配置隧道业务。

**Linux 对端**：

```sh
sudo ip link set Ethernet0 up
sudo ip address add 198.18.240.2/30 dev Ethernet0
sudo ip -6 address add 2001:db8:240::2/64 dev Ethernet0
sudo ip tunnel add gre1 mode gre local 198.18.240.2 remote 198.18.240.1 dev Ethernet0
sudo ip link set gre1 up
sudo ip address add 198.19.240.2/30 dev gre1
sudo ip -6 address add 2001:db8:241::2/64 dev gre1
iperf3 -s -D -p 5203
```

R1 在 `run bash` 中分别运行 `iperf3 -c 198.19.240.2 -p 5203 -P 8 -R -t 3 -b 1M -J` 和对应 IPv6 地址。两种地址族均实际收到数据。

## 实测结果


### Flow Steering 已启用 · R1

以下是同版四端口设备的端口映射示例。前两口对应本例的 PCI 地址和队列数，驱动与 NUMA 信息以实际设备为准。

```text
<VortexROS> display dataplane
Dataplane status
  Active backend  : VPP
  Managed devices : 4

Dataplane interfaces
  PCI            Interface       NUMA     Group    Desired    Active       Driver           RX queues  PHY mode
  0000:00:10.0   GE0/0/1         0(sole)  -        dpdk       DPDK         uio_pci_generic  1/1        -
  0000:00:11.0   GE0/0/2         0(sole)  -        dpdk       DPDK         uio_pci_generic  1/1        -
  0000:00:12.0   GE0/0/3         0(sole)  -        dpdk       DPDK         uio_pci_generic  1/1        -
  0000:00:13.0   GE0/0/4         0(sole)  -        dpdk       DPDK         uio_pci_generic  1/1        -
```

```vortexros-cli
display flow-steering interface GE0/0/1
```

```text
Interface         Configured    Runtime                 Protocols
------------------------------------------------------------------------------------------
Ethernet0         enabled       active/inner-flow       PPPoE MPLS L2TP GRE VXLAN IP-in-IP
------------------------------------------------------------------------------------------
```

```text
<VortexROS> ping -c 3 198.19.240.2
PING 198.19.240.2 (198.19.240.2) 56(84) bytes of data.
64 bytes from 198.19.240.2: icmp_seq=1 ttl=64 time=1.16 ms
64 bytes from 198.19.240.2: icmp_seq=2 ttl=64 time=0.550 ms
64 bytes from 198.19.240.2: icmp_seq=3 ttl=64 time=0.557 ms

--- 198.19.240.2 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2002ms
rtt min/avg/max/mdev = 0.550/0.755/1.160/0.285 ms
```

```text
<VortexROS> ping ipv6 -c 3 2001:db8:241::2
PING 2001:db8:241::2 (2001:db8:241::2) 56 data bytes
64 bytes from 2001:db8:241::2: icmp_seq=1 ttl=64 time=0.580 ms
64 bytes from 2001:db8:241::2: icmp_seq=2 ttl=64 time=0.536 ms
64 bytes from 2001:db8:241::2: icmp_seq=3 ttl=64 time=0.574 ms

--- 2001:db8:241::2 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2079ms
rtt min/avg/max/mdev = 0.536/0.563/0.580/0.019 ms
```

### Flow Steering 已撤销 · R1

```vortexros-cli
display flow-steering interface GE0/0/1
```

```text
Interface         Configured    Runtime                 Protocols
------------------------------------------------------------------------------------------
------------------------------------------------------------------------------------------
```

```text
<VortexROS> ping -c 3 198.19.240.2
PING 198.19.240.2 (198.19.240.2) 56(84) bytes of data.
64 bytes from 198.19.240.2: icmp_seq=1 ttl=64 time=0.614 ms
64 bytes from 198.19.240.2: icmp_seq=2 ttl=64 time=0.589 ms
64 bytes from 198.19.240.2: icmp_seq=3 ttl=64 time=0.566 ms

--- 198.19.240.2 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2007ms
rtt min/avg/max/mdev = 0.566/0.589/0.614/0.019 ms
```

```text
<VortexROS> ping ipv6 -c 3 2001:db8:241::2
PING 2001:db8:241::2 (2001:db8:241::2) 56 data bytes
64 bytes from 2001:db8:241::2: icmp_seq=1 ttl=64 time=0.565 ms
64 bytes from 2001:db8:241::2: icmp_seq=2 ttl=64 time=0.601 ms
64 bytes from 2001:db8:241::2: icmp_seq=3 ttl=64 time=0.604 ms

--- 2001:db8:241::2 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2003ms
rtt min/avg/max/mdev = 0.565/0.590/0.604/0.017 ms
```

### 两个 worker 的实际处理计数

下面是同次 `display cpu-usage vpp verbose` 查询中的 `gre4-input` 累计处理计数。两个 worker 均有 GRE 解封装记录，入口 worker 显示 `flow-steering-input`，另一个显示 `flow-steering-resume`。

| Worker | Calls | Vectors |
| --- | ---: | ---: |
| Thread 1 vpp_wk_0 (lcore 2) | 2093 | 2282 |
| Thread 2 vpp_wk_1 (lcore 3) | 1938 | 2307 |

## 撤销与注意事项

网卡 RSS 负责将报文分配给硬件队列，Flow Steering 负责在转发 worker 间分配报文。`active/inner-flow` 表示接口正在按内层流分配。关闭 GE0/0/1 的分流后，两族内层探测均为 3/3。清理本例时，再删除 Tunnel1 和对端 gre1。
