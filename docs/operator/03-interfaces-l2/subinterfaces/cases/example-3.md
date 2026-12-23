---
nav_title: 灵活 QinQ 二层接入与不匹配流量
---

# 灵活 QinQ 二层接入与不匹配流量

## 拓扑与配置条件

![终端 A、R1 和终端 B 的设备互联](example-3.svg)

终端 A 接 R1 GE0/0/1，终端 B 接 R1 GE0/0/2。R1 的两个业务口均由 VPP 管理；两端使用支持 802.1Q 的 Linux 网卡，下文均记为 `Ethernet0`。对照标签层次创建终端子接口，不要把 R1 的业务子接口号当作线上标签的唯一依据。

GE0/0/1.200按外层200、内层20–29匹配，rewrite pop none保留原标签。GE0/0/2作为BD20的普通成员承接原双标签帧，终端B按同样标签收发。内层30不应进入该子接口。

## 完整配置

**R1**，系统视图录入，最后执行 `commit`、`return`：

```vortexros-config
enable switch
bridge-domain 20
#
interface GE0/0/1.200 mode l2
 encapsulation qinq vid 200 ce-vid 20 to 29
 rewrite pop none
 bridge-domain 20
#
interface GE0/0/2
 bridge-domain 20
#
return
```

**终端 A（Linux，使用干净测试接口）**：

```sh
sudo ip link set Ethernet0 up
sudo ip link add link Ethernet0 name Ethernet0.200 type vlan id 200
sudo ip link set Ethernet0.200 up
sudo ip link add link Ethernet0.200 name Ethernet0.20 type vlan id 20
sudo ip link set Ethernet0.20 up
sudo ip addr add 192.0.2.11/24 dev Ethernet0.20
sudo ip link add link Ethernet0.200 name Ethernet0.29 type vlan id 29
sudo ip link set Ethernet0.29 up
sudo ip addr add 198.51.100.11/24 dev Ethernet0.29
sudo ip link add link Ethernet0.200 name Ethernet0.30 type vlan id 30
sudo ip link set Ethernet0.30 up
sudo ip addr add 203.0.113.11/24 dev Ethernet0.30
```

**终端 B（Linux，使用干净测试接口）**：

```sh
sudo ip link set Ethernet0 up
sudo ip link add link Ethernet0 name Ethernet0.200 type vlan id 200
sudo ip link set Ethernet0.200 up
sudo ip link add link Ethernet0.200 name Ethernet0.20 type vlan id 20
sudo ip link set Ethernet0.20 up
sudo ip addr add 192.0.2.22/24 dev Ethernet0.20
sudo ip link add link Ethernet0.200 name Ethernet0.29 type vlan id 29
sudo ip link set Ethernet0.29 up
sudo ip addr add 198.51.100.22/24 dev Ethernet0.29
sudo ip link add link Ethernet0.200 name Ethernet0.30 type vlan id 30
sudo ip link set Ethernet0.30 up
sudo ip addr add 203.0.113.22/24 dev Ethernet0.30
```

## Display 实测结果

本例保留旧版接口详情。当前版本只在物理口显示 `Flow steering`。

```vortexros-cli
display interface GE0/0/1.200
```

```text
<VortexROS> display interface GE0/0/1.200
GE0/0/1.200 current state : UP
Line protocol current state : UP
Description:
Layer 2 Sub-interface
L2 Payload MTU : 1500 bytes
Hardware address : 5254-0042-1000
Last physical up time   : 2026-12-22 11:38:39 UTC+00:00
Physical is 802.1Q sub-interface
VPN-Instance Name is default
Encapsulation is QinQ, Outer VLAN 200, Inner VLAN 20 to 29, TPID 0x8100 (actual)
VLAN tag rewrite (actual): preserve tags
Bridge-domain: 20 (member)
Current system time: 2026-12-22 11:39:21 UTC+00:00
Current input rate 847 bits/sec, 0 packets/sec
Current output rate 847 bits/sec, 0 packets/sec

Input:  22 packets, 2020 bytes
Output: 49 packets, 4338 bytes

Dataplane statistics:
  Detailed counters     : disabled
  Flow steering         : disabled
  Punted packets        : 0
  Receive errors        : 0
  Transmit errors       : 0
```

```text
<VortexROS> display bridge-domain 20

Forwarding      : on    Unknown unicast flood : off    Learning      : on
ARP termination : off   ARP unicast forward   : off    MAC aging (s) : 0


BDID        State       Flood       Description
-------------------------------------------------------------------------------
20          up          enable      --
-------------------------------------------------------------------------------

Ports        State  SHG
-------------------------------------------------------------------------------
GE0/0/1.200  up     0
GE0/0/2      up     0
-------------------------------------------------------------------------------

VLANIDs  State
-------------------------------------------------------------------------------
--       --
-------------------------------------------------------------------------------
Total number of ports: 2
```

```text
<VortexROS> display mac-address bridge-domain 20
-------------------------------------------------------------------------------
MAC Address       VLAN/VSI/BD                    Learned-From        Type
-------------------------------------------------------------------------------
3aa9-d449-b29c    -/-/20                         GE0/0/2             dynamic
5254-0056-0100    -/-/20                         GE0/0/1.200         dynamic
5254-0056-0101    -/-/20                         GE0/0/2             dynamic
-------------------------------------------------------------------------------
Total items displayed = 3
```

## 终端业务实测

对应业务探测：

```text
PING 192.0.2.22 (192.0.2.22) 56(84) bytes of data.
64 bytes from 192.0.2.22: icmp_seq=1 ttl=64 time=0.586 ms
64 bytes from 192.0.2.22: icmp_seq=2 ttl=64 time=0.363 ms
64 bytes from 192.0.2.22: icmp_seq=3 ttl=64 time=0.326 ms

--- 192.0.2.22 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2035ms
rtt min/avg/max/mdev = 0.326/0.425/0.586/0.114 ms
```

对应业务探测：

```text
PING 198.51.100.22 (198.51.100.22) 56(84) bytes of data.
64 bytes from 198.51.100.22: icmp_seq=1 ttl=64 time=0.434 ms
64 bytes from 198.51.100.22: icmp_seq=2 ttl=64 time=0.354 ms
64 bytes from 198.51.100.22: icmp_seq=3 ttl=64 time=0.322 ms

--- 198.51.100.22 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2038ms
rtt min/avg/max/mdev = 0.322/0.370/0.434/0.047 ms
```

内层30的不匹配对照：

```text
PING 203.0.113.22 (203.0.113.22) 56(84) bytes of data.

--- 203.0.113.22 ping statistics ---
3 packets transmitted, 0 received, 100% packet loss, time 2048ms
```

## 撤销与注意事项

先停用终端的测试流，撤销 R1 的子接口或 VLAN/BD 关联并提交，再删除未被其他业务引用的对象。终端上的 VLAN 子接口按内层、外层顺序删除。QinQ 的物理路径 MTU应容纳两层标签；`rewrite pop none`保留标签，并不表示把报文当作无标签三层流量处理。
