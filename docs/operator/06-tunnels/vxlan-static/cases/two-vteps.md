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


## 终端完整配置

终端 A、B 分别接入两端 Ethernet1，不使用默认网关即可验证同网段二层延伸。以下命令在各自 Linux 终端执行；替换真实网卡名。

**终端 A**

```sh
sudo ip link set Ethernet0 up
sudo ip address add 203.0.113.11/24 dev Ethernet0
sudo ip -6 address add 2001:db8:43::11/64 dev Ethernet0
```

**终端 B**

```sh
sudo ip link set Ethernet0 up
sudo ip address add 203.0.113.12/24 dev Ethernet0
sudo ip -6 address add 2001:db8:43::12/64 dev Ethernet0
```

## 验证方法

```vortexros-cli
display vxlan tunnel
display bridge-domain 11
display mac-address
```

每端只有一个远端 VTEP，VNI 为 1011。终端互相 ping 后，检查桥域本地口和远端 MAC 出口，确认隧道计数增长。撤去静态列表条目后，相应远端应从该 VNI 消失。




## 对应配置的实测结果

以下是上述配置在当前版本上重新采集的稳定状态。CLI 节选只去除命令回显和提示符，动态计数、计时和会话编号以实际设备为准。

### 配置后

**PC1**

```text
<VortexROS> ping -c 3 -W 1 203.0.113.12
PING 203.0.113.12 (203.0.113.12) 56(84) bytes of data.
64 bytes from 203.0.113.12: icmp_seq=1 ttl=64 time=0.481 ms
64 bytes from 203.0.113.12: icmp_seq=2 ttl=64 time=0.583 ms
64 bytes from 203.0.113.12: icmp_seq=3 ttl=64 time=0.617 ms

--- 203.0.113.12 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2043ms
rtt min/avg/max/mdev = 0.481/0.560/0.617/0.057 ms

```

**PC2**

```text
<VortexROS> ping -c 3 -W 1 203.0.113.11
PING 203.0.113.11 (203.0.113.11) 56(84) bytes of data.
64 bytes from 203.0.113.11: icmp_seq=1 ttl=64 time=0.353 ms
64 bytes from 203.0.113.11: icmp_seq=2 ttl=64 time=0.600 ms
64 bytes from 203.0.113.11: icmp_seq=3 ttl=64 time=0.566 ms

--- 203.0.113.11 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2041ms
rtt min/avg/max/mdev = 0.353/0.506/0.600/0.109 ms

```

**R1**

```text
<VortexROS> display vxlan tunnel
Tunnel ID   Source                                    Destination                               State     Type
----------------------------------------------------------------------------------------------------------------
5           192.0.2.1                                 192.0.2.2                                 up        static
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
0200-0001-0011    -/-/11                         Ethernet1           dynamic
0200-0002-0012    -/-/11                         192.0.2.2           dynamic
-------------------------------------------------------------------------------
Total items displayed = 2
```

**R2**

```text
<VortexROS> display vxlan tunnel
Tunnel ID   Source                                    Destination                               State     Type
----------------------------------------------------------------------------------------------------------------
5           192.0.2.2                                 192.0.2.1                                 up        static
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
0200-0001-0011    -/-/11                         192.0.2.1           dynamic
0200-0002-0012    -/-/11                         Ethernet1           dynamic
-------------------------------------------------------------------------------
Total items displayed = 2
```

**PC1**

```text
<VortexROS> ping -6 -c 3 -W 1 2001:db8:43::12
PING 2001:db8:43::12 (2001:db8:43::12) 56 data bytes
64 bytes from 2001:db8:43::12: icmp_seq=1 ttl=64 time=0.531 ms
64 bytes from 2001:db8:43::12: icmp_seq=2 ttl=64 time=0.549 ms
64 bytes from 2001:db8:43::12: icmp_seq=3 ttl=64 time=0.596 ms

--- 2001:db8:43::12 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2041ms
rtt min/avg/max/mdev = 0.531/0.558/0.596/0.027 ms

```

### 撤销静态 VNI 后

**R2**

```text
<VortexROS> display vxlan tunnel
Tunnel ID   Source                                    Destination                               State     Type
--------------------------------------------------------------------------------------------------------------
--------------------------------------------------------------------------------------------------------------
 Number of vxlan tunnel :
 Total: 0    Static: 0    L2 dynamic: 0    L3 dynamic: 0    Unmanaged: 0
```

**PC1**

```text
<VortexROS> ping -c 3 -W 1 203.0.113.12
PING 203.0.113.12 (203.0.113.12) 56(84) bytes of data.

--- 203.0.113.12 ping statistics ---
3 packets transmitted, 0 received, 100% packet loss, time 2073ms


```

### 恢复静态 VNI 后

**PC1**

```text
<VortexROS> ping -c 3 -W 1 203.0.113.12
PING 203.0.113.12 (203.0.113.12) 56(84) bytes of data.
64 bytes from 203.0.113.12: icmp_seq=1 ttl=64 time=0.599 ms
64 bytes from 203.0.113.12: icmp_seq=2 ttl=64 time=0.533 ms
64 bytes from 203.0.113.12: icmp_seq=3 ttl=64 time=0.598 ms

--- 203.0.113.12 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2043ms
rtt min/avg/max/mdev = 0.533/0.576/0.599/0.030 ms

```

**PC2**

