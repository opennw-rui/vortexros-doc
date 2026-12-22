# 只请求 PD 的续租与客户端停用清理

## 拓扑与配置条件

![2001:db8:20::1 ↔ ::2/64；委派 2001:db8:100::/56 中的 /64](pd-only-renew-shutdown.svg)

两台设备使用当前版本。R1 为服务端，R2 为客户端，GE0/0/1 直连。由独立 Console 配置，避免改变地址或停用租约时失去管理连接。R2 上联已有静态 IPv6 地址，本例只申请前缀委派，不申请 IA_NA 地址。LoopBack123 使用委派前缀派生地址；服务端另配返回该前缀的路由以验证实际可达。

## 完整配置

按 CFG 缩进录入，`#` 是分节符。两端配置后分别 `commit`，验证通过再 `save`。

**R1**

```vortexros-config
enable dhcp server
#
dhcpv6 pool PD
 prefix-delegation 2001:db8:100::/56 64 life-time 120 60
#
interface GE0/0/1
 ipv6 enable
 ipv6 address 2001:db8:20::1 64
 dhcpv6 server PD
#
return
```

**R2**

```vortexros-config
interface GE0/0/1
 ipv6 enable
 ipv6 address 2001:db8:20::2 64
 dhcpv6 client pd CPE-PREFIX
#
interface LoopBack123
 ipv6 enable
 ipv6 address dhcpv6-prefix CPE-PREFIX ::1/64
#
return
```

R2 实际取得 `2001:db8:100:1::/64` 后，R1 本次补充的返回路由如下。其他部署以客户端实际获配前缀及可达下一跳替换：

```vortexros-config
ipv6 route-static 2001:db8:100:1:: 64 2001:db8:20::2
#
return
```

## 操作与实测验证

以下是同配置的真实查询与业务结果。

### 首次取得租约

本例的历史回显中，`Ethernet0` 对应 `GE0/0/1`。

**R2**

```text
<VortexROS> display dhcpv6 client prefix
Prefix-Name  Interface  Delegated-Prefix     VPN-Instance  State
CPE-PREFIX   Ethernet0  2001:db8:100:1::/64  default       running
```

**R2**

```vortexros-cli
display dhcpv6 client interface GE0/0/1
```

```text
Interface  Address-Family  Role    Pool/Servers  VPN-Instance  State    Address  Delegated-Prefix
Ethernet0  IPv6            client  CPE-PREFIX    default       running  -        2001:db8:100:1::/64
```

**R2**

```text
<VortexROS> display ipv6 interface LoopBack123
LoopBack123 current state : UP
IPv6 protocol current state : UP
  IPv6 configured      : enabled
  VPN instance         : default
  IPv6 addresses (actual):
    2001:db8:100:1::1/64
    fe80::a0a2:2bff:feea:5f1a/64
  SLAAC configured     : disabled
  RA default learning  : disabled
  Temporary addresses  : disabled
  RA sending configured: disabled
  RA flags configured  : M=false O=false
  RA router lifetime   : 1800 seconds
```

**R1**

```text
<VortexROS> ping ipv6 -c 3 2001:db8:100:1::1
PING 2001:db8:100:1::1 (2001:db8:100:1::1) 56 data bytes
64 bytes from 2001:db8:100:1::1: icmp_seq=1 ttl=64 time=3.90 ms
64 bytes from 2001:db8:100:1::1: icmp_seq=2 ttl=64 time=0.849 ms
64 bytes from 2001:db8:100:1::1: icmp_seq=3 ttl=64 time=0.915 ms

--- 2001:db8:100:1::1 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2003ms
rtt min/avg/max/mdev = 0.849/1.889/3.904/1.424 ms
```

### 主动续租后

R2 GE0/0/1 视图执行 `dhcpv6 client renew`，查询前缀及派生地址，并由 R1 再次探测。

**R2**

```text
<VortexROS> display dhcpv6 client prefix
Prefix-Name  Interface  Delegated-Prefix     VPN-Instance  State
CPE-PREFIX   Ethernet0  2001:db8:100:1::/64  default       running
```

**R1**

```text
<VortexROS> display dhcpv6 pool name PD
Pool name  VPN-Instance  Address-prefixes  PD-prefixes  DNS  Used
PD         default       0                 1            0    -
```

**R2**

```text
<VortexROS> display ipv6 interface LoopBack123
LoopBack123 current state : UP
IPv6 protocol current state : UP
  IPv6 configured      : enabled
  VPN instance         : default
  IPv6 addresses (actual):
    2001:db8:100:1::1/64
    fe80::a0a2:2bff:feea:5f1a/64
  SLAAC configured     : disabled
  RA default learning  : disabled
  Temporary addresses  : disabled
  RA sending configured: disabled
  RA flags configured  : M=false O=false
  RA router lifetime   : 1800 seconds
```

**R1**

```text
<VortexROS> ping ipv6 -c 3 2001:db8:100:1::1
PING 2001:db8:100:1::1 (2001:db8:100:1::1) 56 data bytes
64 bytes from 2001:db8:100:1::1: icmp_seq=1 ttl=64 time=2.17 ms
64 bytes from 2001:db8:100:1::1: icmp_seq=2 ttl=64 time=0.893 ms
64 bytes from 2001:db8:100:1::1: icmp_seq=3 ttl=64 time=0.996 ms

--- 2001:db8:100:1::1 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2003ms
rtt min/avg/max/mdev = 0.893/1.351/2.165/0.576 ms
```

### 停用并清理运行前缀

R2 GE0/0/1 视图执行 `dhcp client-relay shutdown` 并提交。停用运行客户端，保留配置。

**R2**

```text
<VortexROS> display dhcpv6 client prefix
Prefix-Name  Interface  Delegated-Prefix  VPN-Instance  State
CPE-PREFIX   Ethernet0  -                 default       shutdown
```

**R2**

```text
<VortexROS> display ipv6 interface LoopBack123
LoopBack123 current state : UP
IPv6 protocol current state : UP
  IPv6 configured      : enabled
  VPN instance         : default
  IPv6 addresses (actual):
    fe80::a0a2:2bff:feea:5f1a/64
  SLAAC configured     : disabled
  RA default learning  : disabled
  Temporary addresses  : disabled
  RA sending configured: disabled
  RA flags configured  : M=false O=false
  RA router lifetime   : 1800 seconds
```

## 撤销与注意事项

本例验证主动续租和客户端停用后的前缀、派生地址清理。它不代替服务端发送有效期为零的 Reply 场景。直接删除 PD 配置前，先移除引用其名称的派生地址；本次该引用检查明确拒绝了删除操作。若仅暂停获取与运行地址，使用 `dhcp client-relay shutdown`。恢复时执行对应 `undo`。
