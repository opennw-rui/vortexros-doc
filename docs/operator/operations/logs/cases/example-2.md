---
nav_title: 用接口变更核对日志与告警
---


# 用接口变更核对日志与告警

## 网络拓扑

![测试主机经 GE0/0/1、Vlanif20 和 GE0/0/2 转发](example-2.svg)

## 配置条件

通过独立 Console 操作，两个测试端口均有链路。测试主机 A 使用图中的 IPv4/IPv6 地址，默认网关为 `198.18.81.1` 和 `2001:db8:81::1`；主机 B 的默认网关为 `198.18.82.1` 和 `2001:db8:82::1`。本案例使用两个测试主机作为流量端，不要求对端运行 VortexROS。

## 配置步骤

在空业务配置上创建 VLAN、接入口和两个网关。已有配置的设备先核对接口模式、地址和 VLAN，避免覆盖现有业务。

```vortexros-config
enable switch
#
vlan 20
#
interface GE0/0/1
 portswitch
 port default vlan 20
#
interface GE0/0/2
 ip address 198.18.82.1 24
 ipv6 enable
 ipv6 address 2001:db8:82::1 64
#
interface Vlanif20
 ip address 198.18.81.1 24
 ipv6 enable
 ipv6 address 2001:db8:81::1 64
#
return
```

```vortexros-cli
commit
return
terminal monitor
```

Vlanif20 的成员链路满足启用条件后变为 UP。在本次独立 Console 中依次关闭和恢复该接口，每次提交后查询状态。

```console
system-view
interface Vlanif20
 shutdown
commit
display interface brief | include Vlanif20
undo shutdown
commit
return
display interface brief | include Vlanif20
display logbuffer service control last 1000 reverse
```

## 验证方法

以下为旧版接口简表回显。当前版本保留相同的统计列，省略了 `InUti`、`MaxSize` 和 `-` 的图例。

```text
<VortexROS> display interface brief | include Vlanif20
PHY: Physical
*down: administratively down
^down: standby down
(s): spoofing
InUti, OutUti: 300-second average bandwidth utilization
MaxSize: L2 maximum frame length or L3 IP MTU, in bytes
-: unavailable or not applicable

Interface               PHY    Proto   InUti  OutUti  InErrors  OutErrors  MaxSize
Vlanif20                up     up          -       -         -          -     1500
```

以下为相同操作步骤的历史日志节选，采样时间与上方接口简表不同。`reverse` 按旧到新展示，便于跟随创建、关闭和恢复的顺序；省略它时最新记录在前。本例设备时区为 UTC。

```text
<VortexROS> display logbuffer service control last 1000 reverse
09:29:39.739+00:00 INFO control IF_STATE interface=Vlanif20 kind=vlanif previous=DOWN state=UP reason=state-restored -- Interface state changed
09:29:39.739+00:00 INFO control LINK_STATE interface=Vlanif20 kind=vlanif previous=DOWN state=UP reason=state-restored -- Line protocol state changed
09:29:42.641+00:00 INFO control IF_STATE interface=Vlanif20 kind=vlanif previous=UP state=DOWN reason=administratively-down -- Interface state changed
09:29:42.641+00:00 INFO control LINK_STATE interface=Vlanif20 kind=vlanif previous=UP state=DOWN reason=administratively-down -- Line protocol state changed
09:29:44.405+00:00 INFO control IF_STATE interface=Vlanif20 kind=vlanif previous=DOWN state=UP reason=state-restored -- Interface state changed
09:29:44.405+00:00 INFO control LINK_STATE interface=Vlanif20 kind=vlanif previous=DOWN state=UP reason=state-restored -- Line protocol state changed
```

历史测试中，恢复后两个主机之间的双向 IPv4/IPv6 探测均通过。本次实际每组发送 2 包、收到 2 包，丢包率为 0%。保存并重启后，接口和跨两口转发再次恢复。

## 注意事项

不要在承载当前 SSH 的 Vlanif 上试验关闭操作。终端监视只影响当前会话的实时输出，不删除历史。接口状态通知与告警不同，正常关闭、恢复不一定产生告警。

## 终端监视范围

Console 和 SSH 的会话监视分别由 `terminal monitor`、`undo terminal monitor` 控制。需要暂停所有终端的实时显示时，在系统视图执行 `undo info-center enable` 并提交；`info-center enable` 提交后恢复。这个开关不删除历史日志，仍可执行 `display logbuffer last 20` 查询。