```text
<VortexROS> ping -c 3 -W 1 203.0.113.11
PING 203.0.113.11 (203.0.113.11) 56(84) bytes of data.
64 bytes from 203.0.113.11: icmp_seq=1 ttl=64 time=0.371 ms
64 bytes from 203.0.113.11: icmp_seq=2 ttl=64 time=0.640 ms
64 bytes from 203.0.113.11: icmp_seq=3 ttl=64 time=0.633 ms

--- 203.0.113.11 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2041ms
rtt min/avg/max/mdev = 0.371/0.548/0.640/0.125 ms

```

**R1**

```text
<VortexROS> display vxlan tunnel
Tunnel ID   Source                                    Destination                               State     Type
----------------------------------------------------------------------------------------------------------------
5           192.0.2.1                                 192.0.2.2                                 up        static
----------------------------------------------------------------------------------------------------------------
 Number of vxlan tunnel :
 Total: 1    Static: 1    L2 dynamic: 0    L3 dynamic: 0    Unmanaged: 0
```

**R1**

```text
<VortexROS> display mac-address
-------------------------------------------------------------------------------
MAC Address       VLAN/VSI/BD                    Learned-From        Type
-------------------------------------------------------------------------------
0200-0001-0011    -/-/11                         Ethernet1           dynamic
0200-0002-0012    -/-/11                         192.0.2.2           dynamic
-------------------------------------------------------------------------------
Total items displayed = 2
```

**R2**

```text
<VortexROS> display vxlan tunnel
Tunnel ID   Source                                    Destination                               State     Type
----------------------------------------------------------------------------------------------------------------
5           192.0.2.2                                 192.0.2.1                                 up        static
----------------------------------------------------------------------------------------------------------------
 Number of vxlan tunnel :
 Total: 1    Static: 1    L2 dynamic: 0    L3 dynamic: 0    Unmanaged: 0
```

**R2**

```text
<VortexROS> display mac-address
-------------------------------------------------------------------------------
MAC Address       VLAN/VSI/BD                    Learned-From        Type
-------------------------------------------------------------------------------
0200-0001-0011    -/-/11                         192.0.2.1           dynamic
0200-0002-0012    -/-/11                         Ethernet1           dynamic
-------------------------------------------------------------------------------
Total items displayed = 2
```

**终端 A**

```text
$ ping -c 3 -W 1 203.0.113.12
PING 203.0.113.12 (203.0.113.12) 56(84) bytes of data.
64 bytes from 203.0.113.12: icmp_seq=1 ttl=64 time=0.481 ms
64 bytes from 203.0.113.12: icmp_seq=2 ttl=64 time=0.583 ms
64 bytes from 203.0.113.12: icmp_seq=3 ttl=64 time=0.617 ms

--- 203.0.113.12 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2043ms
rtt min/avg/max/mdev = 0.481/0.560/0.617/0.057 ms

```

**终端 B**

```text
$ ping -c 3 -W 1 203.0.113.11
PING 203.0.113.11 (203.0.113.11) 56(84) bytes of data.
64 bytes from 203.0.113.11: icmp_seq=1 ttl=64 time=0.353 ms
64 bytes from 203.0.113.11: icmp_seq=2 ttl=64 time=0.600 ms
64 bytes from 203.0.113.11: icmp_seq=3 ttl=64 time=0.566 ms

--- 203.0.113.11 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2041ms
rtt min/avg/max/mdev = 0.353/0.506/0.600/0.109 ms

```

**终端 A**

```text
$ ping -6 -c 3 -W 1 2001:db8:43::12
PING 2001:db8:43::12 (2001:db8:43::12) 56 data bytes
64 bytes from 2001:db8:43::12: icmp_seq=1 ttl=64 time=0.531 ms
64 bytes from 2001:db8:43::12: icmp_seq=2 ttl=64 time=0.549 ms
64 bytes from 2001:db8:43::12: icmp_seq=3 ttl=64 time=0.596 ms

--- 2001:db8:43::12 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2041ms
rtt min/avg/max/mdev = 0.531/0.558/0.596/0.027 ms

```

**终端 A**

```text
$ ping -c 3 -W 1 203.0.113.12
PING 203.0.113.12 (203.0.113.12) 56(84) bytes of data.

--- 203.0.113.12 ping statistics ---
3 packets transmitted, 0 received, 100% packet loss, time 2073ms


```

**终端 A**

```text
$ ping -c 3 -W 1 203.0.113.12
PING 203.0.113.12 (203.0.113.12) 56(84) bytes of data.
64 bytes from 203.0.113.12: icmp_seq=1 ttl=64 time=0.599 ms
64 bytes from 203.0.113.12: icmp_seq=2 ttl=64 time=0.533 ms
64 bytes from 203.0.113.12: icmp_seq=3 ttl=64 time=0.598 ms

--- 203.0.113.12 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2043ms
rtt min/avg/max/mdev = 0.533/0.576/0.599/0.030 ms

```

**终端 B**

```text
$ ping -c 3 -W 1 203.0.113.11
PING 203.0.113.11 (203.0.113.11) 56(84) bytes of data.
64 bytes from 203.0.113.11: icmp_seq=1 ttl=64 time=0.371 ms
64 bytes from 203.0.113.11: icmp_seq=2 ttl=64 time=0.640 ms
64 bytes from 203.0.113.11: icmp_seq=3 ttl=64 time=0.633 ms

--- 203.0.113.11 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2041ms
rtt min/avg/max/mdev = 0.371/0.548/0.640/0.125 ms

```
