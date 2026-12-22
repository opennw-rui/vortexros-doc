# 保存、加载与选择下次启动配置

## 拓扑与配置条件

![Console 管理 R1](save-load-next-startup.svg)

R1 使用当前版本，由独立 Console 操作。管理员为 Level 3。本例只改变 GE0/0/2 的描述，不改变管理地址。所选配置文件必须位于 `/vortexros/config`，先核对完整配置，再将其设为下次启动文件。

## 配置及操作

R1 初始业务配置：

```vortexros-config
interface GE0/0/2
 description SAVED-LINK
#
return
```

提交后返回用户视图，执行 `save handbook-lifecycle.cfg` 并确认。进入系统视图，将描述临时改为 `TEMPORARY-LINK` 并提交。返回用户视图执行 `load configuration handbook-lifecycle.cfg`，随后进入系统视图核对候选并执行 `commit`。

返回用户视图，执行 `startup saved-configuration handbook-lifecycle.cfg` 并确认。本例随后实际重启设备，重新登录后核对当前及下次启动文件、接口描述与健康状态。

### 保存文件后

**R1**

```text
<VortexROS> display configuration storage
Running generation     : 9
Saved generation       : 1
Actual generation      : 9
Reconcile state        : in-sync
Default config file    : /vortexros/config/config.cfg
Selected startup CFG   : /vortexros/config/config.cfg
Startup CFG size       : 627 bytes
Startup CFG modified   : 2026-11-29 11:33:22
```

**R1**

```text
<VortexROS> display startup
LocalDevice:
  Configured startup system software:      0.1.0-dev-amd64-integrated-r20
  Startup system software:                 0.1.0-dev-amd64-integrated-r20
  Next startup system software:            0.1.0-dev-amd64-integrated-r20
  Backup system software:                  NULL
  Startup saved-configuration file:        /vortexros/config/config.cfg
  Next startup saved-configuration file:   /vortexros/config/config.cfg
```

### 加载到候选后

以下回显保留旧版端口名。`Ethernet1` 对应本例的 `GE0/0/2`。

**R1**

```text
<VortexROS> display configuration candidate
interface Ethernet1
 description SAVED-LINK
```

### 选择下次启动文件后

**R1**

```text
<VortexROS> display interface description
PHY: Physical
*down: administratively down
^down: standby down
(l): loopback
(s): spoofing

Interface                     PHY       Protocol  Description
Ethernet0                     up        up        --
Ethernet1                     up        up        SAVED-LINK
```

**R1**

```text
<VortexROS> display startup
LocalDevice:
  Configured startup system software:      0.1.0-dev-amd64-integrated-r20
  Startup system software:                 0.1.0-dev-amd64-integrated-r20
  Next startup system software:            0.1.0-dev-amd64-integrated-r20
  Backup system software:                  NULL
  Startup saved-configuration file:        /vortexros/config/config.cfg
  Next startup saved-configuration file:   /vortexros/config/handbook-lifecycle.cfg
```

### 重新启动后

**R1**

```text
<VortexROS> display startup
LocalDevice:
  Configured startup system software:      0.1.0-dev-amd64-integrated-r20
  Startup system software:                 0.1.0-dev-amd64-integrated-r20
  Next startup system software:            0.1.0-dev-amd64-integrated-r20
  Backup system software:                  NULL
  Startup saved-configuration file:        /vortexros/config/handbook-lifecycle.cfg
  Next startup saved-configuration file:   /vortexros/config/handbook-lifecycle.cfg
```

**R1**

```text
<VortexROS> display configuration storage
Running generation     : 1
Saved generation       : 1
Actual generation      : 1
Reconcile state        : in-sync
Default config file    : /vortexros/config/config.cfg
Selected startup CFG   : /vortexros/config/handbook-lifecycle.cfg
Startup CFG size       : 891 bytes
Startup CFG modified   : 2026-11-29 16:32:46
```

**R1**

```text
<VortexROS> display interface description
PHY: Physical
*down: administratively down
^down: standby down
(l): loopback
(s): spoofing

Interface                     PHY       Protocol  Description
Ethernet0                     up        up        --
Ethernet1                     up        up        SAVED-LINK
```

**R1**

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

## 撤销与注意事项

加载配置会替换候选意图，提交前检查 `display configuration candidate`。选择启动文件影响下次启动，当前配置不会仅因选择文件而立即改变。恢复默认文件前，先将所需完整配置保存到 `config.cfg`，再选择该文件，防止重新启动时恢复意外的旧配置。
