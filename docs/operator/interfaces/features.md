---
nav_title: 功能特性
nav_feature: true
---

# 接口功能特性

接口模式决定地址、协议和策略的作用位置。先选择二层交换或三层路由，再选择入口、出口和相应的策略；配置命令的录入先后不会改变报文处理顺序。

## 二层与三层功能范围

| 功能 | 二层接口 | 三层接口 | 配置位置与注意事项 |
| --- | --- | --- | --- |
| VLAN、Access、Trunk、Hybrid、二层 QinQ | 支持 | 不适用 | 使用 `portswitch` 选择交换模式；聚合成员通过 Eth-Trunk 统一配置交换属性。 |
| Bridge Domain 成员 | 支持 | 不适用 | 业务口归入桥域；网关地址配置在同号 Vbdif。 |
| IPv4/IPv6 地址、VPN 绑定 | 不适用 | 支持 | 二层接入的网关配置在 Vlanif 或 Vbdif，不在成员口上配置 IP。 |
| DHCP/DHCPv6 客户端、中继与服务器监听 | 不适用 | 按对应服务支持的接口类型配置 | 二层接入使用其三层网关；服务器还需全局开关与地址池。 |
| IPv6 RA、SLAAC、邻居与 ARP-Proxy | 不适用 | 按协议和接口类型配置 | 要有对应地址族及可用链路；ARP-Proxy 要求具备 MAC 的接口。 |
| OSPF、IS-IS、RIP、BFD、VRRP 等三层协议 | 不适用 | 按各协议支持的接口类型配置 | 本机 IP、接口状态、组网条件分别满足后再启用协议。 |
| 接口 ACL（`traffic-filter`） | 支持 IP 报文过滤 | 支持 | 绑定地址族与方向；创建 ACL 本身不影响流量。 |
| MQC（`traffic-policy`） | 支持 IP 业务分类与行为 | 支持 | 二层接入和三层网关是不同作用点，见下方顺序与重定向例外。 |
| 接口 QoS（`qos lr`） | 支持 | 支持 | 接口与 VLAN 限速各自配置；同方向叠加 CAR 会重复限速。 |
| TCP MSS | 不支持 | 支持 IPv4/IPv6 TCP | 仅处理 SYN/SYN-ACK；二层透传报文保持普通交换路径。 |
| NAT-Policy | 不支持 | 支持 IPv4 | 在相应三层入口、出口应用；当前不提供 IPv6 NAT。 |
| Flow Steering | 物理 Ethernet 接收口可配置 | 物理 Ethernet 接收口可配置 | 接收侧分配处理线程，不是按路由选择出口；不配置在 Vlanif、Vbdif、LoopBack 或 Tunnel 上。 |

下表说明 DPDK/VPP 数据面的处理顺序。选择物理接口、三层子接口、Vlanif、Vbdif 或 Tunnel 时，按对应功能页确认接口要求。Linux 数据面的适用条件见各功能页。

## 处理顺序

表中的箭头表示报文沿正常路径转发时的处理顺序。设备跳过未启用的功能，丢弃报文时结束处理。入向限速、源地址校验和 MQC 重定向见下文。

### 接收与接口识别

| 顺序 | 处理 | 后续路径 |
| --- | --- | --- |
| 1 | 网卡接收、接收队列 | 报文进入数据面。 |
| 2 | Flow Steering（物理口启用时） | 根据支持的封装与流特征选择 worker；单 worker 不产生跨线程分配。 |
| 3 | 以太网与 VLAN 识别 | 按端口、标签和接入配置选择实际二层或三层接口。 |
| 4 | 二层交换或三层路由 | 按下列对应路径处理。 |

### 三层 IPv4

| 方向 | 顺序 | 此时匹配的地址与字段 |
| --- | --- | --- |
| 入方向 | **ACL → MQC → TCP MSS → NAT-Policy 入向 → 三层查路** | ACL、MQC 看到入向 NAT 转换前的地址与端口。 |
| 出方向 | **NAT-Policy 出向 → ACL → MQC → TCP MSS → 接口 QoS → 发送** | 出向 ACL、MQC 看到该出向 NAT 阶段处理后的地址与端口。 |

### 三层 IPv6

| 方向 | 顺序 | 此时匹配的地址与字段 |
| --- | --- | --- |
| 入方向 | **ACL → MQC → TCP MSS → 三层查路** | 使用 IPv6 地址、协议与端口；没有 NAT-Policy 阶段。 |
| 出方向 | **ACL → MQC → TCP MSS → 接口 QoS → 发送** | MQC 的 DSCP 重标记先于出口 MSS 调整和接口限速。 |

### 二层 IPv4/IPv6 业务

