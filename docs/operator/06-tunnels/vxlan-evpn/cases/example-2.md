---
nav_title: 两个 VTEP 的高位 BD 与动态学习
---


# 两个 VTEP 的高位 BD 与动态学习

## 拓扑

![终端 A 和终端 B 经两台 VTEP 及 VNI 65010 二层互联](example-2.svg)

## 配置条件

先配置两端底层接口、BGP EVPN 邻居和 VTEP 源。两个站点的 VNI 与 RT 相同，RD 分别配置。

R1、R2 通过各自的 Ethernet0 直连，地址分别为 192.0.2.1/24 和 192.0.2.2/24。终端 A 接 R1 的 Ethernet1，地址为 203.0.113.11/24，示例 MAC 为 `0200-0001-0011`。终端 B 接 R2 的 Ethernet1，地址为 203.0.113.12/24，示例 MAC 为 `0200-0002-0012`。两端同用高位 BD 65536 和 VNI 65010，并选不同 RD。

## 配置步骤

两台设备分别在系统视图录入各自的配置片段，退出功能视图后提交。

**R1**

```vortexros-config
enable switch
interface Ethernet 0
 ip address 192.0.2.1 255.255.255.0
#
evpn-overlay enable
#
bgp 65000
 router-id 192.0.2.1
 peer 192.0.2.2 as-number 65000
 l2vpn-family evpn
  peer 192.0.2.2 enable
#
bridge-domain 65536
 vxlan vni 65010
 evpn
  route-distinguisher 65000:1101
  vpn-target 65000:65010 import-extcommunity
  vpn-target 65000:65010 export-extcommunity
#
interface Ethernet 1
 bridge-domain 65536
#
interface Nve 1
 source 192.0.2.1
 vni 65010 head-end peer-list protocol bgp
#
return
```

**R2**

```vortexros-config
enable switch
interface Ethernet 0
 ip address 192.0.2.2 255.255.255.0
#
evpn-overlay enable
#
bgp 65000
 router-id 192.0.2.2
 peer 192.0.2.1 as-number 65000
 l2vpn-family evpn
  peer 192.0.2.1 enable
#
bridge-domain 65536
 vxlan vni 65010
 evpn
  route-distinguisher 65000:1102
  vpn-target 65000:65010 import-extcommunity
  vpn-target 65000:65010 export-extcommunity
#
interface Ethernet 1
 bridge-domain 65536
#
interface Nve 1
 source 192.0.2.2
 vni 65010 head-end peer-list protocol bgp
#
return
```

## 验证方法

对照{ref}`本功能页的实测结果 <recorded-result-06-tunnels-vxlan-evpn>`可以核对设备实际显示的字段或业务表现。不同拓扑请按本案例的地址和接口检查。

对照以下命令和预期结果核对设备状态。

```vortexros-cli
display bgp evpn all routing-table inclusive-route
display bgp evpn all routing-table mac-route
display vxlan tunnel
display bridge-domain 65536
display mac-address bridge-domain 65536
```

先检查 Type-3 路由和对端 VTEP。终端 A 向终端 B 发起 ping 并收到响应后，用 Type-2 路由和 MAC 表核对两端的学习结果。


在 R2 上，终端 B 的 MAC 对应本地 `Ethernet1`，终端 A 的 MAC 对应远端 VTEP `192.0.2.1`。本例只做同网段二层互联，可在终端查看对端的 ARP 表项，并在 VTEP 上用 MAC 表验证转发路径。

撤销 R2 的 NVE 下 VNI 65010 动态对等项，确认远端路径撤销且本地接入配置仍在。重新添加后，确认远端 MAC 和终端互通恢复。

## 终端完整配置

终端 A 接 R1 Ethernet1，终端 B 接 R2 Ethernet1；Linux 网卡名按实际系统替换。

**终端 A**：

```sh
sudo ip link set Ethernet0 address 02:00:00:01:00:11
sudo ip link set Ethernet0 up
sudo ip address add 203.0.113.11/24 dev Ethernet0
sudo ip -6 address add 2001:db8:43::11/64 dev Ethernet0
```

**终端 B**：

```sh
sudo ip link set Ethernet0 address 02:00:00:02:00:12
sudo ip link set Ethernet0 up
sudo ip address add 203.0.113.12/24 dev Ethernet0
sudo ip -6 address add 2001:db8:43::12/64 dev Ethernet0
```

示例 MAC 仅用于核对表项，实际网络应使用终端自己的唯一单播 MAC。本例为同网段二层延伸，不需要配置默认网关。

## 对应配置的 r20 实测结果

以下结果对应本页地址和端口。动态计数、时间和隧道编号以实际设备为准。

**R1**

