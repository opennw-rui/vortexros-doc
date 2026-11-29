---
nav_title: 使用管理域名及搜索后缀
---

# 使用管理域名及搜索后缀

## 拓扑与配置条件

![使用管理域名及搜索后缀的设备互联](example-2.svg)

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
dns resolve
dns server 198.51.100.2
dns domain example.test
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

**独立DNS服务器**：终端B提前安装SmartDNS。在终端B创建`/tmp/example-dns.conf`：

```text
bind :53
server 1.1.1.1
address /router.example.test/198.51.100.2
```

执行`sudo smartdns -c /tmp/example-dns.conf -p /tmp/example-dns.pid`后再查询。这里启动的是示例服务器；R1本机只配置解析客户端，不会自动启动默认禁用的SmartDNS。`router.example.test`由本地记录应答；其他名称使用上游1.1.1.1，实际部署应替换为自己的可用上游。

## Display实测结果

以下结果对应上面的配置和端口；运行计数、采样时间及接口状态会随实际设备变化。

```text
<VortexROS> display dns server
DNS resolution : enabled
No.   IP address
1     198.51.100.2
```

```text
<VortexROS> display current-configuration | include dns
dns resolve
dns server 198.51.100.2
dns domain example.test
```

## 实际业务验证

在R1或对应终端执行的查询与业务结果：

```text
PING router.example.test (198.51.100.2) 56(84) bytes of data.
64 bytes from VortexROS (198.51.100.2): icmp_seq=1 ttl=64 time=0.621 ms
64 bytes from VortexROS (198.51.100.2): icmp_seq=2 ttl=64 time=0.998 ms
64 bytes from VortexROS (198.51.100.2): icmp_seq=3 ttl=64 time=0.948 ms

--- router.example.test ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2003ms
rtt min/avg/max/mdev = 0.621/0.855/0.998/0.167 ms
```

## 撤销与复查

用对应的`undo`命令撤销本例新增的功能配置并提交，重新查询相同对象及业务。删除桥域、VLAN或VPN之前，先解除接口和策略引用；不要删除仍被其他业务使用的对象。
