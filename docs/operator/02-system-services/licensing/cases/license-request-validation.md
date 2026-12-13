# 导出授权申请并识别错误的导入文件

## 拓扑与配置条件

![Console 管理 R1](license-request-validation.svg)

R1 使用当前版本，由独立 Console 操作。管理员为 Level 3。本例演示离线申请与错误文件识别；不需要外部授权服务器，不验证有效授权导入。

## 操作步骤

先查询授权状态，再导出带自定义文件名的申请。把 `.vreq` 交给签发方，并用收到的 `.vlic` 执行[有效离线授权导入](../../license/cases/signed-import.md)。当前版本的文件导入要求 `.vlic` 文件名，会拒绝把 `.vreq` 当作授权文件导入。

```vortexros-cli
display license
license request export handbook
```

## 旧版实测回显

以下回显保留了旧镜像的导出路径和拒绝信息。当前申请默认导出到执行命令的账号主目录。

**R1**

```text
<VortexROS> display license
License status       : active
License type         : trial
License ID           : built-in-trial
Node ID              : dbe57b6aac60d7c53e2e64f1f482133698951cf10739dd9f21357fe664a3f0b9
Binding              : software-host-bound
Configuration access : enabled
Activated at         : 2026-11-29T11:21:24Z
Expires at           : 2026-12-02T11:21:24Z
Remaining seconds    : 240457
Detail               : 72-hour offline trial is active
Expiry policy        : Existing forwarding and automatic recovery continue; operator changes are restricted.
```

**R1**

```text
<VortexROS> license request export handbook-20261130
Info: License request exported to /vortexros/license/handbook-20261130.vreq.
```

**R1**

```text
<VortexROS> license import /vortexros/license/handbook-20261130.vreq
Error: license integrity or node binding is invalid: invalid binary artifact header
```

**R1**

```text
<VortexROS> display license
License status       : active
License type         : trial
License ID           : built-in-trial
Node ID              : dbe57b6aac60d7c53e2e64f1f482133698951cf10739dd9f21357fe664a3f0b9
Binding              : software-host-bound
Configuration access : enabled
Activated at         : 2026-11-29T11:21:24Z
Expires at           : 2026-12-02T11:21:24Z
Remaining seconds    : 240455
Detail               : 72-hour offline trial is active
Expiry policy        : Existing forwarding and automatic recovery continue; operator changes are restricted.
```

## 注意事项

设备拒绝本例的错误申请，已有试用状态保留。将申请交给签发方，取得与设备绑定的授权文件后再按授权导入流程操作。
