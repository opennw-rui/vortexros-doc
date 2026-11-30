---
nav_title: 加密备份导出、SCP 传输与离线解密
---

# 加密备份导出、SCP 传输与离线解密

## 拓扑与配置条件

![管理终端与 EDGE-01](encrypted-export.svg)

管理终端为 Linux，Ethernet0 使用 192.0.2.2/24；EDGE-01 的 Ethernet0 为 192.0.2.1/24。使用当前版本、已有的 Level 3 管理员 vortexros 和独立 Console。备份读取已经选定并保存的启动配置，先按需执行 `save`，用 `display startup` 核对文件。

## 完整服务配置

本例只需要 SCP，不要求开启 STelnet。沿用安装时设置的管理员密码，不在手册中放真实凭据。

```cfg
interface Ethernet0
 ip address 192.0.2.1 255.255.255.0
#
aaa
 local-user vortexros service-type terminal ssh
#
ssh user vortexros
ssh user vortexros authentication-type password
ssh user vortexros service-type scp
scp server enable
#
return
```

在系统视图 `commit` 后查看服务状态。Linux 终端需具备 OpenSSH、OpenSSL 和 tar，并有到设备管理地址的路径。

## 在管理终端准备接收者证书

可使用接收方已有的 RSA 证书。本例使用一天有效期的临时证书验证流程；私钥始终留在管理终端。

```sh
umask 077
openssl req -x509 -newkey rsa:2048 -nodes \
  -keyout handbook-backup.key -out handbook-recipient.pem \
  -days 1 -subj /CN=handbook-backup
scp -O handbook-recipient.pem vortexros@192.0.2.1:./handbook-recipient.pem
```

先核对服务器指纹，按提示输入管理员密码。相对路径从该账户的家目录开始，不能假定 SCP 因账户具有 Level 3 就可以直接写 `/vortexros/install`。

## 设备端导出与准备下载

从 Console 执行 `run bash`，再运行：

```sh
sudo cp /home/vortexros/handbook-recipient.pem /vortexros/install/handbook-recipient.pem
sudo vortexros-image secure-backup handbook-backup.tar.cms handbook-recipient.pem
sudo ls -l /vortexros/install/handbook-backup.tar.cms
sudo install -o vortexros -g vortexros-managed -m 600 \
  /vortexros/install/handbook-backup.tar.cms /home/vortexros/handbook-backup.tar.cms
```

安装目录内的原备份继续保持受保护权限；下载副本是密文，只让目标管理员拥有读写权限。不修改系统目录权限，也不开放私钥。账户不是 vortexros 时，替换实际家目录、属主和属组。

## 管理终端下载并解密

```sh
scp -O vortexros@192.0.2.1:./handbook-backup.tar.cms ./handbook-backup.tar.cms
openssl cms -decrypt -binary -inform DER \
  -in handbook-backup.tar.cms -recip handbook-recipient.pem \
  -inkey handbook-backup.key -out handbook-backup.tar
tar -tf handbook-backup.tar
```

## 实际结果

本次实际上传证书、导出密文、下载密文，并在管理终端解密成功。以下保留设备服务状态、导出文件权限和解密后的归档清单；不公开备份内的配置、身份材料或密钥内容。

```text
<EDGE-01> display ssh server status
SSH version               : 2.0
SSH server port           : 22
STelnet server            : Disable
SCP server                : Enable
```

```text
$ sudo -n vortexros-image secure-backup handbook-backup.tar.cms handbook-recipient.pem
Encrypted device backup saved to /vortexros/install/handbook-backup.tar.cms.
```

```text
$ sudo -n ls -l /vortexros/install/handbook-backup.tar.cms
-rw------- 1 root root 16862 Nov 29 23:56 /vortexros/install/handbook-backup.tar.cms
```

```text
$ sudo -n tar -tf /tmp/handbook-backup.tar
startup.cfg
identity/machine-id
identity/ssh/ssh_host_ecdsa_key
identity/ssh/ssh_host_ecdsa_key.pub
identity/ssh/ssh_host_ed25519_key
identity/ssh/ssh_host_ed25519_key.pub
identity/ssh/ssh_host_rsa_key
identity/ssh/ssh_host_rsa_key.pub
license/activation.state
license/device.identity
```

## 清理与注意事项

确认解密后按自己的保管要求处理私钥、明文归档和密文。本轮验证后已移除临时明文与私钥；实际备份的保留和恢复应按管理制度执行，不自动覆盖设备配置。

不再使用 SCP 时，在设备系统视图执行 `undo scp server enable` 并提交。文件授权与 SSH 用户授权是两个独立检查：服务配置允许上传，不代表账户能够越过 Linux 的目录和文件权限。

配置片段保留已有管理员凭据；新账户按本页口令或公钥步骤完成后再提交，不要把缺少凭据的片段作为独立空配置加载。
