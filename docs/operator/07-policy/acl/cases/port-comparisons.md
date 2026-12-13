# TCP/UDP 端口比较与规则统计

## 拓扑与条件

![客户端经过 R1 到达服务器](interface-statistics.svg)

在隔离测试网络中，客户端经过 R1 到服务器。R1 的两个接口均为三层口。客户端以源端口 30000、30001、30002，分别向服务器的 UDP 端口 40000、40001、40002 发送请求，每个源、目的端口组合发送 3 个，共 27 个。服务器提供 UDP 回应服务，测试端能指定源端口并核对响应。

本例显式匹配对应地址族的全部目的地址，以便单独观察端口比较。实际部署按业务指定源或目的地址范围。

## 两端配置

客户端和服务器为测试终端，以下使用其原生 Linux 网络配置。已配置的地址不重复添加。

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
acl name PORTS4 advance
 rule 10 name PORT-MATCH deny udp destination 0.0.0.0 255.255.255.255 destination-port gt 40001
#
interface Ethernet0
 ip address 198.18.220.1 24
 ipv6 enable
 ipv6 address 2001:db8:220::1 64
 traffic-filter inbound acl PORTS4
#
interface Ethernet1
 ip address 198.18.221.1 24
 ipv6 enable
 ipv6 address 2001:db8:221::1 64
#
return
```

应用配置后执行 `commit`。本例依靠未命中继续处理的接口 ACL 语义：规则拒绝匹配报文，其余报文继续转发，不再追加默认拒绝规则。

## IPv4 实测

按上面的端口组合发送 27 个请求，只有目的端口 40002 匹配 `gt 40001`，9 个请求被拒绝；40000 和 40001 的共 18 个请求全部收到响应。实际计数：

```text
<VortexROS> display acl name PORTS4 statistics
Advanced Name ACL PORTS4, 1 rules
ACL's step is 5
Interface traffic-filter statistics (all interfaces and directions)
Rule                    Packets                Bytes
10                            9                  423
```

将同一条规则改为 `lt 40001`，只有 40000 匹配；改为 `neq 40001`，40000 和 40002 都匹配。每次提交后重新发送 27 个请求，匹配条件变化后的统计重新起算。

```cfg
acl name PORTS4 advance
 rule 10 name PORT-MATCH deny udp destination 0.0.0.0 255.255.255.255 destination-port neq 40001
#
return
```

`neq` 的实际统计如下，6 个端口组合的共 18 个请求被拒绝，目的端口 40001 的 9 个请求全部返回：

```text
<VortexROS> display acl name PORTS4 statistics
Advanced Name ACL PORTS4, 1 rules
ACL's step is 5
Interface traffic-filter statistics (all interfaces and directions)
Rule                    Packets                Bytes
10                           18                  846
```

实测也分别将相同比较符用于源端口，确认等于 30001 的报文不属于 `gt 30001` 或 `lt 30001`，且被 `neq 30001` 排除。

## IPv6 与双端口组合

先解除 IPv4 ACL 引用并删除测试对象，再测试 IPv6：

```cfg
interface Ethernet0
 undo traffic-filter inbound
#
undo acl name PORTS4
#
acl name PORTS6 advance
 rule 10 name PORT-MATCH deny udp destination :: 0 source-port neq 30001 destination-port neq 40001
#
interface Ethernet0
 traffic-filter inbound acl PORTS6
#
return
```

源端口和目的端口条件取交集。只有源端口不是 30001，且目的端口不是 40001 的四个组合被拒绝，共 12 个请求。其余 15 个请求全部收到响应。当前版本用 `display acl name PORTS6 statistics` 查询。以下回显保留采样版本的命令格式。

```text
<VortexROS> display acl ipv6 name PORTS6 statistics
Advanced IPv6 Name ACL PORTS6, 1 rules
ACL's step is 5
Interface traffic-filter statistics (all interfaces and directions)
Rule                    Packets                Bytes
10                           12                  804
```

实测完成两轮双栈创建、修改、撤销和重建。每个阶段都以另一地址族的 27 个请求作对照，均全部返回。保存并加载相同配置后，双端口匹配行为保持一致。

## TCP 与 established

使用同样的源、目的端口组合提供 TCP 回应服务，每个组合建立三次独立连接。先撤销前面的 IPv6 ACL，再配置：

```cfg
interface Ethernet0
 undo traffic-filter inbound
#
undo acl name PORTS6
#
acl name TCPPORTS4 advance
 rule 10 name CONNECT deny tcp destination 0.0.0.0 255.255.255.255 source-port neq 30001 destination-port neq 40001
#
interface Ethernet0
 traffic-filter inbound acl TCPPORTS4
#
return
```

提交后，四个匹配组合的 12 次连接均无法建立，其余五个组合的 15 次连接全部收到回应。此时统计实际为：

```text
<VortexROS> display acl name TCPPORTS4 statistics
Advanced Name ACL TCPPORTS4, 1 rules
ACL's step is 5
Interface traffic-filter statistics (all interfaces and directions)
Rule                    Packets                Bytes
10                           12                  720
```

将该规则改为只匹配 ACK 或 RST：

```cfg
acl name TCPPORTS4 advance
 rule 10 name CONNECT deny tcp destination 0.0.0.0 255.255.255.255 source-port neq 30001 destination-port neq 40001 tcp-flag established
#
return
```

提交后，所有组合的 SYN 均可通过，客户端能发起连接；四个匹配组合的数据无法完成回应，其余组合正常。对应实测节选：

```text
<VortexROS> display acl name TCPPORTS4 statistics
Advanced Name ACL TCPPORTS4, 1 rules
ACL's step is 5
Interface traffic-filter statistics (all interfaces and directions)
Rule                    Packets                Bytes
10                           36                 2112
```

计数以报文为单位，包含匹配的 ACK、RST 和数据报文。IPv6 使用 `acl name TCPPORTS6 advance` 创建 ACL，规则用 `deny tcp destination :: 0`，沿用相同的端口条件。允许和拒绝的实测结果与 IPv4 一致。保存、加载后结果相同。`established` 匹配 TCP 标志，有状态过滤使用连接跟踪。

## 撤销与注意事项

```cfg
interface Ethernet0
 undo traffic-filter inbound
#
undo acl name TCPPORTS4
#
return
```

提交后两种地址族的请求均恢复正常。IPv6 阶段对应删除 `acl name TCPPORTS6`。`gt`、`lt` 是严格比较，`range` 包含两端；不要将 `gt 40001` 理解为包含 40001。`neq` 仍是一条逻辑规则，其两侧范围的命中数在同一编号下汇总。
