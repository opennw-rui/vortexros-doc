---
nav_title: 双标签 QinQ 三层终结
---

# 双标签 QinQ 三层终结

## 拓扑与配置条件

![终端 A、R1 和终端 B 的设备互联](example-1.svg)

终端 A 接 R1 GE0/0/1，终端 B 接 R1 GE0/0/2。R1 已完成数据面激活；两端使用支持 802.1Q 的 Linux 网卡，下文均记为 `Ethernet0`。对照标签层次创建终端子接口，不要把 R1 的业务子接口号当作线上标签的唯一依据。

终端 A 发送外层200、内层20的双标签流量；R1在GE0/0/1.200终结两层标签后路由至GE0/0/2上的服务器。

## 完整配置

下列配置以 PCI 设备 `0000:03:00.0` 对应 `GE0/0/1` 为例。按本机映射替换 PCI 地址和接口名。端口已在 DPDK 模式下工作时，沿用原有的 `dataplane` 配置。首次切换模式请先[保存并重启设备](/installation/05-vpp-startup.md)。

**R1**，系统视图录入，最后执行 `commit`、`return`：

```vortexros-config
dataplane
 device 0000:03:00.0 name GE0/0/1
  mode dpdk
 #
#
interface GE0/0/1.200
 vlan-type dot1q 200 inner 20
 ip address 192.0.2.1 24
 ipv6 enable
 ipv6 address 2001:db8:10::1 64
#
interface GE0/0/2
 ip address 198.51.100.1 24
 ipv6 enable
 ipv6 address 2001:db8:20::1 64
#
return
```

**终端 A（Linux，使用干净测试接口）**：

```sh
sudo ip link set Ethernet0 up
sudo ip link add link Ethernet0 name Ethernet0.200 type vlan id 200
sudo ip link set Ethernet0.200 up
sudo ip link add link Ethernet0.200 name Ethernet0.20 type vlan id 20
sudo ip link set Ethernet0.20 up
sudo ip addr add 192.0.2.2/24 dev Ethernet0.20
sudo ip -6 addr add 2001:db8:10::2/64 dev Ethernet0.20
sudo ip route replace default via 192.0.2.1
sudo ip -6 route replace default via 2001:db8:10::1
```

**终端 B（Linux，使用干净测试接口）**：

```sh
sudo ip link set Ethernet0 up
sudo ip addr add 198.51.100.2/24 dev Ethernet0
sudo ip -6 addr add 2001:db8:20::2/64 dev Ethernet0
sudo ip route replace default via 198.51.100.1
sudo ip -6 route replace default via 2001:db8:20::1
```

## Display 实测结果

以下接口详情保留旧版格式。当前三层接口的 MTU 以字节为单位，见 `The Maximum Transmit Unit`。

```vortexros-cli
display interface GE0/0/1.200
```

```text
Ethernet0.200 current state : UP
Line protocol current state : UP
Description:
Route Port,The Maximum Transmit Unit is 1500
Internet Address is 192.0.2.1/24
IPv6 Address is 2001:db8:10::1/64
IPv6 Address is fe80::5054:ff:fe56:0/64 Sub
IP Sending Frames' Format is PKTFMT_ETHNT_2, Hardware address is 5254-0056-0000
Last physical up time   : 2026-11-29 12:40:36 UTC+00:00
Last physical down time : 2026-11-29 12:40:36 UTC+00:00
Physical is 802.1Q sub-interface
VPN-Instance Name is default
Port BW: -, Duplex: FULL
Encapsulation is QinQ, Outer VLAN 200, Inner VLAN 20, TPID 0x8100 (actual)
VLAN tag rewrite (actual): preserve tags
Current system time: 2026-11-29 12:41:08+00:00
Current input rate 0 bits/sec, 0 packets/sec
Current output rate 0 bits/sec, 0 packets/sec
Last 300 seconds input rate -- bits/sec, -- packets/sec
Last 300 seconds output rate -- bits/sec, -- packets/sec

Input:  20 packets, 2064 bytes
Output: 18 packets, 2132 bytes

    Input bandwidth utilization  : --
    Output bandwidth utilization : --

Dataplane statistics:
  Detailed counters     : disabled
  Flow steering         : disabled
  Punted packets        : 0
  Receive errors        : 0
  Transmit errors       : 0
```

```text
<VortexROS> display ip interface brief
*down: administratively down
^down: standby down
(s): spoofing

The number of interface that is UP in Physical is 3
The number of interface that is DOWN in Physical is 0
The number of interface that is UP in Protocol is 2
The number of interface that is DOWN in Protocol is 1

Interface               IP Address/Mask     Physical  Protocol  VPN-Instance
Ethernet0               unassigned          up        down      default
Ethernet0.200           192.0.2.1/24        up        up        default
Ethernet1               198.51.100.1/24     up        up        default
```

## 终端业务实测

对应业务探测：

```text
PING 198.51.100.2 (198.51.100.2) 56(84) bytes of data.
64 bytes from 198.51.100.2: icmp_seq=1 ttl=63 time=0.727 ms
64 bytes from 198.51.100.2: icmp_seq=2 ttl=63 time=0.850 ms
64 bytes from 198.51.100.2: icmp_seq=3 ttl=63 time=0.949 ms

--- 198.51.100.2 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2063ms
rtt min/avg/max/mdev = 0.727/0.842/0.949/0.090 ms
```

对应业务探测：

```text
PING 2001:db8:20::2 (2001:db8:20::2) 56 data bytes
64 bytes from 2001:db8:20::2: icmp_seq=1 ttl=63 time=1.42 ms
64 bytes from 2001:db8:20::2: icmp_seq=2 ttl=63 time=0.925 ms
64 bytes from 2001:db8:20::2: icmp_seq=3 ttl=63 time=0.919 ms

--- 2001:db8:20::2 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2003ms
rtt min/avg/max/mdev = 0.919/1.089/1.423/0.236 ms
```

新建标签接口后，首轮 IPv4 探测有一个请求未收到回复。邻居解析完成后，上列三个请求均收到回复。遇到首包超时时，先查看 ARP 或 ND 邻居状态，再执行连通性探测。

## 撤销与注意事项

先停用终端的测试流，撤销 R1 的子接口或 VLAN/BD 关联并提交，再删除未被其他业务引用的对象。终端上的 VLAN 子接口按内层、外层顺序删除。QinQ 的物理路径 MTU应容纳两层标签；`rewrite pop none`保留标签，并不表示把报文当作无标签三层流量处理。
