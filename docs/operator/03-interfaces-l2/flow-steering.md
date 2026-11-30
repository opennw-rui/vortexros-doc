# Flow Steering

## 功能介绍

在多 worker 的 VPP 接口上，Flow Steering 用软件将接收流量分配给转发 worker。隧道外层地址相同时，按内层流识别可避免把所有业务只看成一组外层端点。它与网卡 RSS、接口限速、MQC 是不同功能，不修改路由选择或策略动作。

## 工作原理与配置条件

| 阶段 | 作用 |
| --- | --- |
| 硬件队列接收 | RX 队列由网卡和活动驱动提供，数量不等于软件 worker 数量。 |
| 软件流分配 | 已启用的接口按当前模式选择 worker；隧道业务可使用 inner-flow。 |
| 后续转发 | 在相应 worker 继续正常的交换、路由及已挂载策略处理，实际功能顺序见接口功能特性页。 |

至少准备两个实际可用的转发 worker，并按设备 CPU 拓扑配置 main/worker 与队列。数据面 CPU 变更先保存、按激活命令提示处理，不把需要重启生效的参数当成已经运行。纯 Linux 端口不提供本例的 VPP 软件分流。

## 配置与验证

```vortexros-config
interface Ethernet0
 flow-steering enable
#
return
```

提交后用 `display flow-steering interface Ethernet0` 查看实际运行模式，结合 `display dataplane` 检查 worker 和队列；业务用多个不同流进行验证。轮询型 worker 的 CPU 使用率不能直接作为网络业务繁忙程度。

完整两端配置、GRE 内层 IPv4/IPv6 多流、实际查询与撤销见[配置案例](flow-steering/cases/gre-inner-flow.md)。

## 注意事项

软件分流不能凭空增加链路速率，也不能替代端到端性能测试。同一条业务流和多条业务流应分别看待。撤销 `flow-steering enable` 后恢复普通处理路径，不要求删除接口或重启整机；实际可达性仍需查询和探测。
