---
nav_title: 地址池源 NAT 保留端口
---

# 地址池源 NAT 保留端口

## 拓扑与配置条件

![地址池源 NAT 保留端口的设备互联](source-no-pat.svg)

请求从 192.0.2.2 发往服务器，源地址转换为 203.0.113.10，传输层源端口保持。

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
nat-policy address-pool name PUBLIC
 address 203.0.113.10
#
nat-policy name INTERNET
 statistic enable
 rule 10
  source address 192.0.2.0/24
  protocol tcp
  action snat no-pat address-pool PUBLIC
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
sudo ip route replace 203.0.113.10/32 via 198.51.100.1
```

在 PC-B 启动 `iperf3 -s -p 5201`，PC-A 执行 `iperf3 -c 198.51.100.2 -p 5201 -t 1 -J`。另在 PC-B 用 `sudo tcpdump -i Ethernet0 -nn "tcp port 5201"` 核对线上实际地址和端口。

## Display 与业务实测结果

以下为上述配置在当前版本上的实际采样。动态端口、计数和剩余时间会变化；静态 NAT 和 No-NAT 不要求活动转换会话。

**PC-B 报文节选**

```text
reading from file /tmp/audit-snat-no-pat.pcap, link-type EN10MB (Ethernet), snapshot length 128
15:29:06.446515 IP 203.0.113.10.37982 > 198.51.100.2.5201: Flags [S], seq 4043373947, win 64240, options [mss 1460,sackOK,TS val 3281715775 ecr 0,nop,wscale 9], length 0
15:29:06.446631 IP 198.51.100.2.5201 > 203.0.113.10.37982: Flags [S.], seq 3700295781, ack 4043373948, win 65160, options [mss 1460,sackOK,TS val 254192501 ecr 3281715775,nop,wscale 9], length 0
15:29:07.457075 IP 198.51.100.2.5201 > 203.0.113.10.37982: Flags [S.], seq 3700295781, ack 4043373948, win 65160, options [mss 1460,sackOK,TS val 254193512 ecr 3281715775,nop,wscale 9], length 0
15:29:07.457473 IP 203.0.113.10.37982 > 198.51.100.2.5201: Flags [S], seq 4043373947, win 64240, options [mss 1460,sackOK,TS val 3281716799 ecr 0,nop,wscale 9], length 0
15:29:07.457506 IP 198.51.100.2.5201 > 203.0.113.10.37982: Flags [S.], seq 3700295781, ack 4043373948, win 65160, options [mss 1460,sackOK,TS val 254193512 ecr 3281715775,nop,wscale 9], length 0
15:29:07.457731 IP 203.0.113.10.37982 > 198.51.100.2.5201: Flags [.], ack 1, win 126, options [nop,nop,TS val 3281716799 ecr 254193512], length 0
15:29:07.457789 IP 203.0.113.10.37982 > 198.51.100.2.5201: Flags [P.], seq 1:38, ack 1, win 126, options [nop,nop,TS val 3281716799 ecr 254193512], length 37
15:29:07.457798 IP 198.51.100.2.5201 > 203.0.113.10.37982: Flags [.], ack 38, win 128, options [nop,nop,TS val 254193512 ecr 3281716799], length 0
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
Total: 2  TCP:2  UDP:0  ICMP:0  SCTP:0  Other:0
Scope: active stateful NAT translations; no-NAT and static NAT are stateless and are not listed
Session packet/byte statistics: disabled

Session 1  TCP(6) ESTABLISHED  Worker:1  Core:2  Expires:1.544s  Packets:--  Bytes:--
    Ethernet1/outbound  FIB:0 -> FIB:0  Policy:INTERNET(2169947512)/10  Action:SNAT-NO-PAT
    192.0.2.2:37982 -> 198.51.100.2:5201  =>  203.0.113.10:37982 -> 198.51.100.2:5201

Session 2  TCP(6) ESTABLISHED  Worker:1  Core:2  Expires:1.531s  Packets:--  Bytes:--
    Ethernet1/outbound  FIB:0 -> FIB:0  Policy:INTERNET(2169947512)/10  Action:SNAT-NO-PAT
    192.0.2.2:37998 -> 198.51.100.2:5201  =>  203.0.113.10:37998 -> 198.51.100.2:5201
```

**R1**

```text
<VortexROS> display nat-policy statistics
Policy      Rule  Priority  Statistics  Packets  Bytes
-------------------------------------------------------------------------------
2169947512  10    10        policy      56296    84407356
-------------------------------------------------------------------------------
```

该连接在接收端实际收到 **78643200 字节**。

## 撤销与注意事项

先在绑定接口视图执行对应 `undo nat-policy NAME inbound` 或 `outbound` 并提交，再复查新建连接和接收端报文。需要删除策略和地址池时先解除引用。已有连接可能沿用先前映射，不用其存活状态代替新连接的撤销验证。本页上述采样是配置生效阶段；撤销步骤是操作指导，不冒充已采集的撤销结果。
