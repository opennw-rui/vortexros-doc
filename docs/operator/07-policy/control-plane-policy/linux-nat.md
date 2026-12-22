---
nav_title: Linux NAT
nav_feature: true
---

# Linux NAT

Linux NAT 处理经过 Linux 协议栈的流量。在 `chain prerouting` 配置目的地址转换，在 `chain postrouting` 配置源地址转换。VPP 转发的流量使用 NAT-Policy。

## 功能介绍与处理顺序

```{figure} ../../interfaces/diagrams/linux-nat-flow.svg
:alt: 外部来包先进入 prerouting，再按路由进入 input 或 forward。转发流量在 postrouting 执行源地址转换。本机发包走 output 和 postrouting。
:figclass: manual-flow-diagram

Linux 入向先按配置执行 DNAT，再按转换后的目的地址查路。实际经过 postrouting 的流量可按已配置的规则执行 SNAT。
```

Linux 容器或其他原生 Linux 网络可以通过 SNAT 访问外部网络，也可通过 DNAT 发布服务。Docker 继续使用原生 Docker/Compose；这里配置的是 Linux 地址转换，不会自动修改 Docker 的防火墙开关。

| 顺序 | 阶段 | 本模块动作 | 使用的地址 |
| --- | --- | --- | --- |
| 1 | prerouting，路由查找前 | `action dnat ADDRESS` | 匹配原目的地址，转换为目标地址 |
| 2 | 路由选择 | Linux 路由表 | 根据转换后的目的地址选路 |
| 3 | input 或 forward 过滤 | permit、drop、reject、limit | 目的地址已 DNAT，源地址尚未 SNAT |
| 4 | postrouting，发送前 | `action snat ADDRESS`、`action snat masquerade` | 转换源地址；masquerade 使用 Linux 选定的出口地址 |

Linux 本机发起的连接还会经过 output 过滤及 postrouting。本功能不提供 output DNAT。

## 配置

系统视图分别进入 `control-plane policy ip` 或 `control-plane policy ipv6`。转换动作指定本地址族的单个 IP 地址。源和目的匹配条件可使用本地址族的主机地址或网段，见{ref}`源和目的匹配 <control-plane-policy-packet-match>`。

```vortexros-config
control-plane policy ip
 chain prerouting
  rule 10 name PUBLISH
   protocol tcp
   destination address 198.51.100.100
   destination port 19090
   action dnat 192.0.2.2
   statistic enable
  #
 #
 chain postrouting
  rule 10 name OUTBOUND
   source address 198.18.200.0 24
   interface linux Ethernet12
   action snat masquerade
   statistic enable
  #
 #
#
return
```

上例中的 `Ethernet12` 是 Linux 出口的原名，配置时换成本机的出口名。两个方向的规则彼此独立。若出口地址固定，可将 masquerade 改为 `action snat 192.0.2.77`。IPv6 使用相同命令结构及 IPv6 地址。出口有多个地址时，masquerade 的选源遵循 Linux 规则，不能假定固定取第一条地址。

NAT 链内 `action permit` 表示跳过当前阶段的转换，可作排除例外；它不放行其他过滤链。NAT 链不接受 drop、reject、limit 或链尾丢弃。需要过滤或限速时，在 input、forward、output 中配置。

## 有状态转换与无状态过滤

首包建立地址映射，后续报文和回包复用连接跟踪。修改或删除规则时，未到期的已有连接可继续使用旧映射；用新连接验证新规则。设备不会为此清空其他连接。

(nat-chain-lifecycle)=
### 空 NAT 链与已有连接

在已配置的 NAT 链中，删除规则和撤销链是两项独立操作。用 `display control-plane policy ip chain postrouting` 查看指定链的规则。IPv6 使用对应的 `ipv6` 查询。显式 `undo chain prerouting` 或 `undo chain postrouting` 会撤销该处理阶段。

删除最后一条规则时，已配置的空 NAT 链仍处理未到期的连接映射，新连接按剩余规则匹配。显式撤销链会停用该地址转换阶段。

NAT 不自动创建 forward 放行或 established/related 规则。链尾丢弃时还需规划回程。Linux 路由、转发设置、目标服务与返回路由也必须具备。

需要显式放行回程连接状态时，可按[连接状态放行](conntrack-permit.md)配置；这仍是过滤策略的独立选择。

## 查询与统计

```vortexros-cli
display control-plane policy
display control-plane policy ip chain prerouting rule 10
display control-plane policy ip statistics chain postrouting rule 10
display control-plane policy ipv6 statistics chain prerouting
```

NAT 统计只记录经过规则的新连接首包及其字节数，不是连接全程包数或吞吐量。过滤链的计数仍是实际匹配的报文数。关闭统计不创建计数对象；已启用统计却无法读取对象时显示 Unavailable。

## 注意事项

纯 VPP 交换和转发不会因这些 Linux 规则而自动进行 NAT。地址转换不包含应用层网关、前缀映射或端口改写。先验证 Linux 实际路径和两端回包，再结合 NAT 状态判断效果。

[完整配置、拓扑与实测结果](cases/linux-dual-stack-nat.md)
