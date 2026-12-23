---
nav_title: 静态路由组
nav_overview: 介绍
nav_feature: true
---


(section-operator-04-ip-routing-static-route-groups-1)=
# 静态路由组

<span id="overview"></span>

一个前缀清单可以供多条静态路由共用。同组路由使用相同的下一跳和属性。前缀可以手工录入，也可以从文件或 URL 读取。

<span id="principles"></span>

(section-operator-04-ip-routing-static-route-groups-2)=
## 工作原理

在系统视图创建路由组，在组内用 `route` 添加前缀，或指定外部列表。退出组视图后，再把组绑定到下一跳。只定义组和成员不会生成转发路径。

| 操作 | IPv4 | IPv6 |
| --- | --- | --- |
| 定义组 | `route-static group CDN` | `route-static group ipv6 CDN6` |
| 绑定下一跳 | `ip route-static group CDN 192.0.2.2` | `ipv6 route-static group CDN6 2001:db8:1::2` |
| 查看成员 | `display route-static group CDN verbose` | `display route-static group ipv6 CDN6 verbose` |
| 查看绑定 | `display ip routing-table group CDN verbose` | `display ipv6 routing-table group CDN6 verbose` |
| 刷新列表 | `reset route-static group CDN` | `reset ipv6 route-static group CDN6` |
| 撤销绑定 | `undo ip route-static group CDN 192.0.2.2` | `undo ipv6 route-static group CDN6 2001:db8:1::2` |
| 删除组 | `undo route-static group CDN` | `undo route-static group ipv6 CDN6` |

IPv4 和 IPv6 组可以同名。定义 IPv6 组时须写全 `ipv6`，例如 `route-static group ip` 创建的是名为 `ip` 的 IPv4 组。两族的组名都不能用 `verbose`、`route`、`vpn-instance` 或 `all`。IPv4 还保留 `ipv6` 和 `download`。要查询名为 `download` 的 IPv6 组，执行 `display route-static group ipv6 download`。

以下 IPv6 示例使用手工前缀。先确认网关 `2001:db8:1::2` 在目标路由表中可达。

```vortexros-config
route-static group ipv6 CDN6
 route 2001:db8:200:: 48
#
ipv6 route-static group CDN6 2001:db8:1::2
#
return
```

提交后，用表中的查询命令分别核对组成员和下一跳绑定。删除组前先撤销各条绑定。

配置 `source url` 后，提交会保存 URL 和下载参数。新来源显示 `awaiting-reset`，其外部成员为空，手工成员继续使用。首次下载时，执行对应地址族的刷新命令。下载成功后，有绑定的组发布新成员，已配置的自动刷新间隔从成功下载开始计算。本地文件仍在提交时读取。

### 查看和取消下载

用 `display route-static group download` 查看正在进行的手动和自动下载。以下是另一会话查询手动刷新进度的实测回显。

```text
<VortexROS> display route-static group download
Group          AF    Mode    State        Received  Total     Progress  Elapsed
EDGE           IPv4  Manual  Downloading  19.5 KiB  97.7 KiB  19%       00:00:00
```

服务器未提供文件长度时，`Total` 和 `Progress` 显示 `-`。下载完成后还要校验并应用列表，请以刷新命令的最终结果为准。

在执行 `reset` 的终端按 Ctrl+C，可以请求取消正在连接、下载、校验或暂存的这次刷新。收到取消确认后才算取消成功。如果已开始更新路由，请等待命令返回。取消操作不影响其他会话或自动刷新。若下载期间其他会话提交了配置，设备拒绝使用过期的下载结果，请按当前配置重新刷新。

<span id="examples"></span>

(section-operator-04-ip-routing-static-route-groups-3)=
## 配置与验证

(case-conditions-04-ip-routing-static-route-groups)=
### 配置条件

提前准备源文件或 URL、下一跳和 VPN。使用本地文件时，由 Level 3 上传到自己的 `~/route-groupd/`，执行 `import route-group ipv4 FILE` 或 `import route-group ipv6 FILE`。每份文件只放同一地址族的前缀。在相应路由组用 `source file NAME` 引用它，再提交并核对实际安装的路由。大批量变更前准备可用的回退配置。

[查看配置案例](/examples/04-ip-routing-static-route-groups.md)：拓扑、完整配置、Display 实测结果与撤销步骤。

(case-verification-04-ip-routing-static-route-groups)=
### 通用验证

```vortexros-cli
display route-static group CDN verbose
display ip routing-table group CDN verbose
```

用 `display route-static group CDN` 查看汇总。`Members` 是有效成员数，`Bind` 是绑定数。`Config`、`Apply`、`Install`、`Fail` 分别表示配置、应用、安装和失败的数量。

