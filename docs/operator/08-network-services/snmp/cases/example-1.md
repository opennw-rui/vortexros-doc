---
nav_title: 用 SNMPv2c 核对监听
---

# 用 SNMPv2c 核对监听

## 拓扑与配置条件

![用 SNMPv2c 核对监听的设备互联](example-1.svg)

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
snmp-agent
snmp-agent sys-info version v2c
snmp-agent community read ExampleRead2026
snmp-agent protocol source-interface GE0/0/1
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

管理终端需安装Net-SNMP客户端。配置中的Example开头的团体名和口令仅为示例，部署时换成自己的值，并同步修改管理站参数。

```sh
snmpget -v2c -c ExampleRead2026 -On 192.0.2.1 .1.3.6.1.2.1.1.5.0
```

## Display实测结果

本例的历史回显中，`Ethernet0` 对应 `GE0/0/1`。

```text
<VortexROS> display snmp-agent sys-info
SNMP agent configuration: enabled
Versions: v2c=true v3=false
Contact: -
Location: -
Source interface: Ethernet0
VPN instance: public-net
```

```text
<VortexROS> display process udp listen | include snmp
Proto  State   Recv-Q  Send-Q  Local Address   Peer Address  Process
udp    UNCONN  0       0       0.0.0.0:161     0.0.0.0:*     vortexros-snmp-(1012)
udp    UNCONN  0       0       127.0.0.1:1161  0.0.0.0:*     snmpd(1005)
```

## 实际业务验证

```text
Created directory: /var/lib/snmp/cert_indexes
.1.3.6.1.2.1.1.5.0 = STRING: "VortexROS"
```

## 撤销与复查

按配置的相反顺序，用 `undo` 撤销本例新增的配置并提交。
