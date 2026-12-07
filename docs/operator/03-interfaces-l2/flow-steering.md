# Flow Steering

## 功能介绍

在多 worker 的 VPP 接口上，Flow Steering 用软件将接收流量分配给转发 worker。隧道外层地址相同时，按内层流识别可避免把所有业务只看成一组外层端点。它与网卡 RSS、接口限速、MQC 是不同功能，不修改路由选择或策略动作。

## 工作原理与配置条件

```{figure} ../interfaces/diagrams/receive-flow.svg
:alt: 网卡接收和物理口分流后，设备识别聚合成员与 VLAN 标签，再进入二层交换或三层路由。
:figclass: manual-flow-diagram

已启用 Flow Steering 且有多个 worker 时，先在物理接收口选线程，再识别逻辑接口。
```

| 阶段 | 作用 |
| --- | --- |
| 硬件队列接收 | 网卡及活动驱动决定 RX 队列数，数据面配置决定转发 worker 数。 |
| 软件流分配 | 已启用的接口按当前模式选择 worker；隧道业务可使用 inner-flow。 |
| 后续转发 | 对 Eth-Trunk，先在收到帧的物理成员选择 worker，再按聚合口及子接口的绑定处理业务。顺序见{ref}`接口功能特性 <receive-interface-selection>`。 |

在实际收包的 VPP 物理 Ethernet 上启用。VLAN、隧道及 Eth-Trunk 继续使用各自的转发配置。需要分散到不同线程时，数据面必须有至少两个可用转发 worker。变更数据面 CPU 或队列后，保存配置并按[数据面配置说明](../../installation/05-vpp-startup.md)激活。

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
