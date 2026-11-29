---
nav_title: 使用地址池进行 PAT
---

# 使用地址池进行 PAT

## 拓扑与配置条件

![内部客户端、R1和外部服务器](outbound-pat.svg)

PC-A Ethernet0使用192.0.2.2/24，经R1 Ethernet0的192.0.2.1访问服务器PC-B。R1 Ethernet1为198.51.100.1/24，PC-B为198.51.100.2/24。TCP服务使用5201端口，策略只匹配该协议和端口。本例为IPv4 NAT。

## 完整配置

R1完成数据面激活，在系统视图录入后 `commit`、`return`。

```vortexros-config
interface Ethernet0
 ipv6 enable
 ip address 192.0.2.1 255.255.255.0
 ipv6 address 2001:db8:10::1 64
#
interface Ethernet1
 ipv6 enable
 ip address 198.51.100.1 255.255.255.0
 ipv6 address 2001:db8:20::1 64
#
nat-policy address-set name LAN
 address 192.0.2.0/24
#
nat-policy address-pool name PUBLIC
 address 203.0.113.10
 pat-port-range 20000-65535
#
nat-policy name INTERNET
 statistic enable
 rule 100
  priority 10
  source address-set name LAN
  destination port 5201
  protocol tcp
  action snat pat address-pool PUBLIC
#
interface Ethernet1
 nat-policy INTERNET outbound
#
return
```

**PC-A（Linux）**

```sh
sudo ip addr add 192.0.2.2/24 dev Ethernet0
sudo ip link set Ethernet0 up
sudo ip route replace default via 192.0.2.1
```

**PC-B（Linux）**

```sh
sudo ip addr add 198.51.100.2/24 dev Ethernet0
sudo ip link set Ethernet0 up
sudo ip route replace default via 198.51.100.1
sudo ip route replace 203.0.113.10/32 via 198.51.100.1
```

在 PC-B 运行 `iperf3 -s -p 5201`。PC-A 使用 `iperf3 -c 198.51.100.2 -p 5201 -t 25` 建立连接。连接存续期间查询会话，PC-B用 `sudo tcpdump -i Ethernet0 -nn "tcp dst port 5201"` 核对真正收到的源地址。

## Display 实测结果

以下来自上述配置的 integrated-r20，动态端口、计数和会话剩余时间以实际设备为准。

```text
<VortexROS> display nat-policy sessions protocol tcp destination-port 5201 name INTERNET
NAT policy sessions
Total: 2  TCP:2  UDP:0  ICMP:0  SCTP:0  Other:0
Scope: active stateful NAT translations; no-NAT and static NAT are stateless and are not listed
Session packet/byte statistics: disabled

Session 1  TCP(6) ESTABLISHED  Worker:1  Core:2  Expires:7435.898s  Packets:--  Bytes:--
    Ethernet1/outbound  FIB:0 -> FIB:0  Policy:INTERNET(2169947512)/100  Action:SNAT-PAT
    192.0.2.2:47930 -> 198.51.100.2:5201  =>  203.0.113.10:31684 -> 198.51.100.2:5201

Session 2  TCP(6) ESTABLISHED  Worker:1  Core:2  Expires:7439.902s  Packets:--  Bytes:--
    Ethernet1/outbound  FIB:0 -> FIB:0  Policy:INTERNET(2169947512)/100  Action:SNAT-PAT
    192.0.2.2:47946 -> 198.51.100.2:5201  =>  203.0.113.10:41582 -> 198.51.100.2:5201
```

```text
<VortexROS> display nat-policy name INTERNET
Rule ID               Description           STATE           Action
-------------------------------------------------------------------------------
100                   --                    enable          snat-pat
-------------------------------------------------------------------------------
```

```text
<VortexROS> display nat-policy interfaces
Interface  Index  Inbound policy  Outbound policy
-------------------------------------------------------------------------------
Ethernet1  2      --              2169947512
-------------------------------------------------------------------------------
```

```text
<VortexROS> display nat-policy statistics name INTERNET
Policy      Rule  Priority  Statistics  Packets  Bytes
-------------------------------------------------------------------------------
2169947512  100   10        policy      3888544  5831858737
-------------------------------------------------------------------------------
```

```text
<VortexROS> display nat-policy address-pool PUBLIC
Name    Address          PAT range
-------------------------------------------------------------------------------
PUBLIC  203.0.113.10/32  20000-65535
-------------------------------------------------------------------------------
```

**PC-B 线路抓包**

```text
reading from file /tmp/manual-nat.pcap, link-type EN10MB (Ethernet), snapshot length 262144
13:07:06.596972 IP 203.0.113.10.31684 > 198.51.100.2.5201: Flags [S], seq 374074257, win 64240, options [mss 1460,sackOK,TS val 1967324562 ecr 0,nop,wscale 9], length 0
13:07:06.597652 IP 203.0.113.10.31684 > 198.51.100.2.5201: Flags [.], ack 424791423, win 126, options [nop,nop,TS val 1967324563 ecr 2030918391], length 0
13:07:06.597728 IP 203.0.113.10.31684 > 198.51.100.2.5201: Flags [P.], seq 0:37, ack 1, win 126, options [nop,nop,TS val 1967324563 ecr 2030918391], length 37
13:07:06.598075 IP 203.0.113.10.31684 > 198.51.100.2.5201: Flags [.], ack 2, win 126, options [nop,nop,TS val 1967324563 ecr 2030918391], length 0
```

本轮TCP接收字节数为 `5629542400`。源地址与策略一致。会话结束后表项可能清除，空会话表不能单独证明活动连接没有做转换。

## 撤销和统计

在R1 Ethernet1下执行 `undo nat-policy INTERNET outbound` 并提交，重新建立连接。撤销绑定后本轮新连接仍成功，接收字节数为 `1902772224`，使用原始路由，不再依赖该策略。删除策略与地址对象前先解除接口引用。

统计默认关闭，本例显式执行 `statistic enable`。需要重新观察命中时，可执行 `clear nat-policy counters`，确认后重建业务，再执行 `display nat-policy statistics name INTERNET`。已有连接按会话状态处理，规则热改后的验证应另建新连接。
