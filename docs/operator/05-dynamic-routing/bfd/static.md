---
nav_title: 静态 BFD 会话
nav_feature: true
---

# 静态 BFD 会话

静态 BFD 由管理员显式建立。配置会话名称、对端、源地址与接口，再设置发送、接收间隔和检测倍数。名称用于管理，不能当成线侧 Local/Remote 判别符。

| 配置条件 | 要求 |
| --- | --- |
| 全局开关 | 先启用 BFD。 |
| 端点 | 两端本地与对端地址互换，源地址属于正确接口与 VPN。 |
| 定时 | 结合对端能力与链路负载确定，按协商结果核对检测时间。 |
| 查询 | 同时核对名称、Peer、Local/Remote、接口、模式和 State。 |

完整双端配置与实际 Up/300 ms 回显见 [直连静态会话案例](cases/example-3.md)。需要按会话状态切换时，将明确的 IPv4 或 IPv6 下一跳绑定到具名会话，见{ref}`静态路由 <section-operator-04-ip-routing-static-routes-2>`。删除会话前先解除静态路由引用。静态会话和动态会话可能有同一对端，核查时仍需完整的接口、地址族和判别符信息。

使用静态路由跟踪会话时，参见[双栈静态路由的 BFD 主备切换](../../04-ip-routing/static-routes/cases/bfd-failover.md)。
