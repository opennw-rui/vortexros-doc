---
nav_title: WireGuard
nav_overview: 介绍
nav_feature: true
---


(section-operator-06-tunnels-wireguard-1)=
# WireGuard

<span id="overview"></span>

WireGuard 用于在站点或终端之间建立加密三层连接。可按对端指定公钥、网络前缀和远端地址。

<span id="principles"></span>

(section-operator-06-tunnels-wireguard-2)=
## 工作原理

公钥标识对端，Allowed IPs 约束哪些内层地址允许与该对端关联。外层端点和底层路由负责送达加密 UDP。

隧道用本机私钥标识自己，按对端公钥分别建立会话。目的地址属于多个允许前缀时，使用最长的匹配前缀选择 peer。显式配置外层源地址时，该地址须属于指定的底层路由表。

隧道已启用且 WireGuard Profile 和密钥就绪时，`PHY` 可显示 `up`。协议状态还取决于内层地址。`display wireguard peer` 显示对端配置，未提供最近握手时间或每个对端的收发计数。

<span id="examples"></span>

(section-operator-06-tunnels-wireguard-3)=
## 配置与验证

(case-conditions-06-tunnels-wireguard)=
### 配置条件

两端分别生成私钥，只交换公钥。提前规划内层地址、业务前缀、底层 VPN、外层路由及 UDP 端口。配置备份可能含有密钥，按凭据保护。

[查看配置案例](/examples/06-tunnels-wireguard.md)：拓扑、完整配置、Display 实测结果与撤销步骤。

(case-verification-06-tunnels-wireguard)=
[更换一个 WireGuard 对端的密钥](wireguard/cases/rotate-peer-key.md)说明两条隧道同时运行时如何更换密钥。案例也给出双栈检查和回退步骤。

### 通用验证

```vortexros-cli
display wireguard interface
display wireguard peer
display interface Tunnel 10
display ip routing-table
```

先用 `Profile` 核对隧道绑定的配置，再按 `Peer` 核对 `Destination` 和 `Allowed-IP`。分别探测隧道地址和远端业务网段，对照探测前后 Tunnel10 的 `Input`、`Output` 计数。

<span id="observed"></span>

(recorded-result-06-tunnels-wireguard)=
### 底层选路和 MTU 的实测结果

分别使用默认和命名底层 VPN 实例 UPLINK，隧道内层业务使用独立的 PERF 实例。两条 WireGuard 隧道在数据面重启前后双向探测均收到 3/3 回应。使用 1320 字节的隧道 MTU，恰好满足 MTU 的禁止分片探测通过，再大 1 字节时返回 Message too long。

<span id="precautions"></span>

(section-operator-06-tunnels-wireguard-4)=
## 注意事项

响应侧没有固定的对端目的地址时，应配置固定监听端口。自动选源的路径变化后，重新检查底层路由和双向连通性。

<p data-legacy-id="id1" class="manual-previous-section" data-section-moved><a href="#overview">介绍</a></p>
<p data-legacy-id="id2" class="manual-previous-section" data-section-moved><a href="#principles">功能特性</a></p>
<p data-legacy-id="id3" class="manual-previous-section" data-section-moved><a href="#examples">配置案例</a></p>
<p data-legacy-id="id6" class="manual-previous-section" data-section-moved><a href="#case-verification-06-tunnels-wireguard">验证配置</a></p>
<p data-legacy-id="id4" class="manual-previous-section" data-section-moved><a href="cases/example-1/">使用固定对端和业务前缀</a></p>
<p data-legacy-id="id5" class="manual-previous-section" data-section-moved><a href="cases/example-2/">主动连接端与漫游应答端</a></p>
