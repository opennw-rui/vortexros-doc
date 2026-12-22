---
nav_title: BFD
nav_overview: 介绍
---


(section-operator-05-dynamic-routing-bfd-1)=
# BFD

```{toctree}
:maxdepth: 1

bfd/principles
bfd/static
bfd/dynamic
bfd/verification
```

<span id="overview"></span>

BFD 快速检测两个转发端点之间的可达性。可独立建立会话，也可配合动态路由协议加速故障收敛。

<span id="principles"></span>

(section-operator-05-dynamic-routing-bfd-2)=
## 工作原理

BFD 独立探测相邻转发路径。协商检测间隔并进入 Up 后，连续缺少对端控制包达到检测条件会导致 Down。上层协议订阅 BFD 才会按该状态切换。核对 BFD 状态、上层路由和实际业务恢复。

可独立或由动态路由协议建立快速故障检测会话。间隔和检测倍数共同决定检测速度。

### 会话、定时与上层协议

| 对象 | 含义 | 不应混淆的结果 |
| --- | --- | --- |
| 静态会话名称 | 管理员创建的探测对象 | 关联静态与动态会话时，按接口、地址和判别符核对。 |
| 动态会话 | 路由协议等按邻居需要申请的探测 | 同对端、接口及地址族可能由多个上层使用者共享；按实际会话字段核对对应关系。 |
| 发送/接收间隔 | 与对端协商实际探测速率 | 从会话查询查看协商后的间隔。 |
| 检测倍数 | 与协商间隔共同决定判 Down 的时间 | 虚拟机调度、链路拥塞与 CPU 负载会影响过小计时的稳定性。 |
| 上层订阅 | 将探测结果通知已启用 BFD 的 OSPF、BGP 等协议 | 会话变为 Down 后，在相应协议中检查备用路径。 |

先按地址族、接口、源地址、目的地址和判别符核对会话。随后观察断链前后的 Up、Down、路由切换和业务恢复。

<span id="examples"></span>

(section-operator-05-dynamic-routing-bfd-3)=
## 配置与验证

(case-conditions-05-dynamic-routing-bfd)=
### 配置条件

确保两端已经具有可用的三层路径。按链路条件确定计时及检测次数。

BFD可建立独立会话，也可由OSPF、IS-IS、RIP和BGP邻居调用。协议会话默认发送间隔1000ms、接收间隔1000ms、检测次数3。

[查看配置案例](/examples/05-dynamic-routing-bfd.md)：拓扑、完整配置、Display 实测结果与撤销步骤。

(case-verification-05-dynamic-routing-bfd)=
### 通用验证

```vortexros-cli
display bfd configuration
display bfd session all
display bfd statistics
```

用 `display bfd session all` 核对会话状态和收发间隔，用 `display bfd statistics` 比较控制报文收发计数。会话处于 `Up` 时，按维护计划断开链路，检查会话是否转为 `Down`、引用该会话的协议是否切换。恢复链路后复查。

<span id="observed"></span>

(recorded-result-05-dynamic-routing-bfd)=
### 动态 BFD 检测故障的实测结果

在 OSPFv3 主路径使用动态单跳 BFD。会话建立后，超时的原因显示 `control-expired`。此时业务走备路径，恢复主链路后会话重新进入 up。以下为历史协议事件节选。

```text
2026/11/26 06:15:33 BFD: [NQM5A-CJBHQ] Session-Change: [mhop:no peer:fe80::ff:fe02:1202 local:fe80::ff:fe01:1201 vrf:default ifname:Ethernet0] init -> up
2026/11/26 06:15:53 BFD: [NQM5A-CJBHQ] Session-Change: [mhop:no peer:fe80::ff:fe02:1202 local:fe80::ff:fe01:1201 vrf:default ifname:Ethernet0] down -> up
2026/11/26 06:15:45 BFD: [STTY2-28ZPH] Session-Change: [mhop:no peer:fe80::ff:fe02:1202 local:fe80::ff:fe01:1201 vrf:default ifname:Ethernet0] up -> down reason:control-expired
```

