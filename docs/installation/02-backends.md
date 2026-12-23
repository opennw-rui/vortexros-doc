---
nav_title: 系统与数据面组件
nav_overview: 介绍
nav_feature: true
---


# 系统与数据面组件

<span id="overview"></span>

安装镜像包含路由、转发、地址分配、校时和远程登录服务。

<span id="principles"></span>

## 工作原理

Linux、DPDK 和所管理的系统服务可通过设备状态命令查询。

<span id="examples"></span>

## 配置与验证

### 操作流程

![物理网口 → Linux 或 DPDK 模式 → 业务与受管服务](02-backends/cases.svg)

(case-conditions-installation-02-backends)=
### 配置条件

设备已完成安装、启动，并使用实际计划的接口模式。

### 配置步骤

系统自带 Linux、FRR、VPP、Kea、Chrony 和 OpenSSH。FRR 承载动态路由协议，Linux 管理系统的标准网络视图。启用 DPDK 接管时，VPP 负责已接管接口的转发。

| 组件 | 常用检查 |
| --- | --- |
| 整机软件、内核与启动镜像 | `display version verbose`、`display startup` |
| Linux 或 DPDK 端口归属 | `display dataplane interface topological`、`display dataplane interface mapping` |
| 控制面和系统服务 | `display service`、`display health` |
| IPv4、IPv6 路由表 | `display ip routing-table`、`display ipv6 routing-table` |
| VPP 转发表 | `display ip fib`、`display ipv6 fib` |
| 管理和时钟 | `display users`、`display ntp-service status` |

`display version` 显示产品版本、设备信息和运行状态。加 `verbose` 后，查看 `Components` 下的内核、DPDK 以及 FRR 和 VPP 版本。`Runtime Version` 是运行版本，`Package Version` 是已安装的软件包版本。

在 `Operational Status` 中依次查看管理面、路由平面和转发面的运行状态。以下是虚拟机上 `display version` 的实测节选。

```text
Operational Status
  Management Plane     : Running
  Routing Plane        : Running
  Forwarding Plane     : Running
```

以下是另一版本虚拟机上的组件信息节选。

```text
<VortexROS> display version verbose
Components
  Linux Kernel : Linux 7.3.8 x86_64
  DPDK Runtime Version : DPDK 26.07.0
  FRR Runtime Version : v10.7.1-0.1.0-dev
  FRR Package Version : 10.7.1-0.1.0~dev7
  VPP Runtime Version : v26.10-0.1.0-dev
  VPP Package Version : 26.10-0.1.0~dev7
```

(case-verification-installation-02-backends)=
### 验证方法

```vortexros-cli
display dataplane interface topological
display health
display ip routing-table
```

各数据面接口应显示预期的活动模式，服务状态应反映当前运行情况。确认去往测试目的地址的路由和下一跳后，再从隔离对端验证转发。

<span id="observed"></span>

(closeout-result-installation-02-backends)=
### Linux 数据面的实测回显

以下是未启用 DPDK 的虚拟机上的 `display health` 节选。`Interface dataplane owner` 显示整机接口管理状态。混合模式下，用 `display dataplane interface mapping` 的 `Backend` 列逐口核对归属，见[接口映射示例](05-vpp-startup.md)。

```text
<VortexROS> display health
Health state              : ready
Interface dataplane owner : linux
Takeover phase            : ready
Active alarms             : 0
```

<span id="precautions"></span>

## 注意事项

选择适合硬件的接口模式。功能状态与流量路径以实际运行查询及对端验证为准。
