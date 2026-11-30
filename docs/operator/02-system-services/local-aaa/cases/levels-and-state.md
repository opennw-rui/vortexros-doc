---
nav_title: 本地权限等级、账户停用与恢复
---

# 本地权限等级、账户停用与恢复

## 拓扑与配置条件

![Linux 管理终端直连 EDGE-01](levels-and-state.svg)

设备使用当前版本，以独立 Console 配置；Linux 终端与设备 Ethernet0 直连，地址分别为 192.0.2.2/24 和 192.0.2.1/24。沿用安装时建立的 Level 3 管理员 vortexros 及其口令，未修改 SSH 端口，使用默认 TCP/22。设备名称为 EDGE-01。

Linux 终端设置地址：

```sh
sudo ip link set Ethernet0 up
sudo ip address add 192.0.2.2/24 dev Ethernet0
```

## 管理员与设备基础配置

管理员 vortexros 已具有 Level 3 权限。设备接口和 STelnet 按下列配置启用；本例只使用本地认证。

```cfg
interface Ethernet0
 ip address 192.0.2.1 255.255.255.0
#
aaa
 local-user vortexros service-type terminal ssh
#
ssh user vortexros
ssh user vortexros authentication-type password
ssh user vortexros service-type stelnet
stelnet server enable
#
return
```

## 创建 Level 1 与 Level 2 用户

在 AAA 视图设置角色、服务和口令。口令命令会先提示 `Enter password:`，再提示 `Confirm password:`，两次输入相同的设备专用口令。不要把口令占位符当作真实凭据粘贴。

```console
system-view
aaa
local-user audit privilege level 1
local-user audit service-type terminal ssh
local-user audit password irreversible-cipher
```

完成 audit 的口令提示后继续：

```console
local-user netops privilege level 2
local-user netops service-type terminal ssh
local-user netops password irreversible-cipher
```

完成 netops 的口令提示后，回到系统视图设置 SSH 服务并提交：

```console
quit
ssh user audit
ssh user audit authentication-type password
ssh user audit service-type stelnet
ssh user netops
ssh user netops authentication-type password
ssh user netops service-type stelnet
commit
return
```

## 实测：查询权限与系统管理权限分开

在管理终端分别执行 `ssh audit@192.0.2.1` 和 `ssh netops@192.0.2.1`，验证后用 `quit` 退出该 SSH 会话。

```text
<EDGE-01> display aaa user audit
User: audit
Level: 1
Active: true
Console enabled: true
SSH enabled: true
Password : Configured
Public keys: 0
Shell access: false
```

```text
<EDGE-01> display users
User-Intf   Delay      Type  Network Address  AuthenStatus  AuthorcmdFlag
   1   CON 1   00:00:02   CON   -                pass          yes            Username : vortexros
+  34  VTY 0   00:00:00   SSH   192.0.2.2        pass          yes            Username : audit
```

```text
<EDGE-01> system-view
Error: permission denied: read-only user
```

```text
<EDGE-01> display aaa user netops
User: netops
Level: 2
Active: true
Console enabled: true
SSH enabled: true
Password : Configured
Public keys: 0
Shell access: false
```

```text
<EDGE-01> display users
User-Intf   Delay      Type  Network Address  AuthenStatus  AuthorcmdFlag
   1   CON 1   00:00:02   CON   -                pass          yes            Username : vortexros
+  34  VTY 0   00:00:00   SSH   192.0.2.2        pass          yes            Username : netops
```

```text
<EDGE-01> system-view
Enter system view, return user view with return command.
```

```text
<EDGE-01> run bash
Error: rpc access denied: uid=1002 gid=989 pid=897 is not permitted to run shell-access
```

audit 可以查询在线会话，但不能进入系统视图；netops 可以进入系统视图，不能进入 Linux 管理 Shell。本例没有用管理员的现有会话冒充低权限用户的实际登录。

## 账户停用与恢复

```console
system-view
aaa
local-user audit state block
commit
return
display aaa user audit
```

```text
<EDGE-01> display aaa user audit
User: audit
Level: 1
Active: false
Console enabled: false
SSH enabled: false
Password : Configured
Public keys: 0
Shell access: false
```

停用后新 SSH 登录的实际结果：

```text
audit@192.0.2.1: Permission denied (password).
```

```console
system-view
aaa
local-user audit state active
commit
return
```

恢复后用 audit 新建连接，本次重新登录后实际在线会话如下：

```text
<EDGE-01> display users
User-Intf   Delay      Type  Network Address  AuthenStatus  AuthorcmdFlag
   1   CON 1   00:00:03   CON   -                pass          yes            Username : vortexros
+  34  VTY 0   00:00:00   SSH   192.0.2.2        pass          yes            Username : audit
```

## 撤销与注意事项

先退出测试用户的会话，再解除 SSH 用户设置、删除本地账户并提交。删除前确认它不再承担实际管理任务；不要删除唯一管理员。

```console
system-view
undo ssh user audit
undo ssh user netops
aaa
undo local-user audit
undo local-user netops
commit
return
```

密码、服务列表、用户状态和权限等级是独立条件。只给用户设置 Level 不自动授予 SSH 接入；只开放服务器也不替代用户授权。

配置片段保留已有管理员凭据；新账户按本页口令或公钥步骤完成后再提交，不要把缺少凭据的片段作为独立空配置加载。
