---
nav_title: SCP
nav_feature: true
---

# SCP

## 功能介绍

SCP 通过 SSH 加密连接上传、下载文件。它与 STelnet 使用同一监听端口，但由独立服务开关控制，不占用 VTY 会话。仅开启 SCP 时可以传文件而不能进入远程 CLI。

## 功能特性

| 配置位置 | 要求 |
| --- | --- |
| AAA | 本地用户具备 `service-type ssh`，文件访问遵守该账户的 Linux 权限。 |
| SSH 用户 | `service-type scp` 仅允许文件传输；`all` 同时允许 STelnet 与 SCP。 |
| 服务器 | 默认关闭，执行 `scp server enable` 并提交后开启。 |
| 客户端 | 使用 `scp -O` 选择 SCP 协议；此开关不是设备上的配置命令。 |

## 配置与验证

先按 [SSH](ssh.md) 配置用户、认证和监听端口。以下管理终端通过管理网络连接 R1，R1 地址为 `192.0.2.1`，端口为 2222；账户和地址按实际部署替换。

![管理终端与 R1](stelnet/cases.svg)


在 Console 进入系统视图，将该用户的 SSH 服务设为 `all`，并独立开启 SCP。

```text
system-view
ssh user vortexros service-type all
scp server enable
commit
return
display ssh server status
display ssh user-information vortexros
```

预期两个服务器字段都显示 `Enable`，用户的 `Service type` 显示 `stelnet | scp`。在管理终端使用 `scp -O` 选择 SCP 协议。以下命令假定设备的管理地址为 `192.0.2.1`、监听端口为 2222，并且本机存在 `test.txt`。

```bash
scp -O -P 2222 test.txt vortexros@192.0.2.1:./test.txt
scp -O -P 2222 vortexros@192.0.2.1:./test.txt test-returned.txt
cmp test.txt test-returned.txt
```

文件传输使用该账户的 Linux 文件权限。相对路径从账户家目录解析。执行 `undo scp server enable` 并提交后，新 SCP 请求会被拒绝。STelnet 和 SCP 都关闭时，SSH 停止监听。 [OpenSSH scp 手册](https://man.openbsd.org/scp)

(image-exchange-directory)=
### 系统软件交换目录

从 Level 3 管理员的家目录进入各类收件箱。软件包用 `install/`，外部 CFG 用 `config/`，授权文件用 `license/`，路由组文件用 `route-groupd/`。上传后到用户视图执行对应的 `import` 命令。

下列回显记录旧版本共享交换目录的权限，供核对原设备。新版本的升级归档按前述收件箱和导入流程处理。

```sh
stat -c "%a %U %G" /vortexros /vortexros/config /vortexros/install
test -w /vortexros/install && echo TRANSFER_WRITE_OK
```

```text
755 root root
700 root root
2770 root vortexros-transfer
TRANSFER_WRITE_OK
```


## Display 实测结果

启用 SCP、保持 STelnet 关闭时，设备的端口和服务状态如下。管理终端上传文件并下载到另一文件名，两份文件的 SHA-256 一致。

```text
<VortexROS> display ssh server status
SSH version               : 2.0
SSH server port           : 2222
STelnet server            : Disable
SCP server                : Enable
```


## 注意事项

`undo scp server enable` 提交后拒绝新的传输。改变服务、端口或用户权限后用新连接验证；已建立会话不能代替新连接测试。不要向无写入权限的系统目录上传文件。STelnet、SCP 都关闭时 SSH 不监听。

[加密备份与 SCP 完整实测案例](/operator/09-operations/backup-support/cases/encrypted-export.md)：含家目录中转、受保护目录权限、实际归档与离线解密。

[分别开放 STelnet 与 SCP](scp/cases/service-access.md)展示服务器开关与用户服务类型的组合及实测结果。