```text
<VortexROS> display bgp evpn peer
BGP local router ID : 192.0.2.1
 Local AS number : 65000
 Total number of peers : 1                 Peers in established state : 1

  Peer            V          AS  MsgRcvd  MsgSent  OutQ  Up/Down       State       PrefRcv
  192.0.2.2       4       65000        6        7     0  00:00:07      Established       2
```

**R1**

```text
<VortexROS> display bgp evpn all routing-table inclusive-route
Local AS number : 65000
 BGP Local router ID is 192.0.2.1
 Status codes: * - valid, > - best, i - internal
 EVPN address family:

 Route Distinguisher: 65000:1101
       Network                                                        NextHop
 *>    0:32:192.0.2.1                                                 192.0.2.1

 Route Distinguisher: 65000:1102
       Network                                                        NextHop
 *>i   0:32:192.0.2.2                                                 192.0.2.2

 Total Number of Inclusive Routes: 2
```

**R1**

```text
<VortexROS> display bgp evpn all routing-table mac-route
Local AS number : 65000
 BGP Local router ID is 192.0.2.1
 Status codes: * - valid, > - best, i - internal
 EVPN address family:

 Route Distinguisher: 65000:1101
       Network(EthTagId/MacAddrLen/MacAddr/IpAddrLen/IpAddr)          NextHop
 *>    0:48:0200-0001-0011:0:0.0.0.0                                  192.0.2.1
 *>    0:48:0200-0001-0011:32:203.0.113.11                            192.0.2.1
 *>    0:48:0200-0001-0011:128:2001:db8:43::11                        192.0.2.1

 Route Distinguisher: 65000:1102
       Network(EthTagId/MacAddrLen/MacAddr/IpAddrLen/IpAddr)          NextHop
 *>i   0:48:0200-0002-0012:0:0.0.0.0                                  192.0.2.2

 Total Number of MAC Routes: 4
```

**R1**

```text
<VortexROS> display vxlan tunnel
Tunnel ID   Source                                    Destination                               State     Type
--------------------------------------------------------------------------------------------------------------------
6           192.0.2.1                                 192.0.2.2                                 up        L2 dynamic
--------------------------------------------------------------------------------------------------------------------
 Number of vxlan tunnel :
 Total: 1    Static: 0    L2 dynamic: 1    L3 dynamic: 0    Unmanaged: 0
```

**R1**

```text
<VortexROS> display bridge-domain 65536
Forwarding      : on    Unknown unicast flood : off    Learning      : on
ARP termination : on    ARP unicast forward   : off    MAC aging (s) : 0

VNI: 65010

BDID        State       Flood       Description
-------------------------------------------------------------------------------
65536       up          enable      --
-------------------------------------------------------------------------------

Ports      State  SHG
-------------------------------------------------------------------------------
Ethernet1  up     0
-------------------------------------------------------------------------------

VLANIDs  State
-------------------------------------------------------------------------------
--       --
-------------------------------------------------------------------------------
Total number of ports: 1

ARP termination IP  MAC address
-------------------------------------------------------------------------------
203.0.113.11        02:00:00:01:00:11
2001:db8:43::11     02:00:00:01:00:11
-------------------------------------------------------------------------------
```

**R1**

```text
<VortexROS> display mac-address bridge-domain 65536
-------------------------------------------------------------------------------
MAC Address       VLAN/VSI/BD                    Learned-From        Type
-------------------------------------------------------------------------------
0200-0001-0011    -/-/65536                      Ethernet1           dynamic
0200-0002-0012    -/-/65536                      192.0.2.2           dynamic
-------------------------------------------------------------------------------
Total items displayed = 2
```

**R2**

```text
<VortexROS> display bgp evpn peer
BGP local router ID : 192.0.2.2
 Local AS number : 65000
 Total number of peers : 1                 Peers in established state : 1

  Peer            V          AS  MsgRcvd  MsgSent  OutQ  Up/Down       State       PrefRcv
  192.0.2.1       4       65000        7        6     0  00:00:12      Established       4
```

**R2**

```text
<VortexROS> display bgp evpn all routing-table inclusive-route
Local AS number : 65000
 BGP Local router ID is 192.0.2.2
 Status codes: * - valid, > - best, i - internal
 EVPN address family:

 Route Distinguisher: 65000:1101
       Network                                                        NextHop
 *>i   0:32:192.0.2.1                                                 192.0.2.1

 Route Distinguisher: 65000:1102
       Network                                                        NextHop
 *>    0:32:192.0.2.2                                                 192.0.2.2

 Total Number of Inclusive Routes: 2
```

**R2**

