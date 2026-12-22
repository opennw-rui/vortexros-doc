---
nav_title: 从本地文件读取路由组
---

# 从本地文件读取路由组

## 拓扑与配置条件

![从本地文件读取路由组的设备互联](example-2.svg)

R1 的 GE0/0/1 连接终端 A，GE0/0/2 连接终端 B 或服务器。先按[数据面激活步骤](../../../../installation/05-vpp-startup.md)准备 R1 的端口。将两台 Linux 终端命令中的 `Ethernet0` 换成各自的网卡名。

## 完整配置

先按下文准备并导入前缀文件。然后在 R1 的系统视图录入配置并执行 `commit`、`return`。确认实际转发后再 `save`。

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

下方是旧版路由组详情。当前 `verbose` 查询分别列出手工、外部和有效成员数，并用 `Prefix`、`Source` 标明每条前缀的来源。

```vortexros-cli
import route-group ipv4 cdn-v4.txt
```

换版时，上传同名文件并再次导入。需要立即验证新列表时，执行 `reset route-static group CDN`，再核对成员和路由状态。旧版本已部署的系统目录文件可继续读取。同名受管文件导入后，路由组优先使用受管文件。URL 来源的准备见[静态路由组](../../static-route-groups.md)。

## Display实测结果

```vortexros-cli
display route-static group CDN verbose
```

```text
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

```vortexros-cli
display ip routing-table group CDN verbose
```

```text
Group            VPN-Instance NextHop                Interface      Pref    Tag
CDN              default      192.0.2.2              -                60    100
```

## 实际业务验证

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

在系统视图执行 `undo ip route-static group CDN 192.0.2.2`，再用 `undo route-static group CDN` 删除组并提交。用 `display route-static group` 核对剩余路由组。
