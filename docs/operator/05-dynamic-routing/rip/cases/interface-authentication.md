---
nav_title: RIPv2 接口认证
---

# RIPv2 接口认证

RIPv2 进程使用 `version 2`，再按三层链路启用认证。`simple` 兼容明文认证。`md5 nonstandard` 沿用 NE40E 的命令命名，发送 IETF Keyed-MD5 格式，认证数据长度为 16 字节。两端须使用相同的格式、密钥和 `0–255` Key ID。NE40E `usual` 私有格式及 HMAC-SHA256 使用其他报文，不能直接互通。 [RFC 4822](https://www.rfc-editor.org/rfc/rfc4822.html)

## 拓扑与配置条件

![R1 GE0/0/3 连接 R2 GE0/0/1](../../isis/cases/routing-authentication.svg)

| 设备 | 互联端口 | 互联地址 | LoopBack190 |
| --- | --- | --- | --- |
| R1 | GE0/0/3 | `198.19.199.1/30` | `198.19.199.11/32` |
| R2 | GE0/0/1 | `198.19.199.2/30` | `198.19.199.44/32` |

本场景只运行 RIPv2。两端分别替换 `<RIP-KEY>` 为同一密钥，并使用相同 Key ID。

## 配置两端

**R1**

```vortexros-config
rip 89
 version 2
 network 198.19.199.0
#
interface LoopBack190
 ip address 198.19.199.11 255.255.255.255
#
interface GE0/0/3
 ip address 198.19.199.1 255.255.255.252
 rip authentication-mode md5 nonstandard plain <RIP-KEY> 20
#
return
```

**R2**

```vortexros-config
rip 89
 version 2
 network 198.19.199.0
#
interface LoopBack190
 ip address 198.19.199.44 255.255.255.255
#
interface GE0/0/1
 ip address 198.19.199.2 255.255.255.252
 rip authentication-mode md5 nonstandard plain <RIP-KEY> 20
#
return
```

提交后，从 R1 执行 `display ip routing-table 198.19.199.44` 确认 RIP 路由。实测表项如下。

本例的历史回显中，`Ethernet2` 对应 `GE0/0/3`。

```text
Destination/Mask   Proto   Pre  Cost    Flags  NextHop          Interface       VPN-Instance

198.19.199.44/32   RIP     100  2         D    198.19.199.2     Ethernet2       default
```

使用 `ping -c 3 198.19.199.44` 验证转发，实测三包均收到。仅将一端 Key ID 改为 `21` 后，RIP 路由超时撤销，探测不可达。两端改用相同 ID 后恢复。使用 `undo rip authentication-mode` 撤销相应接口的认证。
