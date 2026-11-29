---
nav_title: DSCP 重标记
nav_feature: true
---

# DSCP 重标记

## 功能介绍

DSCP 重标记给指定业务设置 IP 服务类别，供后续网络设备识别。设置 DSCP 本身不等于预留带宽或实现优先队列调度。

## 工作原理

`remark dscp` 接受数值0–63，也接受 `cs0`、`cs1`、`af11`、`ef` 等名称。例如 `cs2` 对应16，`ef` 对应46。分类器和接口方向决定哪些经过该位置的报文会被修改；未命中的流量应保持原有 DSCP。

## 配置与验证

[标记 TCP 流量并原位修改匹配条件](cases/example-3.md)给出端口、完整配置及接收侧检查方法。

```vortexros-cli
display traffic classifier user-defined WEB-MARK
display traffic behavior user-defined SET-DSCP
display traffic policy user-defined MARK-IN
```

从接收侧抓取新建连接的报文，读取 IP DSCP。以一个命中端口和一个未命中端口作对照。IPv4 的 TOS 字段还包含 ECN 位，比较 DSCP 时不要直接把整个 TOS 字节当作 DSCP 数值。

## 注意事项

重标记与下游队列策略需要分别配置和验证。撤销行为中的 `remark dscp` 并提交后，使用新流确认标记不再被该策略修改。
