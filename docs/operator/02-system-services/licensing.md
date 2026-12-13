---
nav_title: 离线设备授权
nav_overview: 介绍
nav_feature: true
---


(section-operator-02-system-services-licensing-1)=
# 离线设备授权

<span id="overview"></span>

设备管理员可以导出授权申请文件并导入与本机匹配的授权文件。适用于不直接接入签发服务的设备。

<span id="principles"></span>

(section-operator-02-system-services-licensing-2)=
## 工作原理

设备可导出与本机绑定的申请，导入签名授权后可查询状态及有效期。

<span id="examples"></span>

(section-operator-02-system-services-licensing-3)=
## 配置与验证

(section-operator-02-system-services-licensing-4)=
### 操作流程

![待授权设备 → 离线申请与签发 → 同一台设备](licensing/cases.svg)

(case-conditions-02-system-services-licensing)=
### 配置条件

使用 Level 3 管理员导出申请或安装授权。准备该账号可写的导出路径，保留现有设备配置。

(section-operator-02-system-services-licensing-5)=
### 配置步骤

```vortexros-cli
license request export
```

命令在当前登录账号的主目录生成 `vortexros-<Node ID 前16位>.vreq` 并打印实际路径，例如 `/home/vortexros/vortexros-9ee54192716a0f25.vreq`。Node ID 是设备的完整授权编号，可以通过 `display license` 核对；文件名中的短编号只便于区分文件，不影响设备绑定和签发。也可以指定 `license request export router01.vreq`，或填写有写入权限的绝对路径。省略文件后缀时会补齐 `.vreq`。重复导出时，使用一个新的文件名可保留之前的请求。

导出文件归执行命令的用户所有，权限为 `0600`，可以使用同一账号通过 SCP 下载。取得该申请对应的 `.vlic` 授权文件后，由 Level 3 管理员上传到自己的 `~/license/`，再在用户视图导入。

```vortexros-cli
import license router01.vlic
```

只有 Console 可用时，可以在管理终端将签发的 `.vlic` 文件编码成一行标准 Base64。设备端在用户视图执行 `license import terminal`，粘贴该行并按回车，输入期间无回显。按 Ctrl+C 可取消。也可用 `license import terminal base64 DATA` 一次输入，替换 `DATA` 为实际内容。这种写法在输入时可见，历史记录使用占位符。

设备到期后，Level 3 管理员仍可从用户视图导出申请，并通过文件或终端导入新的授权。签名、设备绑定或有效期验证失败时，设备保留已有授权。导入成功后执行 `display license`，核对 `License status` 和 `Configuration access`。

[通过 Console 续期](licensing/cases/terminal-import.md)给出编码、实际取消与错误授权回显，以及续期核对步骤。

(case-verification-02-system-services-licensing)=
### 验证方法

```vortexros-cli
display license
```

核对设备当前的授权状态与有效期。申请和授权文件名以实际路径为准。

显式指定无后缀的文件名 `manual-request` 时，导出路径以 `manual-request.vreq` 结尾。导出的相对路径以登录账号主目录为准。导入文件时填写 `~/license/` 中的 `.vlic` 文件名。再次用同一名称导出时，设备会报告文件已存在。完整 Node ID 保留在请求内容中。

下面是普通管理员导出的实际回显节选，文件名以本机实际编号为准：

```text
<VortexROS> license request export
Info: License request exported to /home/vortexros/vortexros-1cf177718a2c81ea.vreq.
```

同一账号可经 SCP 下载请求文件，再把签发的授权文件上传到自己的 `~/license/`。旧版实测回显中的系统授权目录用于识别历史记录。

<span id="observed"></span>

(r4-result-operator-02-system-services-licensing)=
### 内置试用授权的实测回显

示例设备空盘首启的授权状态节选。active 和已启用的 Configuration access 表示当前可以修改配置。其余信息及有效期以本机查询为准。

```text
<VortexROS> display license
License status       : active
License type         : trial
License ID           : built-in-trial
Binding              : software-host-bound
Configuration access : enabled
```

<span id="precautions"></span>

(section-operator-02-system-services-licensing-6)=
## 注意事项

按设备分别保管申请文件和授权文件。导入后查询当前设备的授权状态。

<p data-legacy-id="id2" class="manual-previous-section" data-section-moved><a href="#overview">介绍</a></p>
<p data-legacy-id="id3" class="manual-previous-section" data-section-moved><a href="#case-conditions-02-system-services-licensing">配置准备</a></p>
<p data-legacy-id="id4" class="manual-previous-section" data-section-moved><a href="#examples">配置案例</a></p>
<p data-legacy-id="id5" class="manual-previous-section" data-section-moved><a href="#case-verification-02-system-services-licensing">验证配置</a></p>

[导出授权申请并识别错误的导入文件](licensing/cases/license-request-validation.md)

[有效离线授权导入](license/cases/signed-import.md)展示申请、授权文件上传和导入后的状态。
