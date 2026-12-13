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

路由组负责把一组前缀导入选定的地址族和路由表。先确认路由组已配置，再查前缀是否加载以及路由条目是否进入转发。使用命名组时可精确撤销该组，其它来源的前缀按各自配置继续存在。

多个 IPv4 或 IPv6 前缀可以共用下一跳和属性。成员可手工维护或从受管列表更新。

配置 `source url` 后，提交会保存 URL 和下载参数。新来源显示 `awaiting-reset`，其外部成员为空，手工成员继续使用。首次下载 IPv4 列表用 `reset route-static group name GROUP`，IPv6 用 `reset ipv6 route-static group name GROUP`。下载成功后，有绑定的组发布新成员，已配置的自动刷新间隔从成功下载开始计算。本地文件仍在提交时读取。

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
display route-static group name CDN verbose
display ip routing-table group name CDN verbose
```

确认组内的前缀数量、数据来源和刷新状态。同表下一跳可直接配置。具名 VPN 中的路由若要通过公网表解析下一跳，用 `vpn-instance default` 显式指定。撤销组绑定时填写原绑定的目的 VPN、下一跳 VPN、下一跳及出接口中已配置的字段，省略 `description`、`tag` 和 `preference`。

`pending` 表示当前列表或绑定还在等待发布确认。`Apply`、`Install` 和 `Fail` 可能显示未知，确认后再按实际安装量判断。`partial` 的定位示例见[具名 VPN 内的路由组路径诊断](static-route-groups/cases/vpn-ecmp-partial.md)。检查下一跳后，分别探测一个新增前缀和一个已撤销前缀。

<span id="observed"></span>

(recorded-result-04-ip-routing-static-route-groups)=
(result-operator-04-ip-routing-static-route-groups)=
### 刷新、断源和撤销的实测结果

以下是 URL 路由组首次下载前后的实测节选。示例设置了 5 分钟自动刷新，列表含一个 IPv4 前缀。

```text
<VortexROS> display route-static group name PR45QA verbose
  Members: manual 0  external 0  effective 0
  Source URL: http://127.0.0.1:18087/routes.txt
  Source VPN: default  Resolve address: -  Download: awaiting-reset
  Last refresh: -  Next refresh: -  Auto-refresh: yes (5 minutes)
```

执行 `reset route-static group name PR45QA` 后查询同一组：

```text
<VortexROS> display route-static group name PR45QA verbose
  Members: manual 0  external 1  effective 1
  Source URL: http://127.0.0.1:18087/routes.txt
  Source VPN: default  Resolve address: -  Download: complete
  Last refresh: 2026-12-06T18:40:14Z  Next refresh: 2026-12-06T18:45:14Z  Auto-refresh: yes (5 minutes)
```

本地文件与 HTTP 来源均通过导入和刷新验证。HTTP 临时不可用时，已安装的路由继续转发。恢复来源后可继续刷新。撤销路由组绑定时，只删除该组下发的路由，普通静态路由保留。

<span id="precautions"></span>

(section-operator-04-ip-routing-static-route-groups-4)=
## 注意事项

手工成员和外部成员合并去重后，每组最多 100,000 个前缀。混用地址族会报告首个错误行。刷新遇到超限或同一目的 VPN 的转发归属冲突时，设备拒绝本次变更，保留上次已生效的列表和路由。批量刷新校验失败时，整批保留原结果。

IPv4 和 IPv6 的刷新各用对应命令。`name GROUP` 刷新单组，`all` 刷新该地址族的全部组，两者择一。

<p data-legacy-id="id2" class="manual-previous-section" data-section-moved><a href="#overview">介绍</a></p>
<p data-legacy-id="id3" class="manual-previous-section" data-section-moved><a href="#case-conditions-04-ip-routing-static-route-groups">配置准备</a></p>
<p data-legacy-id="id4" class="manual-previous-section" data-section-moved><a href="#examples">配置案例</a></p>
<p data-legacy-id="id6" class="manual-previous-section" data-section-moved><a href="#case-verification-04-ip-routing-static-route-groups">验证配置</a></p>
<p data-legacy-id="url" class="manual-previous-section" data-section-moved><a href="cases/example-2/">文件成员与URL成员</a></p>
<p data-legacy-id="id5" class="manual-previous-section" data-section-moved><a href="cases/example-3/">普通静态路由与路由组共同提供两条下一跳</a></p>
