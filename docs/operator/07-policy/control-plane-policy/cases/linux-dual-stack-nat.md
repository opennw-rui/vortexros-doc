# Linux 双栈 SNAT、masquerade 与 DNAT

## 拓扑与配置条件

![PC-C、R2 与 PC-S 的实际接口互联](linux-dual-stack-nat.svg)

R2 为 VortexROS，策略作用于 Linux 原生网络；Ethernet11/12 是 Linux 虚拟以太网端口。本例不验证 VPP 转发或物理接管。管理员从独立 Console 配置。

PC-C 和 PC-S 是独立 Linux 终端。下面使用两个 Linux 网络命名空间部署这两个终端，完整建立与图中相同的连接和双栈路由；已有等效接线时按实际接口配置对应地址。使用前确认这些示例接口、命名空间与地址未被其他业务使用。

在 R2 `run bash` 后以管理员权限初始化本例网络：

```sh
ip netns add cppnat-client
ip netns add cppnat-server
ip link add Ethernet11 type veth peer name cpclient
ip link add Ethernet12 type veth peer name cpserver
ip link set cpclient netns cppnat-client
ip link set cpserver netns cppnat-server
ip -n cppnat-client link set cpclient name Ethernet0
ip -n cppnat-server link set cpserver name Ethernet0
ip link set Ethernet11 up
ip link set Ethernet12 up
ip addr add 198.18.200.1/24 dev Ethernet11
ip addr add 192.0.2.1/24 dev Ethernet12
ip addr add 192.0.2.77/24 dev Ethernet12
ip -6 addr add fd00:100::1/64 dev Ethernet11 nodad
ip -6 addr add fd00:200::1/64 dev Ethernet12 nodad
ip -6 addr add fd00:200::77/64 dev Ethernet12 nodad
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

先录入下方的初始策略。后续按相应视图追加或撤销配置，每次修改后执行 `commit`，全部验证后执行 `save`。

## 显式 SNAT 与 masquerade

```vortexros-config
control-plane policy ip
 chain forward
  rule 90 name KEEP-FILTER
   protocol udp
   destination port 19090
   action permit
   statistic enable
  #
 #
 chain postrouting
  rule 10 name OUTBOUND
   source address 198.18.200.0 24
   interface linux Ethernet12
   action snat 192.0.2.77
   statistic enable
  #
 #
#
control-plane policy ipv6
 chain forward
  rule 90 name KEEP-FILTER
   protocol udp
   destination port 19090
   action permit
   statistic enable
  #
 #
 chain postrouting
  rule 10 name OUTBOUND
   source address fd00:100:: 64
   interface linux Ethernet12
   action snat fd00:200::77
   statistic enable
  #
 #
#
return
```

PC-C 依次运行以下 TCP 探测。实测还以 UDP 回显流核对服务端看到的源地址，确认是指定地址。

```sh
sudo ip netns exec cppnat-client iperf3 -c 192.0.2.2 -p 19090 -t 1 -b 1M -J
sudo ip netns exec cppnat-client iperf3 -c fd00:200::2 -p 19090 -t 1 -b 1M -J
```

随后将两族 postrouting 的 rule 10 改为 `action snat masquerade` 并提交，用新连接验证。IPv6 选源按 Linux 实际结果核对，不能假定始终选择 ::1。下面是原始 `end.sum_received` 字段节选。

**指定地址 SNAT**

```json
{
  "end": {
    "sum_received": {
      "start": 0,
      "end": 1.00233,
      "seconds": 1.00233,
      "bytes": 131072,
      "bits_per_second": 1046138.4973012881,
      "sender": true
    }
  }
}
```

**指定地址 SNAT**

```json
{
  "end": {
    "sum_received": {
      "start": 0,
      "end": 1.002035,
      "seconds": 1.002035,
      "bytes": 131072,
      "bits_per_second": 1046446.48141033,
      "sender": true
    }
  }
}
```

**masquerade**

```json
{
  "end": {
    "sum_received": {
      "start": 0,
      "end": 1.00203,
      "seconds": 1.00203,
      "bytes": 131072,
      "bits_per_second": 1046451.7030428231,
      "sender": true
    }
  }
}
```

**masquerade**

```json
{
  "end": {
    "sum_received": {
      "start": 0,
      "end": 1.00204,
      "seconds": 1.00204,
      "bytes": 131072,
      "bits_per_second": 1046441.2598299469,
      "sender": true
    }
  }
}
```

## DNAT 发布与独立过滤

先在两族 postrouting 视图 `undo rule 10` 并提交，结束新连接的源转换。已有 UDP 五元组继续保留原映射，新源端口不再转换。然后配置发布规则：

```vortexros-config
control-plane policy ip
 chain prerouting
  rule 10 name PUBLISH
   protocol udp
   protocol tcp
   destination address 198.51.100.100
   destination port 19090
   action dnat 192.0.2.2
   statistic enable
  #
 #
#
control-plane policy ipv6
 chain prerouting
  rule 10 name PUBLISH
   protocol udp
   protocol tcp
   destination address fd00:300::100
   destination port 19090
   action dnat fd00:200::2
   statistic enable
  #
 #
