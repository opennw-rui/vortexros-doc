---
nav_title: 设备部署检查
nav_overview: 介绍
nav_feature: true
---


# 设备部署检查

<span id="overview"></span>

初次部署时，依次确认设备能从目标盘启动、能通过控制台登录、接口使用预期的驱动并且业务可达。

<span id="principles"></span>

## 检查顺序

先核对存储、启动方式和控制台，再检查接口归属及转发。升级或调整数据面后，沿相同路径复查业务。

<span id="examples"></span>

## 配置与验证

### 拓扑

![管理终端或测试对端 → 部署设备 → 业务对端](08-hardware-acceptance/cases.svg)

(case-conditions-installation-08-hardware-acceptance)=
### 配置条件

准备目标设备、安装介质、可用的管理或业务对端，以及独立于业务链路的控制台。

### 配置步骤

| 项目 | 检查方法和预期状态 |
| --- | --- |
| 离线安装 | 从实体 U 盘启动，离线完成验签和安装。拔盘后能从目标盘登录。 |
| 控制台 | 从实际需要的串口或本地显示进入安装器与已安装系统。 |
| 存储与固件 | 识别目标盘和所需控制器，能从目标盘独立引导。 |
| 网络驱动与 DPDK | 核对 PCI、驱动、IOMMU 组与 Active Mode。接管和撤销后验证实际流量。 |
| CPU、内存与队列 | 核对在线 CPU、SMT、NUMA、大页、队列和实际绑定。 |
| 业务与恢复 | 从隔离对端验证静态与动态路由、双向转发、管理登录和重启后恢复。 |
| 升级和回退 | 用签名包从已知版本试启动、确认后回退，并复核配置和业务。 |

用 `display interface brief` 和 `display dataplane interfaces topological` 核对接口状态及归属。

(case-verification-installation-08-hardware-acceptance)=
### 验证方法

```vortexros-cli
display version
display startup
display interface brief
display dataplane interfaces topological
```

确认运行及启动镜像与计划安装的镜像一致。按接线核对接口、驱动归属和活动模式，再从业务对端交叉探测。

<span id="observed"></span>

(closeout-result-installation-08-hardware-acceptance)=
### 示例设备的检测结果

示例设备使用 Intel N5105、四块 I225-V 和 NVMe，从 UEFI 启动并通过串口操作。备用网卡切换到 Linux 时显示 `igc`，切回 DPDK 时显示 `vfio-pci`。设备为单 NUMA 节点，配置了 1024 个 2 MiB 大页，各网卡分别属于独立 IOMMU 组。按实际设备核对对应的硬件信息。

<span id="precautions"></span>

## 注意事项

维护前准备安装介质和配置备份，并确认独立控制台可用。
