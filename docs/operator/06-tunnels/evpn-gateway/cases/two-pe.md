---
nav_title: 双 VTEP 的桥域网关
---

# 双 VTEP 的桥域网关

## 拓扑与配置条件

![两端接入终端通过两台 VTEP 互联，R1 提供桥域网关](two-pe.svg)

R1、R2 的 GE0/0/1 直连并承载底层，GE0/0/2 各接一台 Linux 终端。终端 A 使用 203.0.113.11/24、2001:db8:43::11/64，终端 B 使用 .12 和 ::12。两端使用相同的 BD 65536、VNI 65010 和 RT，R1 在 Vbdif65536 上提供 .254 与 ::fe 网关。预先完成数据面激活。

## 完整配置

分别在系统视图录入，再执行 `commit`、`return`。

**R1**

```vortexros-config
enable switch
interface GE0/0/1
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
interface GE0/0/2
 bridge-domain 65536
#
interface Nve 1
 source 192.0.2.1
 vni 65010 head-end peer-list protocol bgp
#
interface Vbdif65536
 mac-address 02:76:81:43:00:fe
 ip address 203.0.113.254 255.255.255.0
 ipv6 enable
 ipv6 address 2001:db8:43::fe 64
#
return
```

**R2**

```vortexros-config
enable switch
interface GE0/0/1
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
interface GE0/0/2
 bridge-domain 65536
#
interface Nve 1
 source 192.0.2.2
 vni 65010 head-end peer-list protocol bgp
#
return
```

**终端 A（Linux）**：

```sh
sudo ip link set Ethernet0 up
sudo ip address add 203.0.113.11/24 dev Ethernet0
sudo ip -6 address add 2001:db8:43::11/64 dev Ethernet0
sudo ip route replace default via 203.0.113.254
sudo ip -6 route replace default via 2001:db8:43::fe
```

**终端 B（Linux）**：

```sh
sudo ip link set Ethernet0 up
sudo ip address add 203.0.113.12/24 dev Ethernet0
sudo ip -6 address add 2001:db8:43::12/64 dev Ethernet0
sudo ip route replace default via 203.0.113.254
sudo ip -6 route replace default via 2001:db8:43::fe
```

## 对应配置的实测结果

以下结果对应本页地址和端口。动态计数、时间和隧道编号以实际设备为准。

**R1**

```text
<VortexROS> display bgp evpn peer
BGP local router ID : 192.0.2.1
 Local AS number : 65000
 Total number of peers : 1                 Peers in established state : 1

  Peer            V          AS  MsgRcvd  MsgSent  OutQ  Up/Down       State       PrefRcv
  192.0.2.2       4       65000       14       10     0  00:00:51      Established       4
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
 *>    0:48:0276-8143-00fe:32:203.0.113.254                           192.0.2.1
 *>    0:48:0276-8143-00fe:128:2001:db8:43::fe                        192.0.2.1
 *>    0:48:0276-8143-00fe:128:fe80::76:81ff:fe43:fe                  192.0.2.1

 Route Distinguisher: 65000:1102
       Network(EthTagId/MacAddrLen/MacAddr/IpAddrLen/IpAddr)          NextHop
 *>i   0:48:0200-0002-0012:0:0.0.0.0                                  192.0.2.2
 *>i   0:48:0200-0002-0012:32:203.0.113.12                            192.0.2.2
 *>i   0:48:0200-0002-0012:128:2001:db8:43::12                        192.0.2.2

 Total Number of MAC Routes: 9
```

**R1**

```text
<VortexROS> display vxlan tunnel
Tunnel ID   Source                                    Destination                               State     Type
--------------------------------------------------------------------------------------------------------------------
7           192.0.2.1                                 192.0.2.2                                 up        L2 dynamic
--------------------------------------------------------------------------------------------------------------------
 Number of vxlan tunnel :
 Total: 1    Static: 0    L2 dynamic: 1    L3 dynamic: 0    Unmanaged: 0
```

本例的历史回显中，`Ethernet1` 对应 `GE0/0/2`。

**R1**

```text
<VortexROS> display bridge-domain 65536
Forwarding      : on    Unknown unicast flood : off    Learning      : on
ARP termination : on    ARP unicast forward   : off    MAC aging (s) : 0

VNI: 65010
BVI: Vbdif65536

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
203.0.113.12        02:00:00:02:00:12
2001:db8:43::12     02:00:00:02:00:12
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
  192.0.2.1       4       65000       10       14     0  00:00:55      Established       7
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
 *>i   0:48:0276-8143-00fe:32:203.0.113.254                           192.0.2.1
 *>i   0:48:0276-8143-00fe:128:2001:db8:43::fe                        192.0.2.1
 *>i   0:48:0276-8143-00fe:128:fe80::76:81ff:fe43:fe                  192.0.2.1

 Route Distinguisher: 65000:1102
       Network(EthTagId/MacAddrLen/MacAddr/IpAddrLen/IpAddr)          NextHop
 *>    0:48:0200-0002-0012:0:0.0.0.0                                  192.0.2.2
 *>    0:48:0200-0002-0012:32:203.0.113.12                            192.0.2.2
 *>    0:48:0200-0002-0012:128:2001:db8:43::12                        192.0.2.2

 Total Number of MAC Routes: 9
```

