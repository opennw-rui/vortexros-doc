---
nav_title: 流策略
nav_feature: true
---

# 流策略

## 功能介绍

流策略把流分类与流行为关联起来。一个策略可以组织多类业务，并用 precedence 确定先匹配哪项。创建策略之后还需应用到接口或 VLAN 才会处理报文。

## 功能特性

| 配置对象 | 命令与作用 |
| --- | --- |
| 策略 | `traffic policy WEB-POLICY` 创建或进入策略视图。 |
| 策略项 | `classifier WEB-CLASS behavior WEB-BEHAVIOR precedence 10` 关联已有分类器与行为。 |
| 优先级 | precedence 数值较小的项先匹配；为重叠分类条件明确规划顺序。 |
| 应用 | `traffic-policy WEB-POLICY inbound` 或 `outbound` 指定作用位置与方向。 |
| 修改 | 修改分类或行为会影响引用它的策略；修改后分别核对命中流和未命中流。 |

## 配置与验证

```cfg
traffic policy WEB-POLICY
 classifier WEB-CLASS behavior WEB-BEHAVIOR precedence 10
```

上段仅演示策略关联，先创建分类器和行为。可照做的整套配置与实际查询结果见 [分类、CAR 与接口应用](cases/example-1.md)。接口与 VLAN 的应用位置见 [接口与 VLAN 应用](policy-attachment.md)，处理顺序见 [接口功能特性](../../interfaces/features.md)。

```vortexros-cli
display traffic policy user-defined WEB-POLICY
```

核对分类器、行为与 Precedence，再从实际端点发出目标业务。运行查询本身不能证明业务已命中。

## 注意事项

删除策略前先撤销接口和 VLAN 引用；删除被引用分类器或行为前先解除策略项。`commit` 激活变更，确认业务后再 `save`。

本页的增量与撤销片段依赖前文已创建的接口、对象和功能，按所述视图追加并提交；它们不代表空设备的完整配置文件。
