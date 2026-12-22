---
nav_title: 扩展匹配与 Link 策略
nav_feature: true
---

# 扩展匹配与 Link 策略

本页适用于提供 `control-plane policy link`、协议专属字段和 `rule ... renumber ...` 的软件。使用前需确认设备已安装包含这些扩展的软件包。先通过设备 `?` 核对可用命令；IPv4/IPv6 的原有 input、forward、output 过滤语义不变。

## 功能介绍

除 IP 地址和端口外，可按 Linux 接口、VPN、协议头字段或以太网帧类型区分报文。Link 策略处理进入 Linux 或从 Linux 发出的受管以太网帧，适合限制已经送达 Linux 的 ARP 等流量。它不代替 VPP 中的二层转发策略，也不保证所有二层控制帧都会被 VPP 上送。

| 策略 | 阶段 | 可选条件 |
| --- | --- | --- |
| ip、ipv6 | input、forward、output | 接口及接口集、VPN、协议及协议集、地址及地址集、端口及端口集、DSCP、ECN、报文长度、分片；IPv4 TTL、IPv6 Hop Limit |
| ip、ipv6 | 同上 | TCP flags、序列号、确认号、窗口、选项及 MSS；UDP 长度/校验和；ICMP/ICMPv6、IGMP、SCTP、ESP、AH 的相应字段 |
| link | ingress、egress | 接口及接口集、源/目的 MAC 及 MAC 集、EtherType 及 EtherType 集、报文长度、ARP 字段和慢协议子类型 |

协议专属字段同时限定对应协议。端口仅在 TCP、UDP、SCTP 中解析；不能把 TCP 字段用于 GRE 报文。ICMP 等协议的不同消息类型承载不同字段，使用设备帮助列出的组合。

## 多值、集合与排除条件

同一字段的直接值和集合成员任一匹配即可，不同字段必须同时匹配。`not` 排除同一字段列出的值。`source address-set not name TRUSTED` 排除 TRUSTED 地址集，`protocol tcp flags not syn` 要求报文属于 TCP 且 SYN 未置位。参见{ref}`源和目的匹配 <control-plane-policy-packet-match>`。

集合分别通过 `control-plane address-set { ip | ipv6 } name NAME`、`port-set`、`interface-set`、`protocol-set`、`mac-address-set`、`ethertype-set` 配置。地址集区分地址族。正向引用空集合时不匹配任何报文；排除空集合不增加限制。先移除规则引用，再删除集合。

## 接口与方向

| 链 | `interface` 默认匹配方向 | 可显式指定方向 |
| --- | --- | --- |
| input、prerouting | 入接口 | 无 |
| output、postrouting | 出接口 | 无 |
| forward | 入接口 | inbound 或 outbound |
| Link ingress、egress | 对应入、出设备 | 无 |

prerouting/postrouting 还需要支持 [Linux NAT](linux-nat.md) 的软件。默认按受管接口的当前映射匹配。直接填写 Linux 网卡名时须加 `linux`，见[接口与接口集](configuration.md)。VPN 匹配本机 Linux VRF 及其成员；forward 使用入接口所属 VPN。

## 规则顺序、限速与统计

链内规则按编号升序执行。在链视图用 `rule 30 renumber 50` 改号。编号 50 已存在时，设备拒绝覆盖。改号成功后，匹配条件、动作、名称和计数开关随规则移到新编号。改号规则重新计数，其他规则保留原计数。

除按 bit rate 限速外，还可使用 `action limit 100 pps burst 200` 按包限速。使用 `statistic enable` 启用统计。Link 的动作支持 permit、drop、limit；IPv4/IPv6 过滤还支持 reject。

以下配置在 Link 的 egress 链匹配并放行 ARP 请求。随后附对应规则的实测计数，一帧命中为 42 字节。

```vortexros-config
control-plane policy link
 chain egress
  rule 10 name COUNT-ARP
   ethertype arp opcode request
   statistic enable
   action permit
  #
 #
#
return
```

```text
<VortexROS> display control-plane policy link statistics chain egress rule 10
Address family: Link  Chain: egress
Rule: 10  Name: COUNT-ARP  Action: permit
Statistics: Enabled

Item                            Packets            Bytes
Matched                               1               42
```

## 注意事项

Link 默认只选择受管 Linux 以太网口和对应的 LCP TAP。未纳管的物理网卡不会因出现在拓扑清单中而自动加入。TUN 和回环接口不承载以太网帧。没有可绑定接口时显示 `Unbound`。排查策略时结合 ingress 规则计数和接收端结果，AF_PACKET 抓包可能先于 ingress 策略收到副本。撤销 Link 规则与链尾丢弃后解除挂接。
