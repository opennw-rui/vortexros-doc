---
nav_title: NAT 回流
nav_feature: true
---

# NAT 回流

## 功能与条件

NAT 回流支持内侧客户端通过对外发布地址访问内侧服务器。验证回流时，从内侧客户端连接发布地址。

全局开关与承载发布映射的策略开关都需开启：

```vortexros-config
nat-policy hairpin enable
#
nat-policy name INTERNET
 hairpin enable
#
return
```

上段只展示开关，仍需配置发布映射、接口地址、策略绑定及路由。可使用的发布映射包括 DNAT、Twice NAT 和静态 NAT；根据实际业务选择。

## 匹配与会话

| 对象 | 要点 |
| --- | --- |
| 显式规则 | 显式 No-NAT、DNAT、静态规则优先，先检查是否已被命中。 |
| 隐式回流选择 | 只有进入隐式缺省 No-NAT 后，才继续查找同一 VPN 内允许回流的发布策略。 |
| 相同发布目标 | 同一 VPN 下多个策略发布同一目标时，不按策略编号随意选择服务器；应消除歧义。 |
| 关闭开关 | 关闭全局或策略开关影响新会话，已有会话保持到正常结束或被清理。 |

## 查询与验证

使用 `display nat-policy sessions` 对照原始与转换后的五元组，使用 `display nat-policy workers` 检查回流命中及失败指标。在客户端和服务器两侧确认实际地址与返回路径。

检查各开关时，分别关闭全局回流、策略回流或撤销发布映射，并发起新连接。若要检查已有业务受变更的影响，请保留原会话单独观察。清理会话会中断相应连接。

[完整配置与当前版本实测](cases/hairpin-published-service.md)：含允许、限制、撤销与对应的真实结果。
