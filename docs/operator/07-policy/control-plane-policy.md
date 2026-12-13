---
nav_title: Control-Plane Policy
nav_overview: 概览
---

# Control-Plane Policy

本页说明当前版本的基础过滤能力。[扩展匹配与 Link 策略](control-plane-policy/extended-matches.md)、[Linux NAT](control-plane-policy/linux-nat.md) 和[连接状态放行](control-plane-policy/conntrack-permit.md)分别说明所需命令与使用条件。配置前通过设备的 `?` 帮助确认对应命令可用。

```{toctree}
:maxdepth: 1

control-plane-policy/introduction
control-plane-policy/principles
control-plane-policy/configuration
control-plane-policy/statistics
control-plane-policy/maintenance
control-plane-policy/extended-matches
control-plane-policy/linux-nat
control-plane-policy/conntrack-permit
```

## 功能介绍

控制面策略按地址、协议和端口筛选 Linux 收发或转发的报文。可限制访问 SSH、SNMP 等本机监听服务，也可对 Linux 转发的指定流量限速。

## 工作原理

IPv4 用 `control-plane policy ip`，IPv6 用 `control-plane policy ipv6`。每套策略各有以下三条链。

| 链 | 处理的流量 |
| --- | --- |
| `input` | 送到本机 Linux 的流量，包括 VPP 上送 Linux 的本机报文。 |
| `forward` | 由 Linux 三层转发的过境流量。 |
| `output` | 路由器上的 Linux 进程与协议栈发出的流量。 |

当前版本默认按逐包条件匹配，不自动放行已建立连接或关联流量。需要状态放行时，显式配置 `action conntrack permit` 或链首的 `default-action conntrack permit`；否则按相应链和方向规划返回路径。

每条链按规则编号顺序查找，执行首条命中的规则。规则的直接地址与引用的同族地址集一起匹配，命中其中一个即可。协议、源地址、目的地址、源端口和目的端口是独立的匹配条件。已填写的条件组都要命中。两族可共用端口集，并分别设置默认动作、限速和计数。

`action limit rate 20 mbps burst 65536 bytes` 放行额度内的报文并丢弃超额报文。速率可用 `kbps`、`mbps` 或 `gbps`。突发参数为追加的字节容量。

## 配置与验证

[查看配置案例](/examples/07-policy-control-plane-policy.md)：拓扑、完整配置、Display 实测结果与撤销步骤。

从 Console 配置。例中管理终端经管理网络接入 R1 的 `Ethernet0`，R1 已启用 SSH 并监听 TCP/2222。把示例网段换成实际允许的管理网段。

| 设备 | IPv4 | IPv6 |
| --- | --- | --- |
| 管理终端 | 192.0.2.10/24 | 2001:db8:10::10/64 |
| R1 Ethernet0 | 192.0.2.1/24 | 2001:db8:10::1/64 |

```text
管理终端 ── 管理网络 ── Ethernet0 [R1]
```

先建立同名双栈地址集和共享端口集，再明确放行管理来源及拒绝其余访问 TCP/2222 的来源。规则和集合的其他用法见{ref}`源和目的匹配 <control-plane-policy-packet-match>`。

```vortexros-config
control-plane address-set ip name management
 address 192.0.2.0 24
#
control-plane address-set ipv6 name management
 address 2001:db8:10:: 64
#
control-plane port-set name ssh-ports
 port 2222
#
control-plane policy ip
 chain input
  rule 10 name management-ssh
   protocol tcp
   source address-set name management
   destination port-set name ssh-ports
   action permit
   statistic enable
  #
  rule 20 name deny-other-ssh
   protocol tcp
   destination port-set name ssh-ports
   action drop
#
control-plane policy ipv6
 chain input
  rule 10 name management-ssh
   protocol tcp
   source address-set name management
   destination port-set name ssh-ports
   action permit
   statistic enable
  #
  rule 20 name deny-other-ssh
   protocol tcp
   destination port-set name ssh-ports
   action drop
#
return
```

```vortexros-cli
commit
return
display control-plane policy
display control-plane policy ip chain input rule 10
display control-plane policy statistics
display control-plane policy ipv6 statistics chain input rule 10
```

预期两族的 `input` 显示 `Active`，规则 10 的统计显示 `Enabled`。分别从允许和未允许的来源尝试使用 IPv4、IPv6 登录。允许来源通过策略后继续接受现有 SSH 认证。通过规则 10 的报文会增加其包数和字节数。确认结果后执行 `save`。

`statistic enable` 在规则视图启用统计，`undo statistic enable` 关闭。启用后尚未命中时显示零，停用时显示 `Disabled`。限速规则的详细计数同时显示限额内和超额丢弃。设备每 30 秒核对已启用的控制面策略，可从已提交配置自动恢复丢失的规则。配置变更或自动恢复导致内核策略重建时，计数重新起算。

以下是 UDP 实测中的统计回显。示例规则同时匹配一个直接地址和包含该地址的地址集，同一个报文只计一次。

```text
<VortexROS> display control-plane policy ip statistics chain input rule 20
Address family: IPv4  Chain: input
Rule: 20  Name: allow-manager  Action: permit
Statistics: Enabled

Item                            Packets            Bytes
Matched                               1               48
```

## 注意事项

- Linux 和 VPP 各自处理过境流量。仅用 VPP 转发的报文继续走 VPP 数据面。
- BGP TCP/179 邻居保护独立生效。允许某个配置邻居的通用策略仍须通过 BGP 检查。
- 在 Console 中可以执行 `undo control-plane policy ip` 或 `undo control-plane policy ipv6`，提交后撤销对应地址族的所有策略。地址集和端口集仍可供其他规则引用。
