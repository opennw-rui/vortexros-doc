---
nav_title: OSPFv3（IPv6）
nav_overview: 介绍
nav_feature: true
---


(section-operator-05-dynamic-routing-ospfv3-1)=
# OSPFv3（IPv6）

<span id="overview"></span>

OSPFv3 为 IPv6 域内业务学习路由，在指定链路的三层接口建立邻居。

<span id="principles"></span>

(section-operator-05-dynamic-routing-ospfv3-2)=
## 工作原理

OSPFv3 使用 IPv6 链路本地地址建立邻接，发布待转发的 IPv6 前缀。对端链路本地地址只在所在接口有效，因此路由表应同时显示正确的一跳地址和出接口。Full 及实包分别证明邻接和业务。

按三层接口建立 IPv6 邻接，可用独立 VPN 的进程和不同区域组织路由。

NSSA 中的外部路由通过 Type-7 通告，由区域边界路由器转换为 Type-5 后传到普通区域。需要向区域外传播的 Type-7 必须携带全局 IPv6 转发地址；仅有链路本地地址足以建立 OSPFv3 邻接，却不足以完成这种外部路由通告。转发地址位于直连网段时，它是外部路由的下一跳，远端目的前缀本身不属于该直连网段。

### 协议对象与检查顺序

| 对象 | 作用 | 配置与验证要点 |
| --- | --- | --- |
| Router ID | 标识路由器，仍为 32 位标识 | 不把 Router ID 当作接口 IPv6 地址；在同一域内保证唯一。 |
| 链路本地邻居 | 在指定接口交换 OSPFv3 协议报文 | 对端 `fe80::` 地址必须与实际出接口一起解释。 |
| 区域与 LSDB | 在区域内同步链路状态与前缀信息 | 进程、区域与接口启用一致；Full 后再检查目的前缀。 |
| IPv6 下一跳 | 路由选中的邻居与作用接口 | 路由存在但下一跳缺失不能记为可转发，应继续核对接口与邻居。 |
| 外部导入 | 将指定来源按策略发布进协议 | 分别核对源路由、外部通告和远端转发表。 |
| NSSA 转换 | 将符合条件的区域内 Type-7 转换为区域外 Type-5 | 转发地址需要在目的设备上可达，不能把远端目的前缀误当作直连邻居。 |

切换区域类型、撤销导入或修改策略后，应再次观察相同前缀：旧外部通告是否撤销、下一跳是否正确、实际业务是否变化。不能只重建邻接后检查一次 Full。

### 接口带宽与自动成本

OSPFv3 的参考带宽默认 100 Mbit/s，使用有效带宽计算整数 Cost。进程启用 `bandwidth-config enable` 后才使用接口配置的 `bandwidth`；否则使用实际链路速率。`ospfv3 cost` 手工值优先，撤销后恢复自动计算。逻辑 LoopBack 的自动成本为 0。

完整双栈配置、40/60 Mbit/s 的整数边界和实际查询见[双栈自动成本与逻辑带宽](ospf/cases/bandwidth-cost.md)。带宽配置不改变网卡速率或吞吐量，OSPF 与 OSPFv3 的开关和参考带宽独立管理。

<span id="examples"></span>

(section-operator-05-dynamic-routing-ospfv3-3)=
## 配置与验证

跨区域发布外部路由的完整双栈配置及实际回显见[三节点 NSSA](ospf/cases/example-3.md)。

(case-conditions-05-dynamic-routing-ospfv3)=
### 配置条件

准备 IPv6 上联、非重复的 Router ID 和两端相同的区域。

[查看配置案例](/examples/05-dynamic-routing-ospfv3.md)：拓扑、完整配置、Display 实测结果与撤销步骤。

(case-verification-05-dynamic-routing-ospfv3)=
### 通用验证

```vortexros-cli
display ospfv3 peer
display ospfv3 routing
display ipv6 routing-table
```

确认邻接建立、远端 IPv6 前缀可见并在相应实例中从端点完成测试。

### LSDB 选择

`display ospfv3 1 lsdb` 查看数据库摘要。可以先限定 `area AREA`，再用 `originate-router ROUTER-ID` 或 `self-originate` 选择发布者，最后指定类型及可选的 Link State ID。Link State ID 使用 IPv4 格式的 32 位标识，与 IPv6 目的前缀不同。查询只读，不改变邻接、路由或保存配置。

