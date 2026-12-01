---
nav_title: OSPF（IPv4）
nav_overview: 介绍
nav_feature: true
---


(section-operator-05-dynamic-routing-ospf-1)=
# OSPF（IPv4）

<span id="overview"></span>

OSPF 为 IPv4 域内路由交换链路状态，可用多区域组织网络。

<span id="principles"></span>

(section-operator-05-dynamic-routing-ospf-2)=
## 工作原理

OSPF 路由器通过 Hello 发现同链路邻居，再在区域内同步链路状态。邻接完成后使用 SPF 选路。多接入网络中部分邻居可停留在 2-Way，判断时结合网络类型与 DR 角色。

支持通过 area 的 network 或接口命令激活。不同区域类型和接口开销用于控制拓扑与路由发布。

### 邻接、区域与路由的关系

| 阶段或对象 | 协议作用 | 操作时应检查的内容 |
| --- | --- | --- |
| Hello 与邻居 | 在链路上发现对端、维持存活关系 | 区域、认证、Hello/Dead 参数和网络类型匹配；Router ID 不重复。 |
| DR/BDR | 在广播等多接入网络上减少同步关系 | 两台非 DR/BDR 之间停留 2-Way 可以是正常状态，不应要求所有邻居都 Full。 |
| 数据库同步 | 通过数据库描述与链路状态交换形成区域内 LSDB | 目标邻接达到 Full，再检查相关链路与前缀通告。 |
| SPF 与区域内路由 | 按链路开销计算到目的的路径 | 邻接正常但没有目的前缀时，核对接口激活、前缀与开销。 |
| ABR 与多区域 | 在骨干区域与其他区域之间传递区域间可达性 | 规划 Area 0 连通性；区域类型在同链路两端一致。 |
| ASBR 与外部路由 | 将其他来源路由按导入策略发布进 OSPF | 源路由存在、策略允许和导入命令是三个独立条件。 |
| NSSA | 在区域内使用 Type-7 表达外部路由，再按条件转换到其他区域 | 查看 NSSA 与外部 LSA，并在撤销导入、变更区域后复查旧前缀是否消失。 |

配置 `network` 或接口 `ospf enable` 用于选择参与协议的接口；不是把任意未配置的地址直接发布出去。先确认接口所在 VPN，再选择对应的进程和区域。路由策略热修改后，除了显示新参数，还要核对对端旧路由的撤销及实际转发。

### 接口带宽与 Cost

链路速率、逻辑带宽和 OSPF Cost 分别表示物理能力、管理员为协议配置的参考值和路径开销。配置 `bandwidth` 不改变接口协商速率，也不限制实际吞吐量。

| 配置或输入 | 单位及作用 | 优先级 |
| --- | --- | --- |
| 接口 `ospf cost VALUE` | 手工指定 1～65535 的接口开销 | 最高。配置后不再使用自动值。 |
| 接口 `bandwidth VALUE` | 逻辑带宽，单位 Mbit/s | 进程启用 `bandwidth-config enable` 后参与自动计算。 |
| 接口实际链路速率 | 由实际网卡提供 | 未启用配置带宽或接口未配置带宽时使用。 |
| 进程 `bandwidth-reference VALUE` | 自动计算参考带宽，单位 Mbit/s，默认 100 | 自动 Cost 取参考带宽除以有效接口带宽的整数部分。 |

普通接口自动 Cost 最小为 1，最大为 65535。参考带宽为 100 时，40 Mbit/s 的 Cost 为 2，60 Mbit/s 的 Cost 为 1。大于等于 100 Mbit/s 的接口默认都为 1；需要区分高速链路时，在整个 OSPF 域内统一提高参考带宽。

逻辑 LoopBack 的自动 Cost 为 0。`undo ospf cost` 恢复自动计算；`undo bandwidth` 删除逻辑带宽配置；`undo bandwidth-config enable` 恢复使用实际链路速率；`undo bandwidth-reference` 恢复默认参考带宽。修改后检查接口开销、远端 OSPF 路由与实际业务，不能只查看本机配置。

### 查询顺序

| 顺序 | 查询或操作 | 通过条件 |
| --- | --- | --- |
| 1 | `display ospf 1 interface` | 目标接口进入正确进程、区域与网络类型。 |
| 2 | `display ospf 1 peer brief` | 应同步的邻接为 Full；其他状态结合 DR/BDR 判断。 |
| 3 | `display ospf 1 lsdb` | 目的前缀所需的链路状态或外部通告存在。 |
| 4 | `display ospf 1 routing`、IP 路由表 | 下一跳与出接口符合拓扑。 |
| 5 | 从业务端发送报文，随后撤销或切换再复查 | 路由和实际流量随配置改变，恢复后再次可用。 |

<span id="examples"></span>

(section-operator-05-dynamic-routing-ospf-3)=
## 配置与验证

