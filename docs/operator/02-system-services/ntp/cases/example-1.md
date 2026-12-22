---
nav_title: 设置 IPv4 与 IPv6 时间源
---

# 设置 IPv4 与 IPv6 时间源

## 拓扑与配置条件

![设置 IPv4 与 IPv6 时间源的设备互联](example-1.svg)

R1 的 GE0/0/1 连接终端 A，GE0/0/2 连接终端 B 或服务器。先按[数据面激活步骤](../../../../installation/05-vpp-startup.md)准备 R1 的端口。将两台 Linux 终端命令中的 `Ethernet0` 换成各自的网卡名。

## 完整配置

**R1** 在系统视图逐级录入配置，执行 `commit`、`return`，验证业务后再执行 `save`。

```vortexros-config
interface GE0/0/1
 ipv6 enable
 ip address 192.0.2.1 255.255.255.0
 ipv6 address 2001:db8:10::1 64
#
interface GE0/0/2
 ipv6 enable
 ip address 198.51.100.1 255.255.255.0
 ipv6 address 2001:db8:20::1 64
#
ntp-service unicast-server 198.51.100.2 version 4
ntp-service ipv6 unicast-server 2001:db8:20::2 version 4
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

## Display实测结果

```text
<VortexROS> display ntp-service status
Clock status: synchronized
Clock stratum: 9
Reference clock: 2001:db8:20::2
Clock offset: -0.016858188 s
Root delay: 0.000728509 s
Root dispersion: 0.000171377 s
```

```text
<VortexROS> display ntp-service sessions
Clock source    VPN-Instance  State  Stratum  Poll  Reach
198.51.100.2    default       -      8        6     17
2001:db8:20::2  default       *      8        6     17
```

## 撤销与复查

按配置的相反顺序，用 `undo` 撤销本例新增的配置并提交。
