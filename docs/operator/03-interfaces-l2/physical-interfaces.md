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

在接口编号固定的镜像中，物理口编号为 `Ethernet0` 至 `Ethernet99`。接口编号由逻辑槽位决定。网卡换到映射为不同编号的槽位后，监控以新接口身份采集。子接口范围见[802.1Q 与 QinQ 三层子接口](subinterfaces.md)。

接口简表的 PHY 表示物理链路或管理状态，Proto 表示接口可承载上层协议的状态。先确认管理开关和线侧载波，再检查三层地址或二层成员资格。网卡从 Linux 切换到 VPP 后，用 Type 和数据面拓扑表确认当前归属。

物理接口可在三层地址配置与二层交换之间切换，支持查询链路、错误、MTU 和网卡卸载能力。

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
interface Ethernet 1
 description uplink
 mtu 9000
 ip address 192.0.2.2 255.255.255.0
 undo hardware offload tso tx-checksum rx-checksum
#
return
```

录入前在 R1 执行 `display interface hardware offload Ethernet1`，确认支持示例中的卸载项。示例同时关闭 TSO 及收发校验和卸载。只配置链路地址和 MTU 时可省略卸载命令。用 `hardware offload` 加对应选项重新启用卸载。

**R2**

```vortexros-config
interface Ethernet 1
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
display interface Ethernet 1
display interface hardware offload Ethernet1
```

设备只允许一个转发平面管理物理接口。VPP未启用时，可在CLI中配置Linux能够识别的物理口；VPP接管完成后，只允许配置设备已经识别的业务接口。接管过程中接口配置暂时只读，避免同一接口同时由两套转发平面管理。

```vortexros-cli
display vpp interface-ownership verbose
display interface brief
display ip interface brief
display ipv6 interface brief
```

状态含义：`^down`表示配置对象已创建但尚不满足底层数据面创建条件；普通`down`表示底层对象存在但链路或协议条件未满足。接口无IP不应因此down。

`display interface brief`中的`CRC`只显示网卡驱动提供的硬件CRC/FCS坏帧计数；驱动或虚拟接口不支持该计数时显示`--`。它不会把接口down期间的发送尝试、转发丢弃或其他软件错误混入CRC。使用`display interface <接口>`查看CRC/FCS、丢弃、punt以及收发方向的软件错误明细。

IPv6 简表每个接口先列物理状态、协议状态和 VPN，随后逐行列出 IPv6 地址和前缀长度。接口之间空一行，保留表头。链路本地地址到接口详情中查看。`Unassigned` 表示没有 IPv6 地址，`Unavailable` 表示暂时无法读取地址，接口恢复后可重新查询。通过 `| section` 匹配任何一个 IPv6 地址时，同接口的其他地址也会显示。详见 [IP 地址查询](../04-ip-routing/ip-addresses.md)。

本例预期两端 Ethernet1 均为 `up`，`MTU` 为 `9000`。若执行了卸载配置，检查 R1 对应的活动卸载状态。只看到接口 Up 时，从实际对端再确认收发。

`display interface`中的最近up/down时间来自接口实际状态变化，不会因为执行display而重置。设备无法确认的历史时间显示 `-`；修改时区只会改变时间的显示方式。

InUti/OutUti 为最近 300 秒的平均速率占比。完整观察窗口形成前，摘要可能显示 0.0%。

### 批量配置同类端口

下面在同一台设备上为已存在的 Ethernet2 和 Ethernet3 设置公共描述。范围包含两端口。所选接口需要属于同一类型与命令分区，各自不同的配置请进入单个端口设置。

```console
system-view
interface range Ethernet2 to Ethernet3
 description access-row-a
 quit
commit
return
display interface Ethernet 2
display interface Ethernet 3
```

预期两个端口都显示 `Description: access-row-a`。若这两个端口起初没有描述，可在同一范围使用 `undo description` 并提交。端口原有描述不同的，逐个恢复。

<span id="observed"></span>

(section-operator-03-interfaces-l2-physical-interfaces-6)=
### 两口已接管的实测回显

两块 Virtio 口交给 DPDK 后，接口简表的 Type 为 DPDK。链接状态和接口模式应分别核对。

```text
<VortexROS> display interface brief
Interface               PHY    Proto   InUti  OutUti  CRC    Type      MTU
Ethernet0               up     up       0.0%    0.0%   --    DPDK      1500
Ethernet1               up     up       0.0%    0.0%   --    DPDK      1500
```

(physical-link-mode)=
## 速率、双工和自协商

接口视图下使用 `speed`、`duplex` 和 `negotiation auto` 配置链路模式。先用各命令的 `?` 查看选项，再根据两端网卡与驱动能力选择参数。关闭自协商时，同时指定速率和双工。下面以支持固定 10 Gbit/s 全双工的链路为例，两端设置相同的速率和双工。

```vortexros-config
interface Ethernet0
 speed 10000
 duplex full
 undo negotiation auto
#
return
```

| 端口归属 | 生效步骤 | 查询 |
| --- | --- | --- |
| Linux | 执行 `commit`，检查实际链路状态 | `display interface Ethernet0` |
| DPDK | 执行 `commit` 和 `save`，在维护窗口执行 `reset dataplane`。重置期间转发会中断 | `display dataplane interfaces` |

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

在使用 DPDK 的双 Virtio 口设备上，Ethernet0 配置关闭自协商，接通后设备仍报告开启。Ethernet1 则读回一致。下面是该场景的实际回显。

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

各类报文只显示直接计数。系统不会用总数减去其他分类来推算单播。

卸载选项依网卡和活动驱动而异。调整 MTU、端口模式和硬件卸载前先核对对端及当前管理链路。

迁移旧 CFG 时，把 `interface user-defined` 开头的旧物理口配置改为普通 `interface` 配置。先确认相应物理口已可见，再加载配置。端口交还 Linux 后，按实际归属核对 PHY 设置。DPDK 激活失败回退后，用 `display dataplane interfaces` 核对旧端口与驱动是否恢复，并复测业务。

<p data-legacy-id="id2" class="manual-previous-section" data-section-moved><a href="#overview">介绍</a></p>
<p data-legacy-id="id3" class="manual-previous-section" data-section-moved><a href="#case-conditions-03-interfaces-l2-physical-interfaces">配置准备</a></p>
<p data-legacy-id="id4" class="manual-previous-section" data-section-moved><a href="#examples">配置案例</a></p>
<p data-legacy-id="id5" class="manual-previous-section" data-section-moved><a href="#case-verification-03-interfaces-l2-physical-interfaces">验证配置</a></p>

匹配配置、实际能力、GSO 关闭/恢复及双栈 GRE 实测见[卸载生命周期案例](hardware-offload/cases/gso-lifecycle.md)。本页的 9000 MTU 是通用配置示例，下方 1500 简表来自已接管基线，不是该示例的配置后回显。
