---
nav_title: SNMP 监控
nav_overview: 介绍
nav_feature: true
---


(section-operator-08-network-services-snmp-1)=
# SNMP 监控

<span id="overview"></span>

SNMP 允许网管系统读取设备状态并接收通知。只读轮询支持 SNMPv2c，SNMPv3 支持 authPriv。

<span id="principles"></span>

(section-operator-08-network-services-snmp-2)=
## 工作原理

管理站访问设备 UDP/161。设备内部通过本机 UDP/1161 转交给 SNMP 主代理，该端口不作为管理站的查询入口。AgentX 使用本地连接，系统不需要旧 SMUX 的 TCP/199 监听。

查询返回设备当前的管理对象，通知用于主动上报事件。固定源接口与 VPN 会影响接收请求和发送通知的路径。检查访问方式、采集端实际应答及接口计数。

SNMP 可用只读轮询查询设备信息，并支持通知。v3 支持 authPriv 和按管理实例绑定源接口。

### 认证、授权与采样

| 对象 | 含义与操作要求 |
| --- | --- |
| v2c 团体名 | 作为只读访问凭据；报文不提供 v3 的机密性，应限制管理路径并使用设备专用值。 |
| v3 用户 | 本设备案例使用 authPriv，同时进行身份认证和报文加密；两端算法及凭据需一致。 |
| MIB 视图 | 限定允许读取的对象范围。认证后仍按视图检查每个 OID 的访问权限。 |
| GET / GETNEXT / GETBULK | 分别读取对象或遍历表；表索引、对象可用性和访问权限分别判断。 |
| Trap / Inform | 主动通知事件。Inform 要求接收端确认。在通知接收端核对实际收到的事件。 |
| 计数与速率 | 设备返回累计计数，网管按时间差计算速率。重启或计数不连续后不能继续按旧差值计算。 |

Level 2 管理员查询 `display snmp-agent community` 和 `display snmp-agent target-host` 时，设备会隐藏 v2c 团体名。目标地址、端口、版本和 v3 用户名仍可查询。Running 和 Candidate 的回显对 Level 2 同样隐藏 v2c 团体名及 v3 密码，候选差异只提示凭据发生变化。具备 Level 3 权限的管理员可查看完整回显。

优先查询 64 位字节计数，并在两次采样之间发送指定方向的业务。修改描述后，比较设备返回的 ifIndex、ifName 和 ifAlias。设备查询已更新而监控图表仍显示旧描述时，检查网管发现规则的刷新周期。

接口以 `ifIndex` 标识，`ifName` 是接口名，`ifAlias` 是接口描述。修改或撤销 `description` 只更新 `ifAlias`。监控发现使用 `ifIndex` 关联计数，使用 `ifName` 和 `ifAlias` 标注图表。

固定编号版按产品接口编号保留身份。接口重建后若名称与类型相同，索引仍可复用。改变逻辑槽位或接口编号后，在网管侧重新运行接口发现，核对监控项的 OID 实例。

| 接口 | 编号 | IF-MIB 索引 |
| --- | --- | --- |
| Ethernet | 0–99 | 1 + 接口号 |
| Eth-Trunk | 0–9 | 1,000 + 接口号 |
| VLAN / Vlanif | 1–4094 | 分别为 10,000 + VLAN ID、20,000 + VLAN ID |
| LoopBack | 0–255 | 30,000 + 接口号 |
| Tunnel | 0–9999 | 40,000 + 接口号 |
| Vbdif | 1–16777215 | 10,000,000 + 接口号 |
| 显式子接口 | 1–9999 | 1,000,000 + 父口槽位 × 10,000 + 子接口号。Ethernet 槽位取接口号，Eth-Trunk 槽位取 256 + 接口号 |
| LCP 诊断行 | 由产品接口对应 | 100,000,000 + 产品接口索引 |

(snmp-vlan-counters)=
### VLAN 与 Vlanif 计数

启用{ref}`VLAN 统计 <vlan-traffic-statistics>`并取得 VPP 样本后，网管可读到 `VLAN<VID>` 二层接口行，`ifType` 为 `l2vlan(135)`。该行的 `ifHCInOctets` 和 `ifHCOutOctets` 与 `display vlan VID statistics` 使用同一份成员累计字节数。以 VLAN 100 为例，二层行的索引是 `10100`，`Vlanif100` 三层接口的索引是 `20100`。

