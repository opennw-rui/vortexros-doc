---
nav_title: 两台设备双链路 LACP
---

# 两台设备双链路 LACP

## 拓扑与配置条件

![R1 与 R2 的设备互联](example-2.svg)

两端 GE0/0/1 对接 GE0/0/1，GE0/0/2 对接 GE0/0/2。成员上不配置独立地址，两个口加入同一聚合。已完成[数据面激活](../../../../installation/05-vpp-startup.md)，两端使用独立 Console 管理；不要把正在使用的管理接口加入本例聚合或桥域。

## 完整配置

分别在系统视图录入以下配置，执行 `commit`、`return`，验证后再 `save`。

**R1**

```vortexros-config
interface Eth-Trunk10
 mode lacp-static
 trunkport GE0/0/1 to GE0/0/2
 ip address 192.0.2.1 255.255.255.0
 ipv6 enable
 ipv6 address 2001:db8:12::1 64
#
return
```

**R2**

```vortexros-config
interface Eth-Trunk10
 mode lacp-static
 trunkport GE0/0/1 to GE0/0/2
 ip address 192.0.2.2 255.255.255.0
 ipv6 enable
 ipv6 address 2001:db8:12::2 64
#
return
```

## Display 与业务实测结果

本页的接口简表保留旧版图例。当前版本仍按 `MaxSize` 列查看最大帧长或 IP MTU。

检查 `Eth-Trunk10` 下的两个成员，再用 `display eth-trunk 10` 确认它们均为 `Selected`。

**R1**

```text
<VortexROS> ping -c 3 192.0.2.2
PING 192.0.2.2 (192.0.2.2) 56(84) bytes of data.
64 bytes from 192.0.2.2: icmp_seq=1 ttl=64 time=0.793 ms
64 bytes from 192.0.2.2: icmp_seq=2 ttl=64 time=0.836 ms
64 bytes from 192.0.2.2: icmp_seq=3 ttl=64 time=0.992 ms

--- 192.0.2.2 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2029ms
rtt min/avg/max/mdev = 0.793/0.873/0.992/0.085 ms
```

**R1**

```text
<VortexROS> ping ipv6 -c 3 2001:db8:12::2
PING 2001:db8:12::2 (2001:db8:12::2) 56 data bytes
64 bytes from 2001:db8:12::2: icmp_seq=1 ttl=64 time=0.721 ms
64 bytes from 2001:db8:12::2: icmp_seq=2 ttl=64 time=0.659 ms
64 bytes from 2001:db8:12::2: icmp_seq=3 ttl=64 time=9.33 ms

--- 2001:db8:12::2 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2070ms
rtt min/avg/max/mdev = 0.659/3.568/9.326/4.071 ms
```

**R2**

```text
<VortexROS> ping -c 3 192.0.2.1
PING 192.0.2.1 (192.0.2.1) 56(84) bytes of data.
64 bytes from 192.0.2.1: icmp_seq=1 ttl=64 time=1.29 ms
64 bytes from 192.0.2.1: icmp_seq=2 ttl=64 time=0.929 ms
64 bytes from 192.0.2.1: icmp_seq=3 ttl=64 time=0.828 ms

--- 192.0.2.1 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2003ms
rtt min/avg/max/mdev = 0.828/1.015/1.290/0.198 ms
```

**R2**

```text
<VortexROS> ping ipv6 -c 3 2001:db8:12::1
PING 2001:db8:12::1 (2001:db8:12::1) 56 data bytes
64 bytes from 2001:db8:12::1: icmp_seq=1 ttl=64 time=1.10 ms
64 bytes from 2001:db8:12::1: icmp_seq=2 ttl=64 time=0.880 ms
64 bytes from 2001:db8:12::1: icmp_seq=3 ttl=64 time=0.962 ms

--- 2001:db8:12::1 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2002ms
rtt min/avg/max/mdev = 0.880/0.979/1.095/0.088 ms
```

**R1**

```text
<VortexROS> display eth-trunk 10
Eth-Trunk10's state information is:
Local:
LAG ID: 10                  WorkingMode: STATIC
System Priority: 65535      System ID: 5254-0042-1000
Operate status: up          Number Of Up Port In Trunk: 2
--------------------------------------------------------------------------------
ActorPortName          Status   PortPri PortNo PortKey PortState Weight
GE0/0/1                Selected 255     1      9       00111111  1
GE0/0/2                Selected 255     2      9       00111111  1

Partner:
--------------------------------------------------------------------------------
ActorPortName          SysPri   SystemID        PortPri PortNo PortKey PortState
GE0/0/1                65535    5254-0042-1100  255     1      9       00111111
GE0/0/2                65535    5254-0042-1100  255     2      9       00111111
```

**R1**

```text
<VortexROS> display interface brief
PHY: Physical
*down: administratively down
^down: standby down
(s): spoofing
InUti, OutUti: 300-second average bandwidth utilization
MaxSize: L2 maximum frame length or L3 IP MTU, in bytes
-: unavailable or not applicable

Interface               PHY    Proto   InUti  OutUti  InErrors  OutErrors  MaxSize
Eth-Trunk10             up     up          -       -         0          0     1500
  GE0/0/1               up     up          -       -         0          0     1500
  GE0/0/2               up     up          -       -         0          0     1500
GE0/0/3                 up     up          -       -         0          0     1500
GE0/0/4                 up     up          -       -         0          0     1500
```

**R2**

```text
<VortexROS> display eth-trunk 10
Eth-Trunk10's state information is:
Local:
LAG ID: 10                  WorkingMode: STATIC
System Priority: 65535      System ID: 5254-0042-1100
Operate status: up          Number Of Up Port In Trunk: 2
--------------------------------------------------------------------------------
ActorPortName          Status   PortPri PortNo PortKey PortState Weight
GE0/0/1                Selected 255     1      9       00111111  1
GE0/0/2                Selected 255     2      9       00111111  1

Partner:
--------------------------------------------------------------------------------
ActorPortName          SysPri   SystemID        PortPri PortNo PortKey PortState
GE0/0/1                65535    5254-0042-1000  255     1      9       00111111
GE0/0/2                65535    5254-0042-1000  255     2      9       00111111
```

**R2**

```text
<VortexROS> display interface brief
PHY: Physical
*down: administratively down
^down: standby down
(s): spoofing
InUti, OutUti: 300-second average bandwidth utilization
MaxSize: L2 maximum frame length or L3 IP MTU, in bytes
-: unavailable or not applicable

Interface               PHY    Proto   InUti  OutUti  InErrors  OutErrors  MaxSize
Eth-Trunk10             up     up          -       -         0          0     1500
  GE0/0/1               up     up          -       -         0          0     1500
  GE0/0/2               up     up          -       -         0          0     1500
GE0/0/3                 up     up          -       -         0          0     1500
GE0/0/4                 up     up          -       -         0          0     1500
```

## 成员变更与撤销

先查看两个成员是否均为选中状态。进入 Eth-Trunk10，用 `undo trunkport GE0/0/2` 移除第二个成员并提交；再次探测对端聚合地址，核对剩余成员可转发。恢复时在同一视图执行 `trunkport GE0/0/2` 并提交。删除整个聚合前先解除成员，最后在系统视图执行 `undo interface Eth-Trunk10`；成员退出后才能恢复独立接口业务。
