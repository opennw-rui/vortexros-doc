---
nav_title: 密码、公钥任选与 RSA 加密码双因素
---

# 密码、公钥任选与 RSA 加密码双因素

## 拓扑与配置条件

![Linux 管理终端直连 EDGE-01](authentication-methods.svg)

设备使用当前版本，以独立 Console 配置；Linux 终端与设备 Ethernet0 直连，地址分别为 192.0.2.2/24 和 192.0.2.1/24。沿用安装时建立的 Level 3 管理员 vortexros 及其口令，未修改 SSH 端口，使用默认 TCP/22。设备名称为 EDGE-01。

Linux 终端设置地址：

```sh
sudo ip link set Ethernet0 up
sudo ip address add 192.0.2.2/24 dev Ethernet0
```

## 完整配置

在设备已有管理员之外保留 Console，按 CFG 设置服务和接口：

```text
sysname EDGE-01
#
interface Ethernet0
 ip address 192.0.2.1 255.255.255.0
#
aaa
 local-user vortexros service-type terminal ssh
#
ssh user vortexros
ssh user vortexros service-type stelnet
stelnet server enable
#
return
```

在 Linux 终端生成一对专用于本例的 RSA 密钥。私钥留在终端，不上传设备：

```sh
ssh-keygen -t rsa -b 2048 -N "" -f /tmp/handbook-rsa
cat /tmp/handbook-rsa.pub
```

下面展示公钥导入步骤。用自己的 `.pub` 文件中 `ssh-rsa` 后面的完整 Base64 字段替换占位符。公钥可分成多条 `key-code` 录入，示例每行使用 64 个字符。

```console
system-view
rsa peer-public-key handbook-rsa encoding-type openssh
public-key-code begin
key-code <RSA-PUBLIC-KEY-BASE64>
public-key-code end
peer-public-key end
ssh user vortexros assign rsa-key handbook-rsa
ssh user vortexros authentication-type all
commit
return
```

## all：任选一种凭据

先查询用户设置，再分别限制客户端只使用密码或公钥。为避免管理终端的其他密钥或代理影响结果，公钥测试指定 `IdentitiesOnly=yes` 和唯一私钥。

```sh
ssh -tt -o PubkeyAuthentication=no -o PreferredAuthentications=password vortexros@192.0.2.1
ssh -tt -o IdentitiesOnly=yes -o PasswordAuthentication=no -i /tmp/handbook-rsa vortexros@192.0.2.1
```

首次连接时，先用可信渠道核对服务器指纹。下面示例使用单独的 known_hosts 文件。选择口令认证时，按提示输入管理员口令，再查询会话。

```text
<EDGE-01> display ssh user-information vortexros
User name                 : vortexros
Authentication type       : all
Service type              : stelnet
User public key names     : handbook-rsa

Total: 1
```

**仅密码**

```text
<EDGE-01> display users
User-Intf   Delay      Type  Network Address  AuthenStatus  AuthorcmdFlag
   1   CON 1   00:00:03   CON   -                pass          yes            Username : vortexros
+  34  VTY 0   00:00:00   SSH   192.0.2.2        pass          yes            Username : vortexros
```

**仅 RSA 公钥**

```text
<EDGE-01> display users
User-Intf   Delay      Type  Network Address  AuthenStatus  AuthorcmdFlag
   1   CON 1   00:00:05   CON   -                pass          yes            Username : vortexros
+  34  VTY 0   00:00:00   SSH   192.0.2.2        pass          yes            Username : vortexros
```

## password-rsa：两种凭据都必须通过

```console
system-view
ssh user vortexros authentication-type password-rsa
commit
return
display ssh user-information vortexros
```

使用上面两条命令分别尝试单一凭据，应失败。联合认证使用：

```sh
ssh -tt -v -o IdentitiesOnly=yes -o PreferredAuthentications=publickey,password -i /tmp/handbook-rsa vortexros@192.0.2.1
```

以下只摘录真实 SSH 客户端的认证结论行，未把预期状态改写成回显：

**仅密码被拒绝**

```text
vortexros@192.0.2.1: Permission denied (publickey).
```

**仅 RSA 公钥被拒绝**

```text
Authenticated using "publickey" with partial success.
vortexros@192.0.2.1: Permission denied (password).
```

**RSA 公钥后继续验证密码**

```text
Authenticated using "publickey" with partial success.
Authenticated to 192.0.2.1 ([192.0.2.1]:22) using "password".
<EDGE-01>
<EDGE-01>
```

```text
<EDGE-01> display ssh user-information vortexros
User name                 : vortexros
Authentication type       : password-rsa
Service type              : stelnet
User public key names     : handbook-rsa

Total: 1
```

```text
<EDGE-01> display users
User-Intf   Delay      Type  Network Address  AuthenStatus  AuthorcmdFlag
   1   CON 1   00:00:04   CON   -                pass          yes            Username : vortexros
+  34  VTY 0   00:00:00   SSH   192.0.2.2        pass          yes            Username : vortexros
```

## 撤销与注意事项

`all` 允许使用其中一种已配置的认证方式。`password-rsa` 要求 RSA 公钥和口令均验证通过。修改后通过新连接验证。

撤销时先解除用户的公钥绑定，再删除命名公钥。关闭 STelnet 会影响后续远程 CLI 接入；SCP 是独立服务。变更或撤销管理入口时保留 Console。

```console
system-view
ssh user vortexros authentication-type password
undo ssh user vortexros assign rsa-key handbook-rsa
undo rsa peer-public-key handbook-rsa
undo stelnet server enable
commit
return
```

配置片段保留已有管理员凭据；新账户按本页口令或公钥步骤完成后再提交，不要把缺少凭据的片段作为独立空配置加载。
