---
nav_title: 按 VPN 或接口定位邻居
---

# 按 VPN 或接口定位邻居

## 拓扑与配置条件

![按 VPN 或接口定位邻居的设备互联](example-2.svg)

R1 的 GE0/0/1 连接终端 A，GE0/0/2 连接终端 B 或服务器。先按[数据面激活步骤](../../../../installation/05-vpp-startup.md)准备 R1 的端口。将两台 Linux 终端命令中的 `Ethernet0` 换成各自的网卡名。

## 完整配置

**R1** 在系统视图逐级录入配置，执行 `commit`、`return`，验证业务后再执行 `save`。

```vortexros-config
ip vpn-instance BLUE
 ipv4-family
 ipv6-family
#
interface GE0/0/1
 ip bind vpn BLUE
 ipv6 enable
 ip address 192.0.2.1 255.255.255.0
 ipv6 address 2001:db8:10::1 64
#
interface GE0/0/2
 ipv6 enable
 ip address 198.51.100.1 255.255.255.0
 ipv6 address 2001:db8:20::1 64
#
#
return
```

**终端A（Linux）**：

```sh
sudo ip link set Ethernet0 up
sudo ip address add 192.0.2.2/24 dev Ethernet0
sudo ip -6 address add 2001:db8:10::2/64 dev Ethernet0
sudo ip route replace default via 192.0.2.1
sudo ip -6 route replace default via 2001:db8:10::1
```

**终端B / 服务器（Linux）**：

```sh
sudo ip link set Ethernet0 up
sudo ip address add 198.51.100.2/24 dev Ethernet0
sudo ip -6 address add 2001:db8:20::2/64 dev Ethernet0
sudo ip route replace default via 198.51.100.1
sudo ip -6 route replace default via 2001:db8:20::1
```

## Display实测结果

本例保留旧版邻居回显。当前版本可查看动态邻居距上次更新的时间及路由器标志，见{ref}`邻居查询 <case-verification-03-interfaces-l2-ipv6-neighbor-discovery>`。

```text
<VortexROS> display ipv6 neighbors vpn-instance BLUE
-------------------------------------------------------------------------------
IPv6 Address : 2001:db8:10::2                           VPN-Instance : BLUE
Link-layer   : 5254-0056-0100                           Interface    : GE0/0/1
Type         : Dynamic                                  State        : Delay
Age          : Unknown                                  Is Router    : -
VLAN         : -                                        CEVLAN       : -
Secure FLAG  : -
-------------------------------------------------------------------------------
IPv6 Address : fe80::5054:ff:fe56:100                   VPN-Instance : BLUE
Link-layer   : 5254-0056-0100                           Interface    : GE0/0/1
Type         : Dynamic                                  State        : Stale
Age          : Unknown                                  Is Router    : -
VLAN         : -                                        CEVLAN       : -
Secure FLAG  : -
-------------------------------------------------------------------------------
IPv6 Address : fe80::a05f:37ff:fe6a:505a                VPN-Instance : BLUE
Link-layer   : da32-f1fa-33d2                           Interface    : GE0/0/1
Type         : Dynamic                                  State        : Stale
Age          : Unknown                                  Is Router    : -
VLAN         : -                                        CEVLAN       : -
Secure FLAG  : -
-------------------------------------------------------------------------------
Total: 3        Dynamic: 3      Static: 0
```

```vortexros-cli
display ipv6 neighbors interface GE0/0/1
```

```text
<VortexROS> display ipv6 neighbors interface GE0/0/1
-------------------------------------------------------------------------------
IPv6 Address : 2001:db8:10::2                           VPN-Instance : BLUE
Link-layer   : 5254-0056-0100                           Interface    : GE0/0/1
Type         : Dynamic                                  State        : Delay
Age          : Unknown                                  Is Router    : -
VLAN         : -                                        CEVLAN       : -
Secure FLAG  : -
-------------------------------------------------------------------------------
IPv6 Address : fe80::5054:ff:fe56:100                   VPN-Instance : BLUE
Link-layer   : 5254-0056-0100                           Interface    : GE0/0/1
Type         : Dynamic                                  State        : Stale
Age          : Unknown                                  Is Router    : -
VLAN         : -                                        CEVLAN       : -
Secure FLAG  : -
-------------------------------------------------------------------------------
IPv6 Address : fe80::a05f:37ff:fe6a:505a                VPN-Instance : BLUE
Link-layer   : da32-f1fa-33d2                           Interface    : GE0/0/1
Type         : Dynamic                                  State        : Stale
Age          : Unknown                                  Is Router    : -
VLAN         : -                                        CEVLAN       : -
Secure FLAG  : -
-------------------------------------------------------------------------------
Total: 3        Dynamic: 3      Static: 0
```

## 实际业务验证

```text
<VortexROS> ping ipv6 vpn-instance BLUE -c 3 2001:db8:10::2
PING 2001:db8:10::2 (2001:db8:10::2) 56 data bytes
64 bytes from 2001:db8:10::2: icmp_seq=1 ttl=64 time=2.44 ms
64 bytes from 2001:db8:10::2: icmp_seq=2 ttl=64 time=0.605 ms
64 bytes from 2001:db8:10::2: icmp_seq=3 ttl=64 time=0.463 ms

--- 2001:db8:10::2 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2057ms
rtt min/avg/max/mdev = 0.463/1.169/2.441/0.900 ms
```

## 撤销与复查

按配置的相反顺序，用 `undo` 撤销本例新增的配置并提交。
