---
nav_title: RIPng（IPv6）
nav_overview: 介绍
nav_feature: true
---


(section-operator-05-dynamic-routing-ripng-1)=
# RIPng（IPv6）

<span id="overview"></span>

RIPng 根据跳数交换 IPv6 路由。可在指定三层接口接收和发送路由更新。

<span id="principles"></span>

(section-operator-05-dynamic-routing-ripng-2)=
## 工作原理

RIPng 在 IPv6 接口上交换路由，路径度量仍为跳数。查看学习到的前缀时应同时核对其出接口和链路本地下一跳，再用 IPv6 流量验证双向可达。

RIPng 根据跳数发布 IPv6 路由，可在独立 VPN 内运行。

### 邻接链路、下一跳与收敛

| 对象 | 含义与检查方法 |
| --- | --- |
| 协议报文 | 使用 IPv6 和 UDP/521 在启用的链路交换路由，不能直接沿用 RIPv2 的地址族配置。 |
| 下一跳 | 常见为链路本地地址，必须连同出接口解释；相同链路本地地址出现在不同接口时不是同一条邻接路径。 |
| 度量 | 使用跳数，16 表示不可达；不适合依赖很长跳数路径的大型域。 |
| 更新与老化 | 周期更新维持路由，触发更新传播变化；超时后路由进入失效和清理过程。 |
| 环路约束 | 水平分割等机制限制反向通告，重分发仍需检查路由回灌。 |

先查协议表中收到的前缀，再查所选 IPv6 路由及接口，最后从两端发流。只看到路由不能证明对端已有返回路径。VPN 内查询和探测使用同一 VPN；不要用默认表的 Ping 代替。协议说明见 [RFC 2080](https://datatracker.ietf.org/doc/html/rfc2080)。

<span id="examples"></span>

(section-operator-05-dynamic-routing-ripng-3)=
## 配置与验证

(case-conditions-05-dynamic-routing-ripng)=
### 配置条件

准备已配置 IPv6 的链路。如果使用 BLUE，先创建并配置相应的 IPv6 VPN 实例。

[查看配置案例](/examples/05-dynamic-routing-ripng.md)：拓扑、完整配置、Display 实测结果与撤销步骤。

### 按策略引入其他路由

RIPng 视图支持 `import-route PROTOCOL route-policy NAME cost N`。策略使用 IPv6 前缀条件；IPv4 前缀或 BGP 专有 AS_Path、community、local-preference 不能用于该引入。先创建策略，再引用；`undo import-route PROTOCOL` 撤销对应来源及其引入选项。

RIPng 的下一跳通常为链路本地地址，必须连同出接口验证。[RIP/RIPng 策略引入案例](rip/cases/redistribution-policy.md)提供双栈完整配置、实际路由及业务结果，并说明策略修改后的老化时序。

(case-verification-05-dynamic-routing-ripng)=
### 通用验证

```vortexros-cli
display ripng 2 route
display ipv6 routing-table vpn-instance BLUE
```

确认学到的前缀出现在对应 VPN 和接口。撤销进程后，相关学到的路由应退出路由表。

<span id="observed"></span>

实测节选中的物理接口按文档端口编号记为 EthernetX。其他表项保留原始验证值。

(recorded-result-05-dynamic-routing-ripng)=
### 运行查询实测节选

三节点拓扑实际 RIPng 路由回显，使用进程 11。核对前缀、跳数和所在接口。

```text
<VortexROS> display ripng 11 route
RIPng Process 11 Routing Table
Destination/Mask                            Cost  NextHop                                  Interface/Source       Tag  TimeLeft
2001:db8:ffff::1/128                        2     fe80::ff:fe01:1201                       Ethernet0              0    00:22
2001:db8:ffff::3/128                        2     fe80::ff:fe03:2303                       Ethernet1              0    00:19
Total Routes: 2
```

<span id="precautions"></span>

(section-operator-05-dynamic-routing-ripng-4)=
## 注意事项

核对启用的 IPv6 接口、链路本地下一跳及 VPN。变更通告后等待更新再查询。

<p data-legacy-id="id1" class="manual-previous-section" data-section-moved><a href="#overview">介绍</a></p>
<p data-legacy-id="id2" class="manual-previous-section" data-section-moved><a href="#case-conditions-05-dynamic-routing-ripng">配置准备</a></p>
<p data-legacy-id="id3" class="manual-previous-section" data-section-moved><a href="#examples">配置案例</a></p>
<p data-legacy-id="id5" class="manual-previous-section" data-section-moved><a href="#case-verification-05-dynamic-routing-ripng">验证配置</a></p>
<p data-legacy-id="id4" class="manual-previous-section" data-section-moved><a href="cases/example-2/">RIPng 两端交换 IPv6 环回</a></p>
