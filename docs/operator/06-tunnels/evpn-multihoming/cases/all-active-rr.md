---
nav_title: 三PE、独立RR与双归CE的完整配置
---

# 三PE、独立RR与双归CE的完整配置

## 拓扑与配置条件

![P1和P2接入同一CE，P3接远端，RR连接P2](all-active-rr.svg)

P1、P2、P3使用VortexROS，P4是运行FRR的独立路由反射器。它只处理EVPN路由，不承载客户数据。物理底层是P1—P2—P3，P4从P2另一个三层端口接入。CE是Linux静态聚合终端，两路分别接P1、P2；H3单归P3。

| 设备 | 底层连接 | VTEP / Router ID | 客户接入 |
| --- | --- | --- | --- |
| P1 | Ethernet0：10.201.12.1/24→P2 | 10.255.0.1/32 | Ethernet7加入Eth-Trunk1；Ethernet6保留单归接入口 |
| P2 | Ethernet0：10.201.12.2/24；Ethernet1：10.201.23.2/24；Ethernet8：10.201.24.2/24 | 10.255.0.2/32 | Ethernet7加入Eth-Trunk1 |
| P3 | Ethernet0：10.201.23.3/24→P2 | 10.255.0.3/32 | Ethernet3连接H3 |
| P4 RR | Ethernet0：10.201.24.4/24→P2 | 10.255.0.4/32 | 无客户接入 |
| CE | Ethernet0→P1 Ethernet7；Ethernet1→P2 Ethernet7 | Eth-Trunk1：192.0.2.12/24 | MAC0200-0000-1212 |
| H3 | Ethernet0→P3 Ethernet3 | 192.0.2.3/24 | 单归终端 |

三台PE使用AS65000。P1/P2的ESI相同，业务VLAN101、BD101、VNI5010及RT一致，RD各自唯一。CE两口属于同一个静态聚合，不能独立配置相同IP后冒充聚合。先完成三层底层及LoopBack0可达，再配置EVPN。

三台PE均与P4建立EVPN会话，P1/P3另外保留一条直接EVPN会话。因此P3可能同时从直连邻居和RR收到同一条路由的不同路径；本例验证接入故障和恢复，不将其当作仅有一条RR控制路径的故障案例。

## 三台 VortexROS PE 的完整配置

下列配置来自本轮Running查询，实验物理端口按上图一致整理为EthernetX，未改变地址、ESI、VNI或协议参数。保留普通VLAN102和空物理口段，便于和完整回显对照。分别在系统视图录入，执行 `commit`、`return`；验证后执行 `save`。

**P1**

```vortexros-config
#
sysname P1
#
enable switch
#
evpn-overlay enable
#
vlan batch 1 101 to 102
#
bridge-domain 101
 l2 binding vlan 101
 vxlan vni 5010
 evpn
  route-distinguisher 65000:101
  vpn-target 65000:5010 export-extcommunity
  vpn-target 65000:5010 import-extcommunity
#
bridge-domain 102
 l2 binding vlan 102
 vxlan vni 5020
 evpn
  route-distinguisher 65000:102
  vpn-target 65000:5020 export-extcommunity
  vpn-target 65000:5020 import-extcommunity
#
interface Eth-Trunk1
 esi 0000.1111.2222.1111.1111
 portswitch
 port link-type trunk
 port trunk pvid vlan 101
 port trunk allow-pass vlan 101
#
interface Ethernet4
#
interface Ethernet5
#
interface Ethernet0
 ip address 10.201.12.1 255.255.255.0
#
interface Ethernet6
 portswitch
 port link-type trunk
 port trunk pvid vlan 101
 port trunk allow-pass vlan 101 to 102
#
interface Ethernet7
 eth-trunk 1
#
interface Ethernet1
#
interface Ethernet2
#
interface Ethernet3
#
interface LoopBack0
 ip address 10.255.0.1 255.255.255.255
#
interface Nve1
 source 10.255.0.1
 vni 5010 head-end peer-list protocol bgp
 vni 5020 head-end peer-list protocol bgp
#
ip route-static 10.255.0.2 255.255.255.255 10.201.12.2
ip route-static 10.255.0.3 255.255.255.255 10.201.12.2
ip route-static 10.255.0.4 255.255.255.255 10.201.12.2
#
bgp 65000
 router-id 10.255.0.1
 peer 10.255.0.3 as-number 65000
 peer 10.255.0.3 connect-interface LoopBack0
 peer 10.255.0.4 as-number 65000
 peer 10.255.0.4 connect-interface LoopBack0
 #
 ipv4-family unicast
 #
 l2vpn-family evpn
  peer 10.255.0.3 enable
  peer 10.255.0.4 enable
#
return
```

