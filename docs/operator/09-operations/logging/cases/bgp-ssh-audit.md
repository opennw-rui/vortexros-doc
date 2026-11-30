# BGP、SSH 审计与终端实时日志

## 拓扑与配置条件

![R1 与 R2 的 BGP 和 SSH 连接](bgp-ssh-audit.svg)

两端 Ethernet0 已激活，使用独立 Console 管理 R1。账号 vortexros 使用安装时设置的口令；本例配置保留该凭据，不创建无口令账号。日志时间使用设备配置的时区，本例为 UTC。

## 完整配置

**R1**：

```cfg
interface Ethernet0
 ip address 198.18.220.1 255.255.255.0
 ipv6 enable
 ipv6 address 2001:db8:220::1 64
#
bgp 65022
 router-id 198.18.220.1
 peer 198.18.220.254 as-number 65023
 peer 2001:db8:220::fe as-number 65023
 ipv4-family unicast
  peer 198.18.220.254 enable
 #
 ipv6-family unicast
  peer 2001:db8:220::fe enable
 #
#
aaa
 local-user vortexros privilege level 3
 local-user vortexros service-type terminal ssh
#
ssh user vortexros
ssh user vortexros authentication-type password
ssh user vortexros service-type stelnet
stelnet server enable
#
return
```

**R2**：

```cfg
interface Ethernet0
 ip address 198.18.220.254 255.255.255.0
 ipv6 enable
 ipv6 address 2001:db8:220::fe 64
#
interface LoopBack22
 ip address 198.19.22.2 255.255.255.255
 ipv6 enable
 ipv6 address 2001:db8:22::2 128
#
interface LoopBack23
 ip address 198.19.23.2 255.255.255.255
 ipv6 enable
 ipv6 address 2001:db8:23::2 128
#
bgp 65023
 router-id 198.18.220.254
 peer 198.18.220.1 as-number 65022
 peer 2001:db8:220::1 as-number 65022
 ipv4-family unicast
  peer 198.18.220.1 enable
  network 198.19.22.2 32
  network 198.19.23.2 32
 #
 ipv6-family unicast
  peer 2001:db8:220::1 enable
  network 2001:db8:22::2 128
  network 2001:db8:23::2 128
 #
#
return
```

分别提交配置。R1 Console 开启实时监视：

```vortexros-cli
commit
return
terminal monitor
```

从 R2 的管理员维护环境登录 R1：

```vortexros-cli
run bash
```

```sh
ssh -tt vortexros@198.18.220.1
```

使用安装时的口令。进入 R1 CLI 后创建一个可见接口，用于观察实际状态通知：

```cfg
interface LoopBack220
 ip address 198.19.220.1 32
#
return
```

在该 SSH 会话中设置上述片段后提交：

```vortexros-cli
commit
return
```

SSH 终端默认不接收实时通知，按需使用 `terminal monitor`。本例实时输出观察点为 R1 Console。

## 实测结果

### 历史查询

以下为实际查询节选，保留原有顺序。普通候选编辑和 RPC 准入不逐条展示；提交仍区分接受与完成，登录记录包含用户、来源和结果。

```text
<VortexROS> display logbuffer service control last 1000
07:34:07.272+00:00 INFO CONFIG/COMMIT: Configuration commit by user vortexros: completed
07:34:07.272+00:00 INFO CONFIG/COMMIT: Configuration commit: completed
07:34:06.090+00:00 INFO IFNET/LINK_CHANGE: Line protocol on LoopBack220 changed from DOWN to UP (state-restored)
07:34:06.090+00:00 INFO IFNET/IF_CHANGE: Interface LoopBack220 changed from DOWN to UP (state-restored)
07:34:06.055+00:00 INFO CONFIG/COMMIT: Configuration commit: accepted; activation pending
07:34:02.914+00:00 INFO AAA/LOGIN: SSH login succeeded for user vortexros from 198.18.220.254: Management session opened
07:33:57.948+00:00 INFO CONFIG/COMMIT: Configuration commit by user vortexros: completed
07:33:57.947+00:00 INFO CONFIG/COMMIT: Configuration commit: completed
07:33:57.383+00:00 INFO CONFIG/COMMIT: Configuration commit: accepted; activation pending
```

### 终端实时通知

R2 通过 SSH 创建 LoopBack220 后，R1 Console 实际收到：

```text
07:34:06.090+00:00 INFO IFNET/IF_CHANGE: Interface LoopBack220 changed from DOWN to UP (state-restored)
```

实时默认显示警告及以上、已识别的网络状态变化；正常候选编辑、普通查询和提交审计不会逐条打断输入。成功审计可在历史查询中查看。

### SSH 拒绝原因

从 R2 作一次错误口令登录后，在 R1 使用专门的 SSH 登录审计查询。实际回显如下，不包含输入的错误口令：

```text
<VortexROS> display ssh user vortexros login-info failed
Time                     Source                User       Method    Result  Reason
2026-11-30 07:37:07 UTC  198.18.220.254:51242  vortexros  password  failed  Password rejected
```

## 撤销与注意事项

```vortexros-cli
undo terminal monitor
```

接口删除在系统视图执行：

```console
<VortexROS> system-view
[~VortexROS] undo interface LoopBack220
[*VortexROS] commit
[~VortexROS] return
```

不要删除仍在使用的管理账号和 BGP 邻居。接口通知、BGP 状态和 SSH 鉴权各自有独立来源，时间接近不能据此推断因果关系。`display logbuffer` 默认最新在前，`reverse` 按相同查询窗口反向显示；原始 journal 保留完整日期和详细审计。

`last N` 限定选取的原始记录数，常规内部记录不在默认视图展示，因此可见行数可能少于 N。保留真实服务错误；正常引号和路径不重复转义，终端控制字符仍以单行安全形式显示。
