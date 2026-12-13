---
nav_title: 实现原理
nav_feature: true
---

# 实现原理

## 处理模型

控制面策略转换成 Linux nftables 规则，按 IPv4/IPv6 和 input、forward、output 分开执行。处理次序为：

| 顺序 | 判断 | 结果 |
| --- | --- | --- |
| 1 | 报文地址族和所在链 | 选择对应策略。 |
| 2 | 按规则编号从小到大检查 | 第一条命中规则决定处理动作。 |
| 3 | 同类值和集合成员 | 同一条件组内满足任意一项即可。 |
| 4 | 协议、源地址、目的地址、源端口、目的端口 | 已填写的不同条件组都必须满足。 |
| 5 | 没有规则命中 | 使用该链配置的默认动作。 |

规则中的直接地址与同族地址集作为同一个地址条件组匹配。源和目的不是同一组，源端口和目的端口也不是同一组。ICMP、ICMPv6、AH、ESP、GRE 等无 TCP/UDP 端口的协议不能借用端口规则表达。

## 逐包匹配与连接状态动作

| 动作或机制 | 语义 |
| --- | --- |
| permit | 放行该策略命中的报文，仍需满足系统其他独立限制及服务认证。 |
| drop | 直接丢弃。 |
| reject | 拒绝报文，并按协议返回相应的拒绝信息。 |
| limit | 额度内放行，超额丢弃；速率单位 kbps、mbps、gbps，burst 使用字节。 |
| conntrack permit | 原规则条件与 established/related 状态同时满足才放行；未命中时继续后续规则。 |
| statistic enable | 记录匹配包数和字节数；不自动引入连接状态追踪。 |

默认策略按逐包条件匹配，不自动允许 established/related。显式启用链首状态放行后，先处理 established/related，再查编号规则，链尾仍按原 permit/drop 设置处理。未启用状态放行时，应规划另一方向的规则。限制 ICMPv6 时保留实际需要的邻居发现和错误反馈，避免只放行 TCP 后破坏底层 IPv6 可达性。

Linux 地址转换按独立阶段配置：prerouting 执行 DNAT，forward 处理过滤，postrouting 执行 SNAT 或 masquerade。NAT 仅处理连接首包，并不隐式放行过滤规则。完整顺序与使用条件见 [Linux NAT](linux-nat.md)。

## 维护边界

提供[连接状态放行](conntrack-permit.md)的软件允许显式启用 established/related 放行；未配置时保持上述逐包策略。该开关不会改变原 permit/drop 链尾，也不会由 NAT 自动开启。

设备定期检查自身 IPv4、IPv6 策略表的链、规则标识、集合结构和计数器。缺失的受管结构可根据已提交配置重建，重建的计数从零开始。规则内容和集合成员通过 CLI 修改。BGP TCP 保护与 Docker 各自管理自己的表。
