---
nav_title: 具名 VPN 内的路由组路径诊断
---

# 具名 VPN 内的路由组路径诊断

路由组 `EDGE` 绑定到 VPN `BLUE`。两条同优先级路径均省略下一跳 VPN，设备在 `BLUE` 中解析接口。`LoopBack10` 存在，`Tunnel4094` 故意留空以观察单路径未解析。此例用于查看已安装的路由，不使用环回接口模拟对外转发。

![R1 在 BLUE 中对照已安装和未解析的路径](vpn-ecmp-partial.svg)

## 完整配置

在独立设备的系统视图录入配置并提交。沿用已有的管理入口。

```vortexros-config
ip vpn-instance BLUE
 ipv4-family
#
interface LoopBack10
 ip binding vpn-instance BLUE
 ip address 198.18.10.1 255.255.255.255
#
route-static group name EDGE
 route 198.18.7.0/24
#
ip route-static group vpn-instance BLUE EDGE LoopBack10
ip route-static group vpn-instance BLUE EDGE Tunnel4094
#
return
```

## 查看路径与安装结果

两条模板路径均已应用。设备报告一条未解析路径，路由组显示为 partial。查看 Failed route 字段确认未解析的 VPN 和接口，再在目标 VPN 中查看实际安装的路径。

```text
<VortexROS> display route-static group name EDGE verbose
Group            AF   Members Bind Config  Apply Install  Fail State
EDGE             IPv4       1    2      2      2       -     1 partial
  Members: manual 1  external 0  effective 1
  Running generation: 2  Last sample: -
  Last transaction: routes 1  batches 1  batch-paths 1  batch-bytes 0  edit-window 0
  ZAPI timing: prepare 0ms  encode 0ms  enqueue 0ms  converge -  total 1ms
  Route operations: add success 1  failed 0  delete success 0  failed 0
  Zebra feedback: suppressed 0  unresolved paths 1
  Failed route: path      vpn-instance BLUE         198.18.7.0/24            preference 60  interface Tunnel4094  interface Tunnel4094 is unavailable in VRF BLUE
  Last error: one or more route-group paths did not converge
  198.18.7.0/24
```

```text
<VortexROS> display ip routing-table vpn-instance BLUE 198.18.7.0 24
Route Flags: R - relay, D - download to fib, T - nexthop VPN instance, B - black hole route
-----------------------------------------------------------------------------------------------
Routing Table : BLUE
         Destinations : 1         Routes : 1

Destination/Mask   Proto   Pre  Cost    Flags  NextHop          Interface       VPN-Instance

   198.18.7.0/24   Static  60   0         D    -                LoopBack10      BLUE
```

## 撤销未解析路径

在系统视图执行 `undo ip route-static group vpn-instance BLUE EDGE Tunnel4094` 并提交。重新查询路由组，`Bind`、`Install` 各为 1，状态为 `installed`。`BLUE` 中的 `LoopBack10` 路径保留。删除整组时，先撤销剩余绑定，再执行 `undo route-static group name EDGE`。