**P2**

```vortexros-config
#
sysname P2
#
enable switch
#
evpn-overlay enable
#
vlan batch 1 101
#
bridge-domain 101
 l2 binding vlan 101
 vxlan vni 5010
 evpn
  route-distinguisher 65000:201
  vpn-target 65000:5010 export-extcommunity
  vpn-target 65000:5010 import-extcommunity
#
interface Eth-Trunk1
 esi 0000.1111.2222.1111.1111
 portswitch
 port link-type trunk
 port trunk pvid vlan 101
 port trunk allow-pass vlan 101
#
interface Ethernet4
#
interface Ethernet5
#
interface Ethernet6
#
interface Ethernet0
 ip address 10.201.12.2 255.255.255.0
#
interface Ethernet1
 ip address 10.201.23.2 255.255.255.0
#
interface Ethernet8
 ip address 10.201.24.2 255.255.255.0
#
interface Ethernet7
 eth-trunk 1
#
interface Ethernet2
#
interface Ethernet3
#
interface LoopBack0
 ip address 10.255.0.2 255.255.255.255
#
interface Nve1
 source 10.255.0.2
 vni 5010 head-end peer-list protocol bgp
#
ip route-static 10.255.0.1 255.255.255.255 10.201.12.1
ip route-static 10.255.0.3 255.255.255.255 10.201.23.3
ip route-static 10.255.0.4 255.255.255.255 10.201.24.4
#
bgp 65000
 router-id 10.255.0.2
 peer 10.255.0.4 as-number 65000
 peer 10.255.0.4 connect-interface LoopBack0
 #
 ipv4-family unicast
 #
 l2vpn-family evpn
  peer 10.255.0.4 enable
#
return
```

**P3**

```vortexros-config
#
sysname P3
#
enable switch
#
evpn-overlay enable
#
vlan batch 1 101 to 102
#
bridge-domain 101
 l2 binding vlan 101
 vxlan vni 5010
 evpn
  route-distinguisher 65000:301
  vpn-target 65000:5010 export-extcommunity
  vpn-target 65000:5010 import-extcommunity
#
bridge-domain 102
 l2 binding vlan 102
 vxlan vni 5020
 evpn
  route-distinguisher 65000:302
  vpn-target 65000:5020 export-extcommunity
  vpn-target 65000:5020 import-extcommunity
#
interface Ethernet2
#
interface Ethernet0
 ip address 10.201.23.3 255.255.255.0
#
interface Ethernet3
 portswitch
 port link-type trunk
 port trunk pvid vlan 101
 port trunk allow-pass vlan 101 to 102
#
interface Ethernet1
#
interface LoopBack0
 ip address 10.255.0.3 255.255.255.255
#
interface Nve1
 source 10.255.0.3
 vni 5010 head-end peer-list protocol bgp
 vni 5020 head-end peer-list protocol bgp
#
ip route-static 10.255.0.1 255.255.255.255 10.201.23.2
ip route-static 10.255.0.2 255.255.255.255 10.201.23.2
ip route-static 10.255.0.4 255.255.255.255 10.201.23.2
#
bgp 65000
 router-id 10.255.0.3
 peer 10.255.0.1 as-number 65000
 peer 10.255.0.1 connect-interface LoopBack0
 peer 10.255.0.4 as-number 65000
 peer 10.255.0.4 connect-interface LoopBack0
 #
 ipv4-family unicast
 #
 l2vpn-family evpn
  peer 10.255.0.1 enable
  peer 10.255.0.4 enable
#
return
```

