---
nav_title: 双 BD 的接入与独立撤销
---

# 双 BD 的接入与独立撤销

## 拓扑与配置条件

![两台 VTEP 分别通过同一业务口承载两个客户 VLAN](two-bridge-domains.svg)

| 对象 | R1 / PC-A | R2 / PC-B |
| --- | --- | --- |
| 底层 GE0/0/1 | 192.0.2.1/24 | 192.0.2.2/24 |
| 业务 GE0/0/2 | Trunk，PVID101，允许101/102 | 相同 |
| VLAN101 / BD101 / VNI5010 | PC-A 203.0.113.11、2001:db8:101::11 | PC-B 203.0.113.12、2001:db8:101::12 |
| VLAN102 / BD102 / VNI5020 | PC-A 198.18.2.11、2001:db8:102::11 | PC-B 198.18.2.12、2001:db8:102::12 |

各IPv4业务地址使用/24，IPv6使用/64。本例在同一对VTEP之间建立两个普通VLAN业务域。VLAN101从PC发送不带标签的帧，由PVID归入业务域；VLAN102使用标签102。VNI和RT在两端一致，RD各自唯一。同域为二层通信，不需要默认网关。

## 完整配置

先完成[接口命名与数据面激活](../../../../installation/05-vpp-startup.md)，确认底层GE0/0/1可达。分别在系统视图录入以下配置，再执行 `commit`、`return`；业务验证后执行 `save`。

**R1**

```vortexros-config
enable switch
#
vlan batch 101 102
#
interface GE0/0/1
 ip address 192.0.2.1 24
#
evpn-overlay enable
#
bgp 65000
 router-id 192.0.2.1
 peer 192.0.2.2 as-number 65000
 l2vpn-family evpn
  peer 192.0.2.2 enable
#
bridge-domain 101
 l2 binding vlan 101
 vxlan vni 5010
 evpn
  route-distinguisher 65000:1101
  vpn-target 65000:5010 import-extcommunity
  vpn-target 65000:5010 export-extcommunity
#
bridge-domain 102
 l2 binding vlan 102
 vxlan vni 5020
 evpn
  route-distinguisher 65000:1102
  vpn-target 65000:5020 import-extcommunity
  vpn-target 65000:5020 export-extcommunity
#
interface GE0/0/2
 portswitch
 port link-type trunk
 port trunk pvid vlan 101
 port trunk allow-pass vlan 101 102
#
interface Nve1
 source 192.0.2.1
 vni 5010 head-end peer-list protocol bgp
 vni 5020 head-end peer-list protocol bgp
#
return
```

**R2**

```vortexros-config
enable switch
#
vlan batch 101 102
#
interface GE0/0/1
 ip address 192.0.2.2 24
#
evpn-overlay enable
#
bgp 65000
 router-id 192.0.2.2
 peer 192.0.2.1 as-number 65000
 l2vpn-family evpn
  peer 192.0.2.1 enable
#
bridge-domain 101
 l2 binding vlan 101
 vxlan vni 5010
 evpn
  route-distinguisher 65000:2101
  vpn-target 65000:5010 import-extcommunity
  vpn-target 65000:5010 export-extcommunity
#
bridge-domain 102
 l2 binding vlan 102
 vxlan vni 5020
 evpn
  route-distinguisher 65000:2102
  vpn-target 65000:5020 import-extcommunity
  vpn-target 65000:5020 export-extcommunity
#
interface GE0/0/2
 portswitch
 port link-type trunk
 port trunk pvid vlan 101
 port trunk allow-pass vlan 101 102
#
interface Nve1
 source 192.0.2.2
 vni 5010 head-end peer-list protocol bgp
 vni 5020 head-end peer-list protocol bgp
#
return
```

## 两端终端

以下命令在两台独立Linux终端操作。GE0/0/1连接本端VTEP的GE0/0/2；子接口只用于VLAN102。应从无重复地址、无同名子接口的测试终端开始。

**PC-A**

```sh
sudo ip link set Ethernet0 up
sudo ip addr add 203.0.113.11/24 dev Ethernet0
sudo ip -6 addr add 2001:db8:101::11/64 dev Ethernet0
sudo ip link add link Ethernet0 name Ethernet0.102 type vlan id 102
sudo ip link set Ethernet0.102 up
sudo ip addr add 198.18.2.11/24 dev Ethernet0.102
sudo ip -6 addr add 2001:db8:102::11/64 dev Ethernet0.102
```

**PC-B**

