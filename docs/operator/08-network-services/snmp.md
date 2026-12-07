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

优先查询 64 位字节计数，并在两次采样之间发送指定方向的业务。修改描述后，比较设备返回的 ifIndex、ifName 和 ifAlias。设备查询已更新而监控图表仍显示旧描述时，检查网管发现规则的刷新周期。

接口以 `ifIndex` 标识，`ifName` 是接口名，`ifAlias` 是接口描述。修改或撤销 description 会更新 `ifAlias`，不会更换同一接口的 `ifIndex`。接口改名属于接口身份变更；监控模板不应使用描述作为监控项的唯一键。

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
