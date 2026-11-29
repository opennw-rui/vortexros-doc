---
nav_title: 普通 VLAN 与高位 BD 并存、隔离及恢复
---

# 普通 VLAN 与高位 BD 并存、隔离及恢复

## 拓扑与配置条件

![三台 PE、两个高位业务域与独立客户终端](example-3.svg)

P1、P3 经 P2 互联，三个 LoopBack0 的 VTEP 地址为10.255.0.1、.2、.3。VNI65010对应BD65536，VNI65020对应BD65537；普通 VLAN101/102及VNI5010/5020同时保留。BD65536/65537直接关联业务口，不使用 `l2 binding vlan`，也不借用普通 VID 编码高位域。

| 业务 | P1 接入口 | P3 接入口 | 两端客户地址 |
| --- | --- | --- | --- |
| BD65536 / VNI65010 | Ethernet7 | Ethernet4 | 198.19.43.11、.33；2001:db8:43::11、::33 |
| BD65537 / VNI65020 | Ethernet8 | Ethernet5 | 同上，使用另一对独立终端 |
| 普通 VLAN101/102 | Ethernet6 | Ethernet3 | 保留普通 VLAN 接入，按各自 VLAN 的地址规划 |

两个高位域使用独立终端，允许地址重叠；不能把重叠网段放在同一终端的同一路由表中再用路由选出口。P2另外以Ethernet7接入BD65536，可作为第三站点的组播订阅端。

## 三台 PE 的完整配置

先完成接口准备和数据面激活。以下来自实际 Running 配置，仅把实验物理端口名一致地整理成图中的 EthernetX；地址、BD、VNI和协议参数没有改写。没有配置的物理口保留空段。分别在系统视图录入并执行 `commit`、`return`，验证后 `save`。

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
bridge-domain 65536
 vxlan vni 65010
 evpn
  route-distinguisher 65000:1101
  vpn-target 65000:65010 export-extcommunity
  vpn-target 65000:65010 import-extcommunity
#
bridge-domain 65537
 vxlan vni 65020
 evpn
  route-distinguisher 65000:1102
  vpn-target 65000:65020 export-extcommunity
  vpn-target 65000:65020 import-extcommunity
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
 bridge-domain 65536
#
interface Ethernet8
 bridge-domain 65537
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
 vni 65010 head-end peer-list protocol bgp
 vni 65020 head-end peer-list protocol bgp
#
ip route-static 10.255.0.2 255.255.255.255 10.201.12.2
ip route-static 10.255.0.3 255.255.255.255 10.201.12.2
#
bgp 65000
 router-id 10.255.0.1
 peer 10.255.0.2 as-number 65000
 peer 10.255.0.2 connect-interface LoopBack0
 peer 10.255.0.3 as-number 65000
 peer 10.255.0.3 connect-interface LoopBack0
 #
 ipv4-family unicast
 #
 l2vpn-family evpn
  peer 10.255.0.3 enable
  peer 10.255.0.2 enable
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
vlan batch 1
#
bridge-domain 65536
 vxlan vni 65010
 evpn
  route-distinguisher 65000:2101
  vpn-target 65000:65010 export-extcommunity
  vpn-target 65000:65010 import-extcommunity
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
interface Ethernet7
 bridge-domain 65536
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
 vni 65010 head-end peer-list protocol bgp
#
ip route-static 10.255.0.1 255.255.255.255 10.201.12.1
ip route-static 10.255.0.3 255.255.255.255 10.201.23.3
#
bgp 65000
 router-id 10.255.0.2
 peer 10.255.0.1 as-number 65000
 peer 10.255.0.1 connect-interface LoopBack0
 peer 10.255.0.3 as-number 65000
 peer 10.255.0.3 connect-interface LoopBack0
 #
 ipv4-family unicast
 #
 l2vpn-family evpn
  peer 10.255.0.1 enable
  peer 10.255.0.3 enable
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
bridge-domain 65536
 vxlan vni 65010
 evpn
  route-distinguisher 65000:3101
  vpn-target 65000:65010 export-extcommunity
  vpn-target 65000:65010 import-extcommunity
#
bridge-domain 65537
 vxlan vni 65020
 evpn
  route-distinguisher 65000:3102
  vpn-target 65000:65020 export-extcommunity
  vpn-target 65000:65020 import-extcommunity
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
interface Ethernet4
 bridge-domain 65536
#
interface Ethernet5
 bridge-domain 65537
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
 vni 65010 head-end peer-list protocol bgp
 vni 65020 head-end peer-list protocol bgp
#
ip route-static 10.255.0.1 255.255.255.255 10.201.23.2
ip route-static 10.255.0.2 255.255.255.255 10.201.23.2
#
bgp 65000
 router-id 10.255.0.3
 peer 10.255.0.1 as-number 65000
 peer 10.255.0.1 connect-interface LoopBack0
 peer 10.255.0.2 as-number 65000
 peer 10.255.0.2 connect-interface LoopBack0
 #
 ipv4-family unicast
 #
 l2vpn-family evpn
  peer 10.255.0.1 enable
  peer 10.255.0.2 enable
