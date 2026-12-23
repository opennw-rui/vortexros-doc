---
nav_title: IPv6 邻居发现与静态邻居
nav_overview: 介绍
nav_feature: true
---


(section-operator-03-interfaces-l2-ipv6-neighbor-discovery-1)=
# IPv6 邻居发现与静态邻居

<span id="overview"></span>

IPv6 邻居发现用于解析相邻节点的链路层地址。可为已知对端设置静态映射，或按需要调整数据面邻居表容量和老化时间。

<span id="principles"></span>

(section-operator-03-interfaces-l2-ipv6-neighbor-discovery-2)=
## 工作原理

IPv6 用邻居请求与通告解析同链路地址、维护可达性。解析状态和三层路由分别检查。存在一条路由时，下一跳的邻居仍可能未解析或已失效。

可按接口和 VPN 查询动态 IPv6 邻居，并可配置静态 IPv6 到 MAC 映射及邻居表老化。

### 邻居发现与地址配置的边界

| 过程 | 作用 | 验证重点 |
| --- | --- | --- |
| NS/NA | 邻居请求与通告，用于链路层解析和可达性维护 | IPv6、MAC、接口、VPN 与邻居状态相互对应。 |
| DAD | 在链路上检查地址是否重复 | 不能把地址配置已提交当作地址已可用于业务。 |
| 邻居可达性 | 随请求、反馈和老化改变状态 | `STALE` 表示近期没有确认该邻居的可达性。可发送业务流量触发重新确认。 |
| 链路本地作用域 | `fe80::` 地址只在具体链路有意义 | 同时指定或读取接口，不能跨接口仅按地址判断下一跳。 |
| 静态邻居 | 固定 IPv6、MAC 与接口的关联 | 撤销静态项后，发起新探测并检查动态邻居是否重新出现。 |
| RA 与 SLAAC | 通告路由器、前缀并用于无状态地址配置 | 不属于静态邻居配置；从 IPv6 下的 RA/SLAAC 页面单独配置。 |

<span id="examples"></span>

(section-operator-03-interfaces-l2-ipv6-neighbor-discovery-3)=
## 配置与验证

(case-conditions-03-interfaces-l2-ipv6-neighbor-discovery)=
### 配置条件

选定三层接口并确认对端 IPv6 和单播 MAC 地址。动态表项由流量学习。

[查看配置案例](/examples/03-interfaces-l2-ipv6-neighbor-discovery.md)：拓扑、完整配置、Display 实测结果与撤销步骤。

(case-verification-03-interfaces-l2-ipv6-neighbor-discovery)=
### 通用验证

```vortexros-cli
display ipv6 nd
display ipv6 neighbors static
display ipv6 neighbors interface Vlanif10
```

确认老化时间、容量和回收策略符合预期。静态列表应出现配置的 IPv6、MAC 与接口。使用实际流量核对转发。

在 `display ipv6 neighbors` 中，Linux 管理的动态邻居的 `Age` 表示距上次更新的时间。`0 s` 表示刚更新，无法获取时显示 `Unknown`。静态邻居的年龄显示 `-`。`Is Router` 的 `Yes` 和 `No` 表示邻居是否带有路由器标志，`-` 表示无法确定。仅由 VPP 维护的邻居沿用其报告的年龄。

以下为虚拟机上 Vlanif20 的动态邻居节选。

```text
-------------------------------------------------------------------------------
IPv6 Address : 2001:db8:20::2                           VPN-Instance : default
Link-layer   : d6d1-242f-5f41                           Interface    : Vlanif20
Type         : Dynamic                                  State        : Delay
Age          : 0 s                                      Is Router    : No
VLAN         : 20                                       CEVLAN       : -
Secure FLAG  : -
-------------------------------------------------------------------------------
```

<span id="observed"></span>

(recorded-result-03-interfaces-l2-ipv6-neighbor-discovery)=
(result-operator-03-interfaces-l2-ipv6-neighbor-discovery)=
### 静态邻居增删的实测结果

在开发镜像的三节点 IPv6 拓扑上验证静态邻居可通过配置添加和撤销。与动态项区分时，应核对目标 IPv6、链路层地址、接口及条目来源，再从相应接口发包确认。

原生 Linux 接口或 LCP TAP 被管理关闭时，静态 IPv6 邻居配置会保留，内核条目会撤下。接口恢复后，设备重新下发该接口已提交的邻居。复查时核对邻居的 IPv6 地址、MAC 和静态类型，并发包确认连通。

<span id="precautions"></span>

(section-operator-03-interfaces-l2-ipv6-neighbor-discovery-4)=
## 注意事项

静态条目要关联已启用 IPv6 的三层接口。跨 VPN 时先核对接口归属；静态条目不会随动态回收移除。

<p data-legacy-id="id1" class="manual-previous-section" data-section-moved><a href="#overview">介绍</a></p>
<p data-legacy-id="id2" class="manual-previous-section" data-section-moved><a href="#case-conditions-03-interfaces-l2-ipv6-neighbor-discovery">配置准备</a></p>
<p data-legacy-id="id3" class="manual-previous-section" data-section-moved><a href="#examples">配置案例</a></p>
<p data-legacy-id="id4" class="manual-previous-section" data-section-moved><a href="#case-verification-03-interfaces-l2-ipv6-neighbor-discovery">验证配置</a></p>
<p data-legacy-id="vpn" class="manual-previous-section" data-section-moved><a href="cases/example-2/">按 VPN 或接口定位邻居</a></p>
