---
nav_title: 分别开放 STelnet 与 SCP
---

# 分别开放 STelnet 与 SCP

## 拓扑与配置条件

![管理终端经 R1 的 Ethernet0 连接 SSH 端口 22](service-access.svg)

R1 的 Ethernet0 提供三层管理接入。示例用 `192.0.2.1/24`，管理终端用 `192.0.2.2/24`。通过独立 Console 执行配置，留出关闭两个远程服务时的管理入口。R1 上的 `qatransfer` 为本例的文件传输账户。

## 配置设备和终端

从 Console 进入系统视图，配置管理接口。若该口已有管理地址，保留原地址并用其完成验证。

```vortexros-config
interface Ethernet0
 ip address 192.0.2.1 255.255.255.0
#
return
```

回到系统视图，进入 AAA 视图配置账号。执行最后一条命令后，按提示输入并确认密码。

```text
aaa
local-user qatransfer
local-user qatransfer privilege level 3
local-user qatransfer service-type ssh
local-user qatransfer password irreversible-cipher
```

退出 AAA 视图到系统视图，继续设置该账号和服务器。以下命令与前一步的口令输入属于同一配置事务。

```text
ssh user qatransfer
ssh user qatransfer authentication-type password
ssh user qatransfer service-type scp
stelnet server enable
scp server enable
commit
return
```

管理终端配置同网段地址。在可用的新连接上分别尝试登录和双向传输。当前 OpenSSH 的 `scp -O` 使用设备支持的 SCP 协议。

```sh
sudo ip link set eth0 up
sudo ip address add 192.0.2.2/24 dev eth0
ssh -tt qatransfer@192.0.2.1
printf 'SCP transfer check\n' > sample.txt
scp -O sample.txt qatransfer@192.0.2.1:./sample.txt
scp -O qatransfer@192.0.2.1:./sample.txt sample-returned.txt
cmp sample.txt sample-returned.txt
```

## Display 和业务实测结果

两个服务器均开启，账户仅允许 SCP 时，查询如下。此时用该账号请求远程 CLI 会被拒绝，上传和下载成功，318 字节原文件与回收文件的 SHA-256 一致。

```text
<VortexROS> display ssh server status
SSH version               : 2.0
SSH server port           : 22
STelnet server            : Enable
SCP server                : Enable
```

```text
<VortexROS> display ssh user-information qatransfer
User name                 : qatransfer
Authentication type       : password
Service type              : scp
User public key names     :

Total: 1
```

按下表每次从 Console 修改开关及服务类型，再 `commit`，最后从管理终端新建连接比较。服务器的开关分别使用 `stelnet server enable`、`scp server enable`，关闭时加 `undo`。账户通过 `ssh user qatransfer service-type` 选择服务。

| STelnet 服务器 | SCP 服务器 | 用户服务类型 | CLI 登录 | SCP 上传、下载 |
| --- | --- | --- | --- | --- |
| 开启 | 关闭 | all | 成功 | 拒绝 |
| 关闭 | 关闭 | all | 无法建立连接 | 无法建立连接 |
| 关闭 | 开启 | all | 拒绝 | 成功 |
| 开启 | 开启 | stelnet | 成功 | 拒绝 |
| 开启 | 开启 | scp | 拒绝 | 成功 |
| 开启 | 开启 | all | 成功 | 成功 |

## 撤销与复查

在 Console 恢复所需的两个服务器开关，以及该用户的服务类型。用 `display ssh server status` 和 `display ssh user-information qatransfer` 核对设备状态，再用新会话复查后保存。
