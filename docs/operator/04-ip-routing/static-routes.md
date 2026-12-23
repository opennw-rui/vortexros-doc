---
nav_title: IPv4 与 IPv6 静态路由
nav_overview: 介绍
nav_feature: true
---


(section-operator-04-ip-routing-static-routes-1)=
# IPv4 与 IPv6 静态路由

<span id="overview"></span>

静态路由把指定目的前缀交给固定的下一跳或出接口，适用于默认出口、固定对端或备用路径。

<span id="principles"></span>

(section-operator-04-ip-routing-static-routes-2)=
## 工作原理

转发时先按目的地址做最长前缀匹配。对同一前缀，设备根据优先级等属性选路。使用递归下一跳时，配置中的网关和实际出接口的直连下一跳可以不同。

| 要核对的内容 | IPv4 示例 | 如何判断 |
| --- | --- | --- |
| 已提交的配置 | `display current-configuration` | 查看目的前缀、下一跳和优先级 |
| 普通路由表 | `display ip routing-table` | 查看 Zebra 已选中并安装的路由。只查静态路由时加 `protocol static` |
| 指定地址或前缀 | `display ip routing-table 192.0.2.1`、`display ip routing-table 192.0.2.0 24` | 只给地址时查最佳匹配，给出掩码长度时查指定前缀 |
| 候选路由 | `display ip routing-table all-routes`、`display ip routing-table protocol static inactive` | 比较候选路径，或查未生效的静态路由 |
| VPP 转发表 | `display ip fib 192.0.2.0 24` | 核对实际转发路径、出接口或继续查找的表 |

IPv6 使用 `display ipv6 routing-table` 和 `display ipv6 fib`。查询 VPN 时在 `routing-table` 或 `fib` 后加 `vpn-instance BLUE`。

普通路由表通过 ZAPI 接收 Zebra 的选路和安装结果。重连后需要重新同步。如果查询提示路由信息尚未就绪，请在同步完成后重查。此时无法判断路由表是否为空。`verbose` 用于查看详细属性，`all-routes` 和 `protocol static inactive` 用于查候选路径。查询到一条候选路由，不代表它已进入转发表。

IPv4 路由简表中，同一条已选中并安装的路由有多个等价下一跳时，只在首行显示目的前缀。续行保留各自的下一跳和出接口。筛选命中其中一条路径时，整组一起显示。下例执行 `display ip routing-table | include 192.0.2.3`，同时看到了经 192.0.2.2 的路径。

```text
Destination/Mask   Proto   Pre  Cost    Flags  NextHop          Interface       VPN-Instance

  203.0.113.0/24   Static  60   0         DR   192.0.2.2        GE0/0/1         default
                   Static  60   0         DR   192.0.2.3        GE0/0/1         default
```

例如，`10.201.12.2` 位于直连网段 `10.201.12.0/29`。为 `10.201.12.2/32` 指定同一地址作为下一跳后，其他经该地址递归的路由仍使用对应的直连接口。撤销覆盖该网关的直连地址后，如果没有其他可用路径，主机路由及依赖它的路由会失效。恢复地址后，检查两级路由和双向连通性。

系统视图可分别设置 `ip route-static default-preference INTEGER<1-255>` 和 `ipv6 route-static default-preference INTEGER<1-255>`，初始缺省为 60。修改只影响随后新配置且未显式指定 preference 的普通静态路由；已有路由保持原值，显式 preference 优先。`undo` 恢复全局缺省 60，也不改写已有路由。静态路由组使用自身模板。

[双栈默认优先级案例](../05-dynamic-routing/route-policy/cases/descriptions-and-static-preference.md)给出修改前、修改后和显式优先级的实际对照。

普通 IPv4、IPv6 静态路由支持 `track bfd-session NAME`。先创建具名 BFD 会话，再在静态路由的明确 IP 下一跳后追加跟踪。下一跳与会话的地址族、对端地址和所属 VPN 必须相同，两者都指定接口时也须相同。丢弃路由、仅查表的静态路由和静态路由组不支持此绑定。

| BFD 状态 | 被跟踪路径 |
| --- | --- |
| Up | 路径可以参与常规选路。 |
| 尚未建立或超时 Down | 路径撤出选路，配置仍可查询。有其他可用下一跳时，由正常选路接管。 |
| AdminDown | 路径可参与选路。若要验证故障切换，从链路或探测路径触发故障。 |

