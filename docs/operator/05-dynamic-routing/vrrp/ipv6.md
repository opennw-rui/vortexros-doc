---
nav_title: VRRP6
nav_feature: true
---

# VRRP6

## 功能介绍

为 IPv6 终端提供虚拟网关，使用 VRRPv3。组内配置链路本地虚拟地址，需要时再配置全局单播虚拟地址；单播对端填写真实的链路本地地址。

## 功能特性

| 功能 | 配置与作用 |
| --- | --- |
| 虚拟网关 | 在三层接口使用 `vrrp6 vrid` 配置组与虚拟地址。 |
| 选举 | 优先级决定正常情况下的主备选择；地址所有者与普通优先级组需分别规划。 |
| 链路跟踪 | 被跟踪接口失效时降低运行优先级，让可用设备接管。 |
| 本机应答 | `accept-mode enable` 允许 Master 对虚拟地址本身应答；经网关转发与 VIP 应答分别检查。 |
| 恢复 | 接口恢复后核对角色、抢占及实际转发，不只看服务是否运行。 |

## 配置与验证

[查看配置案例](/examples/05-dynamic-routing-vrrp-ipv6.md)：拓扑、完整配置、Display 实测结果与撤销步骤。

```vortexros-cli
display vrrp6 brief
display vrrp6 interface Vlanif100
display vrrp6 statistics
```

以上案例包含双网关和第三端测试终端、完整配置、角色查询、VIP 应答及故障切换实测结果。双栈单播的共同配置见 [双栈 VRRPv3 单播](cases/dual-stack-vrrp-unicast.md)。

## 注意事项

二层成员口只提供链路，虚拟网关配置在三层接口。两端先具备真实地址与链路可达性，再建立组。撤销前先迁移客户的默认网关，避免正在使用的虚拟地址突然失效。
