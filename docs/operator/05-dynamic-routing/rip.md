---
nav_title: RIP（IPv4）
nav_overview: 介绍
nav_feature: true
---


(section-operator-05-dynamic-routing-rip-1)=
# RIP（IPv4）

<span id="overview"></span>

RIP 根据跳数交换 IPv4 路由，适用于已有 RIP 设备的小型网络。

<span id="principles"></span>

(section-operator-05-dynamic-routing-rip-2)=
## 工作原理

RIP 用到目的地的跳数计算度量。相邻设备周期通告，路由也可能因超时失效。需要核对接收接口、选中的下一跳和跳数是否与拓扑一致。

RIPv2 用跳数发布 IPv4 路由。可调整更新计时、默认开销及等价路径数。

### 度量、环路与失效处理

| 机制 | 工作方式 | 配置与验证要点 |
| --- | --- | --- |
| 跳数 | 1–15 表示可达，16 表示不可达。 | 经过的路由器越多，度量通常越大；增加接口开销会影响候选路径。 |
| 周期更新 | 定期向邻居发送路由；未再次刷新会触发超时处理。 | 查看计时和路由年龄，不能把短暂保留的旧路由当成永久静态路由。 |
| 触发更新 | 路由变化时尽快通知邻居。 | 从链路变化开始观察撤销和下一跳变化，不以进程仍运行判断业务正常。 |
| 水平分割 | 避免把从某方向学来的可达路由原样通告回去。 | 在汇聚、共享介质或特殊组网中，检查它是否影响所需的通告。 |
| 毒性逆转 | 对反向通告使用不可达度量，帮助消除两节点环路。 | 它不是所有多节点环路的完整解决办法，仍要合理设计重分发和拓扑。 |

RIPv2 携带前缀掩码，支持无类别路由。RIP 的协议度量与路由表中的 preference 是两个不同概念；前者用于协议内选路，后者参与不同路由来源的选择。协议机制参见 [RFC 2453](https://www.rfc-editor.org/rfc/rfc2453.html)，实际可配置项以本设备 CLI 为准。

<span id="examples"></span>

(section-operator-05-dynamic-routing-rip-3)=
## 配置与验证

(case-conditions-05-dynamic-routing-rip)=
### 配置条件

在同一 IPv4 链路上配置兼容的 RIP 版本并准备要通告的网段。

[查看配置案例](/examples/05-dynamic-routing-rip.md)：拓扑、完整配置、Display 实测结果与撤销步骤。

### 按策略引入其他路由

在 RIP 视图用 `import-route PROTOCOL route-policy NAME cost N` 控制引入范围和度量。先建立路由策略，再引用；不带可选参数重新输入该协议的引入命令，会恢复相应的缺省引入选项。`undo import-route PROTOCOL` 撤销该来源，不删除源路由本身。

前缀、tag、cost 等条件按 RIP 实际支持的属性处理；AS_Path、community、local-preference 等 BGP 专有属性不适用。策略排除路由后，要观察对端的后续更新和老化，而不是只检查本机源路由是否还存在。

[双栈策略引入案例](rip/cases/redistribution-policy.md)给出两端完整配置、度量修改、前缀替换、撤销和实际 Ping/display 结果。

(case-verification-05-dynamic-routing-rip)=
### 通用验证

```vortexros-cli
display rip 1 route
display ip routing-table
```

确认邻居通告的网段与跳数，使用业务终端确认远端网络可达。

<span id="observed"></span>

(recorded-result-05-dynamic-routing-rip)=
### 运行查询实测节选

三节点拓扑实际 RIP 路由回显节选。测试采用 RIP 进程 10，实际地址与案例可不同。

```text
<VortexROS> display rip 10 route
RIP Process 10 Routing Table
Destination/Mask                            Cost  NextHop                                  Interface/Source       Tag  TimeLeft
10.255.1.1/32                               2     10.201.12.1                              10.201.12.1            0    00:24
10.255.3.3/32                               2     10.201.23.3                              10.201.23.3            0    00:29
172.30.41.1/32                              2     10.201.12.1                              10.201.12.1            0    00:24
192.0.2.0/30                                2     10.201.12.1                              10.201.12.1            0    00:24
192.0.2.4/30                                2     10.201.12.1                              10.201.12.1            0    00:24
Total Routes: 5
```

<span id="precautions"></span>

(section-operator-05-dynamic-routing-rip-4)=
## 注意事项

network 使用主类网络地址，匹配的接口会参与路由交换。核对真实通告范围，并控制无须建立邻居的接口。

<p data-legacy-id="id1" class="manual-previous-section" data-section-moved><a href="#overview">介绍</a></p>
<p data-legacy-id="id2" class="manual-previous-section" data-section-moved><a href="#case-conditions-05-dynamic-routing-rip">配置准备</a></p>
<p data-legacy-id="id3" class="manual-previous-section" data-section-moved><a href="#examples">配置案例</a></p>
<p data-legacy-id="id4" class="manual-previous-section" data-section-moved><a href="#case-verification-05-dynamic-routing-rip">验证配置</a></p>
<p data-legacy-id="ripv2-ipv4" class="manual-previous-section" data-section-moved><a href="cases/example-2/">RIPv2 两端交换 IPv4 前缀</a></p>
