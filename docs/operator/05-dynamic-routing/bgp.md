---
nav_title: BGP 与 MP-BGP
nav_overview: 介绍
nav_feature: true
---


(section-operator-05-dynamic-routing-bgp-1)=
# BGP 与 MP-BGP

<span id="overview"></span>

BGP 用于 AS 间和 AS 内的路由交换。按地址族激活邻居，可处理 IPv4、IPv6 和 VPN 路由。

<span id="principles"></span>

(section-operator-05-dynamic-routing-bgp-2)=
## 工作原理

BGP 建立 TCP 会话后，按已协商的地址族交换路由。会话 Established 只表示对等连接就绪，导入导出策略、下一跳可达性和最优路径选择决定哪些前缀会进入转发表。分别核对邻居、已收到的前缀和转发。

BGP 按地址族建立路由交换，支持邻居组、策略和受支持的 VPN 地址族。

传输邻居和地址族各有作用。一个 IPv6 传输邻居可以同时承载普通 IPv6 和 VPNv6；撤销普通 IPv6 单播族时，仍供 VPNv6 使用的共同邻居定义与该族路由保留。保存并加载配置后，也不会因为传输地址为 IPv6 就重新创建已经撤销的普通单播族。相应地址族的策略、接收副本与其他属性分别配置，不互相替代。

### 团体属性的通告

团体属性由路由策略赋值，邻居的通告开关决定向对端发送哪些类别。开关按地址族配置，可用于邻居或邻居组；成员可以覆盖所属组的设置。

| 命令 | 作用 |
| --- | --- |
| `peer ADDRESS advertise-community` | 发送标准 Community。 |
| `peer ADDRESS advertise-ext-community` | 在支持该命令的普通单播地址族发送扩展团体。 |
| `peer ADDRESS advertise-large-community` | 发送 Large Community。 |

普通单播默认不发送这三类可选属性。VPNv4、VPNv6 的标准团体和 Large Community 也需要显式开启；VPN 所需的 Route Target 自动携带。标准团体开关不会替代另外两类开关。`undo` 只撤销对应类别的通告，不删除本地路由上的属性，也不单独禁止发送路由前缀。

需要通过标准团体或 Large Community 在对端筛选路由时，在发送端的相应地址族启用通告。只在路由策略中配置 `apply community` 或 `apply large-community` 不足以保证对端能收到属性。

### 从会话到转发的处理层次

| 层次 | 作用 | 核对重点 |
| --- | --- | --- |
| TCP 与 BGP 会话 | 对等地址、AS 和认证满足后建立协议连接 | 邻居地址可达、源地址正确；使用 LoopBack 建邻时两端具备回程。 |
| 地址族 | 决定会话交换 IPv4、IPv6 或 VPN 等哪类路由 | 在需要的地址族激活 peer；全局存在 peer 不等于该族已经启用。 |
| 路由导入/导出 | 通过 network、import-route 和路由策略控制发布 | 要发布的基础路由存在，并且相应策略允许。 |
| 路径选择 | 在合法且下一跳可达的路径中选择最优路由 | 接收前缀数量不能替代最优路径、下一跳和出接口查询。 |
| iBGP 与路由反射 | 处理 AS 内路径传播；RR 向其客户端反射路由 | 区分客户端、非客户端和直连会话，避免误以为所有 iBGP 路由都自动转发给其他邻居。 |
| VPN 地址族 | 用 RD 区分前缀，并用 RT 决定导入导出关系 | 结合 VPN 实例、标签或 VNI，以及实际数据面的可达性一起检查。 |
| 故障与撤销 | 会话或策略变化引起路径更新 | 同时观察邻居、路由撤销、替代路径及业务恢复。 |

对等体组用于复用会话或策略设置，组属性与成员覆盖分层生效。修改组、地址族或成员参数后，分别查询受影响成员，不能只看组配置。BGP 的控制报文保护与业务接口 ACL 是不同功能，不要用业务放行结果推断邻居 TCP 已被允许。

<span id="examples"></span>

(section-operator-05-dynamic-routing-bgp-3)=
## 配置与验证

(case-conditions-05-dynamic-routing-bgp)=
### 配置条件

确保邻居地址可达，规划两端 AS、Router ID 以及要交换的前缀。部署应用策略前检查现有会话。

全系统只允许一个主BGP AS。再次输入相同AS会进入现有视图；输入不同AS会报错且不会修改配置。AS 65535不可使用。

[查看配置案例](/examples/05-dynamic-routing-bgp.md)：拓扑、完整配置、Display 实测结果与撤销步骤。

(case-verification-05-dynamic-routing-bgp)=
### 通用验证