加 `verbose` 后，`Manual members`、`External members` 和 `Effective members` 分别列出手工、外部和有效成员数。逐条前缀及来源见 `Prefix` 和 `Source`。用 `display ip routing-table group CDN verbose` 核对绑定的 VPN、下一跳、出接口、优先级和标签。检查单条路由是否安装时，再查询相应 VPN 的路由表。

同表下一跳可直接配置。具名 VPN 中的路由若要通过公网表解析下一跳，用 `vpn-instance default` 显式指定。撤销组绑定时填写原绑定的目的 VPN、下一跳 VPN、下一跳及出接口中已配置的字段，省略 `description`、`tag` 和 `preference`。

`pending` 表示列表或绑定正在等待发布确认。`Apply`、`Install` 和 `Fail` 中的 `-` 表示尚未取得对应计数。`partial` 的定位示例见[具名 VPN 内的路由组路径诊断](static-route-groups/cases/vpn-ecmp-partial.md)。检查下一跳后，分别探测一个新增前缀和一个已撤销前缀。

<span id="observed"></span>

(recorded-result-04-ip-routing-static-route-groups)=
(result-operator-04-ip-routing-static-route-groups)=
### 刷新、断源和撤销的实测结果

同一前缀还配置普通静态路由时，分别查看路由组发布状态、路由表和 FIB。参见[核对普通静态路由与路由组的同前缀选路](static-route-groups/cases/example-3.md)。

以下是 URL 路由组首次下载前后的旧版回显。当前详情将 `Members` 拆分为三行。示例设置了 5 分钟自动刷新，列表含一个 IPv4 前缀。

```text
  Members: manual 0  external 0  effective 0
  Source URL: http://127.0.0.1:18087/routes.txt
  Source VPN: default  Resolve address: -  Download: awaiting-reset
  Last refresh: -  Next refresh: -  Auto-refresh: yes (5 minutes)
```

执行 `reset route-static group PR45QA` 后查询同一组：

```text
  Members: manual 0  external 1  effective 1
  Source URL: http://127.0.0.1:18087/routes.txt
  Source VPN: default  Resolve address: -  Download: complete
  Last refresh: 2026-12-06T18:40:14Z  Next refresh: 2026-12-06T18:45:14Z  Auto-refresh: yes (5 minutes)
```

HTTP 临时不可用时，已安装的路由继续转发。恢复来源后可继续刷新。撤销路由组绑定时，只删除该组下发的路由，普通静态路由保留。

### 对应案例的当前版本回显

以下节选取自 [具名 VPN 内的路由组路径诊断](static-route-groups/cases/vpn-ecmp-partial.md) 的实际查询，地址、接口及运行状态均对应链接中的案例。

```text
<VortexROS> display route-static group EDGE verbose
Group         : EDGE
Address family: IPv4
Description   : -
State         : partial

Manual members   : 1
External members : 0
Effective members: 1
Bindings         : 2
Configured       : 2
Applied          : 2
Installed        : -
Failed           : 1
  Running generation: 11  Last sample: -
  Last transaction: routes 1  batches 1  batch-paths 1  batch-bytes 0  edit-window 0
  ZAPI timing: prepare 0ms  encode 0ms  enqueue 0ms  converge -  total 1ms
  Route operations: add success 1  failed 0  delete success 0  failed 0
  Zebra feedback: suppressed 0  unresolved paths 1
  Failed route: path      vpn-instance BLUE         198.18.7.0/24            preference 60  interface Tunnel4094  interface Tunnel4094 is unavailable in VRF BLUE
  Last error: one or more route-group paths did not converge

Prefix                                      Source
198.18.7.0/24                               manual
```

<span id="precautions"></span>

(section-operator-04-ip-routing-static-route-groups-4)=
## 注意事项

手工成员和外部成员合并去重后，每组最多 100,000 个前缀。混用地址族会报告首个错误行。刷新遇到超限或同一目的 VPN 的转发归属冲突时，设备拒绝本次变更，保留上次已生效的列表和路由。批量刷新校验失败时，整批保留原结果。

IPv4 和 IPv6 的刷新各用对应命令。指定组名刷新单组，`all` 刷新该地址族的全部组，两者择一。

<p data-legacy-id="id2" class="manual-previous-section" data-section-moved><a href="#overview">介绍</a></p>
<p data-legacy-id="id3" class="manual-previous-section" data-section-moved><a href="#case-conditions-04-ip-routing-static-route-groups">配置准备</a></p>
<p data-legacy-id="id4" class="manual-previous-section" data-section-moved><a href="#examples">配置案例</a></p>
<p data-legacy-id="id6" class="manual-previous-section" data-section-moved><a href="#case-verification-04-ip-routing-static-route-groups">验证配置</a></p>
<p data-legacy-id="url" class="manual-previous-section" data-section-moved><a href="cases/example-2/">文件成员与URL成员</a></p>
<p data-legacy-id="id5" class="manual-previous-section" data-section-moved><a href="cases/example-3/">核对普通静态路由与路由组的同前缀选路</a></p>
