---
nav_title: 物理接口与硬件卸载
nav_overview: 介绍
nav_feature: true
---


(section-operator-03-interfaces-l2-physical-interfaces-1)=
# 物理接口与硬件卸载

<span id="overview"></span>

物理接口可以作为三层端口或二层交换端口。接口配置包括描述、MTU、地址和受支持的硬件卸载功能。

<span id="principles"></span>

(section-operator-03-interfaces-l2-physical-interfaces-2)=
## 工作原理

在 `display dataplane interface mapping` 中，用 PCI 地址找到端口。`NOS Interface` 是配置命令使用的名称，`VPP Interface` 和 `Linux Interface` 用于核对实际接口，`Backend` 显示当前归属。切换驱动后重新查询这张表。

端口名由类型和编号组成。例如 `2.5GE0/0/1` 表示 2.5 Gbit/s 类型的端口。设备根据网卡支持的最高速率识别类型，实际协商速率可以更低。类型包括 `Ethernet`、`GE`、`2.5GE`、`5GE`、`10GE`、`25GE`、`40GE`、`100GE` 和 `200GE`。端口号从 1 开始。虚拟机常用的 Virtio 网卡默认识别为 `GE`。

Linux 驱动管理的端口保留系统网卡名。DPDK 端口的 Linux 对应接口可显示为 `eth1` 等名称，聚合口可显示为 `bond1`。不要从端口号推算 Linux 名称。子接口的配置范围见[三层子接口](subinterfaces.md)。

<span id="examples"></span>

(section-operator-03-interfaces-l2-physical-interfaces-3)=
## 配置与验证

(section-operator-03-interfaces-l2-physical-interfaces-4)=
### 拓扑

![R1、R2 的设备互联](physical-interfaces/cases.svg)

(case-conditions-03-interfaces-l2-physical-interfaces)=
### 配置条件

先检查网线、对端和实际接口名称。只有设备支持的卸载项才能配置。调整 MTU 前应统一链路两端参数。

(section-operator-03-interfaces-l2-physical-interfaces-5)=
### 配置步骤

**R1**

```vortexros-config
interface GE0/0/2
 description uplink
 mtu 9000
 ip address 192.0.2.2 255.255.255.0
 undo hardware offload tso tx-checksum rx-checksum
#
return
```

录入前在 R1 执行 `display interface hardware offload GE0/0/2`，确认支持示例中的卸载项。示例同时关闭 TSO 及收发校验和卸载。只配置链路地址和 MTU 时可省略卸载命令。用 `hardware offload` 加对应选项重新启用卸载。

**R2**

```vortexros-config
interface GE0/0/2
 description to-R1
 mtu 9000
 ip address 192.0.2.1 255.255.255.0
#
return
```

两端从系统视图分别录入并执行 `commit`。从 R1 先测试普通报文，再发送总长 9000 字节的 IPv4 ICMP 报文。`-f` 禁止 IPv4 分片，`-s` 设置负载大小。

```vortexros-cli
ping 192.0.2.1
ping -f -s 8972 192.0.2.1
```

(case-verification-03-interfaces-l2-physical-interfaces)=
### 验证方法

```vortexros-cli
display interface brief
display interface GE0/0/2
display interface hardware offload GE0/0/2
```

用 `display dataplane interface topological` 核对网卡和驱动。仅出现在硬件清单中的网卡不一定已纳入设备配置。切换步骤见[配置和激活数据面](/installation/05-vpp-startup.md)。

执行 `display interface brief`，按接口名找到要检查的端口。

| 字段 | 含义 |
| --- | --- |
| `PHY`、`Proto` | 物理状态和协议状态。`*down` 表示已手动关闭，`^down` 表示等待创建条件满足 |
| `InUti`、`OutUti` | 最近 300 秒的平均入、出方向带宽利用率 |
| `InErrors`、`OutErrors` | 接收和发送方向的硬件错误计数 |
| `MaxSize` | 二层口的最大帧长或三层口的 IP MTU，单位为字节 |