## P4 路由反射器

P4是本例已有的Linux/FRR设备，下列两段分别是Linux接口路由命令和FRR配置，不是VortexROS CLI。先启用FRR的BGP服务，再载入配置并保存。

```sh
sudo ip link set Ethernet0 up
sudo ip addr add 10.201.24.4/24 dev Ethernet0
sudo ip addr add 10.255.0.4/32 dev lo
sudo ip route add 10.255.0.1/32 via 10.201.24.2
sudo ip route add 10.255.0.2/32 via 10.201.24.2
sudo ip route add 10.255.0.3/32 via 10.201.24.2
```

```text
frr version 10.7.1-vortexros-1.14-dev
frr defaults traditional
hostname VortexROS
no vrrp default accept
service integrated-vtysh-config
!
router bgp 65000
 bgp router-id 10.255.0.4
 no bgp ebgp-requires-policy
 neighbor 10.255.0.1 remote-as 65000
 neighbor 10.255.0.1 update-source 10.255.0.4
 neighbor 10.255.0.2 remote-as 65000
 neighbor 10.255.0.2 update-source 10.255.0.4
 neighbor 10.255.0.3 remote-as 65000
 neighbor 10.255.0.3 update-source 10.255.0.4
 !
 address-family l2vpn evpn
  neighbor 10.255.0.1 activate
  neighbor 10.255.0.1 route-reflector-client
  neighbor 10.255.0.2 activate
  neighbor 10.255.0.2 route-reflector-client
  neighbor 10.255.0.3 activate
  neighbor 10.255.0.3 route-reflector-client
 exit-address-family
exit
!
end
```

## 客户终端

**CE（Linux）**：两路静态聚合，本文将聚合口命名为Eth-Trunk1。CE物理端口名、聚合口名分别按本文命名整理，地址和MAC保留实测值。

```sh
sudo ip link add Eth-Trunk1 type bond mode balance-xor xmit_hash_policy layer3+4
sudo ip link set Eth-Trunk1 address 02:00:00:00:12:12
sudo ip link set Ethernet0 down
sudo ip link set Ethernet1 down
sudo ip link set Ethernet0 master Eth-Trunk1
sudo ip link set Ethernet1 master Eth-Trunk1
sudo ip link set Ethernet0 up
sudo ip link set Ethernet1 up
sudo ip link set Eth-Trunk1 up
sudo ip addr add 192.0.2.12/24 dev Eth-Trunk1
```

**H3（Linux）**：VLAN101通过未标记帧接入。

```sh
sudo ip link set Ethernet0 up
sudo ip addr add 192.0.2.3/24 dev Ethernet0
sudo ip link add link Ethernet0 name Ethernet0.102 type vlan id 102
sudo ip link set Ethernet0.102 address 02:00:00:00:03:02
sudo ip link set Ethernet0.102 up
sudo ip addr add 198.18.2.3/24 dev Ethernet0.102
```

**H1（Linux）**：保留P1 Ethernet6上的单归终端及另一个普通VLAN。本例的多归属业务探测使用VLAN101。

```sh
sudo ip link set Ethernet0 up
sudo ip addr add 192.0.2.1/24 dev Ethernet0
sudo ip link add link Ethernet0 name Ethernet0.102 type vlan id 102
sudo ip link set Ethernet0.102 address 02:00:00:00:01:02
sudo ip link set Ethernet0.102 up
sudo ip addr add 198.18.2.1/24 dev Ethernet0.102
```

## 初始 Display 实测结果

以下采集于当前版本的上述拓扑。只整理物理端口显示名；ESI、DF角色、MAC和下一跳保留原值。

**P1**

```text
<VortexROS> display bgp evpn peer
 BGP local router ID : 10.255.0.1
 Local AS number : 65000
 Total number of peers : 2                 Peers in established state : 2

  Peer            V          AS  MsgRcvd  MsgSent  OutQ  Up/Down       State       PrefRcv
  10.255.0.3      4       65000       10       29     0  00:02:59      Established       4
  10.255.0.4      4       65000       36       27     0  00:02:48      Established      10
```

