# 双栈连接状态放行与链首优先级

## 拓扑与配置条件

![PC-C、R2 与 PC-S 的实际接口互联](conntrack-established-related.svg)

使用前在设备帮助中确认本例所需命令可用。R2 为 VortexROS，策略作用于 Linux 原生网络；Ethernet101/102 是 Linux 虚拟以太网端口。本例不验证 VPP 转发或物理接管。管理员从独立 Console 配置。

PC-C 和 PC-S 是独立 Linux 终端。下面使用两个 Linux 网络命名空间部署这两个终端，完整建立与图中相同的连接和双栈路由；已有等效接线时按实际接口配置对应地址。使用前确认这些示例接口、命名空间与地址未被其他业务使用。

在 R2 `run bash` 后以管理员权限初始化本例网络：

```sh
ip netns add cppnat-client
ip netns add cppnat-server
ip link add Ethernet101 type veth peer name cpclient
ip link add Ethernet102 type veth peer name cpserver
ip link set cpclient netns cppnat-client
ip link set cpserver netns cppnat-server
ip -n cppnat-client link set cpclient name Ethernet0
ip -n cppnat-server link set cpserver name Ethernet0
ip link set Ethernet101 up
ip link set Ethernet102 up
ip addr add 198.18.200.1/24 dev Ethernet101
ip addr add 192.0.2.1/24 dev Ethernet102
ip addr add 192.0.2.77/24 dev Ethernet102
ip -6 addr add fd00:100::1/64 dev Ethernet101 nodad
ip -6 addr add fd00:200::1/64 dev Ethernet102 nodad
ip -6 addr add fd00:200::77/64 dev Ethernet102 nodad
ip addr add 198.51.100.100/32 dev lo
ip -6 addr add fd00:300::100/128 dev lo nodad
for ns in cppnat-client cppnat-server; do
    ip -n "$ns" link set lo up
    ip -n "$ns" link set Ethernet0 up
done
ip -n cppnat-client addr add 198.18.200.2/24 dev Ethernet0
ip -n cppnat-client -6 addr add fd00:100::2/64 dev Ethernet0 nodad
ip -n cppnat-client route add default via 198.18.200.1
ip -n cppnat-client -6 route add default via fd00:100::1
ip -n cppnat-server addr add 192.0.2.2/24 dev Ethernet0
ip -n cppnat-server -6 addr add fd00:200::2/64 dev Ethernet0 nodad
ip -n cppnat-server route add default via 192.0.2.1
ip -n cppnat-server -6 route add default via fd00:200::1
sysctl -w net.ipv4.ip_forward=1 net.ipv6.conf.all.forwarding=1
```

PC-S 的 TCP 服务：

```sh
sudo ip netns exec cppnat-server iperf3 -s -p 19090
```

以下策略以 CFG 形式给出，按缩进逐层录入，`#` 是分节符。各阶段修改后执行 `commit`，全部验证后再 `save`。不将局部修改片段作为整机配置文件直接加载。

## 初始完整策略

先允许建立服务连接，准备下文的已有连接与新连接对照。

```vortexros-config
control-plane policy ip
 chain forward
  rule 10 name SERVICE
   protocol udp
   protocol tcp
   destination-port 19090
   action permit
   statistic enable
  #
  rule 20 name SERVICE-RETURN
   protocol udp
   protocol tcp
   source-port 19090
   action permit
  #
  rule 30 name RELATED-ERROR
   protocol icmp
   action conntrack permit
   statistic enable
  #
  rule 40 name UDP-CLOSED
   protocol udp
   destination-port 19091
   action permit
  #
  default-action drop
 #
#
control-plane policy ipv6
 chain forward
  rule 10 name SERVICE
   protocol udp
   protocol tcp
   destination-port 19090
   action permit
   statistic enable
  #
  rule 20 name SERVICE-RETURN
   protocol udp
   protocol tcp
   source-port 19090
   action permit
  #
  rule 30 name RELATED-ERROR
   protocol icmpv6
   action conntrack permit
   statistic enable
  #
  rule 40 name UDP-CLOSED
   protocol udp
   destination-port 19091
   action permit
  #
  default-action drop
 #
#
return
```

## 已有 TCP 与新连接

PC-C 分别执行，两个地址族依次验证。

```sh
sudo ip netns exec cppnat-client iperf3 -c 192.0.2.2 -p 19090 -t 15 -b 1M -J
sudo ip netns exec cppnat-client iperf3 -c fd00:200::2 -p 19090 -t 15 -b 1M -J
```

每次在连接已经建立、流量仍持续时，将相应地址族 forward 的 rule 10 改为 `action conntrack permit` 并提交。已有流继续，新 TCP 连接用 `--connect-timeout 1500` 实测超时。下面摘取本次已有流的 `end.sum_received` 及新连接错误，均为真实 JSON 字段。

**IPv4：限制新连接后的查询**

```json
{
  "error": "unable to connect to server - server may have stopped running or use a different port, firewall issue, etc.: Connection timed out"
}
```

**IPv4：限制新连接后的查询**

```json
{
  "end": {
    "sum_received": {
      "start": 0,
      "end": 15.00226,
      "seconds": 15.00226,
      "bytes": 1966080,
      "bits_per_second": 1048418.0383488887,
      "sender": true
    }
  }
}
```

**IPv6：限制新连接后的查询**

