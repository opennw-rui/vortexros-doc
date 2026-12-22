# 地址租约、选项、默认路由与客户端停用

## 拓扑与配置条件

![192.0.2.1/24 → 分配 192.0.2.100–110，默认路由 preference 90](lease-options-route-shutdown.svg)

两台设备使用当前版本。R1 为服务端，R2 为客户端，GE0/0/1 直连。由独立 Console 配置，避免改变地址或停用租约时失去管理连接。服务端已开启 DHCPv4，且接口选用全局地址池。DNS 和域名为下发选项，本例不要求示例 DNS 地址上实际运行服务。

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
interface GE0/0/1
 ip address 192.0.2.1 24
 dhcp select global
#
return
```

**R2**

```vortexros-config
interface GE0/0/1
 ip address dhcp-alloc
 dhcp client default-route preference 90
#
return
```

## 操作与实测验证

在 R2 检查客户端和路由表，在 R1 核对同一地址的租约。

### 首次取得租约

**R2**

```vortexros-cli
display dhcp client interface GE0/0/1
```

```text
Interface  Address-Family  Role    Pool/Servers  VPN-Instance  State    Address         Delegated-Prefix
GE0/0/1    IPv4            client  -             default       running  192.0.2.100/24  -
```

**R2**

```text
<VortexROS> display ip routing-table
Route Flags: R - relay, D - download to fib, T - nexthop VPN instance, B - black hole route
-----------------------------------------------------------------------------------------------
Routing Table : default
         Destinations : 3         Routes : 3

Destination/Mask   Proto   Pre  Cost    Flags  NextHop          Interface       VPN-Instance

      0.0.0.0/0    Kernel  90   0         D    192.0.2.1        GE0/0/1         default
    192.0.2.0/24   Direct  0    0         D    -                GE0/0/1         default
  192.0.2.100/32   Direct  0    0         D    -                GE0/0/1         default
```

**R1**

```text
<VortexROS> display ip pool name LAN used verbose
Pool name  Type    VPN-Instance  Network       Sections  Excluded  Static-bind  Used
LAN        global  default       192.0.2.0/24  1         0         0            1

Lease 0
  Pool/Interface      : LAN
  IP address          : 192.0.2.100
  MAC address         : 52:54:00:42:11:00
  Gateway             : 192.0.2.1
  DNS-Server          : 198.51.100.53
  Range               : 192.0.2.100 - 192.0.2.110
  Domain              : example.test
  Client ID           : 01:52:54:00:42:11:00
  Hostname            : -
  VPN-Instance        : default
  Server instance     : v4-30c2ca90cadc
  Subnet ID           : 602296399
  State               : used
  Last transaction    : 2026-12-22 09:34:02 UTC
  Expire time         : 2026-12-22 09:35:02 UTC
  Valid lifetime      : 60s
  Remaining lease     : 50s
Total: 1
```

**R2**

```text
<VortexROS> ping -c 3 192.0.2.1
PING 192.0.2.1 (192.0.2.1) 56(84) bytes of data.
64 bytes from 192.0.2.1: icmp_seq=1 ttl=64 time=2.85 ms
64 bytes from 192.0.2.1: icmp_seq=2 ttl=64 time=0.820 ms
64 bytes from 192.0.2.1: icmp_seq=3 ttl=64 time=0.841 ms

--- 192.0.2.1 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2034ms
rtt min/avg/max/mdev = 0.820/1.503/2.848/0.951 ms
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

      0.0.0.0/0    Kernel  60   0         D    192.0.2.1        GE0/0/1         default
    192.0.2.0/24   Direct  0    0         D    -                GE0/0/1         default
  192.0.2.100/32   Direct  0    0         D    -                GE0/0/1         default
```

### 停用客户端

R2 GE0/0/1 视图执行 `dhcp client-relay shutdown` 并提交。停用运行客户端，保留配置。

**R2**

```vortexros-cli
display dhcp client interface GE0/0/1
```

```text
Interface  Address-Family  Role    Pool/Servers  VPN-Instance  State     Address  Delegated-Prefix
GE0/0/1    IPv4            client  -             default       shutdown  -        -
```

**R2**

```text
<VortexROS> display ip interface brief
*down: administratively down
^down: standby down
(s): spoofing

The number of interface that is UP in Physical is 4
The number of interface that is DOWN in Physical is 0
The number of interface that is UP in Protocol is 0
The number of interface that is DOWN in Protocol is 4

Interface               IP Address/Mask     Physical  Protocol  VPN-Instance
GE0/0/1                 unassigned          up        down      default
GE0/0/2                 unassigned          up        down      default
GE0/0/3                 unassigned          up        down      default
GE0/0/4                 unassigned          up        down      default
```

### 重新启用客户端

R2 GE0/0/1 视图执行 `undo dhcp client-relay shutdown` 并提交。

**R2**

```vortexros-cli
display dhcp client interface GE0/0/1
```

```text
Interface  Address-Family  Role    Pool/Servers  VPN-Instance  State    Address         Delegated-Prefix
GE0/0/1    IPv4            client  -             default       running  192.0.2.100/24  -
```

**R2**

```text
<VortexROS> display ip routing-table
Route Flags: R - relay, D - download to fib, T - nexthop VPN instance, B - black hole route
-----------------------------------------------------------------------------------------------
Routing Table : default
         Destinations : 3         Routes : 3

Destination/Mask   Proto   Pre  Cost    Flags  NextHop          Interface       VPN-Instance

      0.0.0.0/0    Kernel  60   0         D    192.0.2.1        GE0/0/1         default
    192.0.2.0/24   Direct  0    0         D    -                GE0/0/1         default
  192.0.2.100/32   Direct  0    0         D    -                GE0/0/1         default
```

**R1**

```text
<VortexROS> display ip pool name LAN used verbose
Pool name  Type    VPN-Instance  Network       Sections  Excluded  Static-bind  Used
LAN        global  default       192.0.2.0/24  1         0         0            1

Lease 0
  Pool/Interface      : LAN
  IP address          : 192.0.2.100
  MAC address         : 52:54:00:42:11:00
  Gateway             : 192.0.2.1
  DNS-Server          : 198.51.100.53
  Range               : 192.0.2.100 - 192.0.2.110
  Domain              : example.test
  Client ID           : 01:52:54:00:42:11:00
  Hostname            : -
  VPN-Instance        : default
  Server instance     : v4-30c2ca90cadc
  Subnet ID           : 602296399
  State               : used
  Last transaction    : 2026-12-22 09:34:23 UTC
  Expire time         : 2026-12-22 09:35:23 UTC
  Valid lifetime      : 60s
  Remaining lease     : 50s
Total: 1
```

## 撤销与注意事项

地址、路由和池内租约随租期更新。本例演示恢复默认路由优先级、停用后清理，以及重新启用后取得地址。验证 DNS 时，从客户端查询实际域名。退出 DHCP 模式时，在 R2 撤销 DHCP 地址分配，再配置所需的静态地址。