`-` 表示数据不可用或该项不适用。用 `display interface GE0/0/2` 查看错误和丢弃明细。

物理口可用 `undo hardware offload` 关闭指定卸载项，用 `hardware offload` 恢复按能力启用。`gso` 控制软件分段，`tso` 控制 TCP 硬件分段。关闭 `rx-checksum` 或 `tx-checksum` 前须先关闭 TSO，也可在同一条命令中关闭。恢复时先恢复两项校验和卸载。`multi-segs` 用于多段报文。用 `display interface hardware offload` 分别核对能力、配置和活动状态。

IPv6 简表每个接口先列物理状态、协议状态和 VPN，随后逐行列出 IPv6 地址和前缀长度。接口之间空一行，保留表头。链路本地地址到接口详情中查看。`Unassigned` 表示没有 IPv6 地址，`Unavailable` 表示暂时无法读取地址，接口恢复后可重新查询。通过 `| section` 匹配任何一个 IPv6 地址时，同接口的其他地址也会显示。详见 [IP 地址查询](../04-ip-routing/ip-addresses.md)。

本例中，两端 GE0/0/2 的 `PHY` 和 `Proto` 应均为 `up`，`MaxSize` 应为 `9000`。若调整了卸载项，再核对 R1 的活动卸载状态。最后从对端发包验证双向连通性。

物理口的 `Last physical up time` 和 `Last physical down time` 分别记录最近一次上线和下线时间。首次观测时只登记当时的状态，另一项显示 `-`。修改时区只改变时间的显示方式。

`display interface` 逐行列出 IPv6 地址和前缀长度，链路本地地址单列为 `IPv6 Link-local Address`。`Sub` 只标记附加的 IPv4 地址。以下是虚拟机上 `display interface GE0/0/1` 的地址节选。

```text
Internet Address is 192.0.2.1/24
Internet Address is 198.51.1.1/24 Sub
IPv6 Address is 2001:db8:1::1/64
IPv6 Address is fd00:1::1/64
IPv6 Link-local Address is fe80::5054:ff:fe42:1000/64
```

在物理口或 Eth-Trunk 视图执行 `log-threshold input-rate 90 resume-rate 80`，将入方向告警和恢复阈值设为 90% 和 80%。出方向使用 `output-rate`。恢复阈值必须低于告警阈值。用 `undo log-threshold input-rate` 或 `undo log-threshold output-rate` 恢复默认值 80% 和 75%。

### 批量配置同类端口

下面在同一台设备上为已存在的 GE0/0/3 和 GE0/0/4 设置公共描述。范围包含起止端口。请选择同一类型、同一用途的接口。聚合成员、独立二层口和独立三层口应分别配置。

```console
system-view
interface range GE0/0/3 to GE0/0/4
 description access-row-a
 quit
commit
return
display interface GE0/0/3
display interface GE0/0/4
```

预期两个端口都显示 `Description: access-row-a`。若这两个端口起初没有描述，可在同一范围使用 `undo description` 并提交。端口原有描述不同的，逐个恢复。

<span id="observed"></span>

(section-operator-03-interfaces-l2-physical-interfaces-6)=
### 接口简表实测回显

以下是虚拟机上 `display interface brief` 的实测回显。前两个接口正常，后两个接口已手动关闭。

```text
PHY: Physical
*down: administratively down
^down: standby down
(s): spoofing

Interface               PHY    Proto   InUti  OutUti  InErrors  OutErrors  MaxSize
GE0/0/1                 up     up          -       -         0          0     1500
GE0/0/2                 up     up          -       -         0          0     1500
GE0/0/3                 *down  down        -       -         0          0     1500
GE0/0/4                 *down  down        -       -         0          0     1500
```

用 `display dataplane interface` 查看端口的配置和实际状态，加 `topological` 还可查看未纳入数据面管理的 Linux PCI 网卡，加 `mapping` 查看名称和归属。以下是同一台虚拟机的映射表。GE0/0/1 由 VPP 接管，对应的 Linux 接口为 eth1。其余三个端口由 Linux 管理。

