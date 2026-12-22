# UDP 空闲回收与 TCP 活动、关闭超时

## 拓扑与配置条件

![客户端通过 R1 访问 Echo 服务器](udp-tcp-idle-timeouts.svg)

客户端 Ethernet0 为 192.0.2.2/24，默认网关 192.0.2.1；R1 GE0/0/1 为内侧，GE0/0/2 为 198.51.100.1/24；服务器 Ethernet0 为 198.51.100.2/24，默认网关 198.51.100.1。R1 使用已激活的 DPDK 三层接口。先确认邻居已解析和基础路径可用，再观察短超时。UDP Echo 使用 19090，TCP Echo 使用 19092。

本例使用短超时，必须在隔离环境进行，不能照抄到生产设备。超时作用于每一条会话；持续传输的数据连接不能为另一条空闲控制连接续期。

## 完整配置

**R1**：

```vortexros-config
interface GE0/0/1
 ip address 192.0.2.1 24
#
interface GE0/0/2
 ip address 198.51.100.1 24
#
nat-policy timeout udp 6
nat-policy timeout tcp-established 8
nat-policy timeout tcp-close 3
#
nat-policy name IDLE
 statistic enable
 rule 10
  source address 192.0.2.0/24
  action snat pat interface
#
interface GE0/0/2
 nat-policy IDLE outbound
#
return
```

录入后提交。**Linux 客户端**：

```sh
sudo ip link set Ethernet0 up
sudo ip address add 192.0.2.2/24 dev Ethernet0
sudo ip route replace default via 192.0.2.1
```

**Linux 服务器**：

```sh
sudo ip link set Ethernet0 up
sudo ip address add 198.51.100.2/24 dev Ethernet0
sudo ip route replace default via 198.51.100.1
```

Echo 工具源码可在管理终端编译后传到两端，不需要在网络设备安装编译器：[UDP Echo](udp-echo.go)、[单连接 TCP Echo](tcp-echo.go)。

```sh
go build -o udp-echo udp-echo.go
go build -o tcp-echo tcp-echo.go
```

在服务器分别启动：

```sh
./udp-echo server udp4 198.51.100.2:19090
./tcp-echo server 198.51.100.2:19092
```

客户端发送 UDP 请求，等待不再有新流量；再运行持续 15 秒的单连接 TCP 回显：

```sh
./udp-echo client udp4 198.51.100.2:19090 46401 nat-udp 2
./tcp-echo client 198.51.100.2:19092
```

## Display 实测结果

以下为历史回显。`Ethernet1` 对应 R1 的 `GE0/0/2`。UDP 实际 2 发 2 收，其应答包含服务器看到的转换后源地址。以下先显示活动会话，再显示超过空闲时间后的清理。TCP 以同一连接持续读写；超过 8 秒仍存在，关闭后按短关闭超时回收。

### UDP 活动时

```text
<VortexROS> display nat-policy sessions name IDLE
NAT policy sessions
Total: 1  TCP:0  UDP:1  ICMP:0  SCTP:0  Other:0
Scope: active stateful NAT translations; no-NAT and static NAT are stateless and are not listed
Session packet/byte statistics: disabled

Session 1  UDP(17) UDP  Worker:1  Core:2  Expires:4.605s  Packets:--  Bytes:--
    Ethernet1/outbound  FIB:0 -> FIB:0  Policy:IDLE(1534548193)/10  Action:SNAT-PAT
    192.0.2.2:46401 -> 198.51.100.2:19090  =>  198.51.100.1:13421 -> 198.51.100.2:19090
```

### UDP 空闲超过超时后

```text
<VortexROS> display nat-policy sessions name IDLE
NAT policy sessions
Total: 0  TCP:0  UDP:0  ICMP:0  SCTP:0  Other:0
Scope: active stateful NAT translations; no-NAT and static NAT are stateless and are not listed
Session packet/byte statistics: disabled
```

### 持续读写的 TCP 连接

```text
<VortexROS> display nat-policy sessions name IDLE
NAT policy sessions
Total: 1  TCP:1  UDP:0  ICMP:0  SCTP:0  Other:0
Scope: active stateful NAT translations; no-NAT and static NAT are stateless and are not listed
Session packet/byte statistics: disabled

Session 1  TCP(6) ESTABLISHED  Worker:1  Core:2  Expires:7.815s  Packets:--  Bytes:--
    Ethernet1/outbound  FIB:0 -> FIB:0  Policy:IDLE(1534548193)/10  Action:SNAT-PAT
    192.0.2.2:50920 -> 198.51.100.2:19092  =>  198.51.100.1:57785 -> 198.51.100.2:19092
```

```text
<VortexROS> display nat-policy sessions name IDLE
NAT policy sessions
Total: 1  TCP:1  UDP:0  ICMP:0  SCTP:0  Other:0
Scope: active stateful NAT translations; no-NAT and static NAT are stateless and are not listed
Session packet/byte statistics: disabled

Session 1  TCP(6) ESTABLISHED  Worker:1  Core:2  Expires:7.677s  Packets:--  Bytes:--
    Ethernet1/outbound  FIB:0 -> FIB:0  Policy:IDLE(1534548193)/10  Action:SNAT-PAT
    192.0.2.2:50920 -> 198.51.100.2:19092  =>  198.51.100.1:57785 -> 198.51.100.2:19092
```

### TCP 关闭并回收后

```text
<VortexROS> display nat-policy sessions name IDLE
NAT policy sessions
Total: 0  TCP:0  UDP:0  ICMP:0  SCTP:0  Other:0
Scope: active stateful NAT translations; no-NAT and static NAT are stateless and are not listed
Session packet/byte statistics: disabled
```

### 恢复全局默认值后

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

## 恢复与注意事项

```vortexros-config
undo nat-policy timeout udp
undo nat-policy timeout tcp-established
undo nat-policy timeout tcp-close
#
return
```

提交后核对全局默认值。删除策略前先解除接口引用。空闲回收不会主动删除策略；会话消失与配置消失是两件事。使用 iperf 等有独立控制连接的工具时，过短的 established 超时可能使空闲控制连接先过期，即使数据连接仍在传输；本例使用单连接 Echo 避免混淆这两个条件。未以本例推断所有 TCP 状态或所有协议超时都已独立覆盖。

未写 protocol 的规则按默认不限制协议处理，等效于 protocol any。
