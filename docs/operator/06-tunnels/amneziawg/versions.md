---
nav_title: 版本差异与参数对照
nav_feature: true
---

# AmneziaWG 版本差异与参数对照

## 功能介绍

AmneziaWG 的协议代际、客户端应用版本和 VortexROS 系统版本是三个不同的编号。对接时以对端实际使用的报文参数为准，不能只看应用名称。VortexROS `0.1.0-dev` 的 r20 提供以下参数能力；本机没有 `amneziawg version` 命令，通过不同 Profile 表达所需的参数组合。

| 协议代际 | 配置上的主要区别 | r20 对应能力 |
| --- | --- | --- |
| 1.0 / Legacy | Jc、Jmin/Jmax、S1/S2，以及固定的 H1–H4 | 支持。H 的下限和上限配置为同一个数；Cookie、Transport 额外填充保持为零。 |
| 1.5 | 在早期参数上增加 I1–I5 握手前报文 | 支持 1–5 号静态报文槽和 CPS 表达式。其余参数沿用双方约定。 |
| 2.0 | 增加 S3/S4，H1–H4 可以是范围 | 支持四类前置填充及各自的 Header 范围。 |
| 3.0 | 增加 Header Protection、Content Padding 和会话定时范围 | 提供对应的 Profile 命令。Peer 的持久 Keepalive 仍是单一秒数。 |
| 3.1 | 在 3.x 参数上增加 RandomTrailers、DisableCookies | 提供对应开关，按对端配置启用；默认关闭。 |

