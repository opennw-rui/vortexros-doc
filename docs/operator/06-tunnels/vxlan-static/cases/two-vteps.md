---
nav_title: 两个 VTEP 的静态二层互通
---


# 两个 VTEP 的静态二层互通

## 拓扑

![两个站点通过各自 Ethernet1 接入 VLAN 100 并跨 VXLAN 互通](two-vteps.svg)

## 配置条件

两端 VTEP 的底层地址彼此可达，启用相应的桥域和数据面。选择相同 VNI，并规划每端本地接入口。

R1 和 R2 各用 Ethernet0 作为底层，地址分别为 192.0.2.1/24 和 192.0.2.2/24。终端 A、B 分别接 R1、R2 的 Ethernet1，地址分别为 203.0.113.11/24 和 203.0.113.12/24。两台设备都使用 VLAN 100、BD 11 和 VNI 1011。

## 配置步骤

两台设备分别在系统视图录入各自的配置片段，退出功能视图后提交。

**R1**

```vortexros-config
interface Ethernet 0
 ip address 192.0.2.1 255.255.255.0
#
enable switch
#
vlan 100
#
interface Ethernet 1
 portswitch
 port link-type access
 port default vlan 100
#
bridge-domain 11
 l2 binding vlan 100
 vxlan vni 1011
#
interface Nve 1
 source 192.0.2.1
 vni 1011 head-end peer-list 192.0.2.2
#
return
```

**R2**

```vortexros-config
interface Ethernet 0
 ip address 192.0.2.2 255.255.255.0
#
enable switch
#
vlan 100
#
interface Ethernet 1
 portswitch
 port link-type access
 port default vlan 100
#
bridge-domain 11
 l2 binding vlan 100
 vxlan vni 1011
#
interface Nve 1
 source 192.0.2.2
 vni 1011 head-end peer-list 192.0.2.1
#
return
```

## 验证方法

```vortexros-cli
display vxlan tunnel
display bridge-domain 11
display mac-address
```

每端只有一个远端 VTEP，VNI 为 1011。终端互相 ping 后，检查桥域本地口和远端 MAC 出口，确认隧道计数增长。撤去静态列表条目后，相应远端应从该 VNI 消失。

## 对应配置的实测结果

以下节选对应上面两台设备的配置，使用 VortexROS 0.1.0-dev（integrated-r20）。地址与端口未作替换；时间、计数和动态学习结果会随实际环境变化。

**R1**

```text
<VortexROS> display vxlan tunnel
Tunnel ID   Source                                    Destination                               State     Type
----------------------------------------------------------------------------------------------------------------
7           192.0.2.1                                 192.0.2.2                                 up        static
----------------------------------------------------------------------------------------------------------------
 Number of vxlan tunnel :
 Total: 1    Static: 1    L2 dynamic: 0    L3 dynamic: 0    Unmanaged: 0
```

**R1**

```text
<VortexROS> display bridge-domain 11
Forwarding      : on    Unknown unicast flood : off    Learning      : on
ARP termination : off   ARP unicast forward   : off    MAC aging (s) : 0

VNI: 1011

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

**R1**

```text
<VortexROS> display mac-address
-------------------------------------------------------------------------------
MAC Address       VLAN/VSI/BD                    Learned-From        Type
-------------------------------------------------------------------------------
-------------------------------------------------------------------------------
Total items displayed = 0
```

**R2**

```text
<VortexROS> display vxlan tunnel
Tunnel ID   Source                                    Destination                               State     Type
----------------------------------------------------------------------------------------------------------------
7           192.0.2.2                                 192.0.2.1                                 up        static
----------------------------------------------------------------------------------------------------------------
 Number of vxlan tunnel :
 Total: 1    Static: 1    L2 dynamic: 0    L3 dynamic: 0    Unmanaged: 0
```

**R2**

```text
<VortexROS> display bridge-domain 11
Forwarding      : on    Unknown unicast flood : off    Learning      : on
ARP termination : off   ARP unicast forward   : off    MAC aging (s) : 0

VNI: 1011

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

**R2**

```text
<VortexROS> display mac-address
-------------------------------------------------------------------------------
MAC Address       VLAN/VSI/BD                    Learned-From        Type
-------------------------------------------------------------------------------
-------------------------------------------------------------------------------
Total items displayed = 0
```

**R1**

```text
<VortexROS> ping -c 3 192.0.2.2
PING 192.0.2.2 (192.0.2.2) 56(84) bytes of data.
64 bytes from 192.0.2.2: icmp_seq=1 ttl=64 time=2.10 ms
64 bytes from 192.0.2.2: icmp_seq=2 ttl=64 time=0.668 ms
64 bytes from 192.0.2.2: icmp_seq=3 ttl=64 time=0.651 ms

--- 192.0.2.2 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2065ms
rtt min/avg/max/mdev = 0.651/1.138/2.095/0.676 ms
```

**R2**

```text
<VortexROS> ping -c 3 192.0.2.1
PING 192.0.2.1 (192.0.2.1) 56(84) bytes of data.
64 bytes from 192.0.2.1: icmp_seq=1 ttl=64 time=0.812 ms
64 bytes from 192.0.2.1: icmp_seq=2 ttl=64 time=0.556 ms
64 bytes from 192.0.2.1: icmp_seq=3 ttl=64 time=0.627 ms

--- 192.0.2.1 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2089ms
rtt min/avg/max/mdev = 0.556/0.665/0.812/0.107 ms
```
