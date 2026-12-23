---
nav_title: 配置和激活数据面
nav_overview: 介绍
nav_feature: true
---


(section-installation-05-vpp-startup-1)=
# 配置和激活数据面

<span id="overview"></span>

设备可以选择由 Linux 或 DPDK 管理物理端口。配置数据面时还可为所选端口安排队列和处理资源。

<span id="principles"></span>

(section-installation-05-vpp-startup-2)=
## 工作原理

每个受管物理口可以选择 `kernel` 或 `dpdk`。在同一台设备上，Linux 和 VPP 可以分别管理不同的端口。修改驱动模式、队列、描述符或启动资源后，先提交并保存，再重启设备。重启前，端口仍按当前启动时的配置工作。

<span id="examples"></span>

(section-installation-05-vpp-startup-3)=
## 配置与验证

(section-installation-05-vpp-startup-4)=
### 操作流程

![设备 PCI 网口 → 配置并激活数据面 → 接口拓扑与转发](05-vpp-startup/cases.svg)

(case-conditions-installation-05-vpp-startup)=
### 配置条件

从独立控制台核对 PCI 地址、当前驱动、IOMMU 分组和管理链路。将管理口切换为 DPDK 会中断远程登录。

```vortexros-cli
display dataplane interface topological
display dataplane interface mapping
display dataplane cpu topological
display dataplane memory
display dataplane iommu
```

`interfaces topological` 还列出未纳管的 Linux PCI 网卡。`interface mapping` 显示当前接口对应关系。`Backend` 为 `Kernel` 或 `VPP` 时分别表示 Linux 或 VPP。显示 `-` 时，尚未读到对应的活动接口。配置 CPU 时使用 `CPU` 列的编号，同一插槽、同一物理核心的逻辑 CPU 共享核心资源。按网卡所在 NUMA 节点核对 CPU 与大页。节点未知时，不要将其当作节点 0。

(section-installation-05-vpp-startup-5)=
### 配置步骤

使用下列示例为所选端口配置 DPDK，并替换为设备上实际支持的 PCI 地址和接口编号。

```vortexros-config
dataplane
 device 0000:03:00.0 name GE0/0/1
  mode dpdk
  queues rx 2 tx 2
  descriptors rx 1024 tx 1024
#
return
```

上面是配置文件片段。在终端逐级进入视图，用 `quit` 返回系统视图后执行以下命令。保存时按提示确认，安排好维护窗口再重启。

```vortexros-cli
commit check
commit
return
save
reboot
```

修改已配置端口时，在 `dataplane` 视图执行 `device name GE0/0/1` 即可进入设备视图。要让该口改由 Linux 驱动，在设备视图执行 `mode kernel`，再提交、保存并重启。

(case-verification-installation-05-vpp-startup)=
### 验证方法

```vortexros-cli
display dataplane interface topological
display dataplane interface mapping
display interface brief
display interface hardware offload GE0/0/1
```

核对目标 PCI 设备的 `Desired`、`Active`、`Driver` 和队列数。`Desired` 仅表示配置目标。改回 Linux 后，检查实际网卡名、管理地址和回程路由。用对端双向发包确认业务恢复。

下例是虚拟机上 `display dataplane interface topological` 的回显。第一块网卡由 DPDK 接管，驱动为 `uio_pci_generic`。其余三块使用 Linux 的 `virtio-pci` 驱动。

```text
Dataplane interfaces
  PCI            Interface       NUMA     Group    Desired    Active       Driver           RX queues  PHY mode
  0000:00:10.0   GE0/0/1         0(sole)  -        dpdk       DPDK         uio_pci_generic  1/1        -
  0000:00:11.0   GE0/0/2         0(sole)  -        kernel     Kernel       virtio-pci       -          -
  0000:00:12.0   GE0/0/3         0(sole)  -        kernel     Kernel       virtio-pci       -          -
  0000:00:13.0   GE0/0/4         0(sole)  -        kernel     Kernel       virtio-pci       -          -
```

[接口](../operator/interfaces.md) · [二层交换](../operator/layer2-switching.md)

[调整 DPDK 描述符并检查双向转发](05-vpp-startup/cases/queue-reset-recovery.md)提供双栈设备拓扑、三台设备的网络配置及实际回显。

<span id="observed"></span>

(section-installation-05-vpp-startup-6)=
### 接口已接管的实测回显

以下节选来自 QEMU 虚拟机的 `display dataplane interface mapping`。PCI 地址 `0000:00:10.0` 对应的端口由 VPP 管理，Linux 侧的接口名为 `eth1`。

```text
------------------------------------------------------------------------------
NOS Interface      VPP Interface     Linux Interface   PCI Address     Backend
------------------------------------------------------------------------------
2.5GE0/0/1         2.5GE0/0/1        eth1              0000:00:10.0    VPP
```

<span id="precautions"></span>

(section-installation-05-vpp-startup-7)=
## 注意事项

如果重启后端口归属不符合预期，先从控制台检查 `display health` 和 `display vpp interface-ownership verbose`，再核对保存的 PCI 地址、驱动模式和队列设置。

<p data-legacy-id="id2" class="manual-previous-section" data-section-moved><a href="#overview">介绍</a></p>
<p data-legacy-id="id3" class="manual-previous-section" data-section-moved><a href="#case-conditions-installation-05-vpp-startup">配置准备</a></p>
<p data-legacy-id="id4" class="manual-previous-section" data-section-moved><a href="#examples">配置案例</a></p>
<p data-legacy-id="id5" class="manual-previous-section" data-section-moved><a href="#case-verification-installation-05-vpp-startup">验证配置</a></p>
