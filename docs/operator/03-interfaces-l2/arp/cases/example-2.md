---
nav_title: 桥域静态 ARP 与超时撤销
---

# 桥域静态 ARP 与超时撤销

## 拓扑与配置条件

![桥域静态 ARP 与超时撤销的设备互联](example-2.svg)

R1的Ethernet0连接终端A，Ethernet1连接终端B或服务器。R1已按[数据面激活步骤](../../../../installation/05-vpp-startup.md)完成接口准备。两端使用Linux，下面的终端网卡名Ethernet0应按实际系统替换。地址、桥域与VPN须与既有业务分开。

## 完整配置

**R1**：在系统视图逐层录入后执行`commit`、`return`。确认实际业务后再`save`。

```vortexros-config
enable switch
bridge-domain 100
#
interface Ethernet0
 bridge-domain 100
#
interface Ethernet1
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

静态表项使用本例终端MAC：A为`5254-0056-0100`，B为`5254-0056-0101`。在实际终端用`ip link show Ethernet0`查询MAC，并同步替换R1的静态配置，不能照抄一个不属于对端的MAC。

静态ARP是该桥域内的固定IPv4与MAC应答映射。它不证明终端在线，也不能用来替代完整的三层下一跳和回程检查。下方对照在终端B临时执行 `sudo ip address del 192.0.2.22/24 dev Ethernet0`，排除终端自己应答ARP；终端A清除该邻居后探测目标，检查实际学习到的MAC。随后撤销静态ARP并重复查询。

## Display实测结果

以下结果对应上面的配置和端口；运行计数、采样时间及接口状态会随实际设备变化。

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

在R1或对应终端执行的查询与业务结果：

```text
192.0.2.22 dev Ethernet0 lladdr 52:54:00:56:01:01 REACHABLE
```

在R1或对应终端执行的查询与业务结果：

```text
192.0.2.22 dev Ethernet0 FAILED
```

## 撤销与复查

用对应的`undo`命令撤销本例新增的功能配置并提交，重新查询相同对象及业务。删除桥域、VLAN或VPN之前，先解除接口和策略引用；不要删除仍被其他业务使用的对象。
