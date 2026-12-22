---
nav_title: 在不同 VPN 使用相同时间源地址
---

# 在不同 VPN 使用相同时间源地址

## 拓扑与配置条件

![在不同 VPN 使用相同时间源地址的设备互联](example-2.svg)

R1 的 GE0/0/1 连接终端 A，GE0/0/2 连接终端 B 或服务器。先按[数据面激活步骤](../../../../installation/05-vpp-startup.md)准备 R1 的端口。将两台 Linux 终端命令中的 `Ethernet0` 换成各自的网卡名。

## 完整配置

**R1** 在系统视图逐级录入配置，执行 `commit`、`return`，验证业务后再执行 `save`。

```vortexros-config
ip vpn-instance BLUE
 ipv4-family
 ipv6-family
#
ip vpn-instance RED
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
 ip bind vpn RED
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

按配置的相反顺序，用 `undo` 撤销本例新增的配置并提交。
