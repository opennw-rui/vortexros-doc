---
nav_title: 策略会话配额、撤销与 ICMP 空闲到期
---

# 策略会话配额、撤销与 ICMP 空闲到期

## 拓扑与配置条件

![PC-A 经 R1 访问发布地址或 R2](session-quota-expiry.svg)

R1、R2 使用当前版本和 DPDK 三层接口。PC-A 是独立 Linux 终端，Ethernet0 接 R1 Ethernet1；R1、R2 的 Ethernet0 直连。配置从独立 Console 录入。R2 是 ICMP 目的端。三条并发流用不同 Echo ID，避免把同一会话重复发包误当作三个会话。

## 完整配置

设备配置按 CFG 缩进逐层录入，`#` 是分节符。配置后在系统视图执行 `commit`，验证后再 `save`。

**R1**

```vortexros-config
interface Ethernet0
 ip address 198.18.10.1 24
#
interface Ethernet1
 ip address 198.18.20.1 24
#
nat-policy timeout icmp 5
#
nat-policy name QUOTA
 session-limit 2
 rule 10
  protocol icmp
  source address 198.18.20.0/24
  action snat pat interface
#
interface Ethernet0
 nat-policy QUOTA outbound
#
return
```

**R2**

```vortexros-config
interface Ethernet0
 ip address 198.18.10.2 24
#
ip route-static 198.18.20.0 24 198.18.10.1
#
return
```

**PC-A**：网卡名按实际终端替换。

```sh
sudo ip link set Ethernet0 up
sudo ip address add 198.18.20.100/24 dev Ethernet0
sudo ip route replace default via 198.18.20.1
```

## 验证步骤

在 PC-A 的三个终端同时执行；Echo ID 不同，形成三个 ICMP 会话：

```sh
ping -e 31001 -c 4 -i 0.4 -W 1 198.18.10.2
ping -e 31002 -c 4 -i 0.4 -W 1 198.18.10.2
ping -e 31003 -c 4 -i 0.4 -W 1 198.18.10.2
```

流量期间查询运行配额及会话。停止发包后等待至少 7 秒，再查 QUOTA 会话。本例配置 ICMP 空闲超时为 5 秒，采样确认最终清理，不用于断言精确到期误差。

在 R1 QUOTA 视图执行 `undo session-limit` 并提交，再并发测试三条新流；本次使用 ID 31011、31012、31013。配额限制新会话，并非每秒包数或接口速率。

## Display 与实际业务结果

以下来自上述配置在当前版本的真实记录。iperf3 JSON 仅摘取原始 `end.sum_received` 或 `error` 字段，未把格式重排当作设备原生表格。其余查询和 Ping 保留实际值。

### 配额为 2

**R1**

```text
<VortexROS> display nat-policy runtime
ID          Name   Rules  References  Session limit  Active sessions  Statistics  Hairpin
------------------------------------------------------------------------------------------
3175993359  QUOTA  2      1           2              2                disabled    disabled
------------------------------------------------------------------------------------------
```

**R1**

```text
<VortexROS> display nat-policy sessions name QUOTA
NAT policy sessions
Total: 2  TCP:0  UDP:0  ICMP:2  SCTP:0  Other:0
Scope: active stateful NAT translations; no-NAT and static NAT are stateless and are not listed
Session packet/byte statistics: disabled

Session 1  ICMP(1) ICMP  Worker:1  Core:2  Expires:4.758s  Packets:--  Bytes:--
    Ethernet0/outbound  FIB:0 -> FIB:0  Policy:QUOTA(3175993359)/10  Action:SNAT-PAT
    198.18.20.100 id:31002 -> 198.18.10.2  =>  198.18.10.1 id:47471 -> 198.18.10.2

Session 2  ICMP(1) ICMP  Worker:1  Core:2  Expires:4.710s  Packets:--  Bytes:--
    Ethernet0/outbound  FIB:0 -> FIB:0  Policy:QUOTA(3175993359)/10  Action:SNAT-PAT
    198.18.20.100 id:31001 -> 198.18.10.2  =>  198.18.10.1 id:14514 -> 198.18.10.2
```

**PC-A**

```text
$ ping -e 31001 -c 4 -i 0.4 -W 1 198.18.10.2
PING 198.18.10.2 (198.18.10.2) 56(84) bytes of data.
64 bytes from 198.18.10.2: icmp_seq=1 ttl=63 time=0.572 ms
64 bytes from 198.18.10.2: icmp_seq=2 ttl=63 time=0.598 ms
64 bytes from 198.18.10.2: icmp_seq=3 ttl=63 time=0.608 ms
64 bytes from 198.18.10.2: icmp_seq=4 ttl=63 time=0.618 ms

--- 198.18.10.2 ping statistics ---
4 packets transmitted, 4 received, 0% packet loss, time 1213ms
rtt min/avg/max/mdev = 0.572/0.599/0.618/0.017 ms
```

**PC-A**

```text
$ ping -e 31002 -c 4 -i 0.4 -W 1 198.18.10.2
PING 198.18.10.2 (198.18.10.2) 56(84) bytes of data.
64 bytes from 198.18.10.2: icmp_seq=1 ttl=63 time=0.554 ms
64 bytes from 198.18.10.2: icmp_seq=2 ttl=63 time=0.555 ms
64 bytes from 198.18.10.2: icmp_seq=3 ttl=63 time=0.550 ms
64 bytes from 198.18.10.2: icmp_seq=4 ttl=63 time=0.484 ms

--- 198.18.10.2 ping statistics ---
4 packets transmitted, 4 received, 0% packet loss, time 1210ms
rtt min/avg/max/mdev = 0.484/0.535/0.555/0.029 ms
```