用 `display bfd session NAME` 查看会话。在目的前缀的双栈路由详情中核对 `BFD Session`、`BFD Detect` 和选中路径。撤销跟踪时，用对应的 `undo ip route-static` 或 `undo ipv6 route-static` 指定原路径，并追加 `track bfd-session`。该操作保留路由本身及优先级、tag 和描述。

### IPv4 目的前缀规范化

目的地址包含主机位时，设备按给定掩码生成网络前缀，并在交互终端提示。提交前核对生成的前缀。使用已经对齐的前缀时直接写入候选配置。

```text
[~VortexROS] ip route-static 1.1.1.1 30 10.0.2.2
Warning: The destination address and mask of the configured static route mismatched, and the static route 1.1.1.0/30 was generated.
```

[双栈静态路由的 BFD 主备切换](static-routes/cases/bfd-failover.md)包含两端配置、停止探测时的选路与转发结果。

<span id="examples"></span>

(section-operator-04-ip-routing-static-routes-3)=
## 配置与验证

(case-conditions-04-ip-routing-static-routes)=
### 配置条件

下一跳默认在目的路由所属的表内解析。公网静态路由直接写下一跳即可。目的路由在 `BLUE`、下一跳在公网表时，在下一跳前加 `vpn-instance default`。先创建涉及的具名 VPN，并确认网关在所选表内可达。

```cfg
ip route-static 198.51.100.0 24 192.0.2.1
ip route-static vpn-instance BLUE 198.51.100.0 24 vpn-instance default 192.0.2.1
```

`default` 是公网表。用户创建名为 `public` 的 VPN 时，用 `vpn-instance public` 引用该实例。IPv6 链路本地下一跳必须同时指定出接口。`description` 放在命令末尾，后续文字全部作为描述。

撤销普通静态路由时，只指定目的表和前缀会删除该前缀的所有普通静态路径。只撤销其中一条时，带上该路径的下一跳、出接口和下一跳 VPN 中实际配置的字段。显式指定与目的表相同的下一跳 VPN 时，还要给出下一跳或出接口。撤销命令只填写路径身份，不带 `tag`、`preference` 或 `description`。

[查看配置案例](/examples/04-ip-routing-static-routes.md)：拓扑、完整配置、Display 实测结果与撤销步骤。

(case-verification-04-ip-routing-static-routes)=
### 通用验证

```vortexros-cli
display ip routing-table protocol static
display ip routing-table vpn-instance BLUE
display ipv6 routing-table protocol static
display ip fib
display ipv6 fib
```

检查优选路由的目的前缀、下一跳和出接口。在 VPP 上结合 FIB 核对转发路径。存在多条等价路径时，核对每条有效路径并验证实际转发。

FIB 中同一目的前缀的等价路径集中在该前缀下。IPv4 用续行显示，IPv6 按字段分行显示。表头的 `Destinations` 是目的前缀数，`Paths` 是表中列出的路径记录数。

| 字段 | 如何读取 |
| --- | --- |
| `Flag` | `G` 表示带下一跳地址的 `normal` 路径，`H` 表示主机前缀，`B` 表示 `drop` 路径 |
| IPv4 的 `Lookup-Table`、IPv6 的 `LookupTable` | 表示下一步在哪个 FIB 继续查找。优先显示 VPN 名称。设备无法映射名称时显示 `Unknown`，无需再次查表的路径显示 `-` |
| `PathType` | 表示路径类型，例如 `normal` 或 `drop` |
| `PathFlags` | 表示转发路径的属性 |

匹配任一下一跳时，`| section` 保留完整的目的前缀和全部等价路径。IPv6 路由表中的 `VPN-Instance` 可用于核对下一跳所在的 VPN。

[跨 VPN 指定双栈静态路由下一跳](static-routes/cases/cross-vpn-next-hop.md)给出通过另一张表解析网关的配置和验证。以下示例则通过目标 VPN 对报文目的地址继续查表。

### 跨 VPN 查表实测

三台设备通过两段链路互联。中间设备的 GE0/0/1 属于 INT，GE0/0/2 属于 BLUE，两侧各通过自己的 GE0/0/1 接入。中间设备为目标网段配置了直接跨表查找。在中间设备查询从 INT 到 BLUE 的路由。表头计数针对整个 INT 表。

```vortexros-cli
display ip fib vpn-instance INT | section 198.18.2.0/24
display ipv6 fib vpn-instance INT | section 2001:db8:2::
display ipv6 routing-table vpn-instance INT | section BLUE
```

