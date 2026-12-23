---
nav_title: Eth-Trunk 链路聚合
nav_overview: 介绍
nav_feature: true
---


(section-operator-03-interfaces-l2-eth-trunk-1)=
# Eth-Trunk 链路聚合

<span id="overview"></span>

将多条 Ethernet 链路合为一条逻辑接口，可增加可用带宽并承受单链路故障。可按对端选择手工聚合或 LACP。

<span id="principles"></span>

(section-operator-03-interfaces-l2-eth-trunk-2)=
## 工作原理

手工聚合依赖两端一致的成员和模式。LACP 通过周期性交互判断哪些成员可参与收发。聚合成员变化后先看可用成员，再用跨对端流量验证聚合仍可转发。单条流量的速率还受它所选成员链路限制。

支持手工聚合和 LACP。成员集中归属于聚合口，接口简表将成员显示在 Eth-Trunk 项下。聚合口编号为 `Eth-Trunk0` 至 `Eth-Trunk99`。在聚合口上配置 VLAN、IP、VPN、ACL、MQC 和接口限速。成员口用于链路管理和统计。

<span id="examples"></span>

(section-operator-03-interfaces-l2-eth-trunk-3)=
## 配置与验证

本页的接口简表保留旧版图例。当前版本仍按 `MaxSize` 列查看最大帧长或 IP MTU。

(case-conditions-03-interfaces-l2-eth-trunk)=
### 配置条件

双链路示例使用 GE0/0/1 和 GE0/0/2。先移除成员上独立的二三层业务配置，并确保对端采用相同模式及 MTU。

[查看配置案例](/examples/03-interfaces-l2-eth-trunk.md)：拓扑、完整配置、Display 实测结果与撤销步骤。

(case-verification-03-interfaces-l2-eth-trunk)=
### 通用验证

```vortexros-cli
display eth-trunk 10
display interface brief
```

确认 Eth-Trunk10 和两个成员均已上线。在允许中断一条链路的条件下，断开该链路，验证剩余成员能否继续转发。

<span id="observed"></span>

(recorded-result-03-interfaces-l2-eth-trunk)=
(r4-result-operator-03-interfaces-l2-eth-trunk)=
### 成员加入、迁移和退出时的实测回显

成员加入 Eth-Trunk10 后，在该组下缩进显示。迁至 Eth-Trunk11 后只在新组下出现，退出后恢复为独立行。本例中对端未完成 LACP 协商，聚合口显示为 `down`。以下为未协商时的简表，核对成员时看 `Interface` 列的缩进。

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
Eth-Trunk10             down   down        -       -         0          0     1500
  GE0/0/1               up     up      0.00%   0.00%         0          0     1500
  GE0/0/2               up     up      0.00%   0.00%         0          0     1500
GE0/0/3                 up     up      0.00%   0.00%         0          0     1500
GE0/0/4                 up     up      0.00%   0.00%         0          0     1500
```

(lab-result-operator-03-interfaces-l2-eth-trunk)=
### 双端聚合进入转发状态后的实测回显

历史组网中两台设备启用静态 LACP，断开一条成员后仍能转发，恢复链路后两条成员重新入组。以下为 [两台设备双链路 LACP](eth-trunk/cases/example-2.md) 的当版实际聚合状态，两条成员均处于 Selected。断链和恢复的记录沿用原历史组网。

```text
<VortexROS> display eth-trunk 10
Eth-Trunk10's state information is:
Local:
LAG ID: 10                  WorkingMode: STATIC
System Priority: 65535      System ID: 5254-0042-1000
Operate status: up          Number Of Up Port In Trunk: 2
--------------------------------------------------------------------------------
ActorPortName          Status   PortPri PortNo PortKey PortState Weight
GE0/0/1                Selected 255     1      9       00111111  1
GE0/0/2                Selected 255     2      9       00111111  1

Partner:
--------------------------------------------------------------------------------
ActorPortName          SysPri   SystemID        PortPri PortNo PortKey PortState
GE0/0/1                65535    5254-0042-1100  255     1      9       00111111
GE0/0/2                65535    5254-0042-1100  255     2      9       00111111
```

<span id="precautions"></span>

(section-operator-03-interfaces-l2-eth-trunk-4)=
## 注意事项

两端采用匹配的聚合模式和 MTU。成员退出聚合后才可以单独配置二层或三层属性。

<p data-legacy-id="id1" class="manual-previous-section" data-section-moved><a href="#overview">介绍</a></p>
<p data-legacy-id="id2" class="manual-previous-section" data-section-moved><a href="#case-conditions-03-interfaces-l2-eth-trunk">配置准备</a></p>
<p data-legacy-id="id3" class="manual-previous-section" data-section-moved><a href="#examples">配置案例</a></p>
<p data-legacy-id="id4" class="manual-previous-section" data-section-moved><a href="#case-verification-03-interfaces-l2-eth-trunk">验证配置</a></p>
<p data-legacy-id="lacp" class="manual-previous-section" data-section-moved><a href="cases/example-2/">两台设备双链路 LACP</a></p>
