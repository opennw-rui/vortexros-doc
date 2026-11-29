---
nav_title: 启用 LLDP 并识别两条直连链路
---

# 启用 LLDP 并识别两条直连链路

## 拓扑与配置条件

![R1 与 R2 的设备互联](example-1.svg)

两台设备的 Ethernet0、Ethernet1 分别直连；两台都启用 LLDP。已完成[数据面激活](../../../../installation/05-vpp-startup.md)，两端使用独立 Console 管理；不要把正在使用的管理接口加入本例聚合或桥域。

## 完整配置

分别在系统视图录入以下配置，执行 `commit`、`return`，验证后再 `save`。

**R1**

```vortexros-config
interface Ethernet0
 ip address 192.0.2.1 255.255.255.0
 ipv6 enable
 ipv6 address 2001:db8:12::1 64
#
enable lldp
return
```

**R2**

```vortexros-config
interface Ethernet0
 ip address 192.0.2.2 255.255.255.0
 ipv6 enable
 ipv6 address 2001:db8:12::2 64
#
enable lldp
return
```

## Display 与业务实测结果

以下节选来自上述配置的 integrated-r20 实测。端口与地址未替换，动态计时和计数以自己的设备为准。

**R1**

```text
<VortexROS> ping -c 3 192.0.2.2
PING 192.0.2.2 (192.0.2.2) 56(84) bytes of data.
64 bytes from 192.0.2.2: icmp_seq=1 ttl=64 time=1.39 ms
64 bytes from 192.0.2.2: icmp_seq=2 ttl=64 time=0.721 ms
64 bytes from 192.0.2.2: icmp_seq=3 ttl=64 time=0.729 ms

--- 192.0.2.2 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2016ms
rtt min/avg/max/mdev = 0.721/0.946/1.389/0.313 ms
```

**R1**

```text
<VortexROS> ping ipv6 -c 3 2001:db8:12::2
PING 2001:db8:12::2 (2001:db8:12::2) 56 data bytes
64 bytes from 2001:db8:12::2: icmp_seq=1 ttl=64 time=1.97 ms
64 bytes from 2001:db8:12::2: icmp_seq=2 ttl=64 time=0.774 ms
64 bytes from 2001:db8:12::2: icmp_seq=3 ttl=64 time=0.758 ms

--- 2001:db8:12::2 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2025ms
rtt min/avg/max/mdev = 0.758/1.166/1.966/0.565 ms
```

**R2**

```text
<VortexROS> ping -c 3 192.0.2.1
PING 192.0.2.1 (192.0.2.1) 56(84) bytes of data.
64 bytes from 192.0.2.1: icmp_seq=1 ttl=64 time=1.09 ms
64 bytes from 192.0.2.1: icmp_seq=2 ttl=64 time=0.561 ms
64 bytes from 192.0.2.1: icmp_seq=3 ttl=64 time=0.617 ms

--- 192.0.2.1 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2011ms
rtt min/avg/max/mdev = 0.561/0.756/1.092/0.238 ms
```

**R2**

```text
<VortexROS> ping ipv6 -c 3 2001:db8:12::1
PING 2001:db8:12::1 (2001:db8:12::1) 56 data bytes
64 bytes from 2001:db8:12::1: icmp_seq=1 ttl=64 time=1.24 ms
64 bytes from 2001:db8:12::1: icmp_seq=2 ttl=64 time=0.768 ms
64 bytes from 2001:db8:12::1: icmp_seq=3 ttl=64 time=0.924 ms

--- 2001:db8:12::1 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2046ms
rtt min/avg/max/mdev = 0.768/0.976/1.238/0.195 ms
```

**R1**

```text
<VortexROS> display lldp neighbor brief
Local Intf  Neighbor Dev    Neighbor Intf  Exptime (sec)
-------------------------------------------------------------------------------
Ethernet0   5254-0056-0100  Ethernet0      97
Ethernet1   5254-0056-0101  Ethernet1      97
-------------------------------------------------------------------------------
```

**R1**

```text
<VortexROS> display lldp neighbor interface Ethernet0
Ethernet0 has 1 neighbor(s):

Neighbor index                     : 1
Chassis type                       : macAddress
Chassis ID                         : 5254-0056-0100
Port ID type                       : interfaceName
Port ID                            : Ethernet0
Expired time                       : 96s
Last heard                         : 24.8s ago
Last sent                          : 24.8s ago
```

**R2**

```text
<VortexROS> display lldp neighbor brief
Info: No LLDP neighbor.
```

**R2**

```text
<VortexROS> display lldp neighbor interface Ethernet0
Ethernet0 has 0 neighbor(s):

  (no active neighbor; last state inactive(timeout))
```

## 撤销与注意事项

在系统视图执行 `undo lldp enable` 并提交，等待对端记录的 TTL 到期后重查。LLDP 不依赖接口 IP 建邻；本例 IP 仅用于确认链路业务，发现到的系统名和端口 ID 应与接线一致。