**P1**

```text
<VortexROS> display bgp evpn ethernet-segment verbose
EVPN Ethernet Segment Detail Information
ESI                            Location       Access state  DF role  DF preference  VNI count  Remote VTEPs
-----------------------------------------------------------------------------------------------------------
00:00:11:11:22:22:11:11:11:11  local, remote  Up            DF       32767          1          10.255.0.2
-----------------------------------------------------------------------------------------------------------
Total: 1
```

**P2**

```text
<VortexROS> display bgp evpn ethernet-segment verbose
EVPN Ethernet Segment Detail Information
ESI                            Location       Access state  DF role  DF preference  VNI count  Remote VTEPs
-----------------------------------------------------------------------------------------------------------
00:00:11:11:22:22:11:11:11:11  local, remote  Up            Non-DF   32767          1          10.255.0.1
-----------------------------------------------------------------------------------------------------------
Total: 1
```

**P3**

```text
<VortexROS> display bgp evpn all routing-table ad-route
 Local AS number : 65000
 BGP Local router ID is 10.255.0.3
 Status codes: * - valid, > - best, i - internal
 EVPN address family:

 Route Distinguisher: 65000:101
       Network                                                        NextHop
 *>i   [1]:[0]:[00:00:11:11:22:22:11:11:11:11]:[32]:[0.0.0.0]:[0]     10.255.0.1
 * i   [1]:[0]:[00:00:11:11:22:22:11:11:11:11]:[32]:[0.0.0.0]:[0]     10.255.0.1

 Route Distinguisher: 65000:201
       Network                                                        NextHop
 *>i   [1]:[0]:[00:00:11:11:22:22:11:11:11:11]:[32]:[0.0.0.0]:[0]     10.255.0.2

 Route Distinguisher: 10.255.0.1:4
       Network                                                        NextHop
 *>i   [1]:[4294967295]:[00:00:11:11:22:22:11:11:11:11]:[32]:[0.0.0.0]:[0] 10.255.0.1
 * i   [1]:[4294967295]:[00:00:11:11:22:22:11:11:11:11]:[32]:[0.0.0.0]:[0] 10.255.0.1

 Route Distinguisher: 10.255.0.2:3
       Network                                                        NextHop
 *>i   [1]:[4294967295]:[00:00:11:11:22:22:11:11:11:11]:[32]:[0.0.0.0]:[0] 10.255.0.2

 Total Number of Ethernet A-D Routes: 4
```

**P3**

```text
<VortexROS> display bgp evpn all routing-table es-route
 Local AS number : 65000
 BGP Local router ID is 10.255.0.3
 Status codes: * - valid, > - best, i - internal
 EVPN address family:

 Route Distinguisher: 10.255.0.1:4
       Network                                                        NextHop
 *>i   [4]:[00:00:11:11:22:22:11:11:11:11]:[32]:[10.255.0.1]          10.255.0.1
 * i   [4]:[00:00:11:11:22:22:11:11:11:11]:[32]:[10.255.0.1]          10.255.0.1

 Route Distinguisher: 10.255.0.2:3
       Network                                                        NextHop
 *>i   [4]:[00:00:11:11:22:22:11:11:11:11]:[32]:[10.255.0.2]          10.255.0.2

 Total Number of Ethernet Segment Routes: 2
```

**P3**

```text
<VortexROS> display mac-address bridge-domain 101
-------------------------------------------------------------------------------
MAC Address       VLAN/VSI/BD                    Learned-From        Type
-------------------------------------------------------------------------------
0200-0000-1212    -/-/101                        -                   dynamic
02fe-5632-13b7    -/-/101                        10.255.0.1          dynamic
02fe-6b9c-0b5c    -/-/101                        10.255.0.1          dynamic
32d2-a445-3a3b    -/-/101                        10.255.0.1          dynamic
ce80-8de4-5f0b    -/-/101                        Ethernet3           dynamic
d667-bdbe-52de    -/-/101                        10.255.0.2          dynamic
-------------------------------------------------------------------------------
Total items displayed = 6
```

