# 通过 Console 续期

设备到期且无法通过管理网络传文件时，可用本地 Console 导入与设备绑定的授权。准备签发方提供的 `.vlic` 文件和本地 AAA 的 Level 3 管理员账户。

![管理电脑准备签名授权，再通过 Console 导入同一台设备](../cases.svg)

## 编码和导入

在管理电脑把二进制文件转成一行标准 Base64。下面以 Windows PowerShell 为例，文件名按实际交付替换。

```powershell
[Convert]::ToBase64String([IO.File]::ReadAllBytes((Resolve-Path .\router01.vlic).Path))
```

登录 Console，在用户视图执行下列命令，按提示粘贴完整的一行 Base64 并回车。粘贴时终端不回显内容。按 Ctrl+C 可以取消。

```vortexros-cli
license import terminal
```

也可以输入 `license import terminal base64 DATA`，其中 `DATA` 为上一步生成的内容。直接输入会在当前终端显示授权文本，推荐使用隐藏输入方式。

## 实测回显和结果

签名镜像的 Console 实测中，取消操作返回用户视图。

```text
Enter license Base64:
Info: License import cancelled.
```

无效二进制授权的回显如下。重新导入前应核对文件是否完整、是否为签发方交付的 `.vlic`，以及文件是否对应当前设备。

```text
Error: license integrity or node binding is invalid: invalid binary artifact header
```

有效授权的导入在使用独立测试授权的隔离设备上实测。下列为续期后 `display license` 的实际字段节选。请在自己的设备核对状态、有效期和配置访问权限。

```text
License status       : active
License type         : internal
Configuration access : enabled
```
