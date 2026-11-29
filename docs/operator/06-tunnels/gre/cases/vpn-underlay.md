---
nav_title: 使用 VPN 实例作为 GRE 底层
---

# 使用 VPN 实例作为 GRE 底层

## 拓扑与配置条件

![R1 与 R2 的设备互联](vpn-underlay.svg)

Ethernet0 的底层地址处于 TRANSIT，隧道内业务仍使用默认路由表。两端先绑定底层 VPN，再配置其接口地址。已完成[数据面激活](../../../../installation/05-vpp-startup.md)，两端使用独立 Console 管理；不要把正在使用的管理接口加入本例聚合或桥域。

## 完整配置

分别在系统视图录入以下配置，执行 `commit`、`return`，验证后再 `save`。

**R1**

```vortexros-config
ip vpn-instance TRANSIT
 ipv4-family
#
interface Ethernet 0
 ip binding vpn-instance TRANSIT
 ip address 192.0.2.1 255.255.255.0
#
interface Tunnel 1
 tunnel-protocol gre
 source 192.0.2.1
 destination 192.0.2.2 vpn-instance TRANSIT
 gre key 100
 mtu 1472
 ip address 10.0.12.1 255.255.255.252
#
return
```

**R2**

```vortexros-config
ip vpn-instance TRANSIT
 ipv4-family
#
interface Ethernet 0
 ip binding vpn-instance TRANSIT
 ip address 192.0.2.2 255.255.255.0
#
interface Tunnel 1
 tunnel-protocol gre
 source 192.0.2.2
 destination 192.0.2.1 vpn-instance TRANSIT
 gre key 100
 mtu 1472
 ip address 10.0.12.2 255.255.255.252
#
return
```

## Display 与业务实测结果

以下节选来自上述配置的 integrated-r20 实测。端口与地址未替换，动态计时和计数以自己的设备为准。

**R1**

```text
<VortexROS> display ip routing-table vpn-instance TRANSIT
Route Flags: R - relay, D - download to fib, T - nexthop VPN instance, B - black hole route
-----------------------------------------------------------------------------------------------
Routing Table : TRANSIT
         Destinations : 2         Routes : 2

Destination/Mask   Proto   Pre  Cost    Flags  NextHop          Interface       VPN-Instance

    192.0.2.0/24   Direct  0    0         D    -                Ethernet0       TRANSIT
    192.0.2.1/32   Direct  0    0         D    -                Ethernet0       TRANSIT
```

**R1**

```text
<VortexROS> display interface Tunnel 1
Tunnel1 current state : UP
Line protocol current state : UP
Description:
Route Port,The Maximum Transmit Unit is 1472
Internet Address is 10.0.12.1/30
IP Sending Frames' Format is PKTFMT_ETHNT_2, Hardware address is 0000-0000-0000
Last physical up time   : 2026-11-29 12:44:58 UTC+00:00
Last physical down time : -
Physical is GRE tunnel
VPN-Instance Name is default
Tunnel protocol: gre
Source: 192.0.2.1
Destination: 192.0.2.2
GRE key: 100
Current system time: 2026-11-29 12:45:11+00:00
Current input rate 0 bits/sec, 0 packets/sec
Current output rate 0 bits/sec, 0 packets/sec
Last 300 seconds input rate -- bits/sec, -- packets/sec
Last 300 seconds output rate -- bits/sec, -- packets/sec

Input:  0 packets, 0 bytes
Output: 2 packets, 208 bytes

    Input bandwidth utilization  : --
    Output bandwidth utilization : --

Dataplane statistics:
  Detailed counters     : disabled
  Flow steering         : disabled
  Dropped packets       : 0
  Receive errors        : 0
  Transmit errors       : 0
```

**R2**

```text
<VortexROS> display ip routing-table vpn-instance TRANSIT
Route Flags: R - relay, D - download to fib, T - nexthop VPN instance, B - black hole route
-----------------------------------------------------------------------------------------------
Routing Table : TRANSIT
         Destinations : 2         Routes : 2

Destination/Mask   Proto   Pre  Cost    Flags  NextHop          Interface       VPN-Instance

    192.0.2.0/24   Direct  0    0         D    -                Ethernet0       TRANSIT
    192.0.2.2/32   Direct  0    0         D    -                Ethernet0       TRANSIT
```

**R2**

```text
<VortexROS> display interface Tunnel 1
Tunnel1 current state : UP
Line protocol current state : UP
Description:
Route Port,The Maximum Transmit Unit is 1472
Internet Address is 10.0.12.2/30
IP Sending Frames' Format is PKTFMT_ETHNT_2, Hardware address is 0000-0000-0000
Last physical up time   : 2026-11-29 12:44:58 UTC+00:00
Last physical down time : -
Physical is GRE tunnel
VPN-Instance Name is default
Tunnel protocol: gre
Source: 192.0.2.2
Destination: 192.0.2.1
GRE key: 100
Current system time: 2026-11-29 12:45:13+00:00
Current input rate 0 bits/sec, 0 packets/sec
Current output rate 0 bits/sec, 0 packets/sec
Last 300 seconds input rate -- bits/sec, -- packets/sec
Last 300 seconds output rate -- bits/sec, -- packets/sec

Input:  0 packets, 0 bytes
Output: 2 packets, 208 bytes

    Input bandwidth utilization  : --
    Output bandwidth utilization : --

Dataplane statistics:
  Detailed counters     : disabled
  Flow steering         : disabled
  Dropped packets       : 0
  Receive errors        : 0
  Transmit errors       : 0
```

## 撤销与注意事项

撤销本例协议或接口功能后提交，重新查询同一邻居、路由或地址。先解除仍在引用的对象，再删除接口或 VPN。不要用进程已运行替代路由和实际业务验证。
