---
nav_title: 日志中心
nav_overview: 介绍
nav_feature: true
---


(section-operator-operations-logs-1)=
# 日志中心

<span id="overview"></span>

日志中心用于查看接口、Vlanif、Vbdif、动态路由邻居、BFD 和 VRRP 的状态变化，也可按服务查询设备日志。Console 默认接收实时日志，SSH 默认关闭。

<span id="principles"></span>

(section-operator-operations-logs-2)=
## 工作原理

可按服务和记录数查询历史。实时监视可按终端控制，也可由设备配置启停。

历史查询默认取本次启动最近的 1024 条，最新在前。需要更多记录时用 `display logbuffer last 4096`，`last N` 允许 1 至 10000。日志不足或过滤后，实际显示的条数可能少于查询上限。加 `reverse` 可对相同查询范围按旧到新查看，例如 `display logbuffer service control last 30 reverse`。`service`、`last`、`since` 与 `reverse` 可以组合，最近记录数和时间范围不变。实时通知仍按发生顺序显示。

接口状态包括显式配置的 Vlanif、Vbdif、LoopBack 和 Tunnel。运行中新接口满足启用条件时显示一次 UP，随后显示关闭、依赖失效及恢复；启动初次读取状态不伪造一次故障恢复。内部派生接口不会作为用户接口通知。

`IFNET/SPEED_CHANGE` 记录接口速率变化。物理口按实际链路速率记录，Eth-Trunk 按参与转发的成员口总带宽记录。首次读到速率或无法确定速率时，不报告速率变化。

下例在虚拟机上执行 `display logbuffer | include SPEED_CHANGE`，最新记录在前。

```text
16:04:28.286+00:00 INFO IFNET/SPEED_CHANGE: Interface GE0/0/1 link speed changed from 1000 to 0 Mbps
16:04:14.772+00:00 INFO IFNET/SPEED_CHANGE: Interface GE0/0/2 link speed changed from 0 to 1000 Mbps
```

NTP 首次校时可能使系统时间跳变。`WARN vpp CLOCK_SAMPLE_REJECTED` 表示本次频率校准样本被拒绝、继续使用原频率；`change_percent` 是样本偏差，不是 CPU 频率实际变化。偶发记录需结合校时事件判断，持续出现时应核对时钟来源与实际转发。

<span id="examples"></span>

(section-operator-operations-logs-3)=
## 配置与验证

(case-conditions-operations-logs)=
### 配置条件

先确定是临时调整当前终端，还是调整所有终端。查询历史记录可使用下面的 display 命令。

[查看配置案例](/examples/operations-logs.md)：拓扑、完整配置、Display 实测结果与撤销步骤。

(case-verification-operations-logs)=
### 通用验证

```vortexros-cli
display logbuffer
display logbuffer last 4096
display logbuffer service frr last 30
display logbuffer last 20 since 15
display alarm active
```

核对事件涉及的接口或邻居、状态及本地时间。跨日期或跨启动周期时，在获准的系统维护环境查看带日期的 journal。

当前显示格式为 `时间 级别 模块/事件: 正文`。普通审计展示用户、对象和实际结果，不展示 UID/GID/PID 或重复转义的 JSON。配置已接受但尚未激活时保留对应阶段，不能当作已经完成。

[BGP、SSH 审计与终端实时日志](../09-operations/logging/cases/bgp-ssh-audit.md)包含当前格式的实际历史、Console 通知及 SSH 拒绝查询。原始 journal 仍保留详细来源和审计；真实服务错误不会因无法翻译而被丢弃。

在示例设备提交 LoopBack 配置后，`display logbuffer | include CONFIG` 的完成记录如下。可用这条记录核对操作用户及完成状态，再查询实际接口。

```text
16:06:17.688+00:00 INFO CONFIG/COMMIT: Configuration commit by user vortexros: completed
```

<span id="observed"></span>

(recorded-result-operations-logs)=
### 安装和启动日志的历史回显

以下为先前格式的原始实测记录，保留用于定位原安装过程；当前显示格式见上面的案例。Live 环境中的安装器是按终端实例启动的，`instance` 用于定位实际终端。下面为示例设备串口 Live 与已安装系统的两次查询。时间戳使用设备配置的时区。

```text
<VortexROS> display logbuffer service installer last 10
18:27:07.868+00:00 INFO installer SERVICE_MESSAGE instance="ttyS0" -- Starting vortexros-install@ttyS0.service - VortexROS Live installer...
18:27:07.941+00:00 INFO installer SERVICE_MESSAGE instance="ttyS0" -- Started vortexros-install@ttyS0.service - VortexROS Live installer.
```

```text
<VortexROS> display logbuffer service image
18:36:04.944+00:00 INFO image/confirm SERVICE_MESSAGE -- Confirmed image 0.1.0-dev-amd64-resource-recovery-r4
```

<span id="precautions"></span>

(section-operator-operations-logs-4)=
## 注意事项

终端时间随系统时区。查跨日或跨重启的事件时，按完整时间与启动记录关联。

<p data-legacy-id="id2" class="manual-previous-section" data-section-moved><a href="#overview">介绍</a></p>
<p data-legacy-id="id3" class="manual-previous-section" data-section-moved><a href="#case-conditions-operations-logs">配置准备</a></p>
<p data-legacy-id="id4" class="manual-previous-section" data-section-moved><a href="#examples">配置案例</a></p>
<p data-legacy-id="id6" class="manual-previous-section" data-section-moved><a href="#case-verification-operations-logs">验证配置</a></p>
<p data-legacy-id="id5" class="manual-previous-section" data-section-moved><a href="cases/example-2/">用接口变更核对日志与告警</a></p>

[路由、BFD 与双栈 VRRP](../09-operations/logging/cases/routing-bfd-vrrp.md)和[BGP/SSH 登录审计](../09-operations/logging/cases/bgp-ssh-audit.md)给出实际事件与各自的查询入口。