代际差异参考[官方工具发布记录](https://github.com/amnezia-vpn/amneziawg-tools/releases)、[官方协议说明](https://docs.amnezia.org/documentation/amnezia-wg/)和[官方 3.x 参数说明](https://github.com/amnezia-vpn/amneziawg-go#configuration)。上表的“支持”表示 r20 提供对应的配置与报文机制，并不代表任意版本的手机、桌面客户端都已逐个互通验证。对端还须支持实际启用的参数、地址族与取值。

## 参数与 CLI 对照

下面的 Profile 命令均在 `amneziawg profile NAME` 视图使用。方括号内的 `.conf` 字段属于外部 AmneziaWG 配置文件，不能原样当作 VortexROS 命令录入。

| 外部配置字段 | VortexROS 命令 | 用途与范围 |
| --- | --- | --- |
| Jc | `junk count COUNT` | 握手前随机报文数量，0–128。 |
| Jmin / Jmax | `junk size MIN MAX` | 随机报文长度范围，单位字节。 |
| S1 | `padding init BYTES` | Initiation 前置填充，0–1024 字节。 |
| S2 | `padding response BYTES` | Response 前置填充，0–1024 字节。 |
| S3 | `padding cookie BYTES` | Cookie 前置填充，0–1024 字节。 |
| S4 | `padding transport BYTES` | Transport 前置填充，0–1024 字节。 |
| H1 | `header init LOW HIGH` | Initiation 消息类型范围。 |
| H2 | `header response LOW HIGH` | Response 消息类型范围。 |
| H3 | `header cookie LOW HIGH` | Cookie 消息类型范围。 |
| H4 | `header transport LOW HIGH` | Transport 消息类型范围。 |
| I1–I5 | `junk-packet SLOT expression "EXPRESSION"` | 1–5 号 CPS 表达式；静态原始数据使用 `junk-packet SLOT BASE64`。 |
| HeaderProtectionKey | `header-protection BASE64-KEY` | 双方一致的 32 字节密钥；与接口私钥、Peer 公钥分别管理。 |
| ContentPaddingAddition | `padding content MIN MAX` | 解密后内容的追加填充范围，单位字节。 |
| RekeyAfterTime | `timing rekey-after LOW HIGH` | 会话重新握手时间范围，单位秒。 |
| RekeyTimeout | `timing rekey-timeout LOW HIGH` | 握手重试间隔范围，单位秒。 |
| RejectAfterTime | `timing reject-after LOW HIGH` | 会话有效期相关计时范围，单位秒。 |
| KeepaliveTimeout | `timing keepalive LOW HIGH` | 会话活动超时范围，单位秒。 |
| MaxHandshakeAttempts | `timing max-handshakes LOW HIGH` | 最大握手尝试次数范围。 |
| RandomTrailers | `random-trailers enable` | 启用报文尾部填充。 |
| DisableCookies | `disable-cookies enable` | 关闭 Cookie Reply 发送，改变握手保护行为。 |
| Peer 的 PersistentKeepalive | Peer 视图下 `keepalive SECONDS` | 持久保活间隔；当前不接受 `25-35` 这样的范围。 |

H 的下限和上限均为 1–4294967295，四种消息范围不能重叠。Profile 的内容填充和定时范围使用 0–65535，并要求下限不大于上限。不要把外部程序允许的更大取值直接推定为本机 CLI 也允许。

## 按版本选择参数

### 对接 1.0 / Legacy

在一个新建的 Profile 上配置双方一致的固定 Header 和 S1/S2。例如，对端 `H1 = 100` 对应本机 `header init 100 100`，不是 `header init 100`。

```vortexros-config
amneziawg profile LEGACY
 junk count 3
 junk size 16 48
 padding init 24
 padding response 28
 header init 100 100
 header response 200 200
 header cookie 300 300
 header transport 400 400
#
return
```

本段只说明代际参数，Peer、公私钥、监听端口、接口地址和路由按[完整双端案例](cases/example-1.md)配置。新 Profile 的 S3/S4、Header Protection、内容填充和尾部填充默认关闭。复用已有 3.x Profile 时，必须明确撤销额外机制，不能只修改 H1–H4。

### 对接 1.5

保留对端约定的 Legacy 参数，在主动端按需要加入 I1–I5 对应的报文。I 报文和 J 随机报文不是数据报文的封装，两端不要求使用相同的发送数量与内容。

```vortexros-config
amneziawg profile LEGACY15
 junk-packet 1 expression "<b 0x0102><t><r 16><rc 8><rd 8>"
#
return
```

这段表达式仅演示字段映射，不代表一个完整的应用协议。CPS 的固定字节、时间、随机字节、字母、数字分别使用 `b`、`t`、`r`、`rc`、`rd`。本机另外提供 `c` 计数标签，不能假设其他客户端也接受该标签。

### 对接 2.0

除了 S1/S2，按对端配置填写 S3/S4。Header 范围有两个端点；外部 `H1 = 100-110` 对应 `header init 100 110`。不要额外开启对端没有配置的 Header Protection 或 RandomTrailers。

```vortexros-config
amneziawg profile AWG20
 junk count 3
 junk size 16 48
 padding init 24
 padding response 28
 padding cookie 20
 padding transport 16
 header init 100 110
 header response 200 210
 header cookie 300 310
 header transport 400 410
#
return
```

### 对接 3.0 / 3.1

需要 Header Protection 时，双方使用相同的密钥，S1–S4 均至少 12 字节。以官方当前推荐的兼容 Header 值 1、2、3、4 对接；`RandomTrailers` 启用时采用相同的 S1–S4 长度，减少消息分类歧义。[官方参数约束](https://docs.amnezia.org/documentation/amnezia-wg/#how-it-works)

```vortexros-config
amneziawg profile AWG31
 padding init 16
 padding response 16
 padding cookie 16
 padding transport 16
 header init 1 1
 header response 2 2
 header cookie 3 3
 header transport 4 4
 header-protection <SHARED-HEADER-PROTECTION-KEY>
 padding content 4 16
 timing rekey-timeout 4 6
 random-trailers enable
#
return
```

`<SHARED-HEADER-PROTECTION-KEY>` 必须替换为双方共同持有的实际 Base64 密钥。对端仅使用 3.0 参数时，不配置 3.1 的尾部填充和 Cookie 开关。`RandomTrailers` 会影响接收报文格式，两端应一致；`DisableCookies` 是本地 Cookie Reply 行为，不要求为了对齐版本而一律启用。[官方接收约定](https://github.com/amnezia-vpn/amneziawg-go#configuration)

## 验证与注意事项

```vortexros-cli
display amneziawg profile AWG31
display amneziawg interface Tunnel20
display amneziawg peer AWG31 REMOTE
display interface Tunnel20
```

先核对 Profile 的填充、Header 范围和开关，再用新流量触发握手，核对接口收发和两端业务。Tunnel 为 UP、配置可见或客户端显示已连接，都不能替代双向内层业务验证。完整的外层、内层与对端配置见[固定对端案例](cases/example-1.md)和[主动端与漫游应答端](cases/example-2.md)。

普通 WireGuard 使用独立的 `tunnel-protocol wireguard`。需要与普通 WireGuard 对接时，优先按该功能页配置，不要依靠遗留 Profile 中的默认值猜测是否已关闭全部额外机制。

## r20 参数组合实测

同一对设备分别应用下列代际的参数组合。每组均双向测试隧道地址和远端 LoopBack0，IPv4、IPv6 每次各发送3个请求。它验证本机按这些参数收发，不扩大为所有第三方应用版本的认证清单。

| 参数组合 | 隧道 IPv4 / IPv6 | 业务环回 IPv4 / IPv6 |
| --- | --- | --- |
| 1.0 | 两向各 3/3 | 两向各 3/3 |
| 1.5 | 两向各 3/3 | 两向各 3/3 |
| 2.0 | 两向各 3/3 | 两向各 3/3 |
| 3.0 | 两向各 3/3 | 两向各 3/3 |
| 3.1 | 两向各 3/3 | 两向各 3/3 |

各组合的 Profile 查询实测如下。为方便比较，本组均用名称 `LINK`；在自己的网络中可以按代际使用不同 Profile 名称。

### 1.0 参数回显

```text
<VortexROS> display amneziawg profile LINK
AmneziaWG Profile : LINK
  Junk : count 3, size 16-48
  Padding : init 24, response 28, cookie 0, transport 0, content 0-0
  Headers : init 100-100, response 200-200, cookie 300-300, transport 400-400
  Timing : rekey-after 0-0, rekey-timeout 0-0, reject-after 0-0, keepalive-timeout 0-0, handshake-attempts 0-0
  Header Protection : disabled
  Random Trailers : disabled
  Disable Cookies : disabled
  Peer : REMOTE
    Source :
    Destination : 192.0.2.2
    Underlay VPN : inherit
    Port : 51820
    Keepalive : 5
    Allowed-IP : 10.44.0.0/30,198.51.100.2/32,2001:db8:2::1/128,2001:db8:44::/64
```

### 1.5 参数回显

```text
<VortexROS> display amneziawg profile LINK
AmneziaWG Profile : LINK
  Junk : count 3, size 16-48
  Padding : init 24, response 28, cookie 0, transport 0, content 0-0
  Headers : init 100-100, response 200-200, cookie 300-300, transport 400-400
  Timing : rekey-after 0-0, rekey-timeout 0-0, reject-after 0-0, keepalive-timeout 0-0, handshake-attempts 0-0
  Header Protection : disabled
  Random Trailers : disabled
  Disable Cookies : disabled
  Junk Packet 1 : expression <b 0x0102><t><r 16><rc 8><rd 8>
  Peer : REMOTE
    Source :
    Destination : 192.0.2.2
    Underlay VPN : inherit
    Port : 51820
    Keepalive : 5
    Allowed-IP : 10.44.0.0/30,198.51.100.2/32,2001:db8:2::1/128,2001:db8:44::/64
```

### 2.0 参数回显

```text
<VortexROS> display amneziawg profile LINK
AmneziaWG Profile : LINK
  Junk : count 3, size 16-48
  Padding : init 24, response 28, cookie 20, transport 16, content 0-0
  Headers : init 100-110, response 200-210, cookie 300-310, transport 400-410
  Timing : rekey-after 0-0, rekey-timeout 0-0, reject-after 0-0, keepalive-timeout 0-0, handshake-attempts 0-0
  Header Protection : disabled
  Random Trailers : disabled
  Disable Cookies : disabled
  Peer : REMOTE
    Source :
    Destination : 192.0.2.2
    Underlay VPN : inherit
    Port : 51820
    Keepalive : 5
    Allowed-IP : 10.44.0.0/30,198.51.100.2/32,2001:db8:2::1/128,2001:db8:44::/64
```

### 3.0 参数回显

```text
<VortexROS> display amneziawg profile LINK
AmneziaWG Profile : LINK
  Junk : count 3, size 16-48
  Padding : init 16, response 16, cookie 16, transport 16, content 4-16
  Headers : init 1-1, response 2-2, cookie 3-3, transport 4-4
  Timing : rekey-after 0-0, rekey-timeout 4-6, reject-after 0-0, keepalive-timeout 0-0, handshake-attempts 0-0
  Header Protection : enabled
  Random Trailers : disabled
  Disable Cookies : disabled
  Peer : REMOTE
    Source :
    Destination : 192.0.2.2
    Underlay VPN : inherit
    Port : 51820
    Keepalive : 5
    Allowed-IP : 10.44.0.0/30,198.51.100.2/32,2001:db8:2::1/128,2001:db8:44::/64
```

### 3.1 参数回显

```text
<VortexROS> display amneziawg profile LINK
AmneziaWG Profile : LINK
  Junk : count 3, size 16-48
  Padding : init 16, response 16, cookie 16, transport 16, content 4-16
  Headers : init 1-1, response 2-2, cookie 3-3, transport 4-4
  Timing : rekey-after 0-0, rekey-timeout 4-6, reject-after 0-0, keepalive-timeout 0-0, handshake-attempts 0-0
  Header Protection : enabled
  Random Trailers : enabled
  Disable Cookies : enabled
  Peer : REMOTE
    Source :
    Destination : 192.0.2.2
    Underlay VPN : inherit
    Port : 51820
    Keepalive : 5
    Allowed-IP : 10.44.0.0/30,198.51.100.2/32,2001:db8:2::1/128,2001:db8:44::/64
```
