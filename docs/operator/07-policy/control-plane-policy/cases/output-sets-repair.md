# 本机出口策略、集合、限速与规则恢复

## 拓扑与配置条件

![本机出口访问测试服务器](output-sets-repair.svg)

R1 使用 Linux 数据面，Ethernet102 连接服务器 Ethernet0。R1 使用 `192.0.2.1/24` 和 `fd00:200::1/64`。服务器使用 `192.0.2.2`、`192.0.2.3`、`fd00:200::2` 和 `fd00:200::3`，UDP Echo 监听 19090，19091 仅用于演示集合成员。通过独立控制台管理 R1。`output` 处理设备本机发出的报文。

## 完整配置

先在对应 Linux 终端准备地址并开启网卡。以下为 R1 策略 CFG，录入后 `commit`。链尾保留默认 permit；规则中相同维度是 OR，不同维度是 AND。

```vortexros-config
control-plane address-set ip name SERVERS
 address 192.0.2.2
 address 192.0.2.3
#
control-plane address-set ipv6 name SERVERS
 address fd00:200::2
 address fd00:200::3
#
control-plane port-set name SERVICES
 port 19090
 port 19091
#
control-plane policy ip
 chain output
  rule 10 name ECHO
   protocol icmp
   destination address-set name SERVERS
   action permit
   statistic enable
  #
  rule 20 name SERVICE
   protocol tcp
   protocol udp
   destination address-set name SERVERS
   destination port-set name SERVICES
   action permit
   statistic enable
  #
 #
#
control-plane policy ipv6
 chain output
  rule 10 name ECHO
   protocol icmpv6
   destination address-set name SERVERS
   action permit
   statistic enable
  #
  rule 20 name SERVICE
   protocol tcp
   protocol udp
   destination address-set name SERVERS
   destination port-set name SERVICES
   action permit
   statistic enable
  #
 #
#
return
```

**R1 地址准备（Linux Shell）**：

```sh
sudo ip link set Ethernet102 up
sudo ip address add 192.0.2.1/24 dev Ethernet102
sudo ip -6 address add fd00:200::1/64 dev Ethernet102
```

**服务器地址准备**：

```sh
sudo ip link set Ethernet0 up
sudo ip address add 192.0.2.2/24 dev Ethernet0
sudo ip address add 192.0.2.3/24 dev Ethernet0
sudo ip -6 address add fd00:200::2/64 dev Ethernet0
sudo ip -6 address add fd00:200::3/64 dev Ethernet0
```

服务器使用[UDP Echo 程序](udp-echo.go)，在管理终端编译后上传到两端；服务器分别启动两种地址族监听：

```sh
go build -o udp-echo udp-echo.go
./udp-echo server udp4 192.0.2.2:19090
./udp-echo server udp6 '[fd00:200::2]:19090'
```

在 R1 的 Linux 维护终端运行以下客户端命令。46300 是探测请求的源端口。

```sh
./udp-echo client udp4 192.0.2.2:19090 46300 set-pass 2
./udp-echo client udp6 '[fd00:200::2]:19090' 46300 set-pass 2
```

初始规则 20 为 permit，每族均实收两次应答。将规则 20 改为 reject 后，使用新源端口 46301 的请求失败。以下计数展示规则 10 的 ICMP 动作对照，不能用 ICMP 计数替代 UDP 服务结果。

## 动作切换与实测

在各地址族的 output / rule 10 视图，分别配置 `action drop`、`action reject`、`action limit rate 1 kbps burst 64 bytes`、`action permit` 并提交。Drop 静默丢弃，Reject 主动拒绝；本机发包可能在发送阶段直接收到权限错误。限速的超过部分被丢弃，并非排队整形。初始 permit 阶段，集合内两个地址均有应答。

下面列出了各阶段的规则命中计数。对照 UDP Echo 返回结果检查报文是否放行。

### IPv4 drop

```text
<VortexROS> display control-plane policy ip statistics chain output rule 10
Address family: IPv4  Chain: output
Rule: 10  Name: ECHO  Action: drop
Statistics: Enabled

Item                            Packets            Bytes
Matched                               6              504
```

### IPv4 reject

```text
<VortexROS> display control-plane policy ip statistics chain output rule 10
Address family: IPv4  Chain: output
Rule: 10  Name: ECHO  Action: reject
Statistics: Enabled

Item                            Packets            Bytes
Matched                               8              672
```

### IPv4 limit

```text
<VortexROS> display control-plane policy ip statistics chain output rule 10
Address family: IPv4  Chain: output
Rule: 10  Name: ECHO  Action: limit
Statistics: Enabled

Item                            Packets            Bytes
Matched                              20             1680
Within rate                           3              252
Over rate dropped                    17             1428
```

### IPv6 drop

```text
<VortexROS> display control-plane policy ipv6 statistics chain output rule 10
Address family: IPv6  Chain: output
Rule: 10  Name: ECHO  Action: drop
Statistics: Enabled

Item                            Packets            Bytes
Matched                               7              696
```

### IPv6 reject

```text
<VortexROS> display control-plane policy ipv6 statistics chain output rule 10
Address family: IPv6  Chain: output
Rule: 10  Name: ECHO  Action: reject
Statistics: Enabled

Item                            Packets            Bytes
Matched                               9              904
```

### IPv6 limit

```text
<VortexROS> display control-plane policy ipv6 statistics chain output rule 10
Address family: IPv6  Chain: output
Rule: 10  Name: ECHO  Action: limit
Statistics: Enabled

Item                            Packets            Bytes
Matched                              20             2080
Within rate                           2              208
Over rate dropped                    18             1872
```

## 定时恢复与撤销

正常修改应通过 CLI。本例在隔离设备中模拟误删受管 nftables 表，已提交配置保留。定时维护约 32 秒后恢复规则，两种地址族的新 Echo 仍被 rule 10 丢弃；这不是自动撤销错误配置，也不进行外部连通探测。

```text
<VortexROS> display control-plane policy ip statistics chain output rule 10
Address family: IPv4  Chain: output
Rule: 10  Name: ECHO  Action: drop
Statistics: Enabled

Item                            Packets            Bytes
Matched                               2              168
```

```text
<VortexROS> display control-plane policy ipv6 statistics chain output rule 10
Address family: IPv6  Chain: output
Rule: 10  Name: ECHO  Action: drop
Statistics: Enabled

Item                            Packets            Bytes
Matched                               2              208
```

执行 `undo control-plane policy ip`、`undo control-plane policy ipv6` 后提交。两种地址族分别 2 发 2 收，恢复访问。引用的地址集、端口集不会随策略自动删除，确认无其他引用后再删除。计数在规则重建后重新起算。