**R2**

```text
<VortexROS> display vxlan tunnel
Tunnel ID   Source                                    Destination                               State     Type
--------------------------------------------------------------------------------------------------------------------
7           192.0.2.2                                 192.0.2.1                                 up        L2 dynamic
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

ARP termination IP     MAC address
-------------------------------------------------------------------------------
203.0.113.254          02:76:81:43:00:fe
203.0.113.11           02:00:00:01:00:11
203.0.113.12           02:00:00:02:00:12
fe80::76:81ff:fe43:fe  02:76:81:43:00:fe
2001:db8:43::fe        02:76:81:43:00:fe
2001:db8:43::12        02:00:00:02:00:12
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
0276-8143-00fe    -/-/65536                      192.0.2.1           dynamic
-------------------------------------------------------------------------------
Total items displayed = 3
```

**终端 A 到终端 B**

```text
PING 203.0.113.12 (203.0.113.12) 56(84) bytes of data.
64 bytes from 203.0.113.12: icmp_seq=1 ttl=64 time=0.773 ms
64 bytes from 203.0.113.12: icmp_seq=2 ttl=64 time=0.678 ms
64 bytes from 203.0.113.12: icmp_seq=3 ttl=64 time=0.681 ms

--- 203.0.113.12 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2049ms
rtt min/avg/max/mdev = 0.678/0.710/0.773/0.044 ms
```

**终端 B 到终端 A**

```text
PING 203.0.113.11 (203.0.113.11) 56(84) bytes of data.
64 bytes from 203.0.113.11: icmp_seq=1 ttl=64 time=0.429 ms
64 bytes from 203.0.113.11: icmp_seq=2 ttl=64 time=0.677 ms
64 bytes from 203.0.113.11: icmp_seq=3 ttl=64 time=0.577 ms

--- 203.0.113.11 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2042ms
rtt min/avg/max/mdev = 0.429/0.561/0.677/0.101 ms
```

**同桥域 IPv6 互通**

```text
PING 2001:db8:43::12 (2001:db8:43::12) 56 data bytes
64 bytes from 2001:db8:43::12: icmp_seq=1 ttl=64 time=0.410 ms
64 bytes from 2001:db8:43::12: icmp_seq=2 ttl=64 time=0.627 ms
64 bytes from 2001:db8:43::12: icmp_seq=3 ttl=64 time=0.656 ms

--- 2001:db8:43::12 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2043ms
rtt min/avg/max/mdev = 0.410/0.564/0.656/0.109 ms
```

**终端 B 到远端 IPv4 网关**

```text
PING 203.0.113.254 (203.0.113.254) 56(84) bytes of data.
64 bytes from 203.0.113.254: icmp_seq=1 ttl=64 time=1.02 ms
64 bytes from 203.0.113.254: icmp_seq=2 ttl=64 time=0.682 ms
64 bytes from 203.0.113.254: icmp_seq=3 ttl=64 time=0.638 ms

--- 203.0.113.254 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2043ms
rtt min/avg/max/mdev = 0.638/0.778/1.015/0.168 ms
```

**终端 B 到远端 IPv6 网关**

```text
PING 2001:db8:43::fe (2001:db8:43::fe) 56 data bytes
64 bytes from 2001:db8:43::fe: icmp_seq=1 ttl=64 time=0.959 ms
64 bytes from 2001:db8:43::fe: icmp_seq=2 ttl=64 time=0.768 ms
64 bytes from 2001:db8:43::fe: icmp_seq=3 ttl=64 time=0.647 ms

--- 2001:db8:43::fe ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2043ms
rtt min/avg/max/mdev = 0.647/0.791/0.959/0.128 ms
```

## 撤销与注意事项

删除 R1 的网关使用 `undo interface Vbdif65536` 并提交，再检查 R2 的两条网关 MAC/IP 通告消失。此时桥域和 VNI 仍在，不能把撤销网关等同于删除整个二层业务。Anycast 部署须在每台提供相同网关的 PE 上配置一致的 IP/MAC，并在对应 Vbdif 下启用 `vxlan anycast-gateway enable`；不要仅复制普通网关地址而遗漏 Anycast 语义。
