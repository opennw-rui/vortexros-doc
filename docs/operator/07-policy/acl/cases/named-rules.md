# 具名 ACL、前缀长度与双栈撤销

## 拓扑与配置条件

![客户端经过 R1 到服务器的双栈网络](interface-statistics.svg)

R1 的两口已接管并处于三层模式。客户端 Ethernet0 使用 198.18.220.2/24、2001:db8:220::2/64，网关分别为 198.18.220.1、2001:db8:220::1。服务器 Ethernet0 使用 198.18.221.2/24、2001:db8:221::2/64，网关为 198.18.221.1、2001:db8:221::1。先确认双栈基础转发正常，再绑定 ACL。

## 两端与路由器配置

客户端和服务器可以使用测试主机。以下是两端的原生 Linux 配置，接口均名为 Ethernet0。地址已经存在时无需重复添加。

客户端：

```sh
ip link set Ethernet0 up
ip address add 198.18.220.2/24 dev Ethernet0
ip -6 address add 2001:db8:220::2/64 dev Ethernet0
ip route add default via 198.18.220.1
ip -6 route add default via 2001:db8:220::1
```

服务器：

```sh
ip link set Ethernet0 up
ip address add 198.18.221.2/24 dev Ethernet0
ip -6 address add 2001:db8:221::2/64 dev Ethernet0
ip route add default via 198.18.221.1
ip -6 route add default via 2001:db8:221::1
```

R1 的 IPv4 测试阶段配置：

```vortexros-config
acl name NAMED4 advance
 rule 10 name PROBE permit icmp source 198.18.220.2 0.0.0.255 destination 198.18.221.2 0 icmp-type echo
#
interface GE0/0/1
 ip address 198.18.220.1 24
 ipv6 enable
 ipv6 address 2001:db8:220::1 64
 traffic-filter inbound acl NAMED4
#
interface GE0/0/2
 ip address 198.18.221.1 24
 ipv6 enable
 ipv6 address 2001:db8:221::1 64
#
return
```

源地址的反掩码 `0.0.0.255` 匹配整个 /24 网段。目的地址的 `0` 匹配单个主机。提交后，客户端向服务器发送 3 个 IPv4 ICMP 请求。

```sh
ping -4 -n -c 3 198.18.221.2
```

## 实测结果与名称修改

```text
<VortexROS> display acl name NAMED4 statistics
Advanced Name ACL NAMED4, 1 rules
ACL's step is 5
Interface traffic-filter statistics (all interfaces and directions)
Rule                    Packets                Bytes
10                            3                  252
```

修改名称，保持其他匹配字段和动作不变：

```cfg
acl name NAMED4 advance
 rule 10 name RENAMED permit icmp source 198.18.220.2 0.0.0.255 destination 198.18.221.2 0 icmp-type echo
#
return
```

提交后实测计数仍为 3 包、252 字节。名称变化未重建实际匹配对象。随后按名称修改动作为 deny，编号仍为 10：

```cfg
acl name NAMED4 advance
 rule name RENAMED deny icmp source 198.18.220.2 0.0.0.255 destination 198.18.221.2 0 icmp-type echo
#
return
```

再次从客户端发送 3 个 IPv4 请求，实测全部被拒绝；IPv6 对照的 3 个请求全部返回。

```text
<VortexROS> display acl name NAMED4
Advanced Name ACL NAMED4, 1 rules
ACL's step is 5
 rule 10 name RENAMED deny icmp source 198.18.220.2 0.0.0.255 destination 198.18.221.2 0 icmp-type 8 0 (3 times matched)
```

按名称撤销规则：

```cfg
acl name NAMED4 advance
 undo rule name RENAMED
#
return
```

提交后空 ACL 未命中，IPv4 的 3 个探测全部返回。解除接口引用后可删除 ACL：

```cfg
interface GE0/0/1
 undo traffic-filter inbound
#
undo acl name NAMED4
#
return
```

## IPv6 阶段

在相同接口地址和客户端、服务器配置下，创建独立 IPv6 ACL 并绑定。此时已经解除上面的 IPv4 ACL。

```cfg
acl name NAMED6 advance
 rule 10 name PROBE permit icmpv6 source 2001:db8:220::2 64 destination 2001:db8:221::2 128 icmp6-type echo
#
interface GE0/0/1
 traffic-filter inbound acl NAMED6
#
return
```

发送 3 个 IPv6 请求后，实际统计如下：

```vortexros-cli
display acl name NAMED6 statistics
```

```text
Advanced IPv6 Name ACL NAMED6, 1 rules
ACL's step is 5
Interface traffic-filter statistics (all interfaces and directions)
Rule                    Packets                Bytes
10                            3                  312
```

重复上面的名称修改、按名称改为 deny、按名称撤销规则及解绑操作。当前版本用 `display acl name NAMED6` 查规则，用 `display acl name NAMED6 statistics` 查计数。上方和下方的 IPv6 回显都保留了采样版本的命令格式。

```vortexros-cli
display acl name NAMED6
```

```text
Advanced IPv6 Name ACL NAMED6, 1 rules
ACL's step is 5
 rule 10 name RENAMED deny icmpv6 source 2001:db8:220::2/64 destination 2001:db8:221::2/128 icmp6-type 128 0 (3 times matched)
```

两轮实测中，IPv6 permit 阶段每次 3 个探测全部返回，deny 阶段全部被拒绝，IPv4 对照保持正常；改名保留计数，撤销规则后恢复转发。两轮都重新创建并删除 ACL，未用空结果代替报文验证。

## 注意事项

修改匹配条件或动作会按实际规则更新并重新起算计数。名称变化不属于匹配条件变化。名称在同一 ACL 中唯一，重复名称被拒绝；本案例的 source 使用网段条件，若只需匹配单个客户端，IPv4 使用 32 或主机反掩码 0，IPv6 使用 128。
