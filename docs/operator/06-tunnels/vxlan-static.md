---
nav_title: 静态 VXLAN
nav_overview: 介绍
nav_feature: true
---


(section-operator-06-tunnels-vxlan-static-1)=
# 静态 VXLAN

<span id="overview"></span>

VXLAN 在 IP 网络上延伸二层业务。静态模式从 NVE 手动指定远端 VTEP，适用于远端固定的部署。

<span id="principles"></span>

(section-operator-06-tunnels-vxlan-static-2)=
## 工作原理

静态 VXLAN 依赖显式 VTEP 对端列表和一致的 VNI。报文在入端桥域进入隧道，到达对端后按相同 VNI 映射至对应桥域。检查 NVE 源、VNI 与对端可达性，再验证远端 MAC 学习和实际帧。

NVE 指定本端 VTEP 地址，并为每个 VNI 配置远端 VTEP 列表。发送广播、未知单播或组播时，本端向该 VNI 中的静态对端复制报文。用 `display vxlan tunnel` 核对隧道。要统计指定隧道的收发量，填写本端和对端的 VTEP 地址。例如，`display vxlan statistics source 192.0.2.1 peer 192.0.2.2 vni 1011` 只查询 VNI 1011。

### 本地接入与远端延伸

| 对象 | 作用 | 必须一致或独立的参数 |
| --- | --- | --- |
| 接入口 | 把客户帧归入本地二层业务 | Access/Trunk、客户 VLAN 与本端业务绑定一致。 |
| Bridge Domain | 限定 MAC 学习、泛洪与本地转发范围 | 分别配置业务桥域和客户接入 VLAN。 |
| VNI | 标识跨 IP 网络的 VXLAN 服务 | 同一业务两端 VNI 一致，本地 VLAN 号不必与 VNI 相同。 |
| VTEP | 封装和解封装 VXLAN 的端点 | 本端 source 存在，远端 VTEP 在底层可达。 |
| 静态远端列表 | 确定由谁接收该业务的封装流量 | 两端按实际拓扑建立对应关系；不使用 BGP EVPN 自动发现。 |
| 客户 MAC | 在所属业务内决定已知单播转发 | 分别检查本地接入口与远端 VTEP，再用客户报文验证。 |

底层链路传输外层 IP/UDP/VXLAN，隧道内承载客户以太帧。先检查外层地址可达，再从客户侧检查同域互通及跨业务隔离。撤销远端后复查客户流量，恢复配置后再探测。

<span id="examples"></span>

(section-operator-06-tunnels-vxlan-static-3)=
## 配置与验证

(case-conditions-06-tunnels-vxlan-static)=
### 配置条件

先确认两端的 VTEP 地址彼此可达，再在两端配置相同的 VNI，分别关联本地桥域和接入口。

[查看配置案例](/examples/06-tunnels-vxlan-static.md)：拓扑、完整配置、Display 实测结果与撤销步骤。

(case-verification-06-tunnels-vxlan-static)=
### 通用验证

```vortexros-cli
display vxlan tunnel
display vxlan statistics source 192.0.2.1 peer 192.0.2.2 vni 1011
display bridge-domain 11
```

确认 VNI 与 VTEP 一致，从两端桥域内的终端测试互通，并检查 VXLAN 收发计数。

<span id="observed"></span>

(recorded-result-06-tunnels-vxlan-static)=
### 运行查询实测节选

示例设备静态 VXLAN 的实际查询。检查本地源 VTEP 和对端 VTEP，再从业务网段验证实际报文。

```text
<VortexROS> display vxlan tunnel
Tunnel ID   Source                                    Destination                               State     Type
----------------------------------------------------------------------------------------------------------------
23          10.201.12.1                               10.201.23.3                               up        static
----------------------------------------------------------------------------------------------------------------
 Number of vxlan tunnel :
 Total: 1    Static: 1    L2 dynamic: 0    L3 dynamic: 0    Unmanaged: 0
```

<span id="precautions"></span>

(section-operator-06-tunnels-vxlan-static-4)=
## 注意事项

静态对端列表应双向配置。先保证底层可达和 MTU 足够，再检查同 VNI 的桥域成员。删除整个 NVE 前确认没有其他 VNI 依赖它。

同一设备使用一个 NVE。静态和普通 EVPN 动态端点共用 `source`。静态与动态端点的本端地址、对端地址、VNI 和底层 VPN 均相同时，由静态端点转发。EVPN 邻居和已接收的路由可以保留。撤销静态对端后，有效的动态条目可恢复。核对时同时查看 `display vxlan tunnel`、EVPN 路由和业务桥域的 MAC 表。

<p data-legacy-id="id1" class="manual-previous-section" data-section-moved><a href="#overview">介绍</a></p>
<p data-legacy-id="id2" class="manual-previous-section" data-section-moved><a href="#principles">功能特性</a></p>
<p data-legacy-id="id3" class="manual-previous-section" data-section-moved><a href="#examples">配置案例</a></p>
<p data-legacy-id="id5" class="manual-previous-section" data-section-moved><a href="#case-verification-06-tunnels-vxlan-static">验证配置</a></p>
<p data-legacy-id="id4" class="manual-previous-section" data-section-moved><a href="cases/example-1/">为已有桥域添加一个静态对端</a></p>
<p data-legacy-id="vtep" class="manual-previous-section" data-section-moved><a href="cases/two-vteps/">两个 VTEP 的静态二层互通</a></p>
