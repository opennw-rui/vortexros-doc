---
nav_title: 静态前缀 NAT 的正反向转换
---

# 静态前缀 NAT 的正反向转换

## 拓扑与配置条件

![静态前缀 NAT 的正反向转换的设备互联](static-prefix.svg)

把 192.0.2.0/24 映射为 203.0.114.0/24；192.0.2.2 对应 203.0.114.2。

R1 使用已安装当前版本的 DPDK 三层业务接口。PC-A、PC-B 是两个独立 Linux 网络端点，接线和地址按图配置，网卡名替换成实际值。使用独立管理入口。

## 完整配置

**R1**：按 CFG 缩进及 `#` 录入配置，在系统视图执行 `commit`，验证后再 `save`。

```vortexros-config
interface Ethernet0
 ip address 192.0.2.1 255.255.255.0
#
interface Ethernet1
 ip address 198.51.100.1 255.255.255.0
#
nat-policy name INTERNET
 statistic enable
 rule 100
  priority 100
  source address 192.0.2.0/24
  action static-nat 203.0.114.0/24
#
interface Ethernet1
 nat-policy INTERNET outbound
#
return
```

**PC-A**

```sh
sudo ip link set Ethernet0 up
sudo ip address add 192.0.2.2/24 dev Ethernet0
sudo ip route replace default via 192.0.2.1
```

**PC-B**

```sh
sudo ip link set Ethernet0 up
sudo ip address add 198.51.100.2/24 dev Ethernet0
sudo ip route replace default via 198.51.100.1
sudo ip route replace 203.0.114.0/24 via 198.51.100.1
```

在 PC-B 启动 `iperf3 -s -p 5201`，PC-A 执行 `iperf3 -c 198.51.100.2 -p 5201 -t 1 -J`。另在 PC-B 用 `sudo tcpdump -i Ethernet0 -nn "tcp port 5201"` 核对线上实际地址和端口。

## Display 与业务实测结果

以下为上述配置在当前版本上的实际采样。动态端口、计数和剩余时间会变化；静态 NAT 和 No-NAT 不要求活动转换会话。

**PC-B 报文节选**

```text
reading from file /tmp/audit-static-nat.pcap, link-type EN10MB (Ethernet), snapshot length 128
15:29:38.476830 IP 203.0.114.2.33336 > 198.51.100.2.5201: Flags [S], seq 607868217, win 64240, options [mss 1460,sackOK,TS val 209515381 ecr 0,nop,wscale 9], length 0
15:29:38.476868 IP 198.51.100.2.5201 > 203.0.114.2.33336: Flags [S.], seq 4197545665, ack 607868218, win 65160, options [mss 1460,sackOK,TS val 1647223642 ecr 209515381,nop,wscale 9], length 0
15:29:38.477628 IP 203.0.114.2.33336 > 198.51.100.2.5201: Flags [.], ack 1, win 126, options [nop,nop,TS val 209515382 ecr 1647223642], length 0
15:29:38.477629 IP 203.0.114.2.33336 > 198.51.100.2.5201: Flags [P.], seq 1:38, ack 1, win 126, options [nop,nop,TS val 209515382 ecr 1647223642], length 37
15:29:38.477750 IP 198.51.100.2.5201 > 203.0.114.2.33336: Flags [.], ack 38, win 128, options [nop,nop,TS val 1647223643 ecr 209515382], length 0
15:29:38.477819 IP 198.51.100.2.5201 > 203.0.114.2.33336: Flags [P.], seq 1:2, ack 38, win 128, options [nop,nop,TS val 1647223643 ecr 209515382], length 1
15:29:38.478302 IP 203.0.114.2.33336 > 198.51.100.2.5201: Flags [.], ack 2, win 126, options [nop,nop,TS val 209515383 ecr 1647223643], length 0
15:29:38.478303 IP 203.0.114.2.33336 > 198.51.100.2.5201: Flags [P.], seq 38:42, ack 2, win 126, options [nop,nop,TS val 209515383 ecr 1647223643], length 4
```

**R1**

```text
<VortexROS> display nat-policy configuration
Setting                         Value
-------------------------------------------------------------------------------
Hairpin NAT                     disabled
Session packet/byte statistics  disabled
UDP timeout                     300s
TCP established timeout         7440s
TCP transitory timeout          240s
ICMP timeout                    60s
Other timeout                   120s
TCP close timeout               5s
Sessions per worker             100000
Interface PAT range             10000-65535
LRU refresh                     250ms
Expire check                    50ms
Session cache                   16384/4-way
Verdict cache                   16384/4-way
Frame queue elements            256
-------------------------------------------------------------------------------
```

**R1**

```text
<VortexROS> display nat-policy sessions
NAT policy sessions
Total: 0  TCP:0  UDP:0  ICMP:0  SCTP:0  Other:0
Scope: active stateful NAT translations; no-NAT and static NAT are stateless and are not listed
Session packet/byte statistics: disabled
```

**R1**

```text
<VortexROS> display nat-policy statistics
Policy      Rule  Priority  Statistics  Packets  Bytes
-------------------------------------------------------------------------------
2169947512  100   100       policy      60414    83928965
-------------------------------------------------------------------------------
```

该连接在接收端实际收到 **80084992 字节**。

## 撤销与注意事项

先在绑定接口视图执行对应 `undo nat-policy NAME inbound` 或 `outbound` 并提交，再复查新建连接和接收端报文。需要删除策略和地址池时先解除引用。已有连接可能沿用先前映射，不用其存活状态代替新连接的撤销验证。本页上述采样是配置生效阶段；撤销步骤是操作指导，不冒充已采集的撤销结果。

未写 protocol 的规则按默认不限制协议处理，等效于 protocol any。