**PC-A**

```text
$ ping -e 31003 -c 4 -i 0.4 -W 1 198.18.10.2
PING 198.18.10.2 (198.18.10.2) 56(84) bytes of data.

--- 198.18.10.2 ping statistics ---
4 packets transmitted, 0 received, 100% packet loss, time 1216ms
```

### 停止发包并等待后

**R1**

```text
<VortexROS> display nat-policy sessions name QUOTA
NAT policy sessions
Total: 0  TCP:0  UDP:0  ICMP:0  SCTP:0  Other:0
Scope: active stateful NAT translations; no-NAT and static NAT are stateless and are not listed
Session packet/byte statistics: disabled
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
ICMP timeout                    5s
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

### 撤销配额后

**R1**

```text
<VortexROS> display nat-policy runtime
ID          Name   Rules  References  Session limit  Active sessions  Statistics  Hairpin
------------------------------------------------------------------------------------------
3175993359  QUOTA  2      1           unlimited      3                disabled    disabled
------------------------------------------------------------------------------------------
```

**R1**

```text
<VortexROS> display nat-policy sessions name QUOTA
NAT policy sessions
Total: 3  TCP:0  UDP:0  ICMP:3  SCTP:0  Other:0
Scope: active stateful NAT translations; no-NAT and static NAT are stateless and are not listed
Session packet/byte statistics: disabled

Session 1  ICMP(1) ICMP  Worker:1  Core:2  Expires:4.693s  Packets:--  Bytes:--
    Ethernet0/outbound  FIB:0 -> FIB:0  Policy:QUOTA(3175993359)/10  Action:SNAT-PAT
    198.18.20.100 id:31011 -> 198.18.10.2  =>  198.18.10.1 id:65481 -> 198.18.10.2

Session 2  ICMP(1) ICMP  Worker:1  Core:2  Expires:4.741s  Packets:--  Bytes:--
    Ethernet0/outbound  FIB:0 -> FIB:0  Policy:QUOTA(3175993359)/10  Action:SNAT-PAT
    198.18.20.100 id:31012 -> 198.18.10.2  =>  198.18.10.1 id:53846 -> 198.18.10.2

Session 3  ICMP(1) ICMP  Worker:1  Core:2  Expires:4.797s  Packets:--  Bytes:--
    Ethernet0/outbound  FIB:0 -> FIB:0  Policy:QUOTA(3175993359)/10  Action:SNAT-PAT
    198.18.20.100 id:31013 -> 198.18.10.2  =>  198.18.10.1 id:14504 -> 198.18.10.2
```

**PC-A**

```text
$ ping -e 31011 -c 4 -i 0.4 -W 1 198.18.10.2
PING 198.18.10.2 (198.18.10.2) 56(84) bytes of data.
64 bytes from 198.18.10.2: icmp_seq=1 ttl=63 time=0.595 ms
64 bytes from 198.18.10.2: icmp_seq=2 ttl=63 time=0.582 ms
64 bytes from 198.18.10.2: icmp_seq=3 ttl=63 time=0.617 ms
64 bytes from 198.18.10.2: icmp_seq=4 ttl=63 time=0.553 ms

--- 198.18.10.2 ping statistics ---
4 packets transmitted, 4 received, 0% packet loss, time 1214ms
rtt min/avg/max/mdev = 0.553/0.586/0.617/0.023 ms
```

**PC-A**

```text
$ ping -e 31012 -c 4 -i 0.4 -W 1 198.18.10.2
PING 198.18.10.2 (198.18.10.2) 56(84) bytes of data.
64 bytes from 198.18.10.2: icmp_seq=1 ttl=63 time=0.572 ms
64 bytes from 198.18.10.2: icmp_seq=2 ttl=63 time=0.472 ms
64 bytes from 198.18.10.2: icmp_seq=3 ttl=63 time=0.486 ms
64 bytes from 198.18.10.2: icmp_seq=4 ttl=63 time=0.498 ms

--- 198.18.10.2 ping statistics ---
4 packets transmitted, 4 received, 0% packet loss, time 1211ms
rtt min/avg/max/mdev = 0.472/0.507/0.572/0.038 ms
```

**PC-A**

```text
$ ping -e 31013 -c 4 -i 0.4 -W 1 198.18.10.2
PING 198.18.10.2 (198.18.10.2) 56(84) bytes of data.
64 bytes from 198.18.10.2: icmp_seq=1 ttl=63 time=0.565 ms
64 bytes from 198.18.10.2: icmp_seq=2 ttl=63 time=0.444 ms
64 bytes from 198.18.10.2: icmp_seq=3 ttl=63 time=0.530 ms
64 bytes from 198.18.10.2: icmp_seq=4 ttl=63 time=0.474 ms

--- 198.18.10.2 ping statistics ---
4 packets transmitted, 4 received, 0% packet loss, time 1215ms
rtt min/avg/max/mdev = 0.444/0.503/0.565/0.047 ms
```

## 撤销与注意事项

先撤销 Ethernet0 的 QUOTA 绑定并提交，再删除策略；`undo nat-policy timeout icmp` 恢复全局默认超时。全局 timeout 会影响其他相关业务，不能在共享生产设备上直接套用本例的短超时。三流是否恰好有哪两条先成功取决于到达次序。