```json
{
  "error": "unable to connect to server - server may have stopped running or use a different port, firewall issue, etc.: Connection timed out"
}
```

**IPv6：限制新连接后的查询**

```json
{
  "end": {
    "sum_received": {
      "start": 0,
      "end": 15.002277,
      "seconds": 15.002277,
      "bytes": 1966080,
      "bits_per_second": 1048416.8503221212,
      "sender": true
    }
  }
}
```

## RELATED 与链首放行

本次向未监听的 UDP/19091 发送数据，服务器返回 ICMP/ICMPv6 端口不可达。rule 30 为 conntrack permit 时客户端实际收到 connection refused；改为 drop 后超时，恢复后再次收到错误反馈。以下查询对应原始采样，不把超时对照写成成功。

链首放行阶段另外加入 rule 1 丢弃 UDP 服务回包、rule 2 丢弃 ICMP/ICMPv6，再在链视图启用 `default-action conntrack permit`。状态放行在它们之前执行，TCP/UDP 回程和相关错误均通过；使用 `undo default-action conntrack permit` 后，这两条 drop 生效。

切换 `default-action permit` 与 `default-action drop` 时，Conntrack 开关仍保持 Enabled。保存并独立重启控制服务、重新登录后，开关、链尾及实际双栈业务均保持。

## Display 实测结果

以下为上述阶段的设备原始回显。计数是采样时的累计值，包含变更前未清零的数据；端口和流量数量不同会改变数值。

**IPv4：限制新连接后的查询**

```text
<VortexROS> display control-plane policy ip statistics chain forward rule 10
Address family: IPv4  Chain: forward
Rule: 10  Name: SERVICE  Action: conntrack permit
Statistics: Enabled

Item                            Packets            Bytes
Matched                             142          1973986
```

**IPv4：关联错误报文**

```text
<VortexROS> display control-plane policy ip statistics chain forward rule 30
Address family: IPv4  Chain: forward
Rule: 30  Name: RELATED-ERROR  Action: conntrack permit
Statistics: Enabled

Item                            Packets            Bytes
Matched                               1               71
```

**IPv4：链首状态放行**

```text
<VortexROS> display control-plane policy ip chain forward
Established/related: Permit before numbered rules
Rule         Name                             Action                                           Statistics
1            BLOCK-RETURN                     drop                                             Disabled
2            BLOCK-ERROR                      drop                                             Disabled
10           SERVICE                          permit                                           Enabled
20           SERVICE-RETURN                   permit                                           Disabled
30           RELATED-ERROR                    conntrack permit                                 Enabled
40           UDP-CLOSED                       permit                                           Disabled
```

**IPv6：限制新连接后的查询**

```text
<VortexROS> display control-plane policy ipv6 statistics chain forward rule 10
Address family: IPv6  Chain: forward
Rule: 10  Name: SERVICE  Action: conntrack permit
Statistics: Enabled

Item                            Packets            Bytes
Matched                             137          1976479
```

**IPv6：关联错误报文**

```text
<VortexROS> display control-plane policy ipv6 statistics chain forward rule 30
Address family: IPv6  Chain: forward
Rule: 30  Name: RELATED-ERROR  Action: conntrack permit
Statistics: Enabled

Item                            Packets            Bytes
Matched                               1              113
```

**IPv6：链首状态放行**

```text
<VortexROS> display control-plane policy ipv6 chain forward
Established/related: Permit before numbered rules
Rule         Name                             Action                                           Statistics
1            BLOCK-RETURN                     drop                                             Disabled
2            BLOCK-ERROR                      drop                                             Disabled
10           SERVICE                          permit                                           Enabled
20           SERVICE-RETURN                   permit                                           Disabled
30           RELATED-ERROR                    conntrack permit                                 Enabled
40           UDP-CLOSED                       permit                                           Disabled
```

**保存并重启控制服务后**

```text
<VortexROS> display control-plane policy ip chain forward
Established/related: Permit before numbered rules
Rule         Name                             Action                                           Statistics
1            BLOCK-RETURN                     drop                                             Disabled
2            BLOCK-ERROR                      drop                                             Disabled
10           SERVICE                          permit                                           Enabled
20           SERVICE-RETURN                   permit                                           Disabled
30           RELATED-ERROR                    conntrack permit                                 Enabled
40           UDP-CLOSED                       permit                                           Disabled
```

**保存并重启控制服务后**

```text
<VortexROS> display control-plane policy ipv6 chain forward
Established/related: Permit before numbered rules
Rule         Name                             Action                                           Statistics
1            BLOCK-RETURN                     drop                                             Disabled
2            BLOCK-ERROR                      drop                                             Disabled
10           SERVICE                          permit                                           Enabled
20           SERVICE-RETURN                   permit                                           Disabled
30           RELATED-ERROR                    conntrack permit                                 Enabled
40           UDP-CLOSED                       permit                                           Disabled
```

## 撤销与注意事项

规则动作与链首开关各有独立用途。链首状态放行会绕过后续 drop、limit 及对应计数；需要对已有流量继续检查时，应使用编号规则并关闭链首放行。完整撤销本例时，分别删除两族策略中的实验规则并恢复原链尾。

结束隔离案例后停止端点服务，删除本例的两个网络命名空间、Ethernet101/102 及 lo 上的示例地址，并恢复原来的 Linux 转发设置。不要在承载其他业务的系统上直接复制清理操作。
