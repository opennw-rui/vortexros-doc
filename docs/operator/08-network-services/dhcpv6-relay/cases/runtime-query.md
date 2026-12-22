# 双栈 DHCP 中继的运行状态查询

## 拓扑与配置条件

![双栈 DHCP 中继的运行状态查询](runtime-query.svg)

中继设备的 GE0/0/1 为服务器侧，GE0/0/2 为客户端侧。地址规划沿用三节点租约案例。IPv4 上联为 `10.252.12.0/24`，下联为 `10.252.23.0/24`。IPv6 上联为 `2001:db8:252:12::/64`，下联为 `2001:db8:252:23::/64`。用中继查询核对转发状态，并在客户端查看获得的租约。

## 完整配置与操作


```vortexros-config
interface GE0/0/1
 ip address 10.252.12.2 24
 ipv6 enable
 ipv6 address 2001:db8:252:12::2 64
#
interface GE0/0/2
 ip address 10.252.23.1 24
 ipv6 enable
 ipv6 address 2001:db8:252:23::1 64
 dhcp select relay
 dhcp relay server-ip 10.252.12.1
 dhcpv6 relay interface GE0/0/1
#
return
```
提交后分别查询。服务器与客户端的完整配置和真实租约结果分别见[IPv4 三节点中继](../../dhcpv4-relay/cases/example-2.md)和[IPv6 三节点中继](example-2.md)；本页没有重复声明新一次租约测试。

## 实测结果


### 操作结果 · R2

本例的历史回显中，`Ethernet0` 对应 `GE0/0/1`，`Ethernet1` 对应 `GE0/0/2`。

```vortexros-cli
display dhcp relay interface GE0/0/2
```

```text
Interface  Address-Family  Role   Pool/Servers  VPN-Instance  State    Address  Delegated-Prefix
Ethernet1  IPv4            relay  10.252.12.1   default       running  -        -
```

```vortexros-cli
display dhcpv6 relay interface GE0/0/2
```

```text
Interface  Address-Family  Role   Pool/Servers         VPN-Instance  State    Address  Delegated-Prefix
Ethernet1  IPv6            relay  interface Ethernet0  default       running  -        -
```

## 撤销与注意事项

`Role relay` 和 `State running` 表示中继服务已在相应接口运行。IPv4 的 Pool/Servers 是目标地址，IPv6 本例是上联接口选择；Address / Delegated-Prefix 为 `-` 是正常的中继角色，不是客户端丢失租约。还要分别核对路由、实际租约和业务。先撤销接口中继绑定并提交，再删除不再使用的地址。
