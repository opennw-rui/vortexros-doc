# 调整 DPDK 队列并核对失败回退

本例在三台虚拟机之间核对数据面重置前后的双栈转发。R2 使用 DPDK，R1、R3 使用 Linux 接口。通过独立 Console 操作 R2，并分别从 R1、R3 发起业务探测。

![R1 Ethernet0 连接 R2 Ethernet0，R2 Ethernet1 连接 R3 Ethernet0](queue-reset-recovery.svg)

## 配置准备

| 设备 | 接口 | IPv4 | IPv6 |
| --- | --- | --- | --- |
| R1 | Ethernet0 | 198.18.1.2/24 | 2001:db8:1::2/64 |
| R2 | Ethernet0 | 198.18.1.1/24 | 2001:db8:1::1/64 |
| R2 | Ethernet1 | 198.18.2.1/24 | 2001:db8:2::1/64 |
| R3 | Ethernet0 | 198.18.2.2/24 | 2001:db8:2::2/64 |

先按[数据面激活](../../05-vpp-startup.md)设置接口归属。R2 的两口在本例分别对应 `0000:00:10.0` 和 `0000:00:11.0`，初始收发均为单队列。PCI 地址和可用队列以实际设备为准。

## 网络配置

R1 配置本地接口，并经 R2 的 Ethernet0 到达右侧网段。

```cfg
interface Ethernet0
 ip address 198.18.1.2 24
 ipv6 enable
 ipv6 address 2001:db8:1::2 64
#
ip route-static 198.18.2.0 24 198.18.1.1
ipv6 route-static 2001:db8:2:: 64 2001:db8:1::1
#
return
```

R2 的两段网络均直连。

```cfg
interface Ethernet0
 ip address 198.18.1.1 24
 ipv6 enable
 ipv6 address 2001:db8:1::1 64
#
interface Ethernet1
 ip address 198.18.2.1 24
 ipv6 enable
 ipv6 address 2001:db8:2::1 64
#
return
```

R3 配置本地接口和返回左侧网段的路由。

```cfg
interface Ethernet0
 ip address 198.18.2.2 24
 ipv6 enable
 ipv6 address 2001:db8:2::2 64
#
ip route-static 198.18.1.0 24 198.18.2.1
ipv6 route-static 2001:db8:1:: 64 2001:db8:2::1
#
return
```

分别提交、保存，并先从两端检查双栈连通。在 R2 将 Ethernet0 的收发描述符改为 512。下面是系统视图中的配置片段。

```cfg
dataplane
 device 0000:00:10.0 name Ethernet 0
  descriptors rx 512 tx 512
#
```

提交后回到用户视图执行 `save`。确认保存后执行 `reset dataplane`。该操作会短时中断相关链路。正常激活后的实测节选如下。

```text
apply complete
<VortexROS> display dataplane
Dataplane status
  Active backend  : VPP
  Managed devices : 2

Dataplane interfaces
  PCI            Interface       NUMA     Group    Desired    Active       Driver           RX queues
  0000:00:10.0   Ethernet0       unknown  2        dpdk       DPDK         vfio-pci         1/1
  0000:00:11.0   Ethernet1       unknown  3        dpdk       DPDK         vfio-pci         1/1
```

## 失败回退与业务验证

本例在测试环境中另将 Ethernet0 请求为 RX 1、TX 2。虚拟网卡实际仍为 RX 1、TX 1，CLI 明确报告未激活并恢复上一份运行配置。

```text
Error: new dataplane settings were not activated; previous VPP configuration was restored: Ethernet0 (0000:00:10.0) queues RX/TX 1/1, expected 1/2
```

验证报告回退后，在 R2 查询 `display dataplane` 和 `display interface brief`，核对实际端口归属和链路。在 R1 和 R3 分别执行以下探测。

| 设备 | IPv4 | IPv6 |
| --- | --- | --- |
| R1 | `ping -c 3 198.18.2.2` | `ping ipv6 -c 3 2001:db8:2::2` |
| R3 | `ping -c 3 198.18.1.2` | `ping ipv6 -c 3 2001:db8:1::2` |

正常重置、队列不符回退以及 VPP 未能启动后的回退都重新做了双向探测。正常重置后 R1 的首次 IPv4 探测和紧接着的复测实录如下。

```text
--- 198.18.2.2 ping statistics ---
3 packets transmitted, 2 received, 33.3333% packet loss, time 2021ms
```

```text
--- 198.18.2.2 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2026ms
```

双侧抓包显示，首包抵达 R2 时出接口仍需解析 ARP 或 IPv6 邻居。三种场景的随后四组双栈探测均收到 3/3。回退恢复运行中的旧设置。修正保存配置中不适用于设备的队列或描述符值，再提交、保存和激活。
