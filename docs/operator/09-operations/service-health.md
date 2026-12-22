---
nav_title: 服务状态与监听端口
nav_overview: 介绍
nav_feature: true
---


(section-operator-09-operations-service-health-1)=
# 服务状态与监听端口

<span id="overview"></span>

设备提供服务、健康状态和监听端口查询，可用来区分连通性问题与本地服务未启动。

<span id="principles"></span>

(section-operator-09-operations-service-health-2)=
## 工作原理

`display health` 分别显示基础、路由和服务恢复状态。基础服务就绪后，协议仍可能在建立邻接。通过 `display service` 找到异常服务，再结合日志和对应的业务查询判断影响。

服务状态判断进程是否运行和就绪。监听端口确定本机在哪个地址、协议及端口接收请求。告警和登录日志用于核对服务报错或认证失败。以 SSH 为例，监听地址正确后再从远端发起新会话，区分路径问题和凭据问题。

<span id="examples"></span>

(section-operator-09-operations-service-health-3)=
## 配置与验证

(section-operator-09-operations-service-health-4)=
### 拓扑

![管理终端、R1 的设备互联](service-health/cases.svg)

(case-conditions-09-operations-service-health)=
### 配置条件

确定希望排查的服务和协议。远程排查前保留当前会话。

(section-operator-09-operations-service-health-5)=
### 配置步骤

以 SSH 不通为例，先确认管理接口与路由，再核对 TCP 监听和 SSH 登录记录。服务状态异常时同时查看告警。

```vortexros-cli
display ip interface brief
display process tcp listen
display ssh user login-info failed
```

(case-verification-09-operations-service-health)=
### 验证方法

```vortexros-cli
display service
display service verbose
display health
display process listen
display process udp listen
display alarm active
```

用 `display service` 核对服务是否已启用、运行和就绪。用监听端口查询核对协议、监听地址、端口和对应的进程。恢复后从远端新建连接，确认业务可用。

<span id="observed"></span>

(section-operator-09-operations-service-health-6)=
### 控制层与数据面就绪的实测回显

下方回显已在当前开发版的隔离虚拟机启动后核对。配置代次一致，VPP API 已连接，依赖项就绪。

```text
<VortexROS> display health
Health state              : ready
Running/Actual generation : 1/1
Reconcile state           : in-sync
VPP API state             : connected
Interface dataplane owner : vpp
Takeover phase            : complete
Active alarms             : 0
Foundation recovery       : ready
Routing recovery          : ready
Services recovery         : ready
```

<span id="precautions"></span>

(section-operator-09-operations-service-health-7)=
## 注意事项

监听正常后仍需从管理终端验证真实连接。维护时先核对操作影响和当前会话。

<p data-legacy-id="id2" class="manual-previous-section" data-section-moved><a href="#overview">介绍</a></p>
<p data-legacy-id="id3" class="manual-previous-section" data-section-moved><a href="#case-conditions-09-operations-service-health">配置准备</a></p>
<p data-legacy-id="id4" class="manual-previous-section" data-section-moved><a href="#examples">配置案例</a></p>
<p data-legacy-id="id5" class="manual-previous-section" data-section-moved><a href="#case-verification-09-operations-service-health">验证配置</a></p>

## 监听端口实测

以下为同一台虚拟机的历史回显。

```text
<VortexROS> display process listen
Proto  State   Recv-Q  Send-Q  Local Address   Peer Address  Process
tcp    LISTEN  0       3       127.0.0.1:2608  0.0.0.0:*     isisd(349)
tcp    LISTEN  0       3       127.0.0.1:2612  0.0.0.0:*     ldpd(355)
tcp    LISTEN  0       3       127.0.0.1:2619  0.0.0.0:*     vrrpd(362)
tcp    LISTEN  0       3       127.0.0.1:2616  0.0.0.0:*     staticd(359)
tcp    LISTEN  0       3       127.0.0.1:2617  0.0.0.0:*     bfdd(327)
tcp    LISTEN  0       3       127.0.0.1:2623  0.0.0.0:*     mgmtd(317)
tcp    LISTEN  0       3       127.0.0.1:2602  0.0.0.0:*     ripd(337)
tcp    LISTEN  0       3       127.0.0.1:2601  0.0.0.0:*     zebra(322)
tcp    LISTEN  0       3       127.0.0.1:2604  0.0.0.0:*     ospfd(343)
tcp    LISTEN  0       3       127.0.0.1:2605  0.0.0.0:*     bgpd(330)
tcp    LISTEN  0       3       [::1]:2606      [::]:*        ospf6d(346)
tcp    LISTEN  0       3       [::1]:2603      [::]:*        ripngd(340)
```

```text
<VortexROS> display process tcp listen
Proto  State   Recv-Q  Send-Q  Local Address   Peer Address  Process
tcp    LISTEN  0       3       127.0.0.1:2608  0.0.0.0:*     isisd(349)
tcp    LISTEN  0       3       127.0.0.1:2612  0.0.0.0:*     ldpd(355)
tcp    LISTEN  0       3       127.0.0.1:2619  0.0.0.0:*     vrrpd(362)
tcp    LISTEN  0       3       127.0.0.1:2616  0.0.0.0:*     staticd(359)
tcp    LISTEN  0       3       127.0.0.1:2617  0.0.0.0:*     bfdd(327)
tcp    LISTEN  0       3       127.0.0.1:2623  0.0.0.0:*     mgmtd(317)
tcp    LISTEN  0       3       127.0.0.1:2602  0.0.0.0:*     ripd(337)
tcp    LISTEN  0       3       127.0.0.1:2601  0.0.0.0:*     zebra(322)
tcp    LISTEN  0       3       127.0.0.1:2604  0.0.0.0:*     ospfd(343)
tcp    LISTEN  0       3       127.0.0.1:2605  0.0.0.0:*     bgpd(330)
tcp    LISTEN  0       3       [::1]:2606      [::]:*        ospf6d(346)
tcp    LISTEN  0       3       [::1]:2603      [::]:*        ripngd(340)
```

```text
<VortexROS> display process udp listen
Proto  State  Recv-Q  Send-Q  Local Address  Peer Address  Process
```
