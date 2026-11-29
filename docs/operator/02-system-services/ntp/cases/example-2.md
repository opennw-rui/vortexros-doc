---
nav_title: 在不同 VPN 使用相同时间源地址
---

# 在不同 VPN 使用相同时间源地址

## 拓扑与配置条件

![在不同 VPN 使用相同时间源地址的设备互联](example-2.svg)

R1的Ethernet0连接终端A，Ethernet1连接终端B或服务器。R1已按[数据面激活步骤](../../../../installation/05-vpp-startup.md)完成接口准备。两端使用Linux，下面的终端网卡名Ethernet0应按实际系统替换。地址、桥域与VPN须与既有业务分开。

## 完整配置

**R1**：在系统视图逐层录入后执行`commit`、`return`。确认实际业务后再`save`。

```vortexros-config
ip vpn-instance BLUE
 ipv4-family
 ipv6-family
#
ip vpn-instance RED
 ipv4-family
 ipv6-family
#
interface Ethernet0
 ip binding vpn-instance BLUE
 ipv6 enable
 ip address 192.0.2.1 255.255.255.0
 ipv6 address 2001:db8:10::1 64
#
interface Ethernet1
 ip binding vpn-instance RED
 ipv6 enable
 ip address 192.0.2.1 255.255.255.0
 ipv6 address 2001:db8:10::1 64
#
ntp-service unicast-server 192.0.2.123 vpn-instance BLUE version 4
ntp-service unicast-server 192.0.2.123 vpn-instance RED version 4
#
return
```

**终端A（Linux）**：

```sh
sudo ip link set Ethernet0 up
sudo ip address add 192.0.2.123/24 dev Ethernet0
sudo ip -6 address add 2001:db8:10::123/64 dev Ethernet0
sudo ip route replace default via 192.0.2.1
sudo ip -6 route replace default via 2001:db8:10::1
```

**终端B / 服务器（Linux）**：

```sh
sudo ip link set Ethernet0 up
sudo ip address add 192.0.2.123/24 dev Ethernet0
sudo ip -6 address add 2001:db8:10::123/64 dev Ethernet0
sudo ip route replace default via 192.0.2.1
sudo ip -6 route replace default via 2001:db8:10::1
```

**时间服务器**：使用可达且时间正确的NTP服务。要复现本例的隔离环境，可在服务器安装Chrony并创建`/tmp/example-ntp.conf`：

```text
local stratum 8
pidfile /tmp/example-ntp.pid
allow 0.0.0.0/0
allow ::/0
port 123
cmdport 0
```

执行`sudo chronyd -x -f /tmp/example-ntp.conf`。`local stratum 8`仅用于没有外部时间源的独立示例，生产时间源应有准确授时。

本例两个时间服务器各处于独立链路，分别在终端A和B启动同一份服务配置。不要把两条链路桥接；相同地址通过不同VPN区分。

## Display实测结果

以下结果对应上面的配置和端口；运行计数、采样时间及接口状态会随实际设备变化。

```text
<VortexROS> display ntp-service status
Clock status: synchronized
Clock stratum: 9
Reference clock: 192.0.2.123 (BLUE)
Clock offset: 0.000000409 s
Root delay: 0.000997071 s
Root dispersion: 1.900912285 s
```

```text
<VortexROS> display ntp-service sessions
Clock source  VPN-Instance  State  Stratum  Poll  Reach
192.0.2.123   BLUE          *      8        6     17
192.0.2.123   RED           +      8        6     17
```

## 撤销与复查

用对应的`undo`命令撤销本例新增的功能配置并提交，重新查询相同对象及业务。删除桥域、VLAN或VPN之前，先解除接口和策略引用；不要删除仍被其他业务使用的对象。
