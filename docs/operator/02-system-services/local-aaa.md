---
nav_title: 本地 AAA 与用户权限
nav_overview: 介绍
---


(section-operator-02-system-services-local-aaa-1)=
# 本地 AAA 与用户权限

```{toctree}
:maxdepth: 1

local-aaa/principles
local-aaa/users
local-aaa/authorization
local-aaa/verification
```

<span id="overview"></span>

本地 AAA 管理登录设备的账户和操作权限，适用于 Console 和 SSH 管理。默认认证域为 default，采用本地认证。Level 1 为只读、Level 2 为网络管理员、Level 3 为系统管理员。

<span id="principles"></span>

(section-operator-02-system-services-local-aaa-2)=
## 工作原理

本地 AAA 用 Level 1、2、3 区分用户权限，并使用 `local-user NAME service-type terminal ssh` 授予接入方式。省略服务列表时只允许 Console。SSH 用户还需在系统视图配置所需的 STelnet 或 SCP 服务。 [STelnet、VTY 和 SCP](stelnet.md)

普通 Console 和 SSH 登录使用本地 AAA 账号。通过 Linux 创建的未登记用户和系统 `root` 无法从这两个入口登录。需要救援时，使用启动菜单中的离线救援入口。

### Console 空闲超时

串口和本地屏幕共用 `user-interface console 0` 的空闲策略，默认 10 分钟。以下配置将 Console 超时设为 5 分钟。

```cfg
user-interface console 0
 idle-timeout 5 0
#
```

在系统视图进入该 Console 视图后使用 `display this` 查看配置，提交后 `save` 可跨重启保留。空闲超时后会话断开并返回登录提示。`idle-timeout 0 0` 停用空闲断开，`undo idle-timeout` 恢复默认。SSH 的空闲时间在 VTY 视图独立配置。

串口实测中，提交 `idle-timeout 0 6` 后，现有串口会话空闲 6 秒回到登录提示，同一台设备上的独立 SSH CLI 会话仍可查询。调试超时策略时，可先通过另一会话保持管理接入。

下面是显式关闭空闲断开后的串口实测节选。撤销该配置后，`display this` 省略 `idle-timeout` 行。

```text
[~VortexROS-ui-console0] display this
#
user-interface console 0
 idle-timeout 0 0
#
return
```

<span id="examples"></span>

(section-operator-02-system-services-local-aaa-3)=
## 配置与验证

(section-operator-02-system-services-local-aaa-4)=
### 操作流程

![Console 或 SSH 用户 → 本地 AAA → 对应 CLI 权限](local-aaa/cases.svg)

(case-conditions-02-system-services-local-aaa)=
### 配置条件

使用 Level 3 登录。新增管理员时保留已验证的 Console 会话。

(section-operator-02-system-services-local-aaa-5)=
### 配置步骤

创建一个只读账户 audit。输入密码命令时按交互提示录入设备专用口令。

```text
system-view
aaa
local-user audit privilege level 1
local-user audit password irreversible-cipher
local-user audit service-type terminal ssh
quit
commit
return
```

(case-verification-02-system-services-local-aaa)=
### 验证方法

对照以下命令和预期结果核对设备状态。

```vortexros-cli
display aaa user audit
display current-configuration configuration aaa
```

检查 audit 的权限等级和允许的服务，再用该账户登录，确认可以查询状态。已保存的口令显示为不可逆校验值。新增后先验证再执行 save。

<span id="observed"></span>

(query-result-02-system-services-local-aaa)=
### 命令回显实测节选

为只读账号启动本地会话后执行 display users。加号标出当前会话。已认证的只读账号能够列出会话，尝试进入系统视图会被权限检查拒绝。

```text
<VortexROS> display users
   User-Intf   Delay      Type  Network Address  AuthenStatus  AuthorcmdFlag
+  -           00:00:00   -     -                pass          yes            Username : qa-role1
   1   CON 1   00:00:00   CON   -                pass          yes            Username : vortexros
```

<span id="precautions"></span>

(section-operator-02-system-services-local-aaa-6)=
## 注意事项

变更管理员权限前保留独立 Console 会话。新增或删除远程权限后，用另一会话复查。

<p data-legacy-id="id1" class="manual-previous-section" data-section-moved><a href="#overview">介绍</a></p>
<p data-legacy-id="id2" class="manual-previous-section" data-section-moved><a href="#case-conditions-02-system-services-local-aaa">配置准备</a></p>
<p data-legacy-id="id3" class="manual-previous-section" data-section-moved><a href="#examples">配置案例</a></p>
<p data-legacy-id="id4" class="manual-previous-section" data-section-moved><a href="#case-verification-02-system-services-local-aaa">验证配置</a></p>
