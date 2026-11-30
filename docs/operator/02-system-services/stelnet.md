---
nav_title: STelnet
nav_overview: 介绍
nav_feature: true
---


(section-operator-02-system-services-stelnet-1)=
# STelnet

<span id="overview"></span>

STelnet 通过 SSH 提供远程 CLI。VTY 管理远端会话数量和空闲超时。SCP 可以使用同一 SSH 端口上传和下载文件。两个服务默认关闭，可分别开启。

<span id="principles"></span>

(section-operator-02-system-services-stelnet-2)=
## 工作原理

AAA 的 `privilege level` 决定用户的 CLI 权限。远程访问需要在 AAA 里允许 `ssh`，再在系统视图建立 SSH 用户并分配服务。`service-type stelnet` 允许远程 CLI，`service-type scp` 允许文件传输，`service-type all` 允许两者。SCP 不占用 VTY。

<span id="examples"></span>

(section-operator-02-system-services-stelnet-3)=
## 配置与验证

(section-operator-02-system-services-stelnet-4)=
### 拓扑

![管理终端、R1 的设备互联](stelnet/cases.svg)

(case-conditions-02-system-services-stelnet)=
### 配置条件

先检查管理地址与回程路由，准备具备 SSH 登录权限的账户，并保留 Console。配置非默认端口时同时调整管理路径上的访问规则。

(section-operator-02-system-services-stelnet-5)=
### 配置步骤

```cfg
aaa
 local-user vortexros privilege level 3
 local-user vortexros service-type terminal ssh
#
ssh user vortexros
ssh user vortexros authentication-type password
ssh user vortexros service-type stelnet
stelnet server enable
ssh server port 2222
user-interface maximum-vty 5
#
user-interface vty
 idle-timeout 10
#
return
```

```vortexros-cli
commit
return
display users
display aaa user vortexros
```

在另一终端以 SSH 实际登录后执行 `save`。`display users` 显示 Console、VTY、远端地址和会话状态。`display ssh user login-info failed` 或 `display ssh user vortexros login-info succeeded` 可按结果和用户查询。

(case-verification-02-system-services-stelnet)=
### 验证方法

对照以下命令和预期结果核对设备状态。

```vortexros-cli
display users
display process tcp listen
display ssh server status
display ssh user-information vortexros
display ssh user login-info succeeded
```

确认端口 2222 处于监听状态。从另一终端登录后，VTY 行应显示 SSH、远端地址和用户名。通过后执行 save。

文件传输单独配置，见 [SCP](scp.md)。

[本地 AAA 与用户权限](local-aaa.md) · [SSH 公钥认证](ssh-public-key.md)

<span id="observed"></span>

(query-result-02-system-services-stelnet)=
### 命令回显实测节选

示例设备实测两把公钥均能建立管理会话。成功记录的 Method 为 publickey。另一次 SSH 请求使用有效公钥，但请求执行远程命令，历史将该会话记为 failed 并保留原因。

```text
<VortexROS> display ssh user vortexros login-info succeeded
Time                     Source          User       Method     Result     Reason
2026-11-26 09:45:24 UTC  10.0.2.2:25906  vortexros  publickey  succeeded  Management session opened
2026-11-26 09:45:23 UTC  10.0.2.2:25904  vortexros  publickey  succeeded  Management session opened
```

```text
<VortexROS> display ssh user vortexros login-info failed
Time                     Source          User       Method     Result  Reason
2026-11-26 09:45:24 UTC  10.0.2.2:25918  vortexros  publickey  failed  remote commands are not supported
```

<span id="precautions"></span>

(section-operator-02-system-services-stelnet-6)=
## 注意事项

变更端口、权限或升级前保留 Console。旧配置依赖隐式 SSH 访问时，升级后从 Console 配置 AAA 服务、SSH 用户和服务器开关，再用一条新 SSH 会话验证并保存。公钥认证可以用 `authentication-type rsa` 或 `authentication-type ed25519` 配合对应类型的命名公钥。

<p data-legacy-id="id1" class="manual-previous-section" data-section-moved><a href="#overview">介绍</a></p>
<p data-legacy-id="id2" class="manual-previous-section" data-section-moved><a href="#case-conditions-02-system-services-stelnet">配置准备</a></p>
<p data-legacy-id="id3" class="manual-previous-section" data-section-moved><a href="#examples">配置案例</a></p>
<p data-legacy-id="id4" class="manual-previous-section" data-section-moved><a href="#case-verification-02-system-services-stelnet">验证配置</a></p>

配置片段保留已有管理员凭据；新账户按本页口令或公钥步骤完成后再提交，不要把缺少凭据的片段作为独立空配置加载。