```sh
sudo ip link set Ethernet0 up
sudo ip addr add 203.0.113.12/24 dev Ethernet0
sudo ip -6 addr add 2001:db8:101::12/64 dev Ethernet0
sudo ip link add link Ethernet0 name Ethernet0.102 type vlan id 102
sudo ip link set Ethernet0.102 up
sudo ip addr add 198.18.2.12/24 dev Ethernet0.102
sudo ip -6 addr add 2001:db8:102::12/64 dev Ethernet0.102
```

## Display 实测结果

本例的历史回显中，`Ethernet1` 对应 `GE0/0/2`。

下面是本例的查询回显。两个 PC 的子接口沿用各自物理口的 MAC，同一 PC 的 MAC 可分别出现在两个桥域。查询时同时核对桥域编号和 MAC。隧道编号、计数和计时随运行状态变化。

**R1**

```text
<VortexROS> display bgp evpn peer
BGP local router ID : 192.0.2.1
 Local AS number : 65000
 Total number of peers : 1                 Peers in established state : 1

  Peer            V          AS  MsgRcvd  MsgSent  OutQ  Up/Down       State       PrefRcv
  192.0.2.2       4       65000       10        8     0  00:00:20      Established       5
```

**R1**

```text
<VortexROS> display bridge-domain 101
Forwarding      : on    Unknown unicast flood : off    Learning      : on
ARP termination : on    ARP unicast forward   : off    MAC aging (s) : 0

VNI: 5010

BDID        State       Flood       Description
-------------------------------------------------------------------------------
101         up          enable      --
-------------------------------------------------------------------------------

Ports  State  SHG
-------------------------------------------------------------------------------
--     --     --
-------------------------------------------------------------------------------

VLANIDs  State
-------------------------------------------------------------------------------
101      up
-------------------------------------------------------------------------------
Total number of ports: 0
```

**R1**

```text
<VortexROS> display bridge-domain 102
Forwarding      : on    Unknown unicast flood : off    Learning      : on
ARP termination : on    ARP unicast forward   : off    MAC aging (s) : 0

VNI: 5020

BDID        State       Flood       Description
-------------------------------------------------------------------------------
102         up          enable      --
-------------------------------------------------------------------------------

Ports  State  SHG
-------------------------------------------------------------------------------
--     --     --
-------------------------------------------------------------------------------

VLANIDs  State
-------------------------------------------------------------------------------
102      up
-------------------------------------------------------------------------------
Total number of ports: 0
```

**R1**

```text
<VortexROS> display vxlan tunnel
Tunnel ID   Source                                    Destination                               State     Type
--------------------------------------------------------------------------------------------------------------------
8           192.0.2.1                                 192.0.2.2                                 up        L2 dynamic
9           192.0.2.1                                 192.0.2.2                                 up        L2 dynamic
--------------------------------------------------------------------------------------------------------------------
 Number of vxlan tunnel :
 Total: 2    Static: 0    L2 dynamic: 2    L3 dynamic: 0    Unmanaged: 0
```

**R1**

```text
<VortexROS> display mac-address bridge-domain 101
-------------------------------------------------------------------------------
MAC Address       VLAN/VSI/BD                    Learned-From        Type
-------------------------------------------------------------------------------
0200-0001-0011    -/-/101                        Ethernet1           dynamic
0200-0002-0012    -/-/101                        192.0.2.2           dynamic
0276-8143-00fe    -/-/101                        192.0.2.2           dynamic
-------------------------------------------------------------------------------
Total items displayed = 3
```

**R1**

```text
<VortexROS> display mac-address bridge-domain 102
-------------------------------------------------------------------------------
MAC Address       VLAN/VSI/BD                    Learned-From        Type
-------------------------------------------------------------------------------
0200-0001-0011    -/-/102                        Ethernet1           dynamic
0200-0002-0012    -/-/102                        192.0.2.2           dynamic
-------------------------------------------------------------------------------
Total items displayed = 2
```

## 业务、撤销与恢复

从两台 PC 分别使用对应接口探测对端。下表中 IPv4 和 IPv6 各发送了三个请求。

| 阶段 | VLAN101 IPv4/IPv6 | VLAN102 IPv4/IPv6 |
| --- | --- | --- |
| 初始 | 双向各3/3 | 双向各3/3 |
| R2撤销VNI5010 | 双向各0/3 | 双向各3/3 |
| R2恢复VNI5010 | 双向各3/3 | 双向各3/3 |

在R2的Nve1下撤销单个VNI：

