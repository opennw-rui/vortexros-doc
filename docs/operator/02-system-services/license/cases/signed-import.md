# 离线授权申请与有效文件导入

## 拓扑与配置条件

![离线授权申请与有效文件导入](signed-import.svg)

R1 使用独立 Console。设备导出请求后，通过管理终端交给授权签发方，获得与该设备绑定的 .vlic 文件。图中右侧是文件中转终端，不是另一台需要购买授权的设备。

## 完整配置与操作

先执行 `license request export`，可不指定文件名，也可使用 `license request export r21-handbook`；文件名中的示例前缀可自行选择。将导出的 `.vreq` 交给签发方，不修改文件内容。收到 `.vlic` 后先上传至账户家目录，再由管理员将文件复制到 `/vortexros/license/`；不要扩大受保护目录的写权限。

```sh
sudo install -m 0644 ~/r21-handbook.vlic /vortexros/license/r21-handbook.vlic
```

返回 CLI，执行 `license import r21-handbook.vlic`，再查询。下面保留示例设备实际返回的文件名、身份与时间；自己的设备应与自己的申请对应。

## 实测结果


### 操作结果 · R1

```text
<VortexROS> license import r21-handbook.vlic
Info: License verified and installed.
License status       : active
License type         : trial
License ID           : 4d26299f1935d90117514976a382a7c5
Node ID              : 1cf177718a2c81ea6a8cf2a0170e9452c4ce8e7f7c766cff6ee6e32f58f5dede
Binding              : software-host-bound
Configuration access : enabled
Activated at         : 2026-11-29T19:09:42Z
Expires at           : 2026-12-02T19:09:42Z
Remaining seconds    : 255359
Detail               : 72-hour offline trial is active
Expiry policy        : Existing forwarding and automatic recovery continue; operator changes are restricted.
```

```text
<VortexROS> display license
License status       : active
License type         : trial
License ID           : 4d26299f1935d90117514976a382a7c5
Node ID              : 1cf177718a2c81ea6a8cf2a0170e9452c4ce8e7f7c766cff6ee6e32f58f5dede
Binding              : software-host-bound
Configuration access : enabled
Activated at         : 2026-11-29T19:09:42Z
Expires at           : 2026-12-02T19:09:42Z
Remaining seconds    : 255358
Detail               : 72-hour offline trial is active
Expiry policy        : Existing forwarding and automatic recovery continue; operator changes are restricted.
```

## 撤销与注意事项

本例导入的是设备绑定的试用授权，不是永久授权。设备原有试用起算时间不会因再次导入而重新开始。导入前验证签名和设备绑定，错误文件拒绝案例见授权管理功能页。不要公开私钥或用其他设备的文件替换。
