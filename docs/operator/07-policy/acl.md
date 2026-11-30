---
nav_title: ACL
nav_overview: 介绍
nav_feature: true
---


(section-operator-07-policy-acl-1)=
# ACL 访问控制

<span id="overview"></span>

ACL 按地址、协议及端口匹配报文。接口引用 ACL 后可限制访问，也可在流量策略中复用相同的匹配规则。

<span id="principles"></span>

(section-operator-07-policy-acl-2)=
## 工作原理

ACL 规则按顺序匹配。绑定至接口方向或给其它策略引用后才影响流量。核对规则内容与绑定位置，再用命中和不命中报文检查实际行为。

规则按序匹配，接口绑定时用首条命中决定允许或拒绝。ACL 还可供流量分类引用。

### 匹配、引用与默认结果

| 情况 | 处理结果 |
| --- | --- |
| 只创建 ACL，未应用 | 不改变任何接口的业务转发。 |
| 接口按方向应用 | 对该方向和对应地址族按规则序号从小到大检查，第一条命中决定 permit/deny。 |
| 对应地址族没有规则命中 | 跳过该过滤点，继续后续处理；后续策略仍可能丢弃报文。 |
| 空 ACL 绑定到接口 | 没有规则可命中，继续后续处理。 |
| IPv4 ACL 与 IPv6 报文 | 不把某一地址族的规则解释为另一地址族的匹配条件。 |
| ACL 被 MQC 分类器引用 | 用于分类条件，不等于已经把同一 ACL 作为接口过滤器绑定。 |
| `established` 条件 | 按 TCP 标志进行匹配，不代表建立了有状态防火墙连接追踪。 |

匹配 NAT 转换前还是转换后的地址，取决于应用的入/出方向，见 [接口功能特性](../interfaces/features.md)。本机 Linux 服务的控制策略在独立的 Control-Plane Policy 中配置，不以接口业务 ACL 代替。

### 规则命中统计

`display acl name NAME` 在每条规则后显示 `(N times matched)`。IPv6 使用 `display acl ipv6 name NAME`。追加 `statistics` 可查看各规则的 Packets 和 Bytes。

| 观察项 | 含义与边界 |
| --- | --- |
| 规则计数 | 作为接口 `traffic-filter` 使用时，实际命中该规则的报文数与字节数。显式 permit 和 deny 都统计。 |
| 未匹配报文 | 继续后续处理，不计入任何一条用户规则。 |
| 多接口或方向引用同一 ACL | 显示该 ACL 的接口过滤聚合计数。 |
| 仅供 MQC 引用 | 使用 MQC 的分类、行为与策略统计，不累加到接口 ACL 命中数。 |
| `not applied` | 当前没有接口过滤引用；不将它解释成已绑定但命中数为零。 |
| 计数生命周期 | 修改规则、重建对象或重启数据面会重置相应计数；单独重启控制服务保留数据面已有计数。 |

统计查询不改变过滤配置。读取失败时报告错误，不能把无法取得的统计解释为零。

<span id="examples"></span>

(section-operator-07-policy-acl-3)=
## 配置与验证

[查看配置案例](/examples/07-policy-acl.md)：拓扑、完整配置、Display 实测结果与撤销步骤。

(section-operator-07-policy-acl-4)=
### 拓扑

![源终端、R1、目的终端 的设备互联](acl/cases.svg)

(case-conditions-07-policy-acl)=
### 配置条件

明确允许与拒绝的网段和端口，并预留独立管理路径。接口方向按业务流向选择。

(section-operator-07-policy-acl-5)=
### 配置步骤

```text
acl name WEB-IN advance
 rule 10 permit tcp source 10.0.0.0 0.0.0.255 destination-port eq 443
 rule 20 deny ip
```

ACL可被接口traffic-filter和MQC classifier引用。Linux本机流量的保护使用[控制面策略](control-plane-policy.md)；BGP邻居保护独立生效。删除ACL前必须先解除所有引用。

直接绑定到接口：

```cfg
interface Vlanif 100
 traffic-filter inbound acl WEB-IN
```

提交后，进入Vlanif100的报文按规则序号从小到大匹配。首条匹配规则决定permit或deny；进入ACL检查
但未匹配任何规则的IP报文跳过该过滤点，继续后续处理。空ACL绑定到接口后同样继续处理；
ACL仅创建、未绑定接口时不会过滤接口流量。未命中不记作某条permit规则命中。

例如只拒绝Telnet、其余IPv4流量继续处理：

```text
acl name BLOCK-TELNET advance
 rule 10 deny tcp destination-port eq 23
```

如果需要白名单，在允许规则之后显式配置`deny ip`；IPv6 ACL使用`deny ipv6`。
上例WEB-IN的`rule 20 deny ip`保证未被允许的IPv4流量仍会丢弃。
从接口ACL未命中默认拒绝的旧版本升级前，检查所有依赖隐式拒绝的白名单并补上相应地址族的末尾拒绝规则。
已有显式permit/deny规则保持原作用，升级不会自动改写用户规则。

```vortexros-cli
display acl name WEB-IN
display interface Vlanif 100
```

```cfg
interface Vlanif 100
 undo traffic-filter inbound
#
undo acl name WEB-IN
#
return
```

```vortexros-cli
commit
```

(case-verification-07-policy-acl)=
### 验证方法

对照以下命令和预期结果核对设备状态。

```vortexros-cli
display acl name WEB-IN
display interface Vlanif 100
```

检查规则顺序与绑定方向。分别发送匹配允许、显式拒绝和未匹配的报文，确认结果。

<span id="observed"></span>

(section-operator-07-policy-acl-6)=
### 运行查询实测节选

以下为[双栈接口过滤与统计案例](acl/cases/interface-statistics.md)的真实查询：显式允许 5 包、显式拒绝 3 包，未匹配 4 包继续转发。

```text
<VortexROS> display acl name R22-IN4
Advanced Name ACL R22-IN4, 2 rules
ACL's step is 5
 rule 5 permit icmp destination 198.18.221.2 0 icmp-type 8 0 (5 times matched)
 rule 10 deny icmp destination 198.18.221.3 0 icmp-type 8 0 (3 times matched)
```

```text
<VortexROS> display acl name R22-IN4 statistics
Advanced Name ACL R22-IN4, 2 rules
ACL's step is 5
Interface traffic-filter statistics (all interfaces and directions)
Rule                    Packets                Bytes
5                             5                  420
10                            3                  252
```

<span id="precautions"></span>

(section-operator-07-policy-acl-7)=
## 注意事项

保留独立管理入口，检查末尾策略和未匹配流量。撤销前核对 ACL 是否仍被接口或分类器引用。

<p data-legacy-id="id1" class="manual-previous-section" data-section-moved><a href="#overview">介绍</a></p>
<p data-legacy-id="id2" class="manual-previous-section" data-section-moved><a href="#case-conditions-07-policy-acl">配置准备</a></p>
<p data-legacy-id="id3" class="manual-previous-section" data-section-moved><a href="#examples">配置案例</a></p>
<p data-legacy-id="id4" class="manual-previous-section" data-section-moved><a href="#case-verification-07-policy-acl">验证配置</a></p>

本页的增量与撤销片段依赖前文已创建的接口、对象和功能，按所述视图追加并提交；它们不代表空设备的完整配置文件。