| 方向 | 顺序 | 作用范围 |
| --- | --- | --- |
| 入方向 | **ACL → MQC → 接口 QoS → MAC 学习/查表与桥接** | 对进入该交换端点的 IP 业务生效；不增加 MSS 或 NAT 阶段。 |
| 出方向 | **接口 QoS → ACL → MQC → 发送** | 二层出向限速位置与三层出向不同；CAR 与整口限速均启用时会分别执行。 |
| 经本机网关转发 | **二层接入路径 → Vlanif/Vbdif 三层路径 → 二层出接口路径** | 只有实际经过相应绑定位置的阶段才生效；不能把成员口与网关当作同一作用点。 |

### 三层入向限速与源地址校验

| 功能 | 挂载位置 | 对报文的处理 |
| --- | --- | --- |
| 接口入向限速 | `qos lr inbound` 绑定配置接口的 IPv4、IPv6 单播输入路径，位于目的地址查路前 | 按该接口的入向速率限速。与入向 ACL、MQC、MSS 和 NAT 的相对次序按当前数据面节点调度。 |
| 入向 uRPF | 绑定相应地址族的单播输入路径。正常路径先做 uRPF，再做入向 MSS，IPv4 随后进入入向 NAT | 在指定路由表中检查源地址的反向路由，默认使用入接口所属路由表。严格模式要求反向路径包含该入接口。 |

### MQC 重定向后的报文路径

| 命中动作 | 后续路径 |
| --- | --- |
| `permit` | 沿原路径进入后续阶段。 |
| `deny` 或 CAR 丢弃 | 结束本报文的处理。 |
| 重定向到指定下一跳、接口或 VPN | 进入对应的下一跳、接口邻接或目标 VPN 查表节点，跳过原入向路径剩余的 MSS 和 IPv4 NAT。报文进入所选接口的普通三层出向路径时，执行该出口绑定的策略。 |

### VLAN、隧道与本机策略的绑定点

| 配置位置 | 生效范围 |
| --- | --- |
| VLAN、成员口、网关 | 各自在绑定点生效。同一报文经过多个绑定点时，可能被多次分类或限速。 |
| 物理接口与三层 Tunnel | 物理口匹配隧道外层，三层 Tunnel 按实际经过的内层报文匹配。 |
| Control-Plane Policy | 作用于 Linux 的 input、forward、output 路径。VPP 过境转发由相应业务接口的 ACL 处理。 |

## MQC 行为内的动作顺序

| 配置组合 | 处理顺序 |
| --- | --- |
| 仅允许、丢弃、标记或重定向 | 执行该动作；丢弃结束，允许或标记继续，重定向改变路径。 |
| CAR 与其他动作组合 | **CAR 判色 → 按颜色放行/丢弃 → 行为 DSCP 重标记 → 颜色 DSCP 重标记 → deny 或重定向 → 正常继续** |
| CAR 判定为丢弃 | 立即丢弃，不继续后面的标记与重定向。 |
| 行为 DSCP 与颜色 DSCP 都配置 | 同一报文后执行的颜色 DSCP 值覆盖前一次标记。 |

## 配置与业务核对

| 要核对的内容 | 产品查询 | 对应实际案例 |
| --- | --- | --- |
| 模式、地址和接口状态 | `display interface Ethernet0`、`display ip interface brief` | [物理接口](../03-interfaces-l2/physical-interfaces.md) |
| ACL 的匹配与方向 | `display acl all`、接口配置 | [ACL](../07-policy/acl.md) |
| 分类、行为与策略引用 | `display traffic classifier`、`display traffic behavior`、`display traffic policy` | [MQC 配置案例](../07-policy/mqc/cases/index.md) |
| NAT 会话与实际地址 | `display nat-policy sessions`、`display nat-policy statistics` | [NAT 策略](../07-policy/nat.md) |
| TCP 握手的 MSS | 接口配置与两端新 TCP 连接 | [TCP MSS 案例](../07-policy/tcp-mss.md) |
| worker 分流 | `display flow-steering interface Ethernet0` | 同时检查 worker 数量和接收接口，不用它判断路由出口。 |

查询语法及可选参数以设备 `?` 为准。表中是核对入口，不是新采集的回显。实际结果保留在链接案例中；组合策略必须同时验证命中流、未命中流、出口抓包和撤销后的恢复。

## 注意事项

| 场景 | 要求 |
| --- | --- |
| 二层/三层切换 | 先规划地址、VPN、VLAN 和网关迁移，再提交；切换会改变可用命令和业务路径。 |
| 聚合成员 | 交换与路由属性按 Eth-Trunk 的角色配置，避免把成员口作为独立网关。 |
| 多处限速 | 接口 QoS 与 MQC CAR 是独立限速，不会自动合并成一个速率。 |
| 修改规则 | 先对照匹配字段所处的 NAT 前后位置，用新连接和负对照验证。 |
| 保存与恢复 | `commit` 激活配置，业务验证通过后 `save`；重启后重新核对接口模式、策略与转发。 |
