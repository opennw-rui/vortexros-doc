---
nav_title: RIPv2 具名密钥链
---

# 用具名密钥链认证 RIPv2

## 拓扑与配置条件

两台设备在通过 Ethernet 接口直连的链路上交换 RIPv2 路由。R1 和 R2 分别发布各自的 LoopBack190。两端采用同一密钥 ID 和密钥。配置前请替换示例中的 `<RIP-KEY>`，并在两端使用相同的值。

![R1 GE0/0/3 连接 R2 GE0/0/1](../../isis/cases/routing-authentication.svg)

| 参数 | R1 | R2 |
| --- | --- | --- |
| 接口 | GE0/0/3 | GE0/0/1 |
| 链路 IPv4 地址 | 198.19.199.1/30 | 198.19.199.2/30 |
| 发布的 LoopBack190 地址 | 198.19.199.11/32 | 198.19.199.44/32 |
| RIPv2 进程 | 89 | 89 |
| 密钥链 | branch-rip | branch-rip |
| 密钥 | ID 23，MD5 | ID 23，MD5 |

## 配置两端

**R1**

```vortexros-config
keychain branch-rip mode absolute
 key-id 23
  algorithm md5
  key-string plain <RIP-KEY>
 #
#
interface LoopBack190
 ip address 198.19.199.11 255.255.255.255
#
interface GE0/0/3
 ip address 198.19.199.1 255.255.255.252
 rip authentication-mode keychain branch-rip
#
rip 89
 version 2
 network 198.19.199.0
 timers rip 2 9 15
#
```

**R2**

```vortexros-config
keychain branch-rip mode absolute
 key-id 23
  algorithm md5
  key-string plain <RIP-KEY>
 #
#
interface LoopBack190
 ip address 198.19.199.44 255.255.255.255
#
interface GE0/0/1
 ip address 198.19.199.2 255.255.255.252
 rip authentication-mode keychain branch-rip
#
rip 89
 version 2
 network 198.19.199.0
 timers rip 2 9 15
#
```

## 验证配置

两端分别执行 `commit`。在 R1 执行 `display keychain branch-rip`，确认 Key ID 为 23，算法为 MD5。

```text
Keychain branch-rip
  Mode: Absolute
  Key ID: 23    Algorithm: md5
```

执行 `display rip 89 interface`，确认链路接口的收发版本都是 2，认证列显示所绑定的链名。

本例的历史回显中，`Ethernet2` 对应 `GE0/0/3`。

```text
RIP Process 89, VPN-Instance Public
Interface                Send  Receive Authentication
Ethernet2                2     2       Keychain branch-rip
LoopBack190              2     2       -
```

执行 `display ip routing-table 198.19.199.44` 和 `ping -c 3 198.19.199.44`，确认看到 RIP 学到的 `/32` 路由和成功的探测。以下为实测输出摘录。

```text
Destination/Mask   Proto   Pre  Cost    Flags  NextHop          Interface       VPN-Instance
198.19.199.44/32   RIP     100  2         D    198.19.199.2     Ethernet2       default
```

```text
3 packets transmitted, 3 received, 0% packet loss, time 2054ms
```

R2 配置

```vortexros-config
keychain branch-rip mode absolute
 key-id 23
  algorithm md5
  key-string plain <RIP-KEY>
 #
#
interface LoopBack190
 ip address 198.19.199.44 255.255.255.255
#
interface GE0/0/1
 ip address 198.19.199.2 255.255.255.252
 rip authentication-mode keychain branch-rip
#
rip 89
 version 2
 network 198.19.199.0
 timers rip 2 9 15
#
```
