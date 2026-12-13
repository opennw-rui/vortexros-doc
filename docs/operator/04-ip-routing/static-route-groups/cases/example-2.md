---
nav_title: 从本地文件读取路由组
---

# 从本地文件读取路由组

## 拓扑与配置条件

![从本地文件读取路由组的设备互联](example-2.svg)

R1的Ethernet0连接终端A，Ethernet1连接终端B或服务器。R1已按[数据面激活步骤](../../../../installation/05-vpp-startup.md)完成接口准备。两端使用Linux，下面的终端网卡名Ethernet0应按实际系统替换。地址、桥域与VPN须与既有业务分开。

## 完整配置

先按下文准备并导入前缀文件。然后在 R1 的系统视图录入配置并执行 `commit`、`return`。确认实际转发后再 `save`。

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
 source file cdn-v4.txt
#
ip route-static group CDN 192.0.2.2 preference 60 tag 100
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
```

将以下内容保存为 `cdn-v4.txt`。每行写一个 IPv4 CIDR。

```text
198.18.0.0/24
198.18.1.1/32
```

用 SCP 将文件上传到 Level 3 管理员的 `~/route-groupd/`。在用户视图导入，再提交引用该文件的路由组配置。

```vortexros-cli
import route-group ipv4 cdn-v4.txt
```

换版时，上传同名文件并再次导入。需要立即验证新列表时，执行 `reset route-static group name CDN`，再核对成员和路由状态。旧版本已部署的系统目录文件可继续读取。同名受管文件导入后，路由组优先使用受管文件。URL 来源的准备见[静态路由组](../../static-route-groups.md)。

## Display实测结果

以下结果对应上面的配置和端口；运行计数、采样时间及接口状态会随实际设备变化。

```text
<VortexROS> display route-static group name CDN verbose
Group            AF   Members Bind Config  Apply Install  Fail State
CDN              IPv4       2    1      2      2       2     0 installed
  Members: manual 0  external 2  effective 2
  Source file: cdn-v4.txt  Load: complete
  Version: 0768e399b60b2eb16a582cf61712390adb8a6edc9473700de3b7017697458e92  Last load: 2026-11-29T11:52:31Z
  Running generation: 22  Last sample: 2026-11-29T11:52:37Z
  Last transaction: routes 2  batches 1  batch-paths 2  batch-bytes 0  edit-window 0
  ZAPI timing: prepare 0ms  encode 0ms  enqueue 0ms  converge -  total 1ms
  Route operations: add success 2  failed 0  delete success 0  failed 0
```

```text
<VortexROS> display ip routing-table group name CDN verbose
Group            VPN-Instance NextHop                Interface      Pref    Tag
CDN              default      192.0.2.2              -                60    100
```

## 实际业务验证

在R1或对应终端执行的查询与业务结果：

```text
PING 198.18.1.1 (198.18.1.1) 56(84) bytes of data.
64 bytes from 198.18.1.1: icmp_seq=1 ttl=64 time=2.23 ms
64 bytes from 198.18.1.1: icmp_seq=2 ttl=64 time=1.01 ms
64 bytes from 198.18.1.1: icmp_seq=3 ttl=64 time=1.04 ms

--- 198.18.1.1 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2003ms
rtt min/avg/max/mdev = 1.010/1.424/2.227/0.567 ms
```

## 撤销与复查

用对应的`undo`命令撤销本例新增的功能配置并提交，重新查询相同对象及业务。删除桥域、VLAN或VPN之前，先解除接口和策略引用；不要删除仍被其他业务使用的对象。
