# 地址租约、选项、默认路由与客户端停用

## 拓扑与配置条件

![192.0.2.1/24 → 分配 192.0.2.100–110，默认路由 preference 90](lease-options-route-shutdown.svg)

两台设备使用当前版本。R1 为服务端，R2 为客户端，Ethernet0 直连。由独立 Console 配置，避免改变地址或停用租约时失去管理连接。服务端已开启 DHCPv4，且接口选用全局地址池。DNS 和域名为下发选项，本例不要求示例 DNS 地址上实际运行服务。

## 完整配置

按 CFG 缩进录入，`#` 是分节符。两端配置后分别 `commit`，验证通过再 `save`。

**R1**

```vortexros-config
enable dhcp server
#
ip pool LAN
 network 192.0.2.0 mask 24
 section 0 192.0.2.100 192.0.2.110
 gateway-list 192.0.2.1
 dns-list 198.51.100.53
 domain-name example.test
 lease day 0 hour 0 minute 1
#
interface Ethernet0
 ip address 192.0.2.1 24
 dhcp select global
#
return
```

**R2**

```vortexros-config
interface Ethernet0
 ip address dhcp-alloc
 dhcp client default-route preference 90
#
return
```

## 操作与实测验证

以下是同配置的真实查询与业务结果。

### 首次取得租约

**R2**

```text
<VortexROS> display dhcp client interface Ethernet0
Interface  Address-Family  Role    Pool/Servers  VPN-Instance  State    Address         Delegated-Prefix
Ethernet0  IPv4            client  -             default       running  192.0.2.100/24  -
```

**R2**

```text
<VortexROS> display ip routing-table
Route Flags: R - relay, D - download to fib, T - nexthop VPN instance, B - black hole route
-----------------------------------------------------------------------------------------------
Routing Table : default
         Destinations : 3         Routes : 3

Destination/Mask   Proto   Pre  Cost    Flags  NextHop          Interface       VPN-Instance

      0.0.0.0/0    Kernel  90   0         D    192.0.2.1        Ethernet0       default
    192.0.2.0/24   Direct  0    0         D    -                Ethernet0       default
  192.0.2.100/32   Direct  0    0         D    -                Ethernet0       default
```

**R1**

```text
<VortexROS> display ip pool name LAN used verbose
Pool name  Type    VPN-Instance  Network       Sections  Excluded  Static-bind  Used
LAN        global  default       192.0.2.0/24  1         0         0            1

Lease 0
  Pool/Interface      : LAN
  IP address          : 192.0.2.100
  MAC address         : 52:54:00:56:01:00
  Gateway             : 192.0.2.1
  DNS-Server          : 198.51.100.53
  Range               : 192.0.2.100 - 192.0.2.110
  Domain              : example.test
  Client ID           : 01:52:54:00:56:01:00
  Hostname            : -
  VPN-Instance        : default
  Server instance     : v4-30c2ca90cadc
  Subnet ID           : 602296399
  State               : used
  Last transaction    : 2026-11-29 16:35:16 UTC
  Expire time         : 2026-11-29 16:36:16 UTC
  Valid lifetime      : 60s
  Remaining lease     : 58s
Total: 1
```

**R2**

```text
<VortexROS> ping -c 3 192.0.2.1
PING 192.0.2.1 (192.0.2.1) 56(84) bytes of data.
64 bytes from 192.0.2.1: icmp_seq=1 ttl=64 time=3.25 ms
64 bytes from 192.0.2.1: icmp_seq=2 ttl=64 time=0.652 ms
64 bytes from 192.0.2.1: icmp_seq=3 ttl=64 time=0.784 ms

--- 192.0.2.1 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2024ms
rtt min/avg/max/mdev = 0.652/1.561/3.248/1.193 ms
```

### 恢复默认路由优先级

R2 接口视图执行 `undo dhcp client default-route preference` 并提交；路由优先级恢复为 60。

**R2**

```text
<VortexROS> display ip routing-table
Route Flags: R - relay, D - download to fib, T - nexthop VPN instance, B - black hole route
-----------------------------------------------------------------------------------------------
Routing Table : default
         Destinations : 3         Routes : 3

Destination/Mask   Proto   Pre  Cost    Flags  NextHop          Interface       VPN-Instance

      0.0.0.0/0    Kernel  60   0         D    192.0.2.1        Ethernet0       default
    192.0.2.0/24   Direct  0    0         D    -                Ethernet0       default
  192.0.2.100/32   Direct  0    0         D    -                Ethernet0       default
```

### 停用客户端

R2 Ethernet0 视图执行 `dhcp client-relay shutdown` 并提交。停用运行客户端，保留配置。

**R2**

```text
<VortexROS> display dhcp client interface Ethernet0
Interface  Address-Family  Role    Pool/Servers  VPN-Instance  State     Address  Delegated-Prefix
Ethernet0  IPv4            client  -             default       shutdown  -        -
```

**R2**

```text
<VortexROS> display ip interface brief
*down: administratively down
^down: standby down
(s): spoofing

The number of interface that is UP in Physical is 2
The number of interface that is DOWN in Physical is 0
The number of interface that is UP in Protocol is 0
The number of interface that is DOWN in Protocol is 2

Interface               IP Address/Mask     Physical  Protocol  VPN-Instance
Ethernet0               unassigned          up        down      default
Ethernet1               unassigned          up        down      default
```

### 重新启用客户端

R2 Ethernet0 视图执行 `undo dhcp client-relay shutdown` 并提交。

**R2**

```text
<VortexROS> display dhcp client interface Ethernet0
Interface  Address-Family  Role    Pool/Servers  VPN-Instance  State    Address         Delegated-Prefix
Ethernet0  IPv4            client  -             default       running  192.0.2.100/24  -
```

**R2**

```text
<VortexROS> display ip routing-table
Route Flags: R - relay, D - download to fib, T - nexthop VPN instance, B - black hole route
-----------------------------------------------------------------------------------------------
Routing Table : default
         Destinations : 3         Routes : 3

Destination/Mask   Proto   Pre  Cost    Flags  NextHop          Interface       VPN-Instance

      0.0.0.0/0    Kernel  60   0         D    192.0.2.1        Ethernet0       default
    192.0.2.0/24   Direct  0    0         D    -                Ethernet0       default
  192.0.2.100/32   Direct  0    0         D    -                Ethernet0       default
```

**R1**

```text
<VortexROS> display ip pool name LAN used verbose
Pool name  Type    VPN-Instance  Network       Sections  Excluded  Static-bind  Used
LAN        global  default       192.0.2.0/24  1         0         0            1

Lease 0
  Pool/Interface      : LAN
  IP address          : 192.0.2.100
  MAC address         : 52:54:00:56:01:00
  Gateway             : 192.0.2.1
  DNS-Server          : 198.51.100.53
  Range               : 192.0.2.100 - 192.0.2.110
  Domain              : example.test
  Client ID           : 01:52:54:00:56:01:00
  Hostname            : -
  VPN-Instance        : default
  Server instance     : v4-30c2ca90cadc
  Subnet ID           : 602296399
  State               : used
  Last transaction    : 2026-11-29 16:35:34 UTC
  Expire time         : 2026-11-29 16:36:34 UTC
  Valid lifetime      : 60s
  Remaining lease     : 57s
Total: 1
```

## 撤销与注意事项

地址、路由与池内租约按客户端及服务器的租期管理。本例实际覆盖默认路由 preference 恢复、停用清理和重新取得地址；没有将服务端选项回显当作 DNS 服务可用证明。退出客户端模式时在 R2 先撤销 DHCP 地址分配，再按新的接入方式配置静态地址。
