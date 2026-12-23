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

```{figure} ../interfaces/diagrams/acl-match.svg
:alt: 接口 ACL 按报文地址族和绑定方向匹配。首条命中决定允许或拒绝，未命中时继续后续处理。
:figclass: manual-flow-diagram

接口 ACL 按相应地址族的规则顺序匹配。继续转发的报文仍会经过后续策略。
```

| 情况 | 处理结果 |
| --- | --- |
| 只创建 ACL，未应用 | 不改变任何接口的业务转发。 |
| 接口按方向应用 | 对该方向和对应地址族按规则序号从小到大检查，第一条命中决定 permit/deny。 |
| 对应地址族没有规则命中 | 跳过该过滤点，继续后续处理；后续策略仍可能丢弃报文。 |
| 空 ACL 绑定到接口 | 没有规则可命中，继续后续处理。 |
| 双栈接口 | 同一方向绑定一个具名 ACL。报文只匹配该 ACL 中对应地址族的规则。 |
| ACL 被 MQC 分类器引用 | 在该分类器中匹配报文。需要接口过滤时，在接口上另行绑定 ACL。 |
| `established` 条件 | 匹配 TCP 的 ACK 或 RST 标志。有状态过滤使用连接跟踪。 |

匹配 NAT 转换前还是转换后的地址，取决于应用的入/出方向，见 [接口功能特性](../interfaces/features.md)。本机 Linux 服务的控制策略在独立的 Control-Plane Policy 中配置，不以接口业务 ACL 代替。

### 规则编号、名称和地址写法

规则编号范围为 0～4294967294。省略编号时，系统选取大于现有最大编号的下一个步长倍数，默认步长为 5。在 ACL 视图中用 `step 10` 将步长改为 10，用 `undo step` 恢复默认值。修改步长不改变已有编号。执行 `rule renumber` 才会按当前匹配顺序重新编号。例如步长为 10 时，从 10、20、30 依次编号。规则的名称、描述、动作和命中计数仍对应原规则。

规则名在同一 ACL 内唯一。按名称修改会保留编号，按编号修改具名规则会保留名称。可按编号或名称删除规则。用 `rule 10 description TEXT` 添加或修改描述，用 `undo rule 10 description` 清除描述。

下例在虚拟机上执行 `rule name description permit ip`，再用 `rule 5 description allow clients` 添加描述。保存并重启后，`display acl name EDGE` 显示规则名为 `description`，描述为 `allow clients`。

```text
Advanced Name ACL EDGE, 2 rules
ACL's step is 5
 rule 5 description allow clients
 rule 5 name description permit ip (4 times matched)
 rule 10 name LAST deny ip (0 times matched)
Interface attachment: installed
```

```vortexros-config
acl name EDGE advance
 rule 10 name HTTPS permit tcp source 192.0.2.0 0.0.0.255 destination 198.51.100.10 0 destination-port eq 443
 rule 20 permit tcp source 2001:db8:10:: 64 destination-port eq 443
 rule 30 permit icmpv6 icmp6-type packet-too-big
 rule 40 permit gre source 2001:db8:20:: 64
#
return
```

IPv4 地址可用地址加连续反掩码，例如 `source 198.18.220.2 0.0.0.255`，也可写成 `source 198.18.220.2 24`。`0` 和 `0.0.0.0` 都匹配单个主机。直接指定协议的规则还可输入 IPv4 CIDR。`permit ip` 和 `deny ip` 的地址参数使用独立掩码或长度。保存和回显使用原 IPv4 地址加反掩码。IPv6 地址可输入 `2001:db8:10:: 64` 或 `2001:db8:10::/64`，保存和回显使用地址加前缀长度。

`permit ip` 和 `permit ipv6` 分别匹配对应地址族，可按源或目的地址缩小范围。按协议匹配时，在 `permit` 或 `deny` 后直接写协议名或协议号。ICMP 和 ICMPv6 自带地址族。TCP、UDP 和 GRE 等双栈协议需要至少一个能确定地址族的地址条件。只按端口或协议匹配全族时，可用 `destination 0.0.0.0 255.255.255.255` 指定 IPv4，或用 `destination :: 0` 指定 IPv6。源和目的必须同族。

```cfg
acl name EDGE advance
 undo rule name HTTPS
#
return
```

该撤销命令在所属 ACL 视图执行并提交。改变名称不改变报文匹配条件，也不清除已有规则计数。

### 可用匹配条件

| 条件 | 当前范围 |
| --- | --- |
| 协议 | IPv4/IPv6、TCP、UDP、ICMP、ICMPv6、帮助中列出的协议别名及 1～255 的协议号。`pim` 对应 103，`vrrp` 对应 112 |
| 地址 | 源、目的前缀与 IPv4 连续反掩码 |
| 端口 | TCP/UDP 源、目的端口，支持 eq、range、gt、lt、neq |
| ICMP | IPv4 用 `icmp-type`，IPv6 用 `icmp6-type`。数字类型和代码均可指定闭区间，如 `icmp-type 3 to 4 code 0 to 2`、`icmp6-type 133 to 136` |
| TCP 标志 | ACK、FIN、PSH、RST、SYN、URG、ECE、CWR。多个标志可组合，如 `tcp-flag ece cwr`。`established` 匹配 ACK 或 RST |

