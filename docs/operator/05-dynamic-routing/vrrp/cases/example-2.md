---
nav_title: IPv6 VRRP 与链路跟踪切换
---

# IPv6 VRRP 与链路跟踪切换

## 拓扑与配置条件

![两台网关的 VLAN100 与独立接入端口](example-2.svg)

R1、R2 用 Ethernet0 的 VLAN100 Tagged 链路互联。各自 Ethernet1 为该 VLAN 的 Access 口，PC 接 R2 Ethernet1。两台网关分别使用 10.100.0.1/.2 和 2001:db8:100::1/::2，VRID 为10。PC 使用真实地址10.100.0.101、2001:db8:100::101，按本例地址族把虚拟地址配置为默认网关。

R1 优先级120并跟踪自己的 Ethernet1，链路断开时降低30；R2 优先级100。本例显式开启 accept-mode，用于验证 Master 自身对 VIP 的应答。先完成数据面激活与接线。

## 完整配置

分别在系统视图录入，执行 `commit`、`return`。确认后使用 `save` 保存。

**R1**

```vortexros-config
enable switch
#
vlan 100
#
interface Ethernet0
 portswitch
 port link-type trunk
 port trunk allow-pass vlan 100
#
interface Ethernet1
 portswitch
 port link-type access
 port default vlan 100
#
interface Vlanif100
 ip address 10.100.0.1 24
 ipv6 enable
 ipv6 address 2001:db8:100::1 64
 vrrp6 vrid 10 virtual-ip fe80::fe
 vrrp6 vrid 10 virtual-ip 2001:db8:100::fe
 vrrp6 vrid 10 priority 120
 vrrp6 vrid 10 accept-mode enable
 vrrp6 vrid 10 track interface Ethernet1 reduced 30
#
return
```

**R2**

```vortexros-config
enable switch
#
vlan 100
#
interface Ethernet0
 portswitch
 port link-type trunk
 port trunk allow-pass vlan 100
#
interface Ethernet1
 portswitch
 port link-type access
 port default vlan 100
#
interface Vlanif100
 ip address 10.100.0.2 24
 ipv6 enable
 ipv6 address 2001:db8:100::2 64
 vrrp6 vrid 10 virtual-ip fe80::fe
 vrrp6 vrid 10 virtual-ip 2001:db8:100::fe
 vrrp6 vrid 10 accept-mode enable
#
return
```

**PC（Linux）**

```sh
sudo ip addr add 10.100.0.101/24 dev Ethernet0
sudo ip -6 addr add 2001:db8:100::101/64 dev Ethernet0
sudo ip link set Ethernet0 up
```

## 选举、切换与恢复实测

以下输出按初始状态、关闭 R1 Ethernet1、恢复 R1 Ethernet1 的顺序采集于当前版本。关闭及恢复命令只操作 R1 的被跟踪端口，PC 仍接在 R2。

```console
system-view
interface Ethernet1
shutdown
commit
return
```

恢复时在同一接口执行 `undo shutdown` 并提交。状态输出依次如下：

**R1**

```text
<VortexROS> display vrrp6 brief
Total: 1  Master: 0  Backup: 1  Non-active: 0
VRID  State   Interface  Type    Virtual IP
-------------------------------------------------------------------------------
10    Backup  Vlanif100  Normal  fe80::fe,2001:db8:100::fe
-------------------------------------------------------------------------------
```

**R2**

```text
<VortexROS> display vrrp6 brief
Total: 1  Master: 0  Backup: 1  Non-active: 0
VRID  State   Interface  Type    Virtual IP
-------------------------------------------------------------------------------
10    Backup  Vlanif100  Normal  fe80::fe,2001:db8:100::fe
-------------------------------------------------------------------------------
```

**R1**

```text
<VortexROS> display vrrp6 brief
Total: 1  Master: 1  Backup: 0  Non-active: 0
VRID  State   Interface  Type    Virtual IP
-------------------------------------------------------------------------------
10    Master  Vlanif100  Normal  fe80::fe,2001:db8:100::fe
-------------------------------------------------------------------------------
```

**R2**

```text
<VortexROS> display vrrp6 brief
Total: 1  Master: 0  Backup: 1  Non-active: 0
VRID  State   Interface  Type    Virtual IP
-------------------------------------------------------------------------------
10    Backup  Vlanif100  Normal  fe80::fe,2001:db8:100::fe
-------------------------------------------------------------------------------
```

**R1**

```text
<VortexROS> display vrrp6 brief
Total: 1  Master: 0  Backup: 1  Non-active: 0
VRID  State   Interface  Type    Virtual IP
-------------------------------------------------------------------------------
10    Backup  Vlanif100  Normal  fe80::fe,2001:db8:100::fe
-------------------------------------------------------------------------------
```

**R2**

```text
<VortexROS> display vrrp6 brief
Total: 1  Master: 1  Backup: 0  Non-active: 0
VRID  State   Interface  Type    Virtual IP
-------------------------------------------------------------------------------
10    Master  Vlanif100  Normal  fe80::fe,2001:db8:100::fe
-------------------------------------------------------------------------------
```

### 初始 Master 为 R1

```text
$ ping -6 -c 3 -W 2 2001:db8:100::fe
PING 2001:db8:100::fe (2001:db8:100::fe) 56 data bytes
64 bytes from 2001:db8:100::fe: icmp_seq=1 ttl=64 time=686 ms
64 bytes from 2001:db8:100::fe: icmp_seq=2 ttl=64 time=0.653 ms
64 bytes from 2001:db8:100::fe: icmp_seq=3 ttl=64 time=0.612 ms

--- 2001:db8:100::fe ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2035ms
rtt min/avg/max/mdev = 0.612/229.113/686.074/323.120 ms

```

### R1 跟踪口关闭，R2 接管

```text
$ ping -6 -c 3 -W 2 2001:db8:100::fe
PING 2001:db8:100::fe (2001:db8:100::fe) 56 data bytes
64 bytes from 2001:db8:100::fe: icmp_seq=1 ttl=64 time=0.677 ms
64 bytes from 2001:db8:100::fe: icmp_seq=2 ttl=64 time=0.648 ms
64 bytes from 2001:db8:100::fe: icmp_seq=3 ttl=64 time=0.396 ms

--- 2001:db8:100::fe ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2086ms
rtt min/avg/max/mdev = 0.396/0.573/0.677/0.126 ms

```

### 恢复 R1 后抢占

```text
$ ping -6 -c 3 -W 2 2001:db8:100::fe
PING 2001:db8:100::fe (2001:db8:100::fe) 56 data bytes
64 bytes from 2001:db8:100::fe: icmp_seq=1 ttl=64 time=0.307 ms
64 bytes from 2001:db8:100::fe: icmp_seq=2 ttl=64 time=0.589 ms
64 bytes from 2001:db8:100::fe: icmp_seq=3 ttl=64 time=0.577 ms

--- 2001:db8:100::fe ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2060ms
rtt min/avg/max/mdev = 0.307/0.491/0.589/0.130 ms

```

## 撤销与注意事项

先让终端改用可达网关，再从两端 Vlanif100 执行相应的 `undo vrrp vrid 10` 或 `undo vrrp6 vrid 10` 并提交。删除最后一个 `peer-ip` 后该地址族恢复组播；不要单方面撤销 Peer 却保留另一端单播。双 Master 不是切换成功，应同时核对两端状态与 PC 报文。

未显式写 priority 的组使用默认优先级 100；主设备保留本例显式的较高优先级。
