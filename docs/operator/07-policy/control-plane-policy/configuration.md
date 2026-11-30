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

双栈管理 SSH 的完整配置与查询入口保留在 [专题概览](../control-plane-policy.md)，三端组网与真实回显见 [本机访问控制案例](cases/dual-stack-input.md)。两套案例的地址、规则名和采样不混用。

配置显示时，链级的 `default-action drop`、`default-action conntrack permit` 位于该链的编号规则之前。配置排版不改变报文匹配顺序：连接状态放行在编号规则前执行，普通默认动作在所有规则未命中时生效。

## 查询与撤销

```vortexros-cli
display control-plane policy
display control-plane policy ip chain input rule 10
display control-plane policy statistics
```

在 Console 中执行 `undo control-plane policy ip` 或 IPv6 对应命令并提交，可撤销该地址族策略。它不自动删除仍被其他规则使用的地址集和端口集。受管规则变更后重新核对实际访问与业务。
