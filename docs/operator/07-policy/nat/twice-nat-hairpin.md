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

适用于服务端必须通过同一设备回包的发布场景。客户端访问发布地址，服务器收到以转换地址为来源的请求。若还需改写端口，在规则中指定 TCP 或 UDP。

[Twice NAT 案例](cases/twice-nat.md)展示源地址和目的地址同时转换、服务器收到的端口及返回流量。

## 验证方法与注意事项

使用 `display nat-policy sessions` 对照原始及转换后的五元组。再分别检查客户端和服务器实际收到的报文，核对请求和回包在两端的地址与端口。

撤销规则后使用新连接复查，已有连接的生命周期另行观察。客户端和服务器都在内侧、经发布地址访问时，另见 [NAT 回流](hairpin.md)的开关与匹配条件。
