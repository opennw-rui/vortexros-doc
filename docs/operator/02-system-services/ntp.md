---
nav_title: NTP 时间同步
nav_overview: 介绍
nav_feature: true
---


(section-operator-02-system-services-ntp-1)=
# NTP 时间同步

<span id="overview"></span>

NTP 使设备向指定时间源同步时钟。可使用 IPv4、IPv6 及独立的管理 VPN。

<span id="principles"></span>

(section-operator-02-system-services-ntp-2)=
## 工作原理

设备使用 Chrony 同步时间。`timedatectl status` 展示该同步服务及内核同步状态；查询实际时间源、层级和偏移使用 `display ntp-service status` 和 `display ntp-service sessions`。`timedatectl timesync-status` 是 systemd-timesyncd 的专用命令，不用于查询本设备的 Chrony 来源。配置及撤销统一通过 NTP CLI，VPN-instance 语义不变。

NTP 通过多个时间戳估算本机与服务端之间的偏移和延迟，再选择可用来源处理系统时间。同一个地址位于不同 VPN 时，应按指定 VPN 独立核对可达性。配置了来源还需确认它已被选中。

支持 IPv4 和 IPv6 单播客户端及按 VPN 选择时间源。同一个源地址可在多个 VPN 中分别配置。

<span id="examples"></span>

(section-operator-02-system-services-ntp-3)=
## 配置与验证

(case-conditions-02-system-services-ntp)=
### 配置条件

确认时间源可达。使用 vpn-instance 前先创建相应的 VPN 并准备到服务器的路由。

[查看配置案例](/examples/02-system-services-ntp.md)：拓扑、完整配置、Display 实测结果与撤销步骤。

(case-verification-02-system-services-ntp)=
### 通用验证

```vortexros-cli
display ntp-service status
display ntp-service sessions
```

等待设备选源，核对同步状态、服务器地址、所属 VPN 和可达性。

<span id="observed"></span>

(recorded-result-02-system-services-ntp)=
### 时钟源会话的实测回显

测试设备从默认路由表联系时间源 198.18.81.2。`*` 表示当前选用的时间源，`Reach` 用于观察最近的可达情况。

```text
<VortexROS> display ntp-service sessions
Clock source  VPN-Instance  State  Stratum  Poll  Reach
198.18.81.2   default       *      2        6     17
```

(query-result-02-system-services-ntp)=
### 命令回显实测节选

示例设备在默认路由表和两个命名 VPN 实例测试 NTP。下列两个实例中的 192.0.2.1 地址相同，必须同时核对 VPN-Instance。星号标出当前选用的时间源。

```text
<VortexROS> display ntp-service sessions
Clock source    VPN-Instance  State  Stratum  Poll  Reach
198.51.100.1    default       -      2        6     17
192.0.2.1       qa-blue       *      2        6     17
192.0.2.1       qa-red        -      2        6     7
2001:db8:12::1  qa-blue       -      2        6     7
```

<span id="precautions"></span>

### 首次校时与日志

以下为时间源 `198.18.81.2` 的实际同步结果。同步完成后，设备层级为 2，参考源与配置一致。

```text
<VortexROS> display ntp-service status
Clock status: synchronized
Clock stratum: 2
Reference clock: 198.18.81.2
Clock offset: -0.000000000 s
Root delay: 0.000400749 s
Root dispersion: 0.001599483 s
```

该次首次同步将时钟前移约 9 秒，终端显示如下通知。随后拒绝一次频率校准样本，仍保留原有频率估计。

```text
09:30:22.351+00:00 WARN ntp SERVICE_MESSAGE -- System clock wrong by 9.213670 seconds
09:30:22.351+00:00 WARN ntp SERVICE_MESSAGE -- System clock was stepped by 9.213670 seconds
09:30:34.911+00:00 WARN vpp CLOCK_SAMPLE_REJECTED change_percent=38.15 -- Clock frequency sample rejected; previous rate retained
```

本次校时期间连续 450 个跨两接口转发的探测包全部收到回复。偶发的样本拒绝应结合校时通知判断；持续出现时核对时间源、设备时钟和实际业务。

(section-operator-02-system-services-ntp-4)=
## 注意事项

确认 UDP 123 的回程经过相同 VPN。禁用同步保留已配置时间源，撤销单个源需匹配其地址和 VPN。

<p data-legacy-id="id1" class="manual-previous-section" data-section-moved><a href="#overview">介绍</a></p>
<p data-legacy-id="id2" class="manual-previous-section" data-section-moved><a href="#case-conditions-02-system-services-ntp">配置准备</a></p>
<p data-legacy-id="id3" class="manual-previous-section" data-section-moved><a href="#examples">配置案例</a></p>
<p data-legacy-id="id4" class="manual-previous-section" data-section-moved><a href="#case-verification-02-system-services-ntp">验证配置</a></p>
<p data-legacy-id="vpn" class="manual-previous-section" data-section-moved><a href="cases/example-2/">在不同 VPN 使用相同时间源地址</a></p>