端口成员变化及重建后，同一 VLAN 的统计索引保持不变。关闭 VLAN 统计后，下一次有效采样移除二层行。核对业务流量时，按监控目标选择二层 VLAN 或三层 Vlanif 的 OID 实例。

### 核对网管接口发现

从管理站查询同一设备的 `IF-MIB::ifName` 和 `IF-MIB::ifAlias`。例如执行 `snmpbulkwalk -v2c -c COMMUNITY DEVICE IF-MIB::ifName`，将 `COMMUNITY` 和 `DEVICE` 换成已有只读凭据与设备地址。再查询 `IF-MIB::ifAlias`，比较同一 OID 实例在修改描述前后的内容。

签名整合镜像实测，`Ethernet0.37` 与 `Eth-Trunk0.37` 分别返回索引 `1000037` 和 `3560037`。另一个实测中，同一 PCI 口从 `Ethernet1` 改编为 `Ethernet2` 后，网管读到的索引从 `2` 变为 `3`，`Ethernet0` 始终为 `1`。

网卡驱动提供入向丢弃计数时，设备会上报该值。当前出向丢弃字段 `ifOutDiscards` 未提供，网管显示为不可用或无数据。

<span id="examples"></span>

(section-operator-08-network-services-snmp-3)=
## 配置与验证

(case-conditions-08-network-services-snmp)=
### 配置条件

准备管理站和设备管理接口。下例使用 v2c 联调，请将 COMMUNITY 替换为设备专用的团体名。

[查看配置案例](/examples/08-network-services-snmp.md)：拓扑、完整配置、Display 实测结果与撤销步骤。

(case-verification-08-network-services-snmp)=
### 通用验证

```vortexros-cli
display snmp-agent sys-info
display snmp-agent community
display process udp listen
```

固定源接口时，UDP/161 仍可显示为 `0.0.0.0:161`。设备只转交目的为所选三层接口主 IPv4 的请求，子地址不属于该监听范围。需要限定管理 VPN 时，在 `snmp-agent protocol source-interface` 后指定 `vpn-instance NAME` 和接口。用同一管理站分别对所选主地址和另一可达本机地址发起 GET，核对前者返回 `sysName.0`、后者没有响应。需要各接口均可接入时，使用 `all-interface`。配置 Trap 或 Inform 后，在实际接收端检查通知。

<span id="observed"></span>

(recorded-result-08-network-services-snmp)=
### 实际 GET 查询和 AgentX 连接

在另一个接入网段使用 SNMPv2c 查询 sysName，实际返回如下。发送查询时使用自己配置的只读 community。连接记录可用 `display logbuffer service snmp` 查看。

```text
.1.3.6.1.2.1.1.5.0 = STRING: "VortexROS"
```

```text
<VortexROS> display logbuffer service snmp
02:08:45.772+08:00 INFO snmp/agentx SERVICE_MESSAGE -- NET-SNMP version 5.9.4.pre2 AgentX subagent connected
```

<span id="precautions"></span>

(section-operator-08-network-services-snmp-4)=
## 注意事项

将监听限制在所需管理接口，保护团体名及 v3 口令。应从真实网管终端核对请求和响应。

修改描述后，若 Zabbix 同时出现带旧描述和新描述的图表，应先比较两图引用的监控项和 SNMP 索引。图表名称变化与接口索引变化是两回事；同一组监控项可以被多个图表引用。Zabbix 的已丢失图表会按发现规则的保留期清理，部分版本另有图表改名后重复创建的[已报告问题](https://support.zabbix.com/browse/ZBX-28189)。不要仅因重复图表就删除接口或重建监控项，否则会影响监控历史的连续性。

<p data-legacy-id="id1" class="manual-previous-section" data-section-moved><a href="#overview">介绍</a></p>
<p data-legacy-id="id2" class="manual-previous-section" data-section-moved><a href="#case-conditions-08-network-services-snmp">配置准备</a></p>
<p data-legacy-id="id3" class="manual-previous-section" data-section-moved><a href="#examples">配置案例</a></p>
<p data-legacy-id="id4" class="manual-previous-section" data-section-moved><a href="#case-verification-08-network-services-snmp">验证配置</a></p>
<p data-legacy-id="vpn-snmpv3" class="manual-previous-section" data-section-moved><a href="cases/example-2/">管理 VPN 内的 SNMPv3 轮询</a></p>

[真实 LinkDown/LinkUp 接收案例](snmp/cases/link-notifications.md)给出完整通知配置、接收端程序和实际 OID；接口通知按约 60 秒轮询观察。
