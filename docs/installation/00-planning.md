---
nav_title: 部署规划
nav_overview: 介绍
nav_feature: true
---


# 部署规划

<span id="overview"></span>

VortexROS 开发版面向 amd64。测试环境可使用 BIOS 或 UEFI 的虚拟机，给系统盘配置稳定的虚拟磁盘序列号，使用 Virtio 网卡。真机应记录引导方式、网卡 PCI 地址、存储设备型号、目标盘和控制台能力。

<span id="principles"></span>

## 工作原理

首次安装使用 ISO 安装镜像。已安装系统使用签名升级包（`.tar` 文件）。接口可选择 Linux 或 DPDK 模式。

### 当前版本的适用范围

| 范围 | 说明 |
| --- | --- |
| 平台与介质 | amd64，使用 ISO 安装镜像首装，使用同次构建的签名升级包升级。BIOS、UEFI 与 Virtio 的结果按安装案例核对。 |
| 接口与业务 | Linux/DPDK、VLAN/Bridge Domain、双栈与 VPN、动态路由、隧道、ACL/MQC/NAT、接入与管理服务，以各功能页列出的命令和条件为准。 |
| 路由能力 | 提供已列明的协议、前缀和策略工具；不表示已经具备参考设备的全部高级命令。尚未提供的扩展团体过滤、额外认证或地址族选项不能由同名协议推定支持。 |
| 硬件与容量 | 当前没有覆盖全部机型、NIC/固件、物理接管和卸载组合的兼容清单。未取得相应物理环境结果的线速、时延及容量不作承诺。 |
| 管理文件传输 | 受管 SCP 使用原生 SCP 协议，OpenSSH 客户端使用 `scp -O`；不能将其当成 SFTP 服务。 |
| 监控 | 只提供有可信来源的计数；例如当前 SNMP 不提供出向 `ifOutDiscards`，无数据不能解释成零丢弃。 |

公测期间先在隔离环境核对设备和业务。发现问题时，记录镜像 ID 和接口模式，附上完整配置步骤和实际查询结果，并说明受影响的业务。版本号同为 `0.1.0-dev` 时，也要核对镜像 ID 和文件的 SHA-256。

<span id="examples"></span>

## 配置与验证

### 操作流程

![设备硬件和引导方式 → 安装或升级镜像 → 部署检查与维护计划](00-planning/cases.svg)

(case-conditions-installation-00-planning)=
### 配置条件

在准备安装的设备或虚拟机旁记录硬件、安装目标和维护入口。

### 配置步骤

VortexROS 开发版面向 amd64。测试环境可使用 BIOS 或 UEFI 的虚拟机，给系统盘配置稳定的虚拟磁盘序列号，使用 Virtio 网卡。真机应记录引导方式、网卡 PCI 地址、存储设备型号、目标盘和控制台能力。

准备同次构建的 ISO 安装镜像和签名升级包（`.tar` 文件），并核对各自的 SHA-256。首次安装使用 ISO。已安装设备使用升级包试启动新镜像。同一个产品版本可能有不同的镜像 ID，按文件名和校验值核对具体版本。升级前记录当前运行的镜像、默认镜像、下次启动镜像及后备镜像，并保存可恢复的配置。

数据面有 Linux 和 DPDK 两种接口归属。新环境可以先按 Linux 模式验证管理和路由，再选择适合的 DPDK 端口和 CPU。依赖 VFIO 的设备需要对应的平台 IOMMU 支持。实际队列数、描述符及卸载能力由设备、驱动和工作模式决定。

[控制台](01-management-safety.md) · [安装步骤](03-install-vortexros.md)

(case-verification-installation-00-planning)=
### 验证方法

对照以下命令和预期结果核对设备状态。

安装前核对 ISO 或 TAR 的校验值。启动后执行 `display version`、`display startup`，确认设备使用计划中的镜像与启动方式。

<span id="observed"></span>

(closeout-result-installation-00-planning)=
### 已验证的安装组合

`0.1.0-dev-amd64-routing-r14` 已在 BIOS 和 UEFI 虚拟机从虚拟光驱空盘安装，移除光盘后从系统盘启动并登入 CLI。早期开发镜像另有 UEFI 虚拟 U 盘、本地显示和 SATA 目标盘的实测，以及真机 UEFI、实体 U 盘、NVMe 和串口的离线安装记录。选型时按本机控制台和磁盘类型准备。

<span id="precautions"></span>

## 注意事项

在实际设备确认存储、网卡、IOMMU 和 Console。安装前在设备中核对目标盘和当前数据。