```text
------------------------------------------------------------------------------
NOS Interface      VPP Interface     Linux Interface   PCI Address     Backend
------------------------------------------------------------------------------
GE0/0/1            GE0/0/1           eth1              0000:00:10.0    VPP
GE0/0/2            -                 enp0s17           0000:00:11.0    Kernel
GE0/0/3            -                 enp0s18           0000:00:12.0    Kernel
GE0/0/4            -                 enp0s19           0000:00:13.0    Kernel
------------------------------------------------------------------------------
```

在另一组二层配置中，GE0/0/1 的简表 `MaxSize` 为 `9728`。`display interface GE0/0/1` 将最大帧长和二层载荷 MTU 分开显示，单位为字节。

```text
Switch Port, Link-type : access(configured),
PVID :    1, TPID : 8100(Hex)
The Maximum Frame Length is 9728 bytes
L2 Payload MTU : 9706 bytes
```

### 物理口收发统计

下面是另一台虚拟机上 `display interface GE0/0/1` 的实测节选。当前采样没有流量，最近 300 秒仍有流量。统计窗口未满时，300 秒平均速率显示 `-`。

```text
Current input rate 0 bits/sec, 0 packets/sec
Current output rate 0 bits/sec, 0 packets/sec
Last 300 seconds input rate 1561 bits/sec, 2 packets/sec
Last 300 seconds output rate 1555 bits/sec, 2 packets/sec

Input:  652 packets, 62908 bytes
  Unicast:                        -,  Multicast:                      -
  Broadcast:                      -,  Total Error:                    0
  CRC:                            -
  RX queue discards:              0
  RX buffer allocation failures:  0

Output: 656 packets, 63672 bytes
  Unicast:                        -,  Multicast:                      -
  Broadcast:                      -,  Total Error:                    0

    Input bandwidth utilization threshold : 80.00%
    Output bandwidth utilization threshold: 80.00%
    Input bandwidth utilization           : 0.00%
    Output bandwidth utilization          : 0.00%

Dataplane statistics:
  Detailed counters     : disabled
  Flow steering         : disabled
  Punted packets        : 0
  Receive errors        : 0
  Transmit errors       : 0
```

`Total Error`、`CRC`、接收队列丢包和缓冲区分配失败分别统计。末尾的 `Receive errors`、`Transmit errors` 是数据面处理错误。`Flow steering` 只在物理口的数据面统计中显示。

### 硬件卸载状态

以下节选显示虚拟机上 `2.5GE0/0/1` 的卸载能力。`Supported` 表示是否支持，`Control` 表示控制方式，`Active` 表示当前是否启用。例如，`RX TCP LRO` 的 `Control` 为 `prohibited`，`Active` 为 `no`。

```text
<VortexROS> display interface hardware offload
Interface: 2.5GE0/0/1

--------------------------------------------------------
Offload                 Supported   Control       Active
--------------------------------------------------------
RX VLAN Strip           yes         driver        no
RX UDP Checksum         yes         online        yes
RX TCP Checksum         yes         online        yes
RX TCP LRO              yes         prohibited    no
RX VLAN Filter          yes         driver        no
RX Scatter              yes         online        yes
TX VLAN Insert          yes         driver        no
TX UDP Checksum         yes         online        yes
TX TCP Checksum         yes         online        yes
TX TCP Segmentation     yes         online        yes
TX Multi-Segment        yes         online        yes
Software GSO            yes         online        yes
--------------------------------------------------------
```

(physical-link-mode)=
## 速率、双工和自协商

接口视图下使用 `speed`、`duplex` 和 `negotiation auto` 配置链路模式。先用各命令的 `?` 查看选项，再根据两端网卡与驱动能力选择参数。关闭自协商时，同时指定速率和双工。下面以支持固定 10 Gbit/s 全双工的链路为例，两端设置相同的速率和双工。

