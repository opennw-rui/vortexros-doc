---
nav_title: 流分类
nav_feature: true
---

# 流分类

## 功能介绍

分类器回答“哪些报文属于这项业务”。它只定义条件，必须被策略引用并应用到接口或 VLAN 后才参与转发。

## 工作原理

`traffic classifier NAME operator and` 要求条件全部满足；`operator or` 满足任意条件即可。未指定运算符时默认 `or`。需要同时约束 TCP 和端口时明确使用 `and`，否则仅匹配端口的一项也可能命中。ACL 自身按规则顺序处理，与分类器的条件组合是两个层次。

| 条件 | 分类器视图的命令 | 作用 |
| --- | --- | --- |
| 全部流量 | `if-match any` | 与其他条件互斥。 |
| ACL | `if-match acl WEB-IN` | 复用已存在的 ACL。 |
| 地址族 | `if-match protocol ip` / `ipv6` | 区分 IPv4 和 IPv6。 |
| IP 协议号 | `if-match protocol-number 6` | 常用值为 TCP 6、UDP 17、ICMPv6 58。 |
| 地址前缀 | `if-match source-ip 192.0.2.0/24`、`if-match destination-ip 198.51.100.0/24` | 支持 IPv4/IPv6 前缀。 |
| 端口或范围 | `if-match destination-port 12345 to 12346`、`if-match source-port 12000` | 与 TCP/UDP 协议条件一起使用。 |
| DSCP | `if-match dscp ef` | 接受名称或0–63的数值。 |
| VLAN | `if-match vlan-id 100` | 普通 VLAN ID，不使用BD 编号。 |
| 报文长度 | `if-match packet-length 128 to 1500` | 对长度区间分类。 |
| TCP 标志 | `if-match tcp syn-flag`、`if-match tcp-flags 0x02 mask 0x12` | 按 TCP 标志值和掩码匹配。 |
| VXLAN | `if-match vxlan-vni 5010` | 匹配 VNI，不能与 BD 编号混用。 |
| 接口 | `if-match inbound-interface Ethernet0`、`if-match outbound-interface Ethernet1` | 入、出接口是独立条件；按实际应用方向核对。 |
| 条件取反 | `if-match not source-ip 192.0.2.0/24` | 只反转该条件，不反转整个分类器。 |

使用包含 IPv6 协议识别更新的数据面时，协议号条件使用可解析的上层协议。带 Hop-by-Hop 头的 MLDv2 报告仍可按 ICMPv6 58 匹配。IPv6 扩展头检查限于报文首缓冲区及从 IPv6 头起算的 256 字节。超过范围或不能到达上层头时，协议号条件无法命中。

桥接分片需要协议或端口匹配时，从首片取得这些字段。首片到达前，先到的后续分片只在已有等待范围内保留。设备转发的是原始分片。

## 配置与验证

完整设备互联、ACL、分类器、行为及接口配置见[建立分类、动作与接口绑定](cases/example-1.md)。直接按协议和端口匹配、原位修改条件的步骤见[标记 TCP 流量](cases/example-3.md)。

```vortexros-cli
display traffic classifier user-defined WEB-CLASS
display current-configuration configuration traffic classifier WEB-CLASS
```

分别核对分类器的运算符和匹配条件、策略是否应用到接口，以及实际流量是否命中。

## 注意事项

在分类器中用 `undo if-match destination-port` 等命令撤销对应条件，再录入新条件并 `commit`。对象有策略引用时，先解除引用再删除整个分类器。ACL 热改不要求先解绑策略，提交后用新流复查。
