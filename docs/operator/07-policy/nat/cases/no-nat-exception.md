---
nav_title: No-NAT 例外与普通 PAT 共存
---

# No-NAT 例外与普通 PAT 共存

## 拓扑与配置条件

![No-NAT 例外与普通 PAT 共存的设备互联](no-nat-exception.svg)

访问 198.51.100.2 时保留原始源地址，访问 198.51.100.3 时使用接口地址 PAT。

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
 rule 10
  destination address 198.51.100.2
  protocol tcp
  action no-nat
 rule 20
  source address 192.0.2.0/24
  protocol tcp
  action snat pat interface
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
sudo ip address add 198.51.100.3/24 dev Ethernet0
```

在 PC-B 启动 `iperf3 -s -p 5201`，PC-A 执行 `iperf3 -c 198.51.100.2 -p 5201 -t 1 -J`。另在 PC-B 用 `sudo tcpdump -i Ethernet0 -nn "tcp port 5201"` 核对线上实际地址和端口。

再将客户端目标改为 `198.51.100.3`，建立第二个新连接，核对普通 PAT 与例外的差别。

## Display 与业务实测结果

以下为上述配置在当前版本上的实际采样。动态端口、计数和剩余时间会变化；静态 NAT 和 No-NAT 不要求活动转换会话。

**PC-B 报文节选**

```text
reading from file /tmp/audit-no-nat.pcap, link-type EN10MB (Ethernet), snapshot length 128
15:29:21.071891 IP 192.0.2.2.38682 > 198.51.100.2.5201: Flags [S], seq 342599206, win 64240, options [mss 1460,sackOK,TS val 807542462 ecr 0,nop,wscale 9], length 0
15:29:21.072013 IP 198.51.100.2.5201 > 192.0.2.2.38682: Flags [S.], seq 3288574117, ack 342599207, win 65160, options [mss 1460,sackOK,TS val 4030477502 ecr 807542462,nop,wscale 9], length 0
15:29:21.072866 IP 192.0.2.2.38682 > 198.51.100.2.5201: Flags [.], ack 1, win 126, options [nop,nop,TS val 807542463 ecr 4030477502], length 0
15:29:21.072867 IP 192.0.2.2.38682 > 198.51.100.2.5201: Flags [P.], seq 1:38, ack 1, win 126, options [nop,nop,TS val 807542463 ecr 4030477502], length 37
15:29:21.072913 IP 198.51.100.2.5201 > 192.0.2.2.38682: Flags [.], ack 38, win 128, options [nop,nop,TS val 4030477502 ecr 807542463], length 0
15:29:21.073090 IP 198.51.100.2.5201 > 192.0.2.2.38682: Flags [P.], seq 1:2, ack 38, win 128, options [nop,nop,TS val 4030477503 ecr 807542463], length 1
15:29:21.073640 IP 192.0.2.2.38682 > 198.51.100.2.5201: Flags [.], ack 2, win 126, options [nop,nop,TS val 807542464 ecr 4030477503], length 0
15:29:21.073641 IP 192.0.2.2.38682 > 198.51.100.2.5201: Flags [P.], seq 38:42, ack 2, win 126, options [nop,nop,TS val 807542464 ecr 4030477503], length 4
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
2169947512  10    10        policy      55324    82954116
2169947512  20    20        policy      0        0
-------------------------------------------------------------------------------
```

**R1**

```text
<VortexROS> display nat-policy sessions
NAT policy sessions
Total: 2  TCP:2  UDP:0  ICMP:0  SCTP:0  Other:0
Scope: active stateful NAT translations; no-NAT and static NAT are stateless and are not listed
Session packet/byte statistics: disabled

Session 1  TCP(6) ESTABLISHED  Worker:1  Core:2  Expires:4.057s  Packets:--  Bytes:--
    Ethernet1/outbound  FIB:0 -> FIB:0  Policy:INTERNET(2169947512)/20  Action:SNAT-PAT
    192.0.2.2:39870 -> 198.51.100.3:5201  =>  198.51.100.1:38079 -> 198.51.100.3:5201

Session 2  TCP(6) ESTABLISHED  Worker:1  Core:2  Expires:4.047s  Packets:--  Bytes:--
    Ethernet1/outbound  FIB:0 -> FIB:0  Policy:INTERNET(2169947512)/20  Action:SNAT-PAT
    192.0.2.2:39874 -> 198.51.100.3:5201  =>  198.51.100.1:21404 -> 198.51.100.3:5201
```

该连接在接收端实际收到 **79953920 字节**。另一个目标 `198.51.100.3` 收到 **88080384 字节**，会话中的转换源应为出口地址。

## 撤销与注意事项

先在绑定接口视图执行对应 `undo nat-policy NAME inbound` 或 `outbound` 并提交，再复查新建连接和接收端报文。需要删除策略和地址池时先解除引用。已有连接可能沿用先前映射，不用其存活状态代替新连接的撤销验证。本页上述采样是配置生效阶段；撤销步骤是操作指导，不冒充已采集的撤销结果。
