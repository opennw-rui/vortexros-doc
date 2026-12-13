---
nav_title: 静态前缀映射
nav_feature: true
---

# 静态前缀映射

## 静态前缀映射

`action static-nat PREFIX` 将匹配的源前缀映射到等长的外部前缀。规划时保证两侧长度匹配，使用同一主机部分检查地址对应关系，并设置外部前缀的回程。

静态映射采用无状态转换。通过策略、规则统计和双向报文核对转换后的地址。

[静态前缀 NAT 案例](cases/static-prefix.md)使用 /24 等长前缀，包含服务器回程路由与实际转换后的报文。

## 验证方法与注意事项

分别发送命中和未命中前缀的流量，在两端核对地址、回程及撤销后的变化。使用 `display nat-policy configuration` 和 `display nat-policy statistics` 查询静态规则及匹配情况。

不转换的例外使用 [No-NAT](no-nat.md)；内侧访问发布地址的条件见 [NAT 回流](hairpin.md)。