(case-conditions-05-dynamic-routing-ospf)=
### 配置条件

为每台路由器选独立的 Router ID。检查链路地址、区域、网络类型和计时两端一致。

[查看配置案例](/examples/05-dynamic-routing-ospf.md)：拓扑、完整配置、Display 实测结果与撤销步骤。

(case-verification-05-dynamic-routing-ospf)=
### 通用验证

```vortexros-cli
display ospf peer brief
display ip routing-table protocol ospf
```

核对邻接状态、学习的前缀及下一跳，并从下游测试连通性。

(section-operator-05-dynamic-routing-ospf-4)=
### 验证与撤销

```vortexros-cli
display ospf 1 brief
display ospf 1 peer brief
display ospf 1 peer 10.0.0.2
display ospf 1 interface
display ospf 1 lsdb
display ospf 1 routing
```

`display ospf peer brief`按以下顺序显示，Interface位于Neighbor id左侧：

```text
Area Id    Pri  Up Time   Dead Time  Interface   Neighbor id  State
0.0.0.0      1  00:12:31  00:00:38   Vlanif12    10.0.0.2     Full
```

修改与删除示例：

```text
interface Vlanif 12
 undo ospf dr-priority
 undo ospf network-type
 undo ospf enable 1
undo ospf 1
commit
```

撤销接口激活只影响该接口；删除进程会撤销该进程的全部邻居和路由。

<span id="observed"></span>

实测节选中的物理接口按文档端口编号记为 EthernetX。其他表项保留原始验证值。

(recorded-result-05-dynamic-routing-ospf)=
### 运行查询实测节选

三节点 IPv4 OSPF 实测。P2 在区域 0 中与 1.1.1.1 和 3.3.3.3 都到达 Full。

```text
<VortexROS> display ospf 1 peer brief
OSPF Process 1 with Router ID 2.2.2.2
                  Peer Statistic Information
 ---------------------------------------------------------------------------------------------
 Area Id    Pri   Up Time        Dead Time       Interface         Neighbor id      State

 0.0.0.0    110   5.748s         9.239s          Ethernet0         1.1.1.1          Full
 0.0.0.0    110   2.830s         10.855s         Ethernet1         3.3.3.3          Full
 ---------------------------------------------------------------------------------------------
 Total Peer(s):     2
```

<span id="precautions"></span>

(section-operator-05-dynamic-routing-ospf-5)=
## 注意事项

同一进程不要混用两种接口激活方式。邻居未到 Full 时，先核对两端 Area、计时、网络类型和 MTU。

(section-operator-05-dynamic-routing-ospf-6)=
### 验证与撤销

```vortexros-cli
display ospf 1 brief
display ospf 1 peer brief
display ospf 1 peer 10.0.0.2
display ospf 1 interface
display ospf 1 lsdb
display ospf 1 routing
```

`display ospf peer brief`按以下顺序显示，Interface位于Neighbor id左侧：

```text
Area Id    Pri  Up Time   Dead Time  Interface   Neighbor id  State
0.0.0.0      1  00:12:31  00:00:38   Vlanif12    10.0.0.2     Full
```

修改与删除示例：

```text
interface Vlanif 12
 undo ospf dr-priority
 undo ospf network-type
 undo ospf enable 1
undo ospf 1
commit
```

撤销接口激活只影响该接口；删除进程会撤销该进程的全部邻居和路由。

<p data-legacy-id="id1" class="manual-previous-section" data-section-moved><a href="#overview">介绍</a></p>
<p data-legacy-id="id2" class="manual-previous-section" data-section-moved><a href="#case-conditions-05-dynamic-routing-ospf">配置准备</a></p>
<p data-legacy-id="id3" class="manual-previous-section" data-section-moved><a href="#examples">配置案例</a></p>
<p data-legacy-id="id6" class="manual-previous-section" data-section-moved><a href="#case-verification-05-dynamic-routing-ospf">验证配置</a></p>
<p data-legacy-id="id5" class="manual-previous-section" data-section-moved><a href="#precautions">验证与撤销</a></p>
<p data-legacy-id="areanetwork" class="manual-previous-section" data-section-moved><a href="cases/example-1/">使用area下的network激活</a></p>
<p data-legacy-id="id4" class="manual-previous-section" data-section-moved><a href="cases/example-2/">使用接口命令激活</a></p>
<p data-legacy-id="stubnssa" class="manual-previous-section" data-section-moved><a href="cases/example-3/">Stub、NSSA与区域汇总</a></p>
<p data-legacy-id="area-0" class="manual-previous-section" data-section-moved><a href="cases/area-zero-adjacency/">两台设备建立 Area 0 邻接</a></p>
<p data-legacy-id="vpn-ospf" class="manual-previous-section" data-section-moved><a href="cases/vpn-adjacency/">在管理 VPN 内建立独立 OSPF 邻居</a></p>
