---
nav_title: 命令行视图、帮助与过滤
nav_overview: 介绍
nav_feature: true
---


(section-operator-01-cli-navigation-1)=
# 命令行视图、帮助与过滤

<span id="overview"></span>

设备 CLI 区分用户视图、系统视图和各功能视图。可用问号查询命令或已有对象，用 Tab 补齐唯一匹配项。

<span id="principles"></span>

(section-operator-01-cli-navigation-2)=
## 工作原理

登录后进入用户视图。用 `system-view` 进入系统视图，再选择接口、协议或其他配置对象。`quit` 返回上一级，`return` 从配置视图回到用户视图。

### 对象名称与命令缩写

创建对象时，名称不能与选择该类对象时同一位置的完整关键字重名。检查关键字时不区分大小写。例如 VPN 实例不能取名 `interface`、`verbose` 或 `not`，BFD 会话不能取名 `all`。控制面策略的接口集和 IPv4 地址集不能取名 `not`。路由策略可以取名 `verbose`，因为查看详情的 `verbose` 写在策略名之后。

完整对象名优先于关键字缩写。例如已提交名为 `ver` 的 VPN 实例后，`display ip vpn-instance ver` 查询这个实例。要查看全部实例的详情，请写全 `verbose`。配置引用时，`?` 和 Tab 按本会话的候选配置提示名称。查询和刷新使用已提交的名称。导入和启动时也检查名称冲突。

<span id="examples"></span>

(section-operator-01-cli-navigation-3)=
## 配置与验证

(section-operator-01-cli-navigation-4)=
### 操作流程

![本地或 SSH 终端 → 当前 CLI 视图 → 命令结果](navigation/cases.svg)

(case-conditions-01-cli-navigation)=
### 配置条件

使用本地 Console 或 STelnet 登录。账户权限决定可以使用的命令。

(section-operator-01-cli-navigation-5)=
### 配置步骤

登录后处于用户视图：

```text
<VortexROS> system-view
[~VortexROS] interface Vlanif 100
[~VortexROS-Vlanif100] return
<VortexROS>
```

`?` 先列出当前位置的参数类型，再列可用关键字。`<IMAGE-FILE>` 这样的尖括号标签表示要填写的值，下面列出的文件名可以直接使用。看到 `<cr>` 就可以直接按回车，页面上也可能同时列出子命令。Tab 在唯一匹配时补齐词并进入下一词位。命令关键字可以缩写到当前上下文中的唯一前缀。接口视图的二层和三层命令随当前候选配置变化，例如切到 `portswitch` 后，帮助不列出三层地址和 DHCP 命令。

在用户视图输入 `dis?` 查看以 `dis` 开头的关键字，输入 `display ?` 查看可查询的项目。缩写有多个匹配时，继续输入字符或用 `?` 选择。复制配置时请使用完整关键字。

默认每页显示 30 行。看到 `---more---` 时按空格翻页，按回车显示下一行，按 `q` 或 Ctrl+C 结束本次显示。用 `display user-interface` 查看 Console 和 VTY 的分页及日志设置。

在系统视图进入 `user-interface console 0` 或 `user-interface vty`。`screen-length 50` 将每页设为 50 行，`screen-length 0` 关闭分页，`undo screen-length` 恢复默认值。`terminal monitor default enable` 和 `terminal monitor default disable` 控制新会话是否接收实时日志。`undo terminal monitor default` 恢复默认设置，Console 开启，VTY 关闭。

输出过滤：

```vortexros-cli
display current-configuration | include ospf
display interface brief | include GE0/0/
```

表格过滤保留标题、图例、列名、分隔线和已有表尾。没有数据匹配时仍显示表头，合计代表筛选前的范围。可以连续使用多个过滤条件，后续条件在前一步保留的数据中查找。

IPv6 接口简表把接口状态和全部地址作为一组。IPv4 路由简表把同一条已安装路由的所有等价下一跳作为一组。IPv4 与 IPv6 FIB 按目的前缀和等价路径分组，IPv6 路由表按字段块分组。

| 操作 | 在分组显示中的效果 |
| --- | --- |
| `include` | 保留任一字段命中的完整组 |
| `exclude` | 排除任一字段命中的完整组 |
| `begin` | 从第一个命中的完整组开始显示 |
| `section` | 按字段匹配并输出完整组 |

配置查询使用 `section` 选择配置节。普通文本仍可以按行筛选。不支持的过滤关键字会在该词下方标出错误位置。

(case-verification-01-cli-navigation)=
### 验证方法

```vortexros-cli
display current-configuration | include ospf
display interface brief
```

核对接口和配置摘要。进入三层接口时使用问号查看可用命令，切换为交换接口后对照两种模式的帮助。

输入 `display system-software ?` 时可继续输入 `operation` 查询任务，也可按回车查看已安装软件。查询接口时输入映射表中的完整接口名，例如 `display interface GE0/0/1`。

### 连续 Tab 的串口实测

在系统视图输入 `user`，第一次按 Tab 切换到 `user-interface`，第二次回到 `user`。输入 `sysna` 时只有一个匹配项，按 Tab 后补齐为 `sysname` 并插入空格，光标可以直接输入设备名称。

<span id="observed"></span>

(closeout-result-operator-01-cli-navigation)=
### 操作帮助和显示的实测结果

在当前命令后输入 `?` 查看可用参数。提交配置后，可通过 `display` 查询对应对象的运行状态。完整操作见 [提交与保存](configuration.md)。

以下是系统软件查询的实测帮助。看到最后一行后可直接按回车查看镜像清单。

```text
<VortexROS> display system-software ?
  operation  Display a software operation
  |          output modifiers
  <cr>       execute command
```

<span id="precautions"></span>

(section-operator-01-cli-navigation-6)=
## 注意事项

接口模式和用户权限会影响可用命令。排查配置时先确认当前视图，再用问号核对后续参数。

<p data-legacy-id="id2" class="manual-previous-section" data-section-moved><a href="#overview">介绍</a></p>
<p data-legacy-id="id3" class="manual-previous-section" data-section-moved><a href="#case-conditions-01-cli-navigation">配置准备</a></p>
<p data-legacy-id="id4" class="manual-previous-section" data-section-moved><a href="#examples">配置案例</a></p>
<p data-legacy-id="id5" class="manual-previous-section" data-section-moved><a href="#case-verification-01-cli-navigation">验证配置</a></p>

## 参数帮助和错误定位

在参数后紧跟 `?` 查看当前值的格式。输入空格后再按 `?` 查看后续选项。出错时按 `^` 标记检查对应参数。

地址和前缀长度分开输入时，先检查标记指向哪一项。例如，在 IPv4 单播视图输入 `network 2001:db8:: 64 ?`，标记指向地址。在 WireGuard 或 AmneziaWG 的 peer 视图输入 `allowd-ip 192.0.2.2 64 ?`，标记指向长度。IPv4 前缀长度为 0 至 32，IPv6 为 0 至 128。
