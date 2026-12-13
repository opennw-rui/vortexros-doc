---
nav_title: 双栈接口过滤与规则匹配统计
---

# 双栈接口过滤与规则匹配统计

## 拓扑与配置条件

![客户端经过 R1 访问服务器](interface-statistics.svg)

R1 的 Ethernet0 面向客户端，Ethernet1 面向服务器；两端终端各使用 Ethernet0。终端的其他网卡名称按实际环境替换。客户端默认网关为 R1，服务器配置三个本机目标地址。使用独立管理入口，先验证未挂过滤时双栈可达，再开始计数。

| 设备/接口 | IPv4 | IPv6 | 默认网关 |
| --- | --- | --- | --- |
| 客户端 Ethernet0 | 198.18.220.2/24 | 2001:db8:220::2/64 | 198.18.220.1 / 2001:db8:220::1 |
| R1 Ethernet0 | 198.18.220.1/24 | 2001:db8:220::1/64 | 按实际管理网络配置 |
| R1 Ethernet1 | 198.18.221.1/24 | 2001:db8:221::1/64 | 同上 |
| 服务器 Ethernet0 | 198.18.221.2/24、.3/24、.4/24 | 2001:db8:221::2/64、::3/64、::4/64 | 198.18.221.1 / 2001:db8:221::1 |

本例先挂 IPv4 ACL，撤销后再挂 IPv6 ACL。同一接口方向需要同时过滤 IPv4 和 IPv6 时，把两族规则配置在同一个具名 ACL 中。

## 完整配置

R1 的接口及两份 ACL：

```vortexros-config
interface Ethernet0
 ip address 198.18.220.1 255.255.255.0
 ipv6 enable
 ipv6 address 2001:db8:220::1 64
#
interface Ethernet1
 ip address 198.18.221.1 255.255.255.0
 ipv6 enable
 ipv6 address 2001:db8:221::1 64
#
acl name R22-IN4 advance
 rule 5 permit icmp destination 198.18.221.2 0 icmp-type echo
 rule 10 deny icmp destination 198.18.221.3 0 icmp-type echo
#
acl name R22-IN6 advance
 rule 5 permit icmpv6 destination 2001:db8:221::2 128 icmp6-type echo
 rule 10 deny icmpv6 destination 2001:db8:221::3 128 icmp6-type echo
#
return
```

客户端 Linux 配置，执行前核对已有地址和默认路由：

```sh
ip link set Ethernet0 up
ip address add 198.18.220.2/24 dev Ethernet0
ip -6 address add 2001:db8:220::2/64 dev Ethernet0
ip route add default via 198.18.220.1
ip -6 route add default via 2001:db8:220::1
```

服务器 Linux 配置：

```sh
ip link set Ethernet0 up
ip address add 198.18.221.2/24 dev Ethernet0
ip address add 198.18.221.3/24 dev Ethernet0
ip address add 198.18.221.4/24 dev Ethernet0
ip -6 address add 2001:db8:221::2/64 dev Ethernet0
ip -6 address add 2001:db8:221::3/64 dev Ethernet0
ip -6 address add 2001:db8:221::4/64 dev Ethernet0
ip route add default via 198.18.221.1
ip -6 route add default via 2001:db8:221::1
```

先在 R1 挂 IPv4 ACL，然后执行 `commit`：

```cfg
interface Ethernet0
 traffic-filter inbound acl R22-IN4
#
return
```

本例允许到 .2 的 echo，显式拒绝到 .3 的 echo；到 .4 的报文没有命中这两条规则，继续转发。接口 ACL 没有隐式末尾拒绝。白名单需要明确添加对应地址族的末尾拒绝规则。

## IPv4 实测结果

客户端依次发送以下报文。计数前已完成 ARP/ND 邻居解析，统计使用实际发送数，不用带总截止时间的重复尝试充当固定包数。

```sh
ping -4 -n -c 5 -i 0.1 -W 1 198.18.221.2
ping -4 -n -c 3 -i 0.1 -W 1 198.18.221.3
ping -4 -n -c 4 -i 0.1 -W 1 198.18.221.4
```

实测分别为 5 发 5 收、3 发 0 收、4 发 4 收。随后查询：

```text
<VortexROS> display acl name R22-IN4
Advanced Name ACL R22-IN4, 2 rules
ACL's step is 5
 rule 5 permit icmp destination 198.18.221.2 0 icmp-type 8 0 (5 times matched)
 rule 10 deny icmp destination 198.18.221.3 0 icmp-type 8 0 (3 times matched)
```

```text
<VortexROS> display acl name R22-IN4 statistics
Advanced Name ACL R22-IN4, 2 rules
ACL's step is 5
Interface traffic-filter statistics (all interfaces and directions)
Rule                    Packets                Bytes
5                             5                  420
10                            3                  252
```

规则 5 计入允许的 5 包，规则 10 计入拒绝的 3 包，未匹配的 4 包未计入任何显式规则。Bytes 为对应规则匹配的字节数。

## IPv6 实测结果

先撤销入方向过滤并提交，再挂 IPv6 ACL 并提交；两步分别执行，避免把配置片段误解成同时挂两份。

```cfg
interface Ethernet0
 undo traffic-filter inbound
#
return
```

```vortexros-cli
commit
```

```cfg
interface Ethernet0
 traffic-filter inbound acl R22-IN6
#
return
```

```vortexros-cli
commit
```

客户端分别执行：

```sh
ping -6 -n -c 5 -i 0.1 -W 1 2001:db8:221::2
ping -6 -n -c 3 -i 0.1 -W 1 2001:db8:221::3
ping -6 -n -c 4 -i 0.1 -W 1 2001:db8:221::4
```

实测同样为 5 发 5 收、3 发 0 收、4 发 4 收。当前版本使用统一的具名 ACL 查询。

```vortexros-cli
display acl name R22-IN6
display acl name R22-IN6 statistics
```

以下实测回显保留采样版本的 IPv6 查询格式。

```text
<VortexROS> display acl ipv6 name R22-IN6
Advanced IPv6 Name ACL R22-IN6, 2 rules
ACL's step is 5
 rule 5 permit icmpv6 destination 2001:db8:221::2 icmp6-type 128 0 (5 times matched)
 rule 10 deny icmpv6 destination 2001:db8:221::3 icmp6-type 128 0 (3 times matched)
```

```text
<VortexROS> display acl ipv6 name R22-IN6 statistics
Advanced IPv6 Name ACL R22-IN6, 2 rules
ACL's step is 5
Interface traffic-filter statistics (all interfaces and directions)
Rule                    Packets                Bytes
5                             5                  520
10                            3                  312
```

## 计数范围、重启与撤销

- 这里统计接口 `traffic-filter` 的匹配，跨该 ACL 的接口和方向汇总。MQC 使用同名 ACL 分类时，仍查看 MQC 自己的计数，不混入上述统计。
- 一条逻辑规则在后端展开时，显示仍按用户规则编号汇总；没有绑定到接口时显示未应用，读取失败报告错误，不用 0 代替未知。
- 单独重启控制层会保留正在运行的 VPP 计数。重启 VPP 或替换规则后，按新实例重新计数。检查端到端投递时，在目标端核对实际收包。
- 首次解析邻居可能丢失探测包，计数验证应先确认邻居就绪，再统计实际发送和接收数量。

撤销过滤并提交后，再删除不被其他功能引用的 ACL：

```cfg
interface Ethernet0
 undo traffic-filter inbound
#
undo acl name R22-IN4
undo acl name R22-IN6
#
return
```

```vortexros-cli
commit
```

复查接口绑定及实际双栈业务。长期保存时再执行 `save`。
