---
nav_title: 桥域静态 ARP 与超时撤销
---

# 桥域静态 ARP 与超时撤销

## 拓扑与配置条件

![桥域静态 ARP 与超时撤销的设备互联](example-2.svg)

R1 的 GE0/0/1 连接终端 A，GE0/0/2 连接终端 B 或服务器。先按[数据面激活步骤](../../../../installation/05-vpp-startup.md)准备 R1 的端口。将两台 Linux 终端命令中的 `Ethernet0` 换成各自的网卡名。

## 完整配置

**R1** 在系统视图逐级录入配置，执行 `commit`、`return`，验证业务后再执行 `save`。

```vortexros-config
enable switch
bridge-domain 100
#
interface GE0/0/1
 bridge-domain 100
#
interface GE0/0/2
 bridge-domain 100
#
interface Vbdif100
 ip address 192.0.2.1 255.255.255.0
#
arp timeout 900
arp static 192.0.2.22 5254-0056-0101 bridge-domain 100
#
return
```

**终端A（Linux）**：

```sh
sudo ip link set Ethernet0 up
sudo ip address add 192.0.2.11/24 dev Ethernet0
sudo ip -6 address add 2001:db8:10::11/64 dev Ethernet0
```

**终端B / 服务器（Linux）**：

```sh
sudo ip link set Ethernet0 up
sudo ip address add 192.0.2.22/24 dev Ethernet0
sudo ip -6 address add 2001:db8:10::22/64 dev Ethernet0
```

本例中，终端 A 和 B 的 MAC 地址分别是 `5254-0056-0100` 和 `5254-0056-0101`。在各自的 Linux 终端执行 `ip link show Ethernet0`，用实际 MAC 地址替换 R1 静态表项中的示例值。

静态 ARP 在该桥域内提供固定的 IPv4 与 MAC 映射。下面的对照先在终端 B 执行 `sudo ip address del 192.0.2.22/24 dev Ethernet0`，让终端 B 暂停对该地址的 ARP 应答。终端 A 清除缓存并探测目标，核对实际学到的 MAC。撤销静态 ARP 后重复查询。

## Display实测结果

```text
<VortexROS> display arp static
ARP Entry Types: D - Dynamic, S - Static, I - Interface, RD - Redirect
AGE: Time since last update VLAN: VLAN or Bridge Domain

IP ADDRESS      MAC ADDRESS    AGE(M)   TYPE/VLAN    INTERFACE        VPN-INSTANCE
----------------------------------------------------------------------------------------
192.0.2.22      5254-0056-0101          S/100        Vbdif100         default
----------------------------------------------------------------------------------------
Total:1         Dynamic:0        Static:1     Interface:0
Redirect:0
```

以下为旧版接口详情。当前逻辑接口的 `Input` 和 `Output` 分别汇总接收和发送的报文数、字节数。

```text
<VortexROS> display interface Vbdif100
Vbdif100 current state : UP
Line protocol current state : UP
Description:
VLAN Port,The Maximum Transmit Unit is 1500
Internet Address is 192.0.2.1/24
IP Sending Frames' Format is PKTFMT_ETHNT_2, Hardware address is aac5-c0eb-d486
Last physical up time   : 2026-11-29 12:07:47 UTC+00:00
Last physical down time : -
Physical is BVI
VPN-Instance Name is default
Bridge-domain: 100 (bvi)
Current system time: 2026-11-29 12:08:00+00:00
Current input rate 0 bits/sec, 0 packets/sec
Current output rate 0 bits/sec, 0 packets/sec
Last 300 seconds input rate -- bits/sec, -- packets/sec
Last 300 seconds output rate -- bits/sec, -- packets/sec

Input:  4 packets, 304 bytes
Output: 6 packets, 612 bytes

    Input bandwidth utilization  : --
    Output bandwidth utilization : --

Dataplane statistics:
  Detailed counters     : disabled
  Flow steering         : disabled
  Dropped packets       : 7
  Punted packets        : 0
  Receive errors        : 0
  Transmit errors       : 0
```

```text
<VortexROS> display arp static
ARP Entry Types: D - Dynamic, S - Static, I - Interface, RD - Redirect
AGE: Time since last update VLAN: VLAN or Bridge Domain

IP ADDRESS      MAC ADDRESS    AGE(M)   TYPE/VLAN    INTERFACE        VPN-INSTANCE
----------------------------------------------------------------------------------------
----------------------------------------------------------------------------------------
Total:0         Dynamic:0        Static:0     Interface:0
Redirect:0
```

## 实际业务验证

```text
192.0.2.22 dev Ethernet0 lladdr 52:54:00:56:01:01 REACHABLE
```

```text
192.0.2.22 dev Ethernet0 FAILED
```

## 撤销与复查

按配置的相反顺序，用 `undo` 撤销本例新增的配置并提交。
