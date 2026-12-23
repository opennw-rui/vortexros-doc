---
nav_title: 802.1Q 与 QinQ 三层子接口
nav_overview: 介绍
nav_feature: true
---


(section-operator-03-interfaces-l2-subinterfaces-1)=
# 802.1Q 与 QinQ 三层子接口

<span id="overview"></span>

三层子接口按 802.1Q 标签区分共用物理链路的多个网段。QinQ 用外层和内层标签共同区分业务。

<span id="principles"></span>

(section-operator-03-interfaces-l2-subinterfaces-2)=
## 工作原理

子接口号与 VLAN ID 分开配置。`GE0/0/1.123` 中的 `123` 是子接口号，`vlan-type dot1q 100` 指定线上使用 VLAN 100。每个父口下的子接口号为 1 至 9999。

| 父接口 | 可用的封装与业务 |
| --- | --- |
| 由 Linux 驱动管理的受管物理口 | 三层单标签 802.1Q。即使其他端口使用 DPDK，该子接口仍由 Linux 处理 |
| DPDK 物理口、VPP 的 Eth-Trunk | 三层单标签或双标签终结。二层业务另见 [QinQ 二层接入](qinq.md) |

Linux 物理口下不支持二层子接口、QinQ 或接入 VPP 桥域。自行在 Linux 创建的 VLAN 和桥不随设备配置保存或恢复。

只创建三层子接口而未配置封装时，可以提交、保存和重启。接口处于 `STANDBY DOWN`，简表显示 `^down`。此时地址和依赖该子接口的路由不生效。配置封装并提交后再检查地址和路由。若已配置 `shutdown`，还需执行 `undo shutdown` 才能启用接口。

<span id="examples"></span>

(section-operator-03-interfaces-l2-subinterfaces-3)=
## 配置与验证

(case-conditions-03-interfaces-l2-subinterfaces)=
### 配置条件

确保父接口按三层模式工作。对端须发送与相应子接口匹配的单标签或双标签。

[查看配置案例](/examples/03-interfaces-l2-subinterfaces.md)：拓扑、完整配置、Display 实测结果与撤销步骤。

按双标签条件做二层桥接时，参见 [QinQ 二层接入](qinq.md)中的灵活 QinQ 案例。

(case-verification-03-interfaces-l2-subinterfaces)=
### 通用验证

```vortexros-cli
display interface GE0/0/2.100
display interface GE0/0/2.200
display ip routing-table protocol direct
```

核对两个子接口的状态和直连路由。分别从两种标签的对端发包，确认流量经对应子接口进入。

<span id="observed"></span>

(recorded-result-03-interfaces-l2-subinterfaces)=
### 运行查询实测节选

以下是旧版接口简表中同一父口下的三个子接口。前两个子接口的协议已就绪，第三个的 `PHY` 为 `up`、`Proto` 为 `down`。当前版本在 `MaxSize` 列显示三层子接口的 IP MTU。

```text
<VortexROS> display interface brief
PHY: Physical
*down: administratively down
^down: standby down
(s): spoofing
InUti, OutUti: 300-second average bandwidth utilization
MaxSize: L2 maximum frame length or L3 IP MTU, in bytes
-: unavailable or not applicable

Interface               PHY    Proto   InUti  OutUti  InErrors  OutErrors  MaxSize
GE0/0/1                 up     up      0.00%   0.00%         0          0     1500
GE0/0/2                 up     up      0.00%   0.00%         0          0     1500
GE0/0/2.310             up     up          -       -         -          -     1500
GE0/0/2.320             up     up          -       -         -          -     1500
GE0/0/2.321             up     down        -       -         -          -     1500
GE0/0/3                 up     up      0.00%   0.00%         0          0     1500
GE0/0/4                 up     up      0.00%   0.00%         0          0     1500
```

### 对应案例的当前版本回显

以下节选取自 [两端的 802.1Q 三层子接口](subinterfaces/cases/example-2.md) 的实际查询，地址、接口及运行状态均对应链接中的案例。

```text
<VortexROS> display ip interface brief
*down: administratively down
^down: standby down
(s): spoofing

The number of interface that is UP in Physical is 6
The number of interface that is DOWN in Physical is 0
The number of interface that is UP in Protocol is 2
The number of interface that is DOWN in Protocol is 4

Interface               IP Address/Mask     Physical  Protocol  VPN-Instance
GE0/0/1                 unassigned          up        down      default
GE0/0/2                 unassigned          up        down      default
GE0/0/2.100             198.51.100.1/24     up        up        default
GE0/0/2.200             203.0.113.1/24      up        up        default
GE0/0/3                 unassigned          up        down      default
GE0/0/4                 unassigned          up        down      default
```

<span id="precautions"></span>

(section-operator-03-interfaces-l2-subinterfaces-4)=
## 注意事项

切换父口驱动前，先核对目标模式支持的封装。重启后用 `display dataplane interface mapping` 检查父口和子接口，再检查两端 VLAN ID、地址及双向收发。

父口切换 VPN 时，三层子接口保留各自的 VPN、地址和管理状态。切换可能短暂中断经父口转发的报文。提交后分别查询父口和子接口的状态、地址与 VPN，再测试业务。只迁移子接口的业务时，在对应子接口配置 VPN。

<p data-legacy-id="id1" class="manual-previous-section" data-section-moved><a href="#overview">介绍</a></p>
<p data-legacy-id="id2" class="manual-previous-section" data-section-moved><a href="#case-conditions-03-interfaces-l2-subinterfaces">配置准备</a></p>
<p data-legacy-id="id3" class="manual-previous-section" data-section-moved><a href="#examples">配置案例</a></p>
<p data-legacy-id="id4" class="manual-previous-section" data-section-moved><a href="#case-verification-03-interfaces-l2-subinterfaces">验证配置</a></p>
<p data-legacy-id="q" class="manual-previous-section" data-section-moved><a href="cases/example-2/">两端的 802.1Q 三层子接口</a></p>
<p data-legacy-id="qinq" class="manual-previous-section" data-section-moved><a href="cases/example-3/">灵活 QinQ 二层接入</a></p>
