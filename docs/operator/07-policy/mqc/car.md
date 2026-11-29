---
nav_title: CAR 分类限速
nav_feature: true
---

# CAR 分类限速

## 功能介绍

CAR 对某一类业务限制速率。它适合限制选定地址、协议或端口的业务；整接口限速见[接口 QoS](../interface-qos.md)。

## 工作原理

`cir` 是承诺速率，`pir` 是峰值速率，单位均为 Kbit/s。`cbs`、`pbs` 是突发容量，单位为字节。绿色、黄色、红色分别按配置执行 `pass` 或 `discard`。

短时突发可以消耗桶内额度，所以一秒峰值或很短的 Ping 不能验证限速上限。应发送低于和高于配置速率的持续流量，并在接收端比较稳定区间的速率。线路头部开销、采样窗口和起始突发会影响测量值。

## 配置与验证

完整分类、CAR、策略和两端配置见[建立分类、动作与接口绑定](cases/example-1.md)。修改已有行为时在系统视图进入同一对象，修改后提交，接口不必先解绑。

```vortexros-cli
display traffic behavior user-defined WEB-BEHAVIOR
display traffic policy user-defined WEB-POLICY
display interface Ethernet0
```

先确认单位与颜色动作，再比较同一方向、相同发送速率下的接收结果。必须同时保留未匹配业务对照，避免把物理链路瓶颈当成 CAR 效果。

## 注意事项

接口 `qos lr` 与 MQC CAR 是独立的限速位置。在同一业务方向叠加时可能增加丢弃和抖动。不要依靠配置回显推断限速已经落在预期的接口和方向。
