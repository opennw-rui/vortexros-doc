---
nav_title: 用 SNMPv2c 核对监听
---

# 用 SNMPv2c 核对监听

## 拓扑与配置条件

![用 SNMPv2c 核对监听的设备互联](example-1.svg)

R1的Ethernet0连接终端A，Ethernet1连接终端B或服务器。R1已按[数据面激活步骤](../../../../installation/05-vpp-startup.md)完成接口准备。两端使用Linux，下面的终端网卡名Ethernet0应按实际系统替换。地址、桥域与VPN须与既有业务分开。

## 完整配置

**R1**：在系统视图逐层录入后执行`commit`、`return`。确认实际业务后再`save`。

```vortexros-config
interface Ethernet0
 ipv6 enable
 ip address 192.0.2.1 255.255.255.0
 ipv6 address 2001:db8:10::1 64
#
interface Ethernet1
 ipv6 enable
 ip address 198.51.100.1 255.255.255.0
 ipv6 address 2001:db8:20::1 64
#
snmp-agent
snmp-agent sys-info version v2c
snmp-agent community read ExampleRead2026
snmp-agent protocol source-interface Ethernet0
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

以下结果对应上面的配置和端口；运行计数、采样时间及接口状态会随实际设备变化。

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

在R1或对应终端执行的查询与业务结果：

```text
Created directory: /var/lib/snmp/cert_indexes
.1.3.6.1.2.1.1.5.0 = STRING: "VortexROS"
```

## 撤销与复查

用对应的`undo`命令撤销本例新增的功能配置并提交，重新查询相同对象及业务。删除桥域、VLAN或VPN之前，先解除接口和策略引用；不要删除仍被其他业务使用的对象。
