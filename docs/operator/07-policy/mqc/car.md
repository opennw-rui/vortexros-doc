---
nav_title: MQC 限速
nav_feature: true
---

# MQC 限速

## 功能介绍

CAR 对某一类业务限制速率。它适合限制选定地址、协议或端口的业务；整接口限速见[接口 QoS](../interface-qos.md)。

## 工作原理

`cir` 是承诺速率，`pir` 是峰值速率，默认单位为 kbit/s，也可指定 `mbps`。`cbs`、`pbs` 是突发容量，单位为字节。可按颜色放行、丢弃或重标记 DSCP。

短时突发可以消耗桶内额度，所以一秒峰值或很短的 Ping 不能验证限速上限。应发送低于和高于配置速率的持续流量，并在接收端比较稳定区间的速率。线路头部开销、采样窗口和起始突发会影响测量值。

## 配置与验证

完整分类、CAR、策略和两端配置见[建立分类、动作与接口绑定](cases/example-1.md)。修改已有行为时在系统视图进入同一对象，修改后提交，接口不必先解绑。

```vortexros-cli
display traffic behavior user-defined WEB-BEHAVIOR
display traffic policy user-defined WEB-POLICY
display interface GE0/0/1
```

先确认单位与颜色动作，再比较同一方向、相同发送速率下的接收结果。必须同时保留未匹配业务对照，避免把物理链路瓶颈当成 CAR 效果。

### 多个接口共用限速额度

默认情况下，每个应用位置独立计量。要让多个接口合计限速 100 Mbit/s，在同一个流行为下配置 `car cir 100000 pir 100000 shared`，让各处策略引用这个流行为。不同分类器、策略、接口和方向都可以共享这份额度。空闲时，一个接口可以用满额度。不同名称的流行为即使参数相同，也各自计量。

修改速率会影响所有引用。要恢复独立计量，重新输入完整的 `car` 命令并省略 `shared`。接口限速 `qos lr` 不使用这个参数。

如果同一报文先后经过两个启用该流行为的挂载点，两处都会计量。验证共享限速时，从多个入口同时发送匹配流量，比较各接收端的速率总和。

下例为虚拟机重启后执行 `display current-configuration | include car` 的回显。两个流行为分别限速 10 Mbit/s 和 20 Mbit/s。每个流行为的所有引用共用该行为的额度。

```text
 car cir 10000 pir 10000 cbs 32768 pbs 32768 green pass yellow discard red discard shared
 car cir 20000 pir 20000 cbs 32768 pbs 32768 green pass yellow discard red discard shared
```

## 注意事项

接口 `qos lr` 与 MQC CAR 是独立的限速位置。在同一业务方向叠加时可能增加丢弃和抖动。不要依靠配置回显推断限速已经落在预期的接口和方向。