```vortexros-config
interface Nve1
 undo vni 5010 head-end peer-list protocol bgp
#
return
```

```vortexros-cli
commit
return
```

此时R1的实际MAC回显如下。远端VLAN101表项撤销，VLAN102保留；本地接入口仍可以学习本地MAC。

**R1**

```text
<VortexROS> display mac-address bridge-domain 101
-------------------------------------------------------------------------------
MAC Address       VLAN/VSI/BD                    Learned-From        Type
-------------------------------------------------------------------------------
0200-0001-0011    -/-/101                        Ethernet1           dynamic
-------------------------------------------------------------------------------
Total items displayed = 1
```

**R1**

```text
<VortexROS> display mac-address bridge-domain 102
-------------------------------------------------------------------------------
MAC Address       VLAN/VSI/BD                    Learned-From        Type
-------------------------------------------------------------------------------
0200-0001-0011    -/-/102                        Ethernet1           dynamic
0200-0002-0012    -/-/102                        192.0.2.2           dynamic
-------------------------------------------------------------------------------
Total items displayed = 2
```

**初始，PC-A / VLAN101**

```text
$ ping -c 3 -W 1 -I Ethernet0 203.0.113.12
PING 203.0.113.12 (203.0.113.12) from 203.0.113.11 Ethernet0: 56(84) bytes of data.
64 bytes from 203.0.113.12: icmp_seq=1 ttl=64 time=0.228 ms
64 bytes from 203.0.113.12: icmp_seq=2 ttl=64 time=0.495 ms
64 bytes from 203.0.113.12: icmp_seq=3 ttl=64 time=0.349 ms

--- 203.0.113.12 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2032ms
rtt min/avg/max/mdev = 0.228/0.357/0.495/0.109 ms
```

**初始，PC-A / VLAN102**

```text
$ ping -c 3 -W 1 -I Ethernet0.102 2001:db8:102::12
PING 2001:db8:102::12 (2001:db8:102::12) from 2001:db8:102::11 Ethernet0.102: 56 data bytes
64 bytes from 2001:db8:102::12: icmp_seq=1 ttl=64 time=0.693 ms
64 bytes from 2001:db8:102::12: icmp_seq=2 ttl=64 time=0.674 ms
64 bytes from 2001:db8:102::12: icmp_seq=3 ttl=64 time=0.516 ms

--- 2001:db8:102::12 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2041ms
rtt min/avg/max/mdev = 0.516/0.627/0.693/0.079 ms
```

**撤销后，PC-A / VLAN101**

```text
$ ping -c 3 -W 1 -I Ethernet0 203.0.113.12
PING 203.0.113.12 (203.0.113.12) from 203.0.113.11 Ethernet0: 56(84) bytes of data.

--- 203.0.113.12 ping statistics ---
3 packets transmitted, 0 received, 100% packet loss, time 2083ms
```

**撤销后，PC-A / VLAN102**

```text
$ ping -c 3 -W 1 -I Ethernet0.102 198.18.2.12
PING 198.18.2.12 (198.18.2.12) from 198.18.2.11 Ethernet0.102: 56(84) bytes of data.
64 bytes from 198.18.2.12: icmp_seq=1 ttl=64 time=0.721 ms
64 bytes from 198.18.2.12: icmp_seq=2 ttl=64 time=0.545 ms
64 bytes from 198.18.2.12: icmp_seq=3 ttl=64 time=0.556 ms

--- 198.18.2.12 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2067ms
rtt min/avg/max/mdev = 0.545/0.607/0.721/0.080 ms
```

**恢复后，PC-A / VLAN101**

```text
$ ping -c 3 -W 1 -I Ethernet0 203.0.113.12
PING 203.0.113.12 (203.0.113.12) from 203.0.113.11 Ethernet0: 56(84) bytes of data.
64 bytes from 203.0.113.12: icmp_seq=1 ttl=64 time=0.393 ms
64 bytes from 203.0.113.12: icmp_seq=2 ttl=64 time=0.476 ms
64 bytes from 203.0.113.12: icmp_seq=3 ttl=64 time=0.495 ms

--- 203.0.113.12 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2065ms
rtt min/avg/max/mdev = 0.393/0.454/0.495/0.044 ms
```

恢复时在R2 Nve1重新执行 `vni 5010 head-end peer-list protocol bgp` 并提交。需要拆除整个业务域时，先撤销两端NVE引用及接入VLAN，再删除无引用的BD和VLAN。不要用删除BGP进程代替单个VNI撤销，那会影响共享同一会话的其他业务。