(section-operator-05-dynamic-routing-bfd-4)=
### 会话建立后的实际回显

以下为[OSPFv3 联动 BFD](bfd/cases/example-4.md)案例中 R1 的会话简表。主链路上的动态会话处于 `Up` 状态，检测时间为 900 毫秒。

```text
<VortexROS> display bfd session all
BFD Session Brief Information
-------------------------------------------------------------------------------------------------------------------------------
Name     Peer                     Local       Remote      VPN      Interface  Mode        Tx(ms)    Rx(ms)    Detect(ms)  State
dynamic  fe80::5054:ff:fe42:1100  1671859282  3918224391  default  GE0/0/1    Single-hop  300       300       900         Up
-------------------------------------------------------------------------------------------------------------------------------
Total session(s): 1
```

### 三节点链路与 VRRP 对照

在同一组 P1–P2–P3 接线上，P2 的 IPv4 邻居是 `10.201.12.1` 和 `10.201.23.3`。两条链路分别建立 BFD；同组另配置 VLAN 200 的双栈 VRRP。改变链路或成员状态时，分别检查路由邻居与虚拟网关角色。下方单独在三节点路由链路上核对两条 BFD 会话。检测时间请看会话简表的 `Detect(ms)` 列。

```text
<VortexROS> display bfd session all
BFD Session Brief Information
-------------------------------------------------------------------------------------------------------------------
Name     Peer         Local       Remote      VPN      Interface  Mode        Tx(ms)    Rx(ms)    Detect(ms)  State
dynamic  10.201.12.1  705818423   2937965758  default  GE0/0/1    Single-hop  1000      1000      3000        Up
dynamic  10.201.23.3  3492062402  2937965758  default  GE0/0/2    Single-hop  400       400       1200        Up
-------------------------------------------------------------------------------------------------------------------
Total session(s): 2
```

实测的 Vlanif200 网关在故障和恢复后重新完成主备选举。网关状态与业务转发的检查见 [VRRP](vrrp.md)。

### 对应案例的当前版本回显

以下节选取自 [直连双端独立 BFD 会话](bfd/cases/example-3.md) 的实际查询，地址、接口及运行状态均对应链接中的案例。

```text
<VortexROS> display bfd session all
BFD Session Brief Information
-----------------------------------------------------------------------------------------------------------------
Name     Peer       Local       Remote      VPN      Interface  Mode        Tx(ms)    Rx(ms)    Detect(ms)  State
TO-R2    192.0.2.2  1958002747  3020518279  default  GE0/0/1    Single-hop  300       300       900         Up
-----------------------------------------------------------------------------------------------------------------
Total session(s): 1
```

<span id="precautions"></span>

(section-operator-05-dynamic-routing-bfd-5)=
## 注意事项

启用接口级 BFD 前先启用全局 BFD。过短的检测间隔可能放大抖动，故障测试应核对邻居和路径恢复。

<p data-legacy-id="id1" class="manual-previous-section" data-section-moved><a href="#overview">介绍</a></p>
<p data-legacy-id="id2" class="manual-previous-section" data-section-moved><a href="#case-conditions-05-dynamic-routing-bfd">配置准备</a></p>
<p data-legacy-id="id3" class="manual-previous-section" data-section-moved><a href="#examples">配置案例</a></p>
<p data-legacy-id="id7" class="manual-previous-section" data-section-moved><a href="#case-verification-05-dynamic-routing-bfd">验证配置</a></p>
<p data-legacy-id="id4" class="manual-previous-section" data-section-moved><a href="cases/example-1/">独立BFD会话</a></p>
<p data-legacy-id="id5" class="manual-previous-section" data-section-moved><a href="cases/example-2/">路由协议调用BFD</a></p>
<p data-legacy-id="id6" class="manual-previous-section" data-section-moved><a href="cases/example-3/">直连双端独立 BFD 会话</a></p>
<p data-legacy-id="ospfv3-bfd" class="manual-previous-section" data-section-moved><a href="cases/example-4/">OSPFv3 联动 BFD</a></p>
