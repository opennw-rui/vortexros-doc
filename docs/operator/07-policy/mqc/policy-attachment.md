---
nav_title: 接口与 VLAN 应用
nav_feature: true
---

# 接口与 VLAN 应用

## 功能介绍

策略把分类器与行为关联起来，并决定这些关联在哪个接口或 VLAN、哪个方向生效。未应用的策略不会影响报文。

## 工作原理

```{figure} ../../interfaces/diagrams/attachment-points.svg
:alt: 交换端口和 VLAN 或桥域处理二层流量，网关处理三层流量。物理接口处理隧道外层，Tunnel 处理内层。
:figclass: manual-flow-diagram

按实际绑定点判断策略看到的是接入流量、网关流量、隧道外层还是内层。
```

在 `traffic policy NAME` 下用 `classifier C behavior B precedence N` 建立策略项。较小的 precedence 优先。分类器和行为必须已经存在，修改被引用对象会影响已有绑定。

接口视图用 `traffic-policy NAME inbound` 或 `traffic-policy NAME outbound`。VLAN 视图的策略作用于该 VLAN 的有效交换成员，Vlanif 策略只处理经过本机三层网关的报文。若报文经过多个已绑定位置，各处分别分类。接口 ACL、MQC、整口限速和 NAT 的先后见{ref}`接口功能特性 <interface-packet-order>`。

## 配置与验证

完整案例见[建立分类、动作与接口绑定](cases/example-1.md)。

```vortexros-cli
display traffic policy user-defined WEB-POLICY
display current-configuration configuration interface
display current-configuration configuration vlan
```

检查策略项的分类器、行为与 precedence，并在接口或 VLAN 配置核对方向。删除时先撤销接口和 VLAN 引用，再删除策略项、策略、行为及分类器。

## 注意事项

`inbound` 和 `outbound` 相对设备的转发方向。根据报文经过的物理口、子接口、Vlanif、Vbdif 或三层隧道选择策略应用位置。
