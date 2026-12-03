# Flow Steering

## 功能介绍

在多 worker 的 VPP 接口上，Flow Steering 用软件将接收流量分配给转发 worker。隧道外层地址相同时，按内层流识别可避免把所有业务只看成一组外层端点。它与网卡 RSS、接口限速、MQC 是不同功能，不修改路由选择或策略动作。

## 工作原理与配置条件

| 阶段 | 作用 |
| --- | --- |
| 硬件队列接收 | 网卡及活动驱动决定 RX 队列数，数据面配置决定转发 worker 数。 |
| 软件流分配 | 已启用的接口按当前模式选择 worker；隧道业务可使用 inner-flow。 |
| 后续转发 | 在相应 worker 继续正常的交换、路由及已挂载策略处理，实际功能顺序见接口功能特性页。 |

在 VPP 端口上配置软件分流，至少准备两个可用的转发 worker。按设备 CPU 拓扑配置主线程、worker 和队列。修改数据面 CPU 配置后先保存，再按命令提示激活或重启。

## 配置与验证

```vortexros-config
interface Ethernet0
 flow-steering enable
#
return
```

提交后用 `display flow-steering interface Ethernet0` 查看运行模式，用 `display dataplane` 核对 worker 和队列。发送多条业务流，再查看各 worker 的报文处理计数。

完整两端配置、GRE 内层 IPv4/IPv6 多流、实际查询与撤销见[配置案例](flow-steering/cases/gre-inner-flow.md)。

## 注意事项

在接口视图执行 `undo flow-steering enable` 并提交，即可恢复普通转发路径。接口可保留，撤销无需重启设备。
