---
nav_title: 普通 VLAN 接入桥域与 Vbdif 网关
---

# 普通 VLAN 接入桥域与 Vbdif 网关

## 拓扑与配置条件

![终端 A、R1 和终端 B 的设备互联](example-1.svg)

终端 A 接 R1 GE0/0/1，终端 B 接 R1 GE0/0/2。R1 已完成数据面激活；两端使用支持 802.1Q 的 Linux 网卡，下文均记为 `Ethernet0`。对照标签层次创建终端子接口，不要把 R1 的业务子接口号当作线上标签的唯一依据。

两端无标签进入 VLAN100，VLAN100 与显式 BD11 关联，Vbdif11 提供 192.0.2.1 网关。本例表示同一二层业务的显式绑定，不是让同号普通 VLAN 与独立 BD 隐式共用状态。

## 完整配置

**R1**，系统视图录入，最后执行 `commit`、`return`：

```vortexros-config
enable switch
vlan 100
#
bridge-domain 11
 l2 binding vlan 100
#
interface GE0/0/1
 portswitch
 port link-type access
 port default vlan 100
#
interface GE0/0/2
 portswitch
 port link-type access
 port default vlan 100
#
interface Vbdif11
 ip address 192.0.2.1 24
#
return
```

**终端 A（Linux，使用干净测试接口）**：

```sh
sudo ip link set Ethernet0 up
sudo ip addr add 192.0.2.11/24 dev Ethernet0
```

**终端 B（Linux，使用干净测试接口）**：

```sh
sudo ip link set Ethernet0 up
sudo ip addr add 192.0.2.22/24 dev Ethernet0
```

## Display 实测结果

本例保留旧版接口详情。当前版本只在物理口显示 `Flow steering`。

```text
<VortexROS> display vlan 100
--------------------------------------------------------------------------------------------
U: Up;         D: Down;         TG: Tagged;         UT: Untagged;         ST: VLAN Stacking;
--------------------------------------------------------------------------------------------

VID    Statistics    Description      Ports
--------------------------------------------------------------------------------------------
100    disable       VLAN 100         UT:GE0/0/1(U)  GE0/0/2(U)
--------------------------------------------------------------------------------------------
```

```text
<VortexROS> display bridge-domain 11

Forwarding      : on    Unknown unicast flood : off    Learning      : on
ARP termination : off   ARP unicast forward   : off    MAC aging (s) : 0

BVI: Vbdif11

BDID        State       Flood       Description
-------------------------------------------------------------------------------
11          up          enable      --
-------------------------------------------------------------------------------

Ports  State  SHG
-------------------------------------------------------------------------------
--     --     --
-------------------------------------------------------------------------------

VLANIDs  State
-------------------------------------------------------------------------------
100      up
-------------------------------------------------------------------------------
Total number of ports: 0
```

```text
<VortexROS> display interface Vbdif11
Vbdif11 current state : UP
Line protocol current state : UP
Description:
VLAN Port, The Maximum Transmit Unit is 1500 bytes
Internet Address is 192.0.2.1/24
Hardware address : 42d7-5af8-e999
Last physical up time   : 2026-12-22 11:37:58 UTC+00:00
Physical is BVI
VPN-Instance Name is default
Bridge-domain: 11 (bvi)
Current system time: 2026-12-22 11:38:06 UTC+00:00
Current input rate 672 bits/sec, 1 packets/sec
Current output rate 1568 bits/sec, 2 packets/sec

Input:  22 packets, 1472 bytes
Output: 16 packets, 1504 bytes

Dataplane statistics:
  Detailed counters     : disabled
  Flow steering         : disabled
  Punted packets        : 0
  Receive errors        : 0
  Transmit errors       : 0
```

## 终端业务实测

对应业务探测：

```text
PING 192.0.2.22 (192.0.2.22) 56(84) bytes of data.
64 bytes from 192.0.2.22: icmp_seq=1 ttl=64 time=0.525 ms
64 bytes from 192.0.2.22: icmp_seq=2 ttl=64 time=0.374 ms
64 bytes from 192.0.2.22: icmp_seq=3 ttl=64 time=0.510 ms

--- 192.0.2.22 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2076ms
rtt min/avg/max/mdev = 0.374/0.469/0.525/0.067 ms
```

对应业务探测：

```text
PING 192.0.2.1 (192.0.2.1) 56(84) bytes of data.
64 bytes from 192.0.2.1: icmp_seq=1 ttl=64 time=0.781 ms
64 bytes from 192.0.2.1: icmp_seq=2 ttl=64 time=0.451 ms
64 bytes from 192.0.2.1: icmp_seq=3 ttl=64 time=0.434 ms

--- 192.0.2.1 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2038ms
rtt min/avg/max/mdev = 0.434/0.555/0.781/0.159 ms
```

## 撤销与注意事项

先停用终端的测试流，撤销 R1 的子接口或 VLAN/BD 关联并提交，再删除未被其他业务引用的对象。终端上的 VLAN 子接口按内层、外层顺序删除。QinQ 的物理路径 MTU应容纳两层标签；`rewrite pop none`保留标签，并不表示把报文当作无标签三层流量处理。
