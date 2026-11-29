---
nav_title: 策略关联、优先级与接口绑定
nav_feature: true
---

# 策略关联、优先级与接口绑定

## 功能介绍

策略把分类器与行为关联起来，并决定这些关联在哪个接口或 VLAN、哪个方向生效。未应用的策略不会影响报文。

## 工作原理

在 `traffic policy NAME` 下用 `classifier C behavior B precedence N` 建立策略项。较小的 precedence 优先。分类器和行为必须已经存在，修改被引用对象会影响已有绑定。

接口视图使用 `traffic-policy NAME inbound` 或 `outbound`；VLAN 视图的绑定作用于该 VLAN 当前有效成员，与 Vlanif 网关绑定是不同位置。应用到二层成员和三层网关时，应明确报文会经过哪些策略位置。

## 配置与验证

完整案例见[建立分类、动作与接口绑定](cases/example-1.md)。

```vortexros-cli
display traffic policy user-defined WEB-POLICY
display current-configuration configuration interface
display current-configuration configuration vlan
```

检查策略项的分类器、行为与 precedence，并在接口或 VLAN 配置核对方向。删除时先撤销接口和 VLAN 引用，再删除策略项、策略、行为及分类器。

## 注意事项

`inbound`、`outbound` 相对本设备转发方向。物理接口、显式子接口、Vlanif、Vbdif 和三层隧道的作用位置不同，不能只凭同名策略推断覆盖了同一批报文。