#
return
```

PC-C 改用 198.51.100.100 或 fd00:300::100 访问 TCP/19090。本次两族均接收到服务数据。另在 forward 增加匹配转换后目标地址的 rule 5/drop，实测请求被拒绝；撤销 rule 5 后恢复。prerouting 的 rule 1/permit 可排除转换，撤销后重新发布。每一步使用新的连接验证。

## Display 实测结果

以下为实测阶段的设备原始回显，保留当时软件版本的命令与字段。配置时使用本页步骤中的当前语法。计数是采样时的累计值，包含变更前未清零的数据；端口和流量数量不同会改变数值。

**指定地址 SNAT**

```text
<VortexROS> display control-plane policy ip statistics chain postrouting rule 10
Address family: IPv4  Chain: postrouting
Rule: 10  Name: OUTBOUND  Action: snat 192.0.2.77
Statistics: Enabled
Counter scope: first packet of each new connection

Item                            Packets            Bytes
Matched                               3              164
```

**指定地址 SNAT**

```text
<VortexROS> display control-plane policy ip statistics chain forward rule 90
Address family: IPv4  Chain: forward
Rule: 90  Name: KEEP-FILTER  Action: permit
Statistics: Enabled

Item                            Packets            Bytes
Matched                               5              220
```

**指定地址 SNAT**

```text
<VortexROS> display control-plane policy ipv6 statistics chain postrouting rule 10
Address family: IPv6  Chain: postrouting
Rule: 10  Name: OUTBOUND  Action: snat fd00:200::77
Statistics: Enabled
Counter scope: first packet of each new connection

Item                            Packets            Bytes
Matched                               3              226
```

**指定地址 SNAT**

```text
<VortexROS> display control-plane policy ipv6 statistics chain forward rule 90
Address family: IPv6  Chain: forward
Rule: 90  Name: KEEP-FILTER  Action: permit
Statistics: Enabled

Item                            Packets            Bytes
Matched                               5              330
```

**目的地址转换**

```text
<VortexROS> display control-plane policy ip statistics chain prerouting rule 10
Address family: IPv4  Chain: prerouting
Rule: 10  Name: PUBLISH  Action: dnat 192.0.2.2
Statistics: Enabled
Counter scope: first packet of each new connection

Item                            Packets            Bytes
Matched                               3              155
```

**目的地址转换**

```text
<VortexROS> display control-plane policy ipv6 statistics chain prerouting rule 10
Address family: IPv6  Chain: prerouting
Rule: 10  Name: PUBLISH  Action: dnat fd00:200::2
Statistics: Enabled
Counter scope: first packet of each new connection

Item                            Packets            Bytes
Matched                               3              217
```

**独立的转发过滤**

```text
<VortexROS> display control-plane policy ip statistics chain forward rule 5
Address family: IPv4  Chain: forward
Rule: 5  Name: BLOCK  Action: drop
Statistics: Enabled

Item                            Packets            Bytes
Matched                               1               49
```

**独立的转发过滤**

```text
<VortexROS> display control-plane policy ipv6 statistics chain forward rule 5
Address family: IPv6  Chain: forward
Rule: 5  Name: BLOCK  Action: drop
Statistics: Enabled

Item                            Packets            Bytes
Matched                               1               71
```

**重启控制服务并重新登录后**

```text
<VortexROS> display control-plane policy ip chain prerouting rule 10
Address family      : IPv4
Chain               : prerouting
Rule                : 10
Name                : PUBLISH
  protocol tcp
  protocol udp
  destination 198.51.100.100/32
  destination-port 19090
Action              : dnat 192.0.2.2
Statistics          : Enabled
```

**重启控制服务并重新登录后**

```text
<VortexROS> display control-plane policy ipv6 chain prerouting rule 10
Address family      : IPv6
Chain               : prerouting
Rule                : 10
Name                : PUBLISH
  protocol tcp
  protocol udp
  destination fd00:300::100/128
  destination-port 19090
Action              : dnat fd00:200::2
Statistics          : Enabled
```

`display control-plane policy` 在 `Default` 后列出 `Conntrack`。`Enabled` 表示链首允许已建立连接及其相关流量，`-` 表示该链不适用。

**按上述规则配置后的链状态**

```text
<VortexROS> display control-plane policy
Family   Chain        Status        Default         Conntrack     Rules Statistics
IPv4     input        Inactive      Permit          Disabled          0          0
IPv4     forward      Active        Permit          Disabled          1          1
IPv4     output       Inactive      Permit          Disabled          0          0
IPv4     prerouting   Active        No translation  -                 1          1
IPv4     postrouting  Active        No translation  -                 0          0
IPv6     input        Inactive      Permit          Disabled          0          0
IPv6     forward      Active        Permit          Disabled          1          1
IPv6     output       Inactive      Permit          Disabled          0          0
IPv6     prerouting   Active        No translation  -                 1          1
IPv6     postrouting  Active        No translation  -                 0          0
Link     ingress      Inactive      Permit          -                 0          0
Link     egress       Inactive      Permit          -                 0          0
```

**重启控制服务并重新登录后**

```text
<VortexROS> display health
Health state              : ready
Running/Actual generation : 1/1
Reconcile state           : in-sync
VPP API state             : disconnected
Interface dataplane owner : linux
Takeover phase            : ready
Active alarms             : 0
Foundation recovery       : ready
Routing recovery          : ready
Services recovery         : ready
```

## 撤销与注意事项

NAT 只匹配新连接首包；已有连接、源端口与返回路径要单独核对。规则撤销不会清空其他会话；显式撤销 NAT 链则可能停止已有转换。NAT 不自动放行 forward。完整撤销时删除对应规则，确认不再需要已有映射后再移除空 NAT 链。

结束隔离案例后停止端点服务，删除本例的两个网络命名空间、Ethernet11/12 及 lo 上的示例地址，并恢复原来的 Linux 转发设置。不要在承载其他业务的系统上直接复制清理操作。
