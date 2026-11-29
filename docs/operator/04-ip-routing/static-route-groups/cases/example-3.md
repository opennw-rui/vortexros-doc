---
nav_title: 普通静态路由与路由组共同提供两条下一跳
---

# 普通静态路由与路由组共同提供两条下一跳

## 拓扑与配置条件

![普通静态路由与路由组共同提供两条下一跳的设备互联](example-3.svg)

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
route-static group name CDN
 route 198.18.0.0/24
#
ip route-static group CDN 192.0.2.2
ip route-static 198.18.0.0 24 198.51.100.2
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
sudo ip address add 198.18.1.1/32 dev lo
sudo ip address add 198.18.0.1/32 dev lo
```

**终端B / 服务器（Linux）**：

```sh
sudo ip link set Ethernet0 up
sudo ip address add 198.51.100.2/24 dev Ethernet0
sudo ip -6 address add 2001:db8:20::2/64 dev Ethernet0
sudo ip route replace default via 198.51.100.1
sudo ip -6 route replace default via 2001:db8:20::1
sudo ip address add 198.18.0.1/32 dev lo
```

## Display实测结果

以下结果对应上面的配置和端口；运行计数、采样时间及接口状态会随实际设备变化。

```text
<VortexROS> display route-static group name CDN verbose
Group            AF   Members Bind Config  Apply Install  Fail State
CDN              IPv4       1    1      1      1       1     0 installed
  Members: manual 1  external 0  effective 1
  Running generation: 23  Last sample: 2026-11-29T11:53:49Z
  Last transaction: routes 1  batches 1  batch-paths 1  batch-bytes 0  edit-window 0
  ZAPI timing: prepare 0ms  encode 0ms  enqueue 0ms  converge -  total 0ms
  Route operations: add success 1  failed 0  delete success 0  failed 0
  198.18.0.0/24
```

```text
<VortexROS> display ip routing-table 198.18.0.0 24
Route Flags: R - relay, D - download to fib, T - nexthop VPN instance, B - black hole route
-----------------------------------------------------------------------------------------------
Routing Table : default
         Destinations : 1         Routes : 1

Destination/Mask   Proto   Pre  Cost    Flags  NextHop          Interface       VPN-Instance

   198.18.0.0/24   Static  60   0         RD   192.0.2.2        -               default
```

## 实际业务验证

在R1或对应终端执行的查询与业务结果：

```text
PING 198.18.0.1 (198.18.0.1) 56(84) bytes of data.
64 bytes from 198.18.0.1: icmp_seq=1 ttl=64 time=3.49 ms
64 bytes from 198.18.0.1: icmp_seq=2 ttl=64 time=1.02 ms
64 bytes from 198.18.0.1: icmp_seq=3 ttl=64 time=0.878 ms

--- 198.18.0.1 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2003ms
rtt min/avg/max/mdev = 0.878/1.794/3.488/1.199 ms
```

## 撤销与复查

用对应的`undo`命令撤销本例新增的功能配置并提交，重新查询相同对象及业务。删除桥域、VLAN或VPN之前，先解除接口和策略引用；不要删除仍被其他业务使用的对象。