| 类型 | 选择对象 |
| --- | --- |
| router、network | 路由器拓扑及广播网络信息 |
| inter-prefix、inter-router | 区域间前缀及 ASBR 可达信息 |
| external | AS 作用域的外部 LSA，不能与 area 组合 |
| nssa | NSSA 区域中的 Type-7 外部 LSA |
| link、intra-prefix | 接口链路信息与区域内 IPv6 前缀 |

查询不存在的区域、发布者或标识返回零条，不会改查全部对象。完整两端配置和实测节选见[按区域、发布者和类型查询 LSDB](ospfv3/cases/lsdb-selectors.md)。

<span id="observed"></span>

实测节选中的物理接口按文档端口编号记为 EthernetX。其他表项保留原始验证值。

(recorded-result-05-dynamic-routing-ospfv3)=
### 邻接建成、断开和恢复的实测结果

测试中在主路径上制造邻接故障，再恢复链路。看同一个 Router ID 与接口的状态转换，最后一条 `Full` 表示邻接重新同步完成。以下为实际协议事件节选。

```text
2026/11/26 06:15:32 OSPF6: [GHN28-AMRE7] AdjChg: Nbr 2.2.2.2(default) on 2.2.2.2%Ethernet0: Loading -> Full (LoadingDone)
2026/11/26 06:15:45 OSPF6: [GHN28-AMRE7] AdjChg: Nbr 2.2.2.2(default) on 2.2.2.2%Ethernet0: Loading -> Full (LoadingDone)
2026/11/26 06:15:57 OSPF6: [GHN28-AMRE7] AdjChg: Nbr 2.2.2.2(default) on 2.2.2.2%Ethernet0: Loading -> Full (LoadingDone)
2026/11/26 06:15:45 OSPF6: [GHN28-AMRE7] AdjChg: Nbr 2.2.2.2(default) on 2.2.2.2%Ethernet0: Full -> Down (InactivityTimer)
```

(section-operator-05-dynamic-routing-ospfv3-4)=
### 运行查询实测节选

三节点 IPv6 OSPF 的实际邻接回显节选。对端 Router ID、接口和状态须与拓扑相符。

```text
<VortexROS> display ospfv3 1 peer brief
OSPFv3 Process (1)

Neighbor ID     Pri  State          Dead Time  Interface
1.1.1.1         0    Full/PointToPoint 00:00:10   Ethernet0
3.3.3.3         0    Full/PointToPoint 00:00:11   Ethernet1
```

<span id="precautions"></span>

(section-operator-05-dynamic-routing-ospfv3-5)=
## 注意事项

检查两端 IPv6 与区域，VPN 内接口和进程必须一致。同一 VPN 仅建立一个 OSPFv3 进程。

修改区域类型时，两端都要修改并提交，邻接可能重新同步。区域边界的 Full、外部前缀的路由和端点实际通信应分别检查。不要把临时重新绑定 `import-route` 或重启协议当作常规配置步骤。

<p data-legacy-id="id1" class="manual-previous-section" data-section-moved><a href="#overview">介绍</a></p>
<p data-legacy-id="id2" class="manual-previous-section" data-section-moved><a href="#case-conditions-05-dynamic-routing-ospfv3">配置准备</a></p>
<p data-legacy-id="id3" class="manual-previous-section" data-section-moved><a href="#examples">配置案例</a></p>
<p data-legacy-id="id5" class="manual-previous-section" data-section-moved><a href="#case-verification-05-dynamic-routing-ospfv3">验证配置</a></p>
<p data-legacy-id="id4" class="manual-previous-section" data-section-moved><a href="cases/example-2/">双节点 OSPFv3 发布 IPv6 环回</a></p>

### 进程和区域选项

进程可以配置 `maximum load-balancing`、`bandwidth-reference`、`import-route`。VPN 进程创建时指定 `vpn-instance`，接口必须属于同一 VPN。区域下 `stub` 与 `nssa` 互斥；`nssa no-summary` 限制区域间摘要。`abr-summary PREFIX LENGTH not-advertise` 控制指定范围的摘要发布。默认路由通告是否依赖本机已有默认路由由 `default-route-advertise` 的 `always` 选项决定。`silent-interface` 保留前缀发布但不在该接口建立邻接。完整跨区域双栈案例见上方 NSSA 链接。
