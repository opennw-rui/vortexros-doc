---
nav_title: Twice NAT 双向转换
nav_feature: true
---

# Twice NAT 双向转换

## Twice NAT

在同一规则中同时转换源和目的：

```text
action twice-nat source IP [port PORT] destination IP [port PORT]
```

需分别核对客户端看到的发布地址、服务器看到的来源及实际回程。端口修改用于 TCP/UDP，不能把地址改写成功扩大为所有协议和组合都已验证。

[Twice NAT 案例](cases/twice-nat.md)提供实际的源/目的同时转换、服务器端口和返回流证据。

## 验证方法与注意事项

使用 `display nat-policy sessions` 对照原始及转换后的五元组，在客户端和服务器两侧确认实际地址。源和目的都被转换，不能只核对服务器可达；应分别核对正向和返回报文，确认两端收到各自预期的地址与端口。

撤销规则后使用新连接复查，已有连接的生命周期另行观察。客户端和服务器都在内侧、经发布地址访问时，另见 [NAT 回流](hairpin.md)的开关与匹配条件。
