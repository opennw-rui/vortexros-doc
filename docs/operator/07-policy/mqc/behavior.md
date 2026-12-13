---
nav_title: 流行为
---

# 流行为

## 功能介绍

流行为回答“命中后如何处理”。同一行为可以供多个策略项引用；修改它会影响所有引用位置。

## 工作原理

```{figure} ../../interfaces/diagrams/mqc-actions.svg
:alt: 启用 CAR 的行为先判色，再按颜色动作继续或丢弃。继续的报文随后重标记并执行转发动作。
:figclass: manual-flow-diagram

同一报文同时配置行为 DSCP 和颜色 DSCP 时，后执行的颜色 DSCP 生效。
```

| 动作 | 命令 | 用途 |
| --- | --- | --- |
| 允许 | `permit` | 对命中报文执行允许动作。 |
| 丢弃 | `deny` | 丢弃命中报文；不要同时配置相矛盾的允许和丢弃意图。 |
| 分类限速 | `car cir ...` | 对命中业务实施 CAR。 |
| DSCP 标记 | `remark dscp 16` | 修改命中 IP 报文的 DSCP。 |
| 下一跳 | `redirect ip-nexthop 198.51.100.2` | 为 IPv4 流量选择指定下一跳；IPv6 使用 `ipv6-nexthop`。 |
| 出接口 | `redirect interface Ethernet1` | 按所指定接口转发。 |
| VPN 查路 | `redirect vpn-instance BLUE` | 保留目的地址，改在 BLUE 中查路。 |

CAR、重标记与重定向可以组合。下一跳、出接口和 VPN 查路属于互斥的重定向方式，一个行为只选择其中一种。仅重定向 IPv4 下一跳的配置不能推导 IPv6 下一跳也已经设置。

## 配置与验证

[分类与 CAR 案例](cases/example-1.md)提供两端地址及完整策略；[跨 VPN 案例](cases/example-2.md)给出所需的回程；[DSCP 案例](cases/example-3.md)对照命中与未命中的报文。

```vortexros-cli
display traffic behavior user-defined WEB-BEHAVIOR
display traffic policy user-defined WEB-POLICY
```

逐项检查 CAR、Marking、Redirecting 与策略关联。显示的参数正确之后，继续检查实际丢弃、速率或线侧标记。

CAR 的专门配置见 [QOS → MQC 限速](car.md)。

## 行为配置

```{toctree}
:maxdepth: 1

remark
redirect
```

## 注意事项

`undo remark dscp`、`undo redirect` 或 `undo car` 只撤销相应动作。删除整个行为之前，先在策略中解除分类器与行为的关联。撤销与修改都需要提交。动作组合的先后见 [接口功能特性](../../interfaces/features.md)。
