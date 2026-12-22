---
nav_title: LLDP 邻居发现
nav_overview: 介绍
nav_feature: true
---


(section-operator-08-network-services-lldp-1)=
# LLDP 邻居发现

<span id="overview"></span>

LLDP 发现直连链路另一端的设备与端口，适用于核对链路接线和邻接关系。

<span id="principles"></span>

(section-operator-08-network-services-lldp-2)=
## 工作原理

LLDP 周期发送本地设备及端口信息，接收设备在相应接口维护邻居。未配置 IP 地址时，也可利用 LLDP 核对直接接线。检查跨网段连通性时，从相应端点发起 IP 探测。

LLDP 发现直连设备与端口，可查询本端和邻居信息。

<span id="examples"></span>

(section-operator-08-network-services-lldp-3)=
## 配置与验证

(case-conditions-08-network-services-lldp)=
### 配置条件

在需观察的链路两端启用 LLDP，并确认物理链路已连接。

[查看配置案例](/examples/08-network-services-lldp.md)：拓扑、完整配置、Display 实测结果与撤销步骤。

(case-verification-08-network-services-lldp)=
### 通用验证

```vortexros-cli
display lldp neighbor brief
display lldp neighbor interface GE0/0/1
```

检查本地 GE0/0/1 对应的远端设备和端口，等待下一个通告周期后复查变更。

<span id="observed"></span>

(recorded-result-08-network-services-lldp)=
(lab-result-operator-08-network-services-lldp)=
### 两台设备交换邻居信息的实测回显

以下为 [启用 LLDP 并识别两条直连链路](lldp/cases/example-1.md) 中一端的实际邻居简表。表中四条链路分别显示本地接口、邻居设备、对端接口及剩余有效时间。

```text
<VortexROS> display lldp neighbor brief
Local Intf  Neighbor Dev    Neighbor Intf  Exptime (sec)
-------------------------------------------------------------------------------
GE0/0/1     5254-0042-1100  GE0/0/1        114
GE0/0/2     5254-0042-1101  GE0/0/2        114
GE0/0/3     5254-0042-1102  GE0/0/3        114
GE0/0/4     5254-0042-1103  GE0/0/4        114
-------------------------------------------------------------------------------
```

<span id="precautions"></span>

(section-operator-08-network-services-lldp-4)=
## 注意事项

邻居显示依赖链路和对端 LLDP。改线后等待重新通告或旧条目到期。

<p data-legacy-id="id1" class="manual-previous-section" data-section-moved><a href="#overview">介绍</a></p>
<p data-legacy-id="id2" class="manual-previous-section" data-section-moved><a href="#case-conditions-08-network-services-lldp">配置准备</a></p>
<p data-legacy-id="id3" class="manual-previous-section" data-section-moved><a href="#examples">配置案例</a></p>
<p data-legacy-id="id5" class="manual-previous-section" data-section-moved><a href="#case-verification-08-network-services-lldp">验证配置</a></p>
<p data-legacy-id="id4" class="manual-previous-section" data-section-moved><a href="cases/example-2/">两端对照管理口接线</a></p>
