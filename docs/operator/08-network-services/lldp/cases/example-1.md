---
nav_title: 启用 LLDP 并识别两条直连链路
---

# 启用 LLDP 并识别两条直连链路

## 拓扑与配置条件

![R1 与 R2 的设备互联](example-1.svg)

两台设备的 GE0/0/1、GE0/0/2 分别直连；两台都启用 LLDP。已完成[数据面激活](../../../../installation/05-vpp-startup.md)，两端使用独立 Console 管理；不要把正在使用的管理接口加入本例聚合或桥域。

## 完整配置

分别在系统视图录入以下配置，执行 `commit`、`return`，验证后再 `save`。

**R1**

```vortexros-config
interface GE0/0/1
 ip address 192.0.2.1 255.255.255.0
 ipv6 enable
 ipv6 address 2001:db8:12::1 64
#
enable lldp
return
```

**R2**

```vortexros-config
interface GE0/0/1
 ip address 192.0.2.2 255.255.255.0
 ipv6 enable
 ipv6 address 2001:db8:12::2 64
#
enable lldp
return
```

## Display 与业务实测结果

本次采集时两台设备另有两条直连链路。按 `Local Intf` 查找本例的 GE0/0/1 和 GE0/0/2，再核对对端端口。

**R1**

```text
<VortexROS> ping -c 3 192.0.2.2
PING 192.0.2.2 (192.0.2.2) 56(84) bytes of data.
64 bytes from 192.0.2.2: icmp_seq=1 ttl=64 time=1.68 ms
64 bytes from 192.0.2.2: icmp_seq=2 ttl=64 time=0.806 ms
64 bytes from 192.0.2.2: icmp_seq=3 ttl=64 time=1.10 ms

--- 192.0.2.2 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2017ms
rtt min/avg/max/mdev = 0.806/1.192/1.675/0.361 ms
```

**R1**

```text
<VortexROS> ping ipv6 -c 3 2001:db8:12::2
PING 2001:db8:12::2 (2001:db8:12::2) 56 data bytes
64 bytes from 2001:db8:12::2: icmp_seq=1 ttl=64 time=0.869 ms
64 bytes from 2001:db8:12::2: icmp_seq=2 ttl=64 time=0.847 ms
64 bytes from 2001:db8:12::2: icmp_seq=3 ttl=64 time=3.08 ms

--- 2001:db8:12::2 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2009ms
rtt min/avg/max/mdev = 0.847/1.598/3.078/1.046 ms
```

**R2**

```text
<VortexROS> ping -c 3 192.0.2.1
PING 192.0.2.1 (192.0.2.1) 56(84) bytes of data.
64 bytes from 192.0.2.1: icmp_seq=1 ttl=64 time=0.512 ms
64 bytes from 192.0.2.1: icmp_seq=2 ttl=64 time=0.833 ms
64 bytes from 192.0.2.1: icmp_seq=3 ttl=64 time=0.650 ms

--- 192.0.2.1 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2057ms
rtt min/avg/max/mdev = 0.512/0.665/0.833/0.131 ms
```

**R2**

```text
<VortexROS> ping ipv6 -c 3 2001:db8:12::1
PING 2001:db8:12::1 (2001:db8:12::1) 56 data bytes
64 bytes from 2001:db8:12::1: icmp_seq=1 ttl=64 time=0.919 ms
64 bytes from 2001:db8:12::1: icmp_seq=2 ttl=64 time=0.677 ms
64 bytes from 2001:db8:12::1: icmp_seq=3 ttl=64 time=11.1 ms

--- 2001:db8:12::1 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2015ms
rtt min/avg/max/mdev = 0.677/4.227/11.086/4.850 ms
```

**R1**

```text
<VortexROS> display lldp neighbor brief
Local Intf  Neighbor Dev    Neighbor Intf  Exptime (sec)
-------------------------------------------------------------------------------
GE0/0/1     5254-0042-1100  GE0/0/1        114
GE0/0/2     5254-0042-1101  GE0/0/2        114
GE0/0/3     5254-0042-1102  GE0/0/3        114
GE0/0/4     5254-0042-1103  GE0/0/4        114
-------------------------------------------------------------------------------
```

**R1**

```vortexros-cli
display lldp neighbor interface GE0/0/1
```

```text
GE0/0/1 has 1 neighbor(s):

Neighbor index                     : 1
Chassis type                       : macAddress
Chassis ID                         : 5254-0042-1100
Port ID type                       : interfaceName
Port ID                            : GE0/0/1
Expired time                       : 114s
Last heard                         : 7.3s ago
Last sent                          : 7.4s ago
```

**R2**

```text
<VortexROS> display lldp neighbor brief
Local Intf  Neighbor Dev    Neighbor Intf  Exptime (sec)
-------------------------------------------------------------------------------
GE0/0/1     5254-0042-1000  GE0/0/1        114
GE0/0/2     5254-0042-1001  GE0/0/2        114
GE0/0/3     5254-0042-1002  GE0/0/3        114
GE0/0/4     5254-0042-1003  GE0/0/4        114
-------------------------------------------------------------------------------
```

**R2**

```vortexros-cli
display lldp neighbor interface GE0/0/1
```

```text
GE0/0/1 has 1 neighbor(s):

Neighbor index                     : 1
Chassis type                       : macAddress
Chassis ID                         : 5254-0042-1000
Port ID type                       : interfaceName
Port ID                            : GE0/0/1
Expired time                       : 113s
Last heard                         : 7.5s ago
Last sent                          : 7.5s ago
```

## 撤销与注意事项

在系统视图执行 `undo lldp enable` 并提交，等待对端记录的 TTL 到期后重查。LLDP 不依赖接口 IP 建邻；本例 IP 仅用于确认链路业务，发现到的系统名和端口 ID 应与接线一致。