```text
<VortexROS> display bgp evpn all routing-table mac-route
Local AS number : 65000
 BGP Local router ID is 192.0.2.2
 Status codes: * - valid, > - best, i - internal
 EVPN address family:

 Route Distinguisher: 65000:1101
       Network(EthTagId/MacAddrLen/MacAddr/IpAddrLen/IpAddr)          NextHop
 *>i   0:48:0200-0001-0011:0:0.0.0.0                                  192.0.2.1
 *>i   0:48:0200-0001-0011:32:203.0.113.11                            192.0.2.1
 *>i   0:48:0200-0001-0011:128:2001:db8:43::11                        192.0.2.1

 Route Distinguisher: 65000:1102
       Network(EthTagId/MacAddrLen/MacAddr/IpAddrLen/IpAddr)          NextHop
 *>    0:48:0200-0002-0012:0:0.0.0.0                                  192.0.2.2

 Total Number of MAC Routes: 4
```

**R2**

```text
<VortexROS> display vxlan tunnel
Tunnel ID   Source                                    Destination                               State     Type
--------------------------------------------------------------------------------------------------------------------
6           192.0.2.2                                 192.0.2.1                                 up        L2 dynamic
--------------------------------------------------------------------------------------------------------------------
 Number of vxlan tunnel :
 Total: 1    Static: 0    L2 dynamic: 1    L3 dynamic: 0    Unmanaged: 0
```

**R2**

```text
<VortexROS> display bridge-domain 65536
Forwarding      : on    Unknown unicast flood : off    Learning      : on
ARP termination : on    ARP unicast forward   : off    MAC aging (s) : 0

VNI: 65010

BDID        State       Flood       Description
-------------------------------------------------------------------------------
65536       up          enable      --
-------------------------------------------------------------------------------

Ports      State  SHG
-------------------------------------------------------------------------------
Ethernet1  up     0
-------------------------------------------------------------------------------

VLANIDs  State
-------------------------------------------------------------------------------
--       --
-------------------------------------------------------------------------------
Total number of ports: 1

ARP termination IP  MAC address
-------------------------------------------------------------------------------
203.0.113.11        02:00:00:01:00:11
2001:db8:43::11     02:00:00:01:00:11
-------------------------------------------------------------------------------
```

**R2**

```text
<VortexROS> display mac-address bridge-domain 65536
-------------------------------------------------------------------------------
MAC Address       VLAN/VSI/BD                    Learned-From        Type
-------------------------------------------------------------------------------
0200-0001-0011    -/-/65536                      192.0.2.1           dynamic
0200-0002-0012    -/-/65536                      Ethernet1           dynamic
-------------------------------------------------------------------------------
Total items displayed = 2
```

**终端 A 到终端 B**

```text
PING 203.0.113.12 (203.0.113.12) 56(84) bytes of data.
64 bytes from 203.0.113.12: icmp_seq=1 ttl=64 time=1051 ms
64 bytes from 203.0.113.12: icmp_seq=2 ttl=64 time=1.06 ms
64 bytes from 203.0.113.12: icmp_seq=3 ttl=64 time=0.521 ms

--- 203.0.113.12 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2051ms
rtt min/avg/max/mdev = 0.521/350.772/1050.740/494.951 ms, pipe 2
```

**终端 B 到终端 A**

```text
PING 203.0.113.11 (203.0.113.11) 56(84) bytes of data.
64 bytes from 203.0.113.11: icmp_seq=1 ttl=64 time=0.342 ms
64 bytes from 203.0.113.11: icmp_seq=2 ttl=64 time=0.585 ms
64 bytes from 203.0.113.11: icmp_seq=3 ttl=64 time=0.566 ms

--- 203.0.113.11 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2064ms
rtt min/avg/max/mdev = 0.342/0.497/0.585/0.110 ms
```

**同桥域 IPv6 互通**

```text
PING 2001:db8:43::12 (2001:db8:43::12) 56 data bytes
64 bytes from 2001:db8:43::12: icmp_seq=1 ttl=64 time=0.641 ms
64 bytes from 2001:db8:43::12: icmp_seq=2 ttl=64 time=0.563 ms
64 bytes from 2001:db8:43::12: icmp_seq=3 ttl=64 time=0.418 ms

--- 2001:db8:43::12 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2041ms
rtt min/avg/max/mdev = 0.418/0.540/0.641/0.092 ms
```

**撤销 R2 动态 VNI 后**

```text
PING 203.0.113.12 (203.0.113.12) 56(84) bytes of data.

--- 203.0.113.12 ping statistics ---
3 packets transmitted, 0 received, 100% packet loss, time 2069ms
```

**恢复 R2 动态 VNI 后**

```text
PING 203.0.113.12 (203.0.113.12) 56(84) bytes of data.
64 bytes from 203.0.113.12: icmp_seq=1 ttl=64 time=0.618 ms
64 bytes from 203.0.113.12: icmp_seq=2 ttl=64 time=0.571 ms
64 bytes from 203.0.113.12: icmp_seq=3 ttl=64 time=0.687 ms

--- 203.0.113.12 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2040ms
rtt min/avg/max/mdev = 0.571/0.625/0.687/0.047 ms
```