```vortexros-cli
display bgp peer
display ip routing-table protocol bgp
display ipv6 routing-table
```

确认需要的地址族邻居处于 Established，核对接收路由、下一跳及实际转发。

### 保留邻居接收路由

`received-routes` 查询邻居送来的原始路由，包括被导入策略拒绝的路由。需要先在对应地址族启用 `keep-all-routes` 并提交；该设置按邻居或对等体组生效，需要额外内存保存接收记录。普通 BGP 路由表查询与原始接收记录查询的范围不同。

以下片段假设 AS 64512 及邻居 10.0.0.2 已配置：

```cfg
bgp 64512
 ipv4-family unicast
  peer 10.0.0.2 keep-all-routes
 #
#
return
```

```vortexros-cli
commit
display bgp routing-table peer 10.0.0.2 received-routes
```

IPv6 在 `ipv6-family unicast` 下配置对应邻居。撤销时在同一地址族使用 `undo peer 10.0.0.2 keep-all-routes`，再提交。启用前的历史记录不能凭空恢复；检查新收到的更新，不把查询命令当作启用配置或重置会话的操作。

(section-operator-05-dynamic-routing-bgp-4)=
### 验证与撤销

```vortexros-cli
display bgp peer
display bgp routing-table
display bgp routing-table peer 10.0.0.2 received-routes
display bgp vpnv4 vpn-instance BLUE routing-table
display bgp tcp-protection verbose
```

默认TCP保护只接受已经配置的BGP邻居源地址。需要关闭时：

```text
bgp 64512
 undo default tcp-protected
```

精确删除邻居或单项参数：

```text
bgp 64512
 undo peer 10.0.0.2 route-policy RP-IN import
 undo peer 10.0.0.2 description
 undo peer 10.0.0.2
undo bgp 64512
commit
```

<span id="observed"></span>

(recorded-result-05-dynamic-routing-bgp)=
### 运行查询实测节选

IPv4 BGP 会话实测。先看 Established 和已收前缀数；前缀进入路由表后还需验证下一跳与业务报文。

```text
<VortexROS> display bgp peer
BGP local router ID : 2.2.2.2
 Local AS number : 65000
 Total number of peers : 2                 Peers in established state : 2

  Peer            V          AS  MsgRcvd  MsgSent  OutQ  Up/Down       State       PrefRcv
  10.201.12.1     4       65000        6       16     0  00:00:05      Established       1
  10.201.23.3     4       65000        7       12     0  00:00:03      Established       4
```

<span id="precautions"></span>

(section-operator-05-dynamic-routing-bgp-5)=
## 注意事项

会话已建立只表示 TCP/BGP 正常。还需检查指定地址族的前缀、策略效果和实际路径。共享密钥按设备保存。

(section-operator-05-dynamic-routing-bgp-6)=
### 验证与撤销

```vortexros-cli
display bgp peer
display bgp routing-table
display bgp routing-table peer 10.0.0.2 received-routes
display bgp vpnv4 vpn-instance BLUE routing-table
display bgp tcp-protection verbose
```

默认TCP保护只接受已经配置的BGP邻居源地址。需要关闭时：

```text
bgp 64512
 undo default tcp-protected
```

精确删除邻居或单项参数：

```text
bgp 64512
 undo peer 10.0.0.2 route-policy RP-IN import
 undo peer 10.0.0.2 description
 undo peer 10.0.0.2
undo bgp 64512
commit
```

<p data-legacy-id="id1" class="manual-previous-section" data-section-moved><a href="#overview">介绍</a></p>
<p data-legacy-id="id2" class="manual-previous-section" data-section-moved><a href="#case-conditions-05-dynamic-routing-bgp">配置准备</a></p>
<p data-legacy-id="id3" class="manual-previous-section" data-section-moved><a href="#examples">配置案例</a></p>
<p data-legacy-id="id5" class="manual-previous-section" data-section-moved><a href="#case-verification-05-dynamic-routing-bgp">验证配置</a></p>
<p data-legacy-id="id4" class="manual-previous-section" data-section-moved><a href="#precautions">验证与撤销</a></p>
<p data-legacy-id="ipv4" class="manual-previous-section" data-section-moved><a href="cases/example-1/">建立IPv4邻居</a></p>
<p data-legacy-id="tcp-md5" class="manual-previous-section" data-section-moved><a href="cases/example-2/">邻居组与TCP MD5认证</a></p>
<p data-legacy-id="vpnipv6" class="manual-previous-section" data-section-moved><a href="cases/example-3/">VPN与IPv6地址族</a></p>
<p data-legacy-id="ebgp" class="manual-previous-section" data-section-moved><a href="cases/example-4/">直连 eBGP 双向发布环回地址</a></p>
