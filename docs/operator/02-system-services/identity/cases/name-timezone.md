---
nav_title: 保存设备名称与时区并重启核对
---

# 保存设备名称与时区并重启核对

## 配置条件与完整配置

在当前版本的独立 Console 操作单台设备。本例不依赖外部时间服务器，不调整实际时刻；只改变设备的 CLI 名称和本地时间显示。

```vortexros-config
sysname EDGE-01
clock timezone Asia/Shanghai
#
return
```

```vortexros-cli
commit
return
display clock
display current-configuration | include sysname
save
```

按保存提示确认后，从 Console 执行 `reboot` 并确认。重启会中断业务，在维护窗口操作。

## 保存前的实测结果

```text
<EDGE-01> display clock
2026-11-29 23:38:42 UTC+08:00
Time zone: Asia/Shanghai
```

```text
<EDGE-01> display current-configuration | include sysname
sysname EDGE-01
```

## 重新登录后的实测结果

以下是同一台已安装设备重启后的查询，时区和名称都保留。

```text
<EDGE-01> display clock
2026-11-29 23:41:46 UTC+08:00
Time zone: Asia/Shanghai
```

```text
<EDGE-01> display current-configuration | include sysname
sysname EDGE-01
```

```text
<EDGE-01> display startup
LocalDevice:
  Configured startup system software:      0.1.0-dev-amd64-integrated-r20
  Startup system software:                 0.1.0-dev-amd64-integrated-r20
  Next startup system software:            0.1.0-dev-amd64-integrated-r20
  Backup system software:                  NULL
  Startup saved-configuration file:        /vortexros/config/config.cfg
  Next startup saved-configuration file:   /vortexros/config/config.cfg
```

```text
<EDGE-01> display health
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

## 注意事项

`sysname` 是 CLI 设备名称。本次 Linux `hostname` 仍为 VortexROS，Console 的产品登录提示也继续显示 VortexROS；不要把这些标识与 CLI 名称混为同一个配置项。时区改变显示偏移，不改变事件的真实先后顺序，也不代替 NTP 校时。
