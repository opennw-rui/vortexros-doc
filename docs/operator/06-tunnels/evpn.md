# EVPN

按业务目标选择 EVPN 功能。动态 VXLAN 负责发现远端 VTEP 和学习二层端点，Type-5 承载租户 IP 前缀，多归属让客户网段同时接入两台 PE，Vbdif 网关通告发布网关的 MAC/IP。

```{toctree}
:maxdepth: 1

/operator/06-tunnels/vxlan-evpn
/operator/06-tunnels/evpn-type5
/operator/06-tunnels/evpn-multihoming
/operator/06-tunnels/evpn-gateway
```

配置前先确认 VTEP 间的底层 IP 可达性。接入口和 VNI 的映射参见 [Bridge Domain](../03-interfaces-l2/bridge-domain.md)。

## 邻居与邻居组

在 BGP 视图定义传输邻居和组，在 `l2vpn-family evpn` 下用 `peer ADDRESS enable` 或 `peer GROUP enable` 激活 EVPN。普通单播族中的启用不代替 EVPN 激活。`peer ?` 和 Tab 读取当前 BGP 实例中已有的邻居与组；同一组用于其他地址族时，各族分别启用或撤销。删除仍有成员的组前，先解除成员引用；用 `display bgp evpn peer` 确认实际 EVPN 会话，不能仅以配置命令无报错判断已经建立。

### 限制从 EVPN 邻居接收的路由

在 `l2vpn-family evpn` 下为对端设置 `route-limit`。两台设备建立 EVPN 邻接时，以下配置把来自 198.18.244.2 的上限设为 2，提前告警阈值设为 50%，超限后 1 分钟尝试重连。

先在 BGP 65546 创建对端 198.18.244.2 并配置对端 AS，再在 EVPN 地址族执行以下配置。

```cfg
bgp 65546
 #
 l2vpn-family evpn
  peer 198.18.244.2 enable
  peer 198.18.244.2 route-limit 2 50 idle-timeout 1
 #
#
```

实测对端发布两条 Type-3 路由时，`display bgp evpn peer` 显示如下。

```text
198.18.244.2    4       65556       12       12     0  00:00:20      Established       2
```

第三条路由使邻居进入 `Idle (PfxCt)`。让对端撤销额外路由后，用相同命令确认邻居定时恢复，再用 `display bgp evpn all routing-table inclusive-route` 核对 Type-3 路由。实测恢复后，VXLAN 对端 198.51.100.182 三次探测均收到回复。用 `undo peer 198.18.244.2 route-limit` 移除当前地址族的限制。

## 业务对象与工作原理

| 对象 | 作用 | 不应混淆的概念 |
| --- | --- | --- |
| Bridge Domain | 隔离本地二层广播域，组织接入口和网关。 | 各站点可按本地接入规划使用不同的 VID。 |
| VNI | 标识 VXLAN 覆盖网络中的业务。 | 不代替底层到 VTEP 的 IP 路由。 |
| RD | 使不同来源的相同业务前缀在 BGP 中可区分。 | RD 相同与否不是租户导入隔离的主要开关。 |
| RT | 决定 EVPN 路由允许导出和导入哪些业务实例。 | 两端 BGP Established 不保证 RT 已匹配。 |
| VTEP | 对客户报文封装或解封装。 | 核对底层 VTEP 可达性，再查询对应客户 MAC、网关或租户路由。 |

EVPN 使用 BGP 传递业务可达信息。建立会话后，分别检查二层 MAC 学习、广播复制及三层租户前缀。基本机制见 [RFC 7432](https://www.rfc-editor.org/rfc/rfc7432.html)，VXLAN 对应关系见 [RFC 8365](https://www.rfc-editor.org/rfc/rfc8365.html)。

## 路由类型与场景选择

| 类型或机制 | 用途 | 对应功能 |
| --- | --- | --- |
| Type-2 MAC/IP | 通告二层端点的 MAC，可携带 IP 绑定。 | [动态 VXLAN](vxlan-evpn.md)、[网关通告](evpn-gateway.md)。 |
| Type-3 IMET | 发布参与广播、多播和未知单播复制的端点信息。 | 动态构建二层覆盖网络的复制范围。 |
| Type-5 IP Prefix | 发布租户 IP 前缀，避免用每台主机 MAC 代替整段路由。 | [Type-5 租户路由](evpn-type5.md)。 |
| ESI、Type-1/4、DF | 标识多归属以太网段，发现成员并处理故障和广播转发角色。 | [All-Active 多归属](evpn-multihoming.md)。 |

Type-5 的协议说明见 [RFC 9136](https://www.rfc-editor.org/rfc/rfc9136.html)。本手册各案例明确各自的地址族、网关和多归属条件；协议中存在某种扩展不表示所有扩展都已在设备中提供。

## 验证顺序与注意事项

按“底层 VTEP 路由 → EVPN 邻居 → 对应路由类型与 RT → 本地 MAC/邻居/租户路由 → 客户双向业务”核对。撤销端点后同时观察本地学习项、BGP 通告和远端表项；MAC 迁移时确认远端更新到新位置。二层环路与多归属的分割机制分别规划，不用 STP 自动替代 EVPN 的 DF 与分割行为。
