---
nav_title: 两台设备双链路 LACP
---

# 两台设备双链路 LACP

## 拓扑与配置条件

![R1 与 R2 的设备互联](example-2.svg)

两端 Ethernet0 对接 Ethernet0，Ethernet1 对接 Ethernet1。成员上不配置独立地址，两个口加入同一聚合。已完成[数据面激活](../../../../installation/05-vpp-startup.md)，两端使用独立 Console 管理；不要把正在使用的管理接口加入本例聚合或桥域。

## 完整配置

分别在系统视图录入以下配置，执行 `commit`、`return`，验证后再 `save`。

**R1**

```vortexros-config
interface Eth-Trunk1
 mode lacp-static
 trunkport Ethernet0 to Ethernet1
 ip address 192.0.2.1 255.255.255.0
 ipv6 enable
 ipv6 address 2001:db8:12::1 64
#
return
```

**R2**

```vortexros-config
interface Eth-Trunk1
 mode lacp-static
 trunkport Ethernet0 to Ethernet1
 ip address 192.0.2.2 255.255.255.0
 ipv6 enable
 ipv6 address 2001:db8:12::2 64
#
return
```

## Display 与业务实测结果

以下原始回显使用固定编号前的 Eth-Trunk10。使用上文配置时，查询并核对 Eth-Trunk1。


以下节选来自上述配置的当前版本实测。端口与地址未替换，动态计时和计数以自己的设备为准。

**R1**

```text
<VortexROS> ping -c 3 192.0.2.2
PING 192.0.2.2 (192.0.2.2) 56(84) bytes of data.
64 bytes from 192.0.2.2: icmp_seq=1 ttl=64 time=1.93 ms
64 bytes from 192.0.2.2: icmp_seq=2 ttl=64 time=0.728 ms
64 bytes from 192.0.2.2: icmp_seq=3 ttl=64 time=0.644 ms

--- 192.0.2.2 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2014ms
rtt min/avg/max/mdev = 0.644/1.100/1.930/0.587 ms
```

**R1**

```text
<VortexROS> ping ipv6 -c 3 2001:db8:12::2
PING 2001:db8:12::2 (2001:db8:12::2) 56 data bytes
64 bytes from 2001:db8:12::2: icmp_seq=1 ttl=64 time=1.64 ms
64 bytes from 2001:db8:12::2: icmp_seq=2 ttl=64 time=0.639 ms
64 bytes from 2001:db8:12::2: icmp_seq=3 ttl=64 time=0.568 ms

--- 2001:db8:12::2 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2054ms
rtt min/avg/max/mdev = 0.568/0.949/1.642/0.490 ms
```

**R2**

```text
<VortexROS> ping -c 3 192.0.2.1
PING 192.0.2.1 (192.0.2.1) 56(84) bytes of data.
64 bytes from 192.0.2.1: icmp_seq=1 ttl=64 time=0.669 ms
64 bytes from 192.0.2.1: icmp_seq=2 ttl=64 time=0.623 ms
64 bytes from 192.0.2.1: icmp_seq=3 ttl=64 time=0.646 ms

--- 192.0.2.1 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2057ms
rtt min/avg/max/mdev = 0.623/0.646/0.669/0.018 ms
```

**R2**

```text
<VortexROS> ping ipv6 -c 3 2001:db8:12::1
PING 2001:db8:12::1 (2001:db8:12::1) 56 data bytes
64 bytes from 2001:db8:12::1: icmp_seq=1 ttl=64 time=0.623 ms
64 bytes from 2001:db8:12::1: icmp_seq=2 ttl=64 time=0.648 ms
64 bytes from 2001:db8:12::1: icmp_seq=3 ttl=64 time=0.719 ms

--- 2001:db8:12::1 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2043ms
rtt min/avg/max/mdev = 0.623/0.663/0.719/0.040 ms
```

**R1**

```text
<VortexROS> display eth-trunk 10
Eth-Trunk10's state information is:
Local:
LAG ID: 10                  WorkingMode: STATIC
System Priority: 65535      System ID: 5254-0056-0000
Operate status: up          Number Of Up Port In Trunk: 2
--------------------------------------------------------------------------------
ActorPortName          Status   PortPri PortNo PortKey PortState Weight
Ethernet0              Selected 255     1      7       00111111  1
Ethernet1              Selected 255     2      7       00111111  1

Partner:
--------------------------------------------------------------------------------
ActorPortName          SysPri   SystemID        PortPri PortNo PortKey PortState
Ethernet0              65535    5254-0056-0100  255     1      7       00111111
Ethernet1              65535    5254-0056-0100  255     2      7       00111111
```

**R1**

```text
<VortexROS> display interface brief
PHY: Physical
*down: administratively down
^down: standby down
(s): spoofing
InUti/OutUti: input utility/output utility

Interface               PHY    Proto   InUti  OutUti  CRC    Type      MTU
Eth-Trunk10             up     up       0.0%    0.0%   --    bond      1500
  Ethernet0             up     up       0.0%    0.0%   --    DPDK      1500
  Ethernet1             up     up       0.0%    0.0%   --    DPDK      1500
```

**R2**

```text
<VortexROS> display eth-trunk 10
Eth-Trunk10's state information is:
Local:
LAG ID: 10                  WorkingMode: STATIC
System Priority: 65535      System ID: 5254-0056-0100
Operate status: up          Number Of Up Port In Trunk: 2
--------------------------------------------------------------------------------
ActorPortName          Status   PortPri PortNo PortKey PortState Weight
Ethernet0              Selected 255     1      7       00111111  1
Ethernet1              Selected 255     2      7       00111111  1

Partner:
--------------------------------------------------------------------------------
ActorPortName          SysPri   SystemID        PortPri PortNo PortKey PortState
Ethernet0              65535    5254-0056-0000  255     1      7       00111111
Ethernet1              65535    5254-0056-0000  255     2      7       00111111
```

**R2**

```text
<VortexROS> display interface brief
PHY: Physical
*down: administratively down
^down: standby down
(s): spoofing
InUti/OutUti: input utility/output utility

Interface               PHY    Proto   InUti  OutUti  CRC    Type      MTU
Eth-Trunk10             up     up       0.0%    0.0%   --    bond      1500
  Ethernet0             up     up       0.0%    0.0%   --    DPDK      1500
  Ethernet1             up     up       0.0%    0.0%   --    DPDK      1500
```

## 成员变更与撤销

先查看两个成员是否均为选中状态。进入 Eth-Trunk1，用 `undo trunkport Ethernet1` 移除第二个成员并提交；再次探测对端聚合地址，核对剩余成员可转发。恢复时在同一视图执行 `trunkport Ethernet1` 并提交。删除整个聚合前先解除成员，最后在系统视图执行 `undo interface Eth-Trunk1`；成员退出后才能恢复独立接口业务。