P3的CE MAC `0200-0000-1212` 对应多归属下一跳组；本轮MAC查询的Learned-From为 `-`，该列不展开组内多个出口。不能把它解释为没有路由，也不能据此判断只有一路。需要结合Type-1/Type-4、两端接入状态与下面的实际故障切换验证。

## 成员故障与恢复

先在P1关闭接入成员，再在CE上关闭连接P1的对应口。后者用于明确只保留CE到P2的可用物理路径。

```vortexros-config
interface Ethernet7
 shutdown
#
return
```

```vortexros-cli
commit
return
```

```sh
sudo ip link set Ethernet0 down
```

P1成员关闭后的真实状态：

**P1**

```text
<VortexROS> display bgp evpn ethernet-segment verbose
EVPN Ethernet Segment Detail Information
ESI                            Location       Access state  DF role  DF preference  VNI count  Remote VTEPs
-----------------------------------------------------------------------------------------------------------
00:00:11:11:22:22:11:11:11:11  local, remote  Down          Non-DF   32767          1          10.255.0.2
-----------------------------------------------------------------------------------------------------------
Total: 1
```

**P2**

```text
<VortexROS> display bgp evpn ethernet-segment verbose
EVPN Ethernet Segment Detail Information
ESI                            Location  Access state  DF role  DF preference  VNI count  Remote VTEPs
------------------------------------------------------------------------------------------------------
00:00:11:11:22:22:11:11:11:11  local     Up            DF       32767          1          -
------------------------------------------------------------------------------------------------------
Total: 1
```

### 初始双活

```text
$ ping -c 3 -W 2 192.0.2.3
PING 192.0.2.3 (192.0.2.3) 56(84) bytes of data.
64 bytes from 192.0.2.3: icmp_seq=1 ttl=64 time=19.2 ms
64 bytes from 192.0.2.3: icmp_seq=2 ttl=64 time=16.2 ms
64 bytes from 192.0.2.3: icmp_seq=3 ttl=64 time=13.6 ms

--- 192.0.2.3 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2002ms
rtt min/avg/max/mdev = 13.624/16.350/19.197/2.276 ms
```

### 仅保留CE到P2的链路

```text
$ ping -c 3 -W 2 192.0.2.3
PING 192.0.2.3 (192.0.2.3) 56(84) bytes of data.
64 bytes from 192.0.2.3: icmp_seq=1 ttl=64 time=12.2 ms
64 bytes from 192.0.2.3: icmp_seq=2 ttl=64 time=9.12 ms
64 bytes from 192.0.2.3: icmp_seq=3 ttl=64 time=5.82 ms

--- 192.0.2.3 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2003ms
rtt min/avg/max/mdev = 5.817/9.038/12.176/2.596 ms
```

### 恢复P1成员和CE对应端口

```text
$ ping -c 3 -W 2 192.0.2.3
PING 192.0.2.3 (192.0.2.3) 56(84) bytes of data.
64 bytes from 192.0.2.3: icmp_seq=1 ttl=64 time=13.4 ms
64 bytes from 192.0.2.3: icmp_seq=2 ttl=64 time=19.0 ms
64 bytes from 192.0.2.3: icmp_seq=3 ttl=64 time=18.8 ms

--- 192.0.2.3 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2003ms
rtt min/avg/max/mdev = 13.428/17.055/18.978/2.566 ms
```

恢复时在P1 Ethernet7下执行 `undo shutdown` 并提交，在CE执行 `sudo ip link set Ethernet0 up`。本轮另外通过了P2成员故障以及P1、P2的独立VPP重启恢复，均重新核对实际转发、Type-1/Type-4和ES状态；不把服务已启动单独记为业务成功。

## 撤销与注意事项

先迁移客户流量并解除两端ES接入，再撤销NVE和BGP对应引用，最后删除无引用的BD、聚合和VLAN。只撤销一条接入时，不应删除共享的EVPN BGP会话。DF主要约束指定方向的广播、未知单播和组播转发，All-Active不等于两台PE都可以无条件复制同一泛洪报文。本例的实际业务验证为IPv4二层流量，不将这一结果扩大为所有IPv6或网关组合的验收。
