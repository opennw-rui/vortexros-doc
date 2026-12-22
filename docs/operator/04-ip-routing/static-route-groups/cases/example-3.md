---
nav_title: 普通静态路由与路由组共同提供两条下一跳
---

# 普通静态路由与路由组共同提供两条下一跳

## 拓扑与配置条件

![普通静态路由与路由组共同提供两条下一跳的设备互联](example-3.svg)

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
route-static group CDN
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

下方是旧版路由组详情。当前 `verbose` 查询分别列出手工、外部和有效成员数，并用 `Prefix`、`Source` 标明每条前缀的来源。

```vortexros-cli
display route-static group CDN verbose
```

```text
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

在系统视图执行 `undo ip route-static group CDN 192.0.2.2`，再用 `undo route-static group CDN` 删除组并提交。用 `display ip routing-table 198.18.0.0 24` 确认经 198.51.100.2 的普通静态路由仍在。