以下为实际回显。

```text
<VortexROS> display ip fib vpn-instance INT | section 198.18.2.0/24
Route Flags: G - Gateway, H - Host, B - Black Hole
IPv4 FIB Table: INT
Destinations: 10    Paths: 10

Destination/Mask    NextHop     Flag  Interface  PathType  Pre  Weight  Lookup-Table  PathFlags
198.18.2.0/24       -           -     -          normal    60   1       BLUE          -
```


```text
<VortexROS> display ipv6 fib vpn-instance INT | section 2001:db8:2::
Route Flags: G - Gateway, H - Host, B - Black Hole
IPv6 FIB Table: INT
Destinations: 5    Paths: 5

Destination  : 2001:db8:2::                             PrefixLength : 64
NextHop      : -                                        Flag         : -
Interface    : -                                        PathType     : normal
Preference   : 60                                       Weight       : 1
LookupTable  : BLUE                                     PathFlags    : -
```


```text
<VortexROS> display ipv6 routing-table vpn-instance INT | section BLUE
Routing Table : INT
         Destinations : 3         Routes : 3

Destination  : 2001:db8:2::                             PrefixLength : 64
NextHop      : -                                        Preference   : 60
Cost         : 0                                        Protocol     : Static
RelayNextHop : -                                        Flags        : DT
Interface    : -                                        VPN-Instance : BLUE
```

<span id="observed"></span>

(recorded-result-04-ip-routing-static-routes)=
### 运行查询实测节选

以下为 [双栈主机路由与回程](static-routes/cases/example-2.md) 中 R1 的实际 IPv4 静态路由回显。默认表的路由处于 Active，Flags 包含 D，接口和下一跳对应该案例。

```text
<VortexROS> display ip routing-table protocol static
Route Flags: R - relay, D - download to fib, T - nexthop VPN instance, B - black hole route
-----------------------------------------------------------------------------------------------
Routing Table : default
         Destinations : 1        Routes : 1        Configured Routes : 1

Static routing table status : <Active>
         Destinations : 1        Routes : 1

Destination/Mask   Proto   Pre  Cost    Flags  NextHop          Interface       VPN-Instance

 198.51.100.2/32   Static  60   0         DR   192.0.2.2        GE0/0/1         default
```

### 签名镜像的双栈 FIB 表头

默认 VPN 的三个 IPv4 路径与一个 IPv6 直连路径节选。总计数是实际整表查询结果。

```text
<VortexROS> display ip fib
Route Flags: G - Gateway, H - Host, B - Black Hole
IPv4 FIB Table: default
Destinations: 9    Paths: 9

Destination/Mask    NextHop    Flag  Interface  PathType  Pre  Weight  Lookup-Table  PathFlags
192.0.2.0/24        -          -     Ethernet0  normal    0    1       -             -
192.0.2.1/32        192.0.2.1  H     Ethernet0  local     0    1       -             -
192.0.2.255/32      -          H     Ethernet0  local     0    1       -             -
```

```text
<VortexROS> display ipv6 fib
Route Flags: G - Gateway, H - Host, B - Black Hole
IPv6 FIB Table: default
Destinations: 4    Paths: 4

Destination  : 2001:db8:610::                           PrefixLength : 64
NextHop      : -                                        Flag         : -
Interface    : Ethernet0                                PathType     : normal
Preference   : 0                                        Weight       : 1
LookupTable  : -                                        PathFlags    : -
```

<span id="precautions"></span>

(section-operator-04-ip-routing-static-routes-4)=
## 注意事项

提交前核对下一跳在正确实例内可达。在冗余路径中要同时测试去程和回程。

<p data-legacy-id="id1" class="manual-previous-section" data-section-moved><a href="#overview">介绍</a></p>
<p data-legacy-id="id2" class="manual-previous-section" data-section-moved><a href="#case-conditions-04-ip-routing-static-routes">配置准备</a></p>
<p data-legacy-id="id3" class="manual-previous-section" data-section-moved><a href="#examples">配置案例</a></p>
<p data-legacy-id="id5" class="manual-previous-section" data-section-moved><a href="#case-verification-04-ip-routing-static-routes">验证配置</a></p>
<p data-legacy-id="id4" class="manual-previous-section" data-section-moved><a href="cases/example-2/">双栈主机路由与回程</a></p>
