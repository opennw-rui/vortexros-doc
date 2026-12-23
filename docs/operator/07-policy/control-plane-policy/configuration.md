---
nav_title: 地址集、端口集与策略配置
nav_feature: true
---

# 地址集、端口集与策略配置

## 配置次序

| 步骤 | 配置对象 | 检查点 |
| --- | --- | --- |
| 1 | 同族地址集、共享端口集 | 成员范围与实际来源、目的一致。 |
| 2 | IPv4/IPv6 策略与链 | 明确报文送往本机、由本机发出，还是 Linux 过境转发。 |
| 3 | 编号规则 | 同类 OR、异类 AND，较小编号先检查。 |
| 4 | 动作与统计 | 放行管理来源；需要观察命中时启用 statistic enable。 |
| 5 | 提交并重新建立连接 | 分别使用允许和不允许的来源，不用已有 SSH 连接代替新连接测试。 |

可以分步配置编号规则。只提交合法的匹配条件时，规则可以保存，暂不参与匹配和统计。补上动作并提交后，规则按原编号生效。撤销动作后，匹配条件仍保留。请核对其余规则和链的默认动作，避免阻断管理连接。

双栈管理 SSH 的完整配置与查询入口保留在 [专题概览](../control-plane-policy.md)，三端组网与真实回显见 [本机访问控制案例](cases/dual-stack-input.md)。

配置显示时，链级的 `default-action drop`、`default-action conntrack permit` 位于该链的编号规则之前。配置排版不改变报文匹配顺序：连接状态放行在编号规则前执行，普通默认动作在所有规则未命中时生效。

(control-plane-policy-packet-match)=
## 源和目的匹配

在 IPv4 和 IPv6 的规则视图使用下列命令。过滤链和 Linux NAT 链使用相同的匹配语法。

| 条件 | 源命令 | 目的命令 |
| --- | --- | --- |
| 地址 | `source address [not] ADDRESS` | `destination address [not] ADDRESS` |
| 地址集 | `source address-set [not] name NAME` | `destination address-set [not] name NAME` |
| 端口 | `source port [not] PORT` | `destination port [not] PORT` |
| 端口集 | `source port-set [not] name NAME` | `destination port-set [not] name NAME` |

地址可写为主机地址、CIDR 或地址加前缀长度。IPv4 也支持地址加点分掩码。规则只查询同地址族的地址集，集合名称保留大小写。匹配多个连续端口时，规则中的端口和端口集中的成员都写成 `LOW-HIGH`，包括两端，例如 `destination port 2222-2224`。

`display this`、规则查询、当前配置和保存的 CFG 都用单个地址回显主机，用 `ADDRESS LENGTH` 回显网段，用 `LOW-HIGH` 回显端口区间。规则视图中的 `undo` 需要带完整条件，例如 `undo source address 192.0.2.0 24` 或 `undo source address-set not name MANAGEMENT`。

### 接口与接口集

规则中的 `interface GE0/0/1` 使用受管接口名。设备按当前映射匹配 Linux 侧接口。若要直接匹配 Linux 网卡名，在支持接口条件的规则中使用 `interface linux docker0`。名称合法但接口尚不存在时，设备会提示，配置仍可保留。接口出现后再用实际报文检查命中情况。

系统视图下也可以创建同时包含两种接口的集合。

```vortexros-config
control-plane interface-set name ACCESS
 interface GE0/0/1
 interface linux docker0
#
return
```

删除指定成员时保留原来的限定词，例如在集合视图执行 `undo interface linux docker0`。引用 Linux 接口不会创建或管理该网桥。

## 查询与撤销

```vortexros-cli
display control-plane policy
display control-plane policy ip chain input rule 10
display control-plane policy statistics
```

在 Console 中执行 `undo control-plane policy ip` 或 IPv6 对应命令并提交，可撤销该地址族策略。它不自动删除仍被其他规则使用的地址集和端口集。受管规则变更后重新核对实际访问与业务。