当前接口 ACL 不提供 DSCP、ToS、优先级、TTL、报文长度、分片类型、时间范围、地址池或 VPN 实例匹配。SCTP 可按协议号匹配，不能按端口匹配。`zero` 不作为协议号 0 的匹配入口。不要把 MQC 的分类条件当作接口 ACL 已支持的字段。

端口可以用服务名表示。TCP 支持 `ssh`、`telnet`、`smtp`、`dns`、`http`、`https`、`bgp`，UDP 支持 `dns`、`bootps`、`bootpc`、`ntp`、`snmp`、`snmptrap`。例如 TCP 的 `destination-port eq https` 保存为 `destination-port eq 443`，按端口匹配。

| 端口写法 | 匹配范围 |
| --- | --- |
| `eq 443` | 仅端口 443 |
| `range 8000 9000` | 8000 至 9000，包含两端 |
| `gt 1024` | 严格大于 1024，不包含 1024 |
| `lt 1024` | 严格小于 1024，不包含 1024 |
| `neq 443` | 除 443 外的端口 |

源端口和目的端口条件同时配置时取交集；一项 `neq` 的两侧均属于同一条逻辑规则，命中统计仍按原规则显示。`gt 65535`、`lt 0` 没有可匹配端口，配置会被拒绝。`neq 0` 和 `neq 65535` 可分别匹配边界之外的其余端口。源、目的端口只适用于 TCP/UDP，不能将这种写法用于 SCTP 或任意 IP 协议条件。

### 规则命中统计

用 `display acl name WEB applied-record` 查找引用 WEB 的接口及方向、流分类器、路由策略节点和 RIPng 偏移规则。要看接口实际命中数，用 `display acl name WEB statistics`。

`display acl name NAME` 按规则编号显示两族规则，每条规则后显示 `(N times matched)`。追加 `statistics` 可查看各规则的 Packets 和 Bytes。

| 观察项 | 含义与边界 |
| --- | --- |
| 规则计数 | 作为接口 `traffic-filter` 使用时，实际命中该规则的报文数与字节数。显式 permit 和 deny 都统计。 |
| 未匹配报文 | 继续后续处理，不计入任何一条用户规则。 |
| 多接口或方向引用同一 ACL | 显示该 ACL 的接口过滤聚合计数。 |
| 仅供 MQC 引用 | 使用 MQC 的分类、行为与策略统计，不累加到接口 ACL 命中数。 |
| 规则计数 `not applied` | 当前无法给出接口过滤计数。结合下方的挂载状态判断原因。 |
| `Interface attachment: no interface attachment` | 未绑定接口过滤，包括仅供 MQC 引用的 ACL。 |
| `Interface attachment: not installed` | 已配置接口绑定，当前数据面未安装过滤对象。 |
| `Interface attachment: installed` | 已读回实际挂载。计数为 0 表示本次快照未命中。 |
| `Interface attachment: readback unavailable`、`readback failed` 或具体原因 | 保留配置规则，请检查数据面状态及接口绑定。 |
| 计数生命周期 | 修改规则、重建对象或重启数据面会重置相应计数；单独重启控制服务保留数据面已有计数。 |

统计查询只读取状态。查询报错时，先核对表中已显示的规则与挂载状态，再用 `display health` 检查数据面。

### 接口过滤挂载状态实测

该规则仅定义时，统计显示 `not applied`，挂载状态为 `no interface attachment`。在 `GE0/0/1` 录入 `traffic-filter inbound acl DOC-CHECK` 并提交后，显示 `installed`。此时未发送匹配探测，读到的计数是 0。

```text
[~VortexROS] display acl name DOC-CHECK statistics
Advanced Name ACL DOC-CHECK, 1 rules
ACL's step is 5
Interface traffic-filter statistics (all interfaces and directions)
Rule                    Packets                Bytes
5                   not applied          not applied
Interface attachment: no interface attachment
```

```text
[~VortexROS] display acl name DOC-CHECK statistics
Advanced Name ACL DOC-CHECK, 1 rules
ACL's step is 5
Interface traffic-filter statistics (all interfaces and directions)
Rule                    Packets                Bytes
5                             0                    0
Interface attachment: installed
```

<span id="examples"></span>

(section-operator-07-policy-acl-3)=
## 配置与验证

[查看配置案例](/examples/07-policy-acl.md)：拓扑、完整配置、Display 实测结果与撤销步骤。

[具名规则与双栈前缀长度](acl/cases/named-rules.md)展示两端配置、名称修改、实际计数和两轮撤销恢复。

[端口比较与规则统计](acl/cases/port-comparisons.md)包含两端网络配置、gt/lt/neq 的边界、双端口组合及实测计数。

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
 rule 10 deny tcp destination 0.0.0.0 255.255.255.255 destination-port eq 23
```

配置接口白名单时，在允许规则之后为每个受限地址族添加拒绝规则。IPv4 使用 `deny ip`，IPv6 使用 `deny ipv6`。上例 WEB-IN 的 `rule 20 deny ip` 会丢弃其余 IPv4 报文。

如果旧版本的接口白名单依赖未命中时的隐式拒绝，升级前先补齐对应地址族的末尾拒绝规则。否则升级后，未命中的报文会继续进入后续处理。
升级前检查 CFG 中的 ACL 规则，按上表的协议写法调整后，在目标版本上校验配置。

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