```vortexros-config
interface 10GE0/0/1
 speed 10000
 duplex full
 undo negotiation auto
#
return
```

| 端口归属 | 生效步骤 | 查询 |
| --- | --- | --- |
| Linux | 执行 `commit`，检查实际链路状态 | `display interface 10GE0/0/1` |
| DPDK | 执行 `commit` 和 `save`，在维护窗口重启设备。重启期间转发中断 | `display dataplane interface` |

执行 `negotiation auto` 恢复自协商。执行 `undo speed` 和 `undo duplex` 撤销固定值，然后按端口归属应用配置。

| DPDK 的 PHY mode | 含义 |
| --- | --- |
| `-` | 端口未配置需要确认的链路模式 |
| `awaiting carrier` | 等待载波，接通链路后重新读回 |
| `awaiting link settings`、`unconfirmed` | 已尝试应用，尚未读到足以确认的链路属性 |
| `unknown` | 暂时无法读取该端口的 PHY 状态 |
| `confirmed` | 实际链路属性与配置一致 |
| `mismatch` | 实际链路属性与配置不一致 |

### PHY 失配告警

在使用 DPDK 的双 Virtio 口设备上，GE0/0/1 配置关闭自协商，接通后设备仍报告开启。GE0/0/2 则读回一致。以下为旧版实测回显。当前命令为 `display dataplane interface`。

```text
<VortexROS> display dataplane interfaces
Dataplane interfaces
  PCI            Interface       NUMA     Group    Desired    Active       Driver           RX queues  PHY mode
  0000:00:10.0   Ethernet0       unknown  3        dpdk       DPDK         vfio-pci         1/1        mismatch
  0000:00:11.0   Ethernet1       unknown  4        dpdk       DPDK         vfio-pci         1/1        confirmed

<VortexROS> display alarm active
  Severity  Subsystem    Code                     Resource             Count   Detail
  warning   interface    DPDK_LINK_MODE_MISMATCH  Ethernet0            1       Negotiated link settings differ from the configured DPDK mode
```

设备在 `display alarm active` 中列出失配端口。此时 `display health` 可显示 `degraded`，基础恢复状态仍可显示 `ready`。载波断开期间原告警保留。配置与实际状态重新一致，或撤销该链路模式并成功生效后，活动告警清除，可用 `display alarm history` 查询历史。

<span id="precautions"></span>

(section-operator-03-interfaces-l2-physical-interfaces-7)=
## 注意事项

分类计数显示 `-` 表示当前没有可靠数据。物理口存在子接口时，软件发送分类可能不完整，缺少对应硬件计数的类别显示 `-`。数值 `0` 表示计数可用且为零。总包数和分类计数可能来自不同来源，差额不能直接认定为丢包。

单播包数优先使用网卡的直接计数。对于使用 `igc` 驱动的网卡，缺少直接计数时，可用同一方向的硬件有效包数减去组播和广播包数。各项必须来自同一次采样且统计范围一致。

卸载选项依网卡和活动驱动而异。调整 MTU、端口模式和硬件卸载前先核对对端及当前管理链路。

将端口交还 Linux 后，核对驱动、网卡名、地址和管理回程。

<p data-legacy-id="id2" class="manual-previous-section" data-section-moved><a href="#overview">介绍</a></p>
<p data-legacy-id="id3" class="manual-previous-section" data-section-moved><a href="#case-conditions-03-interfaces-l2-physical-interfaces">配置准备</a></p>
<p data-legacy-id="id4" class="manual-previous-section" data-section-moved><a href="#examples">配置案例</a></p>
<p data-legacy-id="id5" class="manual-previous-section" data-section-moved><a href="#case-verification-03-interfaces-l2-physical-interfaces">验证配置</a></p>

[关闭和恢复 GSO](hardware-offload/cases/gso-lifecycle.md)介绍如何在双栈 GRE 链路上核对分段卸载与业务收发。
