---
nav_title: 策略重定向与跨 VPN 查路
nav_feature: true
---

# 策略重定向与跨 VPN 查路

## 功能介绍

重定向在普通目的路由之外选择下一跳、出接口或另一张 VPN 路由表，适用于按业务端口选择出口和跨 VPN 业务引流。

## 工作原理

```{figure} ../../interfaces/diagrams/mqc-redirect.svg
:alt: MQC 放行时继续原入向路径，丢弃时停止，成功重定向时进入目标邻接或 VPN。
:figclass: manual-flow-diagram

重定向成功后，若报文进入所选接口的普通三层出向路径，继续执行该出口策略。
```

`redirect vpn-instance BLUE` 不改目的 IP。IPv4 和 IPv6 分别进入 BLUE 的对应路由表查目的地址；该表中的直连、静态、动态、递归、ECMP 和缺省路由按已有规则选路。没有匹配路由时丢弃，不静默改回原 VPN。

重定向绑定在三层入方向。命中并成功引流后，报文进入指定邻接或目标 VPN 查路，跳过原入向路径余下的 MSS 和 IPv4 NAT。进入普通三层出向路径时，所选出口的策略仍然生效。包含顺序更新的镜像会在引流前执行入向接口限速，见{ref}`接口功能特性 <mqc-redirect-path>`。

改为指定下一跳时，可以使用 `redirect ip-nexthop ADDRESS [vpn-instance NAME] [interface IFNAME]` 或 IPv6 对应命令。出接口模式使用 `redirect interface IFNAME`。三种模式互斥。

## 配置与验证

完整的前向引流、VPN 路由与回程见[按 TCP 端口选择 VPN 的出口](cases/example-2.md)。

```vortexros-cli
display traffic behavior user-defined WEB-BEHAVIOR
display traffic policy user-defined WEB-POLICY
display ip routing-table vpn-instance BLUE
display ipv6 routing-table vpn-instance BLUE
```

VPN 查路行为的 Runtime 可查询两族表是否可用、Redirect hits 和 FIB misses。先确认表存在，再验证具体目的前缀；表存在并不意味着该目的有路由。命中策略的正向流、未命中流、返回流和撤销后的路径须分别核对。

## 注意事项

重定向不替代回程路由，也不自动创建 NAT。先建立目标 VPN 及两族需要的路由。不要让目标路由再指回同一个引流入口形成业务环路。

如果同时配置了 Linux 策略路由，请检查优先级数值小于 `32765` 的规则。策略表中若有缺省路由，发往管理地址或本机服务的报文可能在查询本机地址前就被转发。还要核对回程流量匹配的路由表。IPv4 和 IPv6 都遵循这一{ref}`查询顺序 <section-operator-04-ip-routing-vpn-instance-2>`，MQC 的流分类顺序不变。