#
return
```

## 客户终端

每个业务域分别使用两台终端，终端Ethernet0直接接上表对应业务口。左端与右端分别执行：

**PC-A1、PC-A2（各自在独立设备上）**

```sh
sudo ip addr add 198.19.43.11/24 dev Ethernet0
sudo ip -6 addr add 2001:db8:43::11/64 dev Ethernet0
sudo ip link set Ethernet0 up
```

**PC-B1、PC-B2（各自在独立设备上）**

```sh
sudo ip addr add 198.19.43.33/24 dev Ethernet0
sudo ip -6 addr add 2001:db8:43::33/64 dev Ethernet0
sudo ip link set Ethernet0 up
```

从左端执行 `ping 198.19.43.33`、`ping -6 2001:db8:43::33`；从右端探测 .11、::11。此处为同域二层通信，不需要默认路由。

## Display 实测结果

以下是 integrated-r20 在完成学习、撤销和恢复后采集的结果。物理端口名按同一映射整理，MAC、远端VTEP和表项保留实测值。

**P1**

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
Ethernet7  up     0
-------------------------------------------------------------------------------

VLANIDs  State
-------------------------------------------------------------------------------
--       --
-------------------------------------------------------------------------------
Total number of ports: 1
```

**P1**

```text
<VortexROS> display bridge-domain 65537
Forwarding      : on    Unknown unicast flood : off    Learning      : on
ARP termination : on    ARP unicast forward   : off    MAC aging (s) : 0

VNI: 65020

BDID        State       Flood       Description
-------------------------------------------------------------------------------
65537       up          enable      --
-------------------------------------------------------------------------------

Ports      State  SHG
-------------------------------------------------------------------------------
Ethernet8  up     0
-------------------------------------------------------------------------------

VLANIDs  State
-------------------------------------------------------------------------------
--       --
-------------------------------------------------------------------------------
Total number of ports: 1
```

**P1**

```text
<VortexROS> display mac-address bridge-domain 65536
-------------------------------------------------------------------------------
MAC Address       VLAN/VSI/BD                    Learned-From        Type
-------------------------------------------------------------------------------
0276-8100-000a    -/-/65536                      Ethernet7           dynamic
0276-8100-0014    -/-/65536                      10.255.0.3          dynamic
0276-8143-0044    -/-/65536                      10.255.0.3          dynamic
1a02-2f5b-06d9    -/-/65536                      10.255.0.2          dynamic
5e98-21f6-0de0    -/-/65536                      Ethernet7           dynamic
-------------------------------------------------------------------------------
Total items displayed = 5
```

**P1**

```text
<VortexROS> display mac-address bridge-domain 65537
-------------------------------------------------------------------------------
MAC Address       VLAN/VSI/BD                    Learned-From        Type
-------------------------------------------------------------------------------
0276-8100-000a    -/-/65537                      10.255.0.3          dynamic
2277-0c0c-e4ac    -/-/65537                      10.255.0.3          dynamic
2ec7-1e10-a472    -/-/65537                      Ethernet8           dynamic
-------------------------------------------------------------------------------
Total items displayed = 3
```

**P3**

```text
<VortexROS> display vxlan tunnel
Tunnel ID   Source                                    Destination                               State     Type
--------------------------------------------------------------------------------------------------------------------
18          10.255.0.3                                10.255.0.1                                up        L2 dynamic
24          10.255.0.3                                10.255.0.1                                up        L2 dynamic
19          10.255.0.3                                10.255.0.1                                up        L2 dynamic
21          10.255.0.3                                10.255.0.1                                up        L2 dynamic
27          10.255.0.3                                10.255.0.2                                up        L2 dynamic
--------------------------------------------------------------------------------------------------------------------
 Number of vxlan tunnel :
 Total: 5    Static: 0    L2 dynamic: 5    L3 dynamic: 0    Unmanaged: 0
```

## 业务、隔离与恢复结果

本轮在相同三PE配置下完成以下实际报文验证：

| 操作 | 实际观察 |
| --- | --- |
| 两域使用相同客户 VID101及相同测试源MAC发送 | 同域正确接收，另一域不接收；客户标签保持。 |
| 两域分别使用同一组 IPv4/IPv6 地址 | 两域各自双向通信，EVPN MAC/IP按VNI区分。 |
| 查询已知端点的ARP/ND | 本地应答，跨VXLAN未出现对应广播/NS请求；未知端点请求仍按域泛洪。 |
| 端点迁移及旧位置撤销 | Type-2 MAC/IP切换到新位置，旧位置表项撤销，另一业务域保持。 |
| 撤销P1 Nve1的VNI65010 | 该VNI的远端MAC/IP撤销，VNI65020继续收发；重新配置后恢复。 |
| 独立重启FRR和VPP | 两次恢复后MAC/IP重新学习、同域通信和跨域隔离均恢复。 |
| 第三VTEP加入、离开组播订阅 | 跨VXLAN复制选择有订阅的出口；撤销和VPP重启后重新报告可恢复。 |

组播出口状态通过高位BD专用API维护，普通VLAN范围及其上层应用不变。当前没有用于手工维护高位MDB的公开CLI，本例的业务配置不能替代组播控制器下发订阅状态；不要用普通 `bridge vlan` 命令代替该API，也不要把BD编号截断成VID。STP、MST/MSTP继续使用普通VLAN范围，不在此处配置高位MSTP。

## 维护和撤销

在P1 Nve1下执行 `undo vni 65010 head-end peer-list protocol bgp` 并提交，重复两个业务域的报文探测及MAC查询。重新加入该VNI后重测；只有发生故障的域应受影响。删除整个业务时，先撤销接入接口和NVE引用，再删除无引用的BD。VPP运行编号由系统分配，不是本页用户配置的BD编号，不能从一次运行结果推定下一次仍相同。
