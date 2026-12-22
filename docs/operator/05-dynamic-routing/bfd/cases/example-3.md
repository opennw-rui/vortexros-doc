---
nav_title: 直连双端独立 BFD 会话
---


# 直连双端独立 BFD 会话

## 拓扑

![R1、R2 的设备互联](example-3.svg)

## 配置条件

确保两端已经具有可用的三层路径。按链路条件确定计时及检测次数。

两个 GE0/0/1 位于 192.0.2.0/24。两端本地地址和对端地址互换，检测间隔 300 ms、倍数 3。

## 配置步骤

两台设备分别在系统视图录入各自的配置片段，退出功能视图后提交。

**R1**

```vortexros-config
interface GE0/0/1
 ip address 192.0.2.1 255.255.255.0
#
bfd
#
bfd TO-R2 bind peer-ip 192.0.2.2 source-ip 192.0.2.1 interface GE0/0/1
 min-tx-interval 300
 min-rx-interval 300
 log-session-changes
#
return
```

**R2**

```vortexros-config
interface GE0/0/1
 ip address 192.0.2.2 255.255.255.0
#
bfd
#
bfd TO-R1 bind peer-ip 192.0.2.1 source-ip 192.0.2.2 interface GE0/0/1
 min-tx-interval 300
 min-rx-interval 300
 log-session-changes
#
return
```

## 验证方法

```vortexros-cli
display bfd session all
display bfd statistics
```

两端会话为 Up，发送和接收计数增加。受控断开链路并恢复时，记录 Down 和随后回到 Up 的过程。

## 对应配置的实测结果

以下为两台设备的查询节选。

`display bfd session all` 列出收发间隔和检测时间，`display bfd statistics` 列出控制报文收发数。

**R1**

```text
<VortexROS> display bfd session all
BFD Session Brief Information
-----------------------------------------------------------------------------------------------------------------
Name     Peer       Local       Remote      VPN      Interface  Mode        Tx(ms)    Rx(ms)    Detect(ms)  State
TO-R2    192.0.2.2  1958002747  3020518279  default  GE0/0/1    Single-hop  300       300       900         Up
-----------------------------------------------------------------------------------------------------------------
Total session(s): 1
```

**R1**

```text
<VortexROS> display bfd statistics
BFD Session Statistic Information
-------------------------------------------------------------------------------------------------
Name     Peer       Local       Source     VPN      Interface  Mode        Control Tx  Control Rx
TO-R2    192.0.2.2  1958002747  192.0.2.1  default  GE0/0/1    Single-hop          39          39
-------------------------------------------------------------------------------------------------
Total session(s): 1
```

**R2**

```text
<VortexROS> display bfd session all
BFD Session Brief Information
-----------------------------------------------------------------------------------------------------------------
Name     Peer       Local       Remote      VPN      Interface  Mode        Tx(ms)    Rx(ms)    Detect(ms)  State
TO-R1    192.0.2.1  3020518279  1958002747  default  GE0/0/1    Single-hop  300       300       900         Up
-----------------------------------------------------------------------------------------------------------------
Total session(s): 1
```

**R2**

```text
<VortexROS> display bfd statistics
BFD Session Statistic Information
-------------------------------------------------------------------------------------------------
Name     Peer       Local       Source     VPN      Interface  Mode        Control Tx  Control Rx
TO-R1    192.0.2.1  3020518279  192.0.2.2  default  GE0/0/1    Single-hop          39          39
-------------------------------------------------------------------------------------------------
Total session(s): 1
```

**R1**

```text
<VortexROS> ping -c 3 192.0.2.2
PING 192.0.2.2 (192.0.2.2) 56(84) bytes of data.
64 bytes from 192.0.2.2: icmp_seq=1 ttl=64 time=0.573 ms
64 bytes from 192.0.2.2: icmp_seq=2 ttl=64 time=0.605 ms
64 bytes from 192.0.2.2: icmp_seq=3 ttl=64 time=0.790 ms

--- 192.0.2.2 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2043ms
rtt min/avg/max/mdev = 0.573/0.656/0.790/0.095 ms
```

**R2**

```text
<VortexROS> ping -c 3 192.0.2.1
PING 192.0.2.1 (192.0.2.1) 56(84) bytes of data.
64 bytes from 192.0.2.1: icmp_seq=1 ttl=64 time=0.752 ms
64 bytes from 192.0.2.1: icmp_seq=2 ttl=64 time=0.578 ms
64 bytes from 192.0.2.1: icmp_seq=3 ttl=64 time=0.678 ms

--- 192.0.2.1 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2083ms
rtt min/avg/max/mdev = 0.578/0.669/0.752/0.071 ms
```
