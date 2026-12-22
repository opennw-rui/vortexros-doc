---
nav_title: CPU、内存与数据面资源
nav_overview: 介绍
nav_feature: true
---


(section-operator-09-operations-resource-usage-1)=
# CPU、内存与数据面资源

<span id="overview"></span>

CPU 和内存查询用于辨别持续负载、短时峰值与数据面资源使用情况。

<span id="principles"></span>

(section-operator-09-operations-resource-usage-2)=
## 工作原理

显示 CPU、历史占用、内存和 VPP 运行资源，也可查看 CPU 与 NUMA 拓扑。

### 统计口径

| 查询对象 | 用途 | 核对方法 |
| --- | --- | --- |
| 系统与各 CPU 利用率 | 对比当前值、短期平均及分钟窗口，辨别突发或持续负载。 | 在业务高峰时连续采样，排查持续负载。 |
| 服务用量 | 用于定位主要消耗来源。 | 服务采样与整机窗口不同，不能要求各行随时精确相加。 |
| VPP runtime | 核对工作线程、节点调用和处理成本。 | DPDK 轮询线程繁忙不等同于已经达到转发瓶颈；结合吞吐、队列及丢弃判断。 |
| 系统内存 | 区分设备总量、已用和可用情况。 | 文件缓存可回收，不能把所有缓存都当作泄漏。 |
| VPP 与大页 | 核对数据面分配、池容量和实际占用。 | 已预留的大页与应用实际使用的缓冲池不是同一个数值。 |
| CPU / NUMA 拓扑 | CPU ID 用于绑核，NUMA 信息用于理解内存位置。 | 按当前设备查询到的 CPU 和 NUMA 映射配置绑核。 |

采样期间保持业务条件一致。比较优化前后时保留相同报文大小、方向、队列和 CPU 分配，先确认功能和丢包没有变化，再解释利用率差异。

<span id="examples"></span>

(section-operator-09-operations-resource-usage-3)=
## 配置与验证

(section-operator-09-operations-resource-usage-4)=
### 操作流程

![业务时间窗 → 设备运行统计 → 对照负载](resource-usage/cases.svg)

(case-conditions-09-operations-resource-usage)=
### 配置条件

在出现性能问题的业务时间段读取状态。使用数据面查询前确认 VPP 已运行。

(section-operator-09-operations-resource-usage-5)=
### 配置步骤

```vortexros-cli
display cpu-usage
display cpu-usage history
display memory-usage
```

设备使用 DPDK 时进一步查看 VPP 的运行时明细。

(case-verification-09-operations-resource-usage)=
### 验证方法

```vortexros-cli
display cpu-usage vpp verbose
display memory-usage vpp verbose
display dataplane cpu topological
display dataplane memory
```

比较各核心占用、近期历史与 VPP 工作线程及内存分配。按需要对照接口吞吐和丢包变化。

### 设备、CPU 缓存与温度

| 命令 | 查询结果 |
| --- | --- |
| `display device` | 设备平台与 CPU 型号。 |
| `display device fan` | 平台提供的风扇转速。 |
| `display device power` | 平台提供的电源类型和状态。 |
| `display cpu-usage cache` | 各级缓存的类型、容量和共享 CPU。 |
| `display cpu-usage temperature` | CPU 当前温度，以及 3 分钟和 5 分钟平均温度。相应窗口缺少读数时显示 `Unavailable`。 |

以下回显来自同一台 QEMU 虚拟机。该平台提供缓存信息，未提供风扇、电源及温度读数。

```text
<VortexROS> display device
Device hardware
  Platform: QEMU Standard PC (Q35 + ICH9, 2009)
  CPU: Intel(R) Xeon(R) CPU E5-2670 v3 @ 2.30GHz

<VortexROS> display cpu-usage cache
CPU cache
Level  Type         Size    Shared CPUs
L1     Data         32K     0
L1     Instruction  32K     0
L2     Unified      4096K   0
L3     Unified      16384K  0-3
L1     Data         32K     1
L1     Instruction  32K     1
L2     Unified      4096K   1
L1     Data         32K     2
L1     Instruction  32K     2
L2     Unified      4096K   2
L1     Data         32K     3
L1     Instruction  32K     3
L2     Unified      4096K   3
```

```text
<VortexROS> display device fan
Fan  Speed
Unavailable

<VortexROS> display device power
Power supply  Type  State
Unavailable

<VortexROS> display cpu-usage temperature
CPU package temperature
  Current: Unavailable
  3-minute average: Unavailable
  5-minute average: Unavailable
```

<span id="observed"></span>

(r4-result-operator-09-operations-resource-usage)=
### CPU 和内存的实测回显

示例设备在启动后不久查询。当前和五秒利用率已有读数，一分钟、五分钟的采样窗口尚未填满。内存量和比例以实际设备为准。

```text
<VortexROS> display cpu-usage
CPU utilization statistics at 2026-12-22 11:10:07.599
System CPU use rate is : 52%
CPU utilization for five seconds: 36%   one minute: --   five minutes: --
Max CPU Usage : 52%
Max CPU Usage Stat. Time : 2026-12-22 11:10:07.599
---------------------------
ServiceName      UseRate
---------------------------
SYSTEM               52%
---------------------------
CPU Usage Details
---------------------------------------------------------------------
CPU        Current  FiveSec   OneMin  FiveMin     Max  MaxTime
---------------------------------------------------------------------
cpu0           20%       9%       --       --     20%  2026-12-22 11:10:07
cpu1          100%      96%       --       --    100%  2026-12-22 11:10:04
cpu2           73%      27%       --       --     73%  2026-12-22 11:10:07
cpu3           14%      10%       --       --     14%  2026-12-22 11:10:02
---------------------------------------------------------------------
```

```text
<VortexROS> display memory-usage
Memory utilization statistics at 2026-12-22 11:10:08.094
System Total Memory Is: 5020264 kbytes
Total Memory Used Is: 435608 kbytes
Memory Using Percentage Is: 9%
```

<span id="precautions"></span>

(section-operator-09-operations-resource-usage-6)=
## 注意事项

比较结果时采用一致的时间窗和流量负载。仅在 VPP 运行时查看相应数据面统计。

<p data-legacy-id="id1" class="manual-previous-section" data-section-moved><a href="#overview">介绍</a></p>
<p data-legacy-id="id2" class="manual-previous-section" data-section-moved><a href="#case-conditions-09-operations-resource-usage">配置准备</a></p>
<p data-legacy-id="id3" class="manual-previous-section" data-section-moved><a href="#examples">配置案例</a></p>
<p data-legacy-id="id4" class="manual-previous-section" data-section-moved><a href="#case-verification-09-operations-resource-usage">验证配置</a></p>

## 资源查询实测

以下是同一虚拟机、同一采样阶段的 CPU 历史图、VPP 运行资源及 CPU/NUMA 查询。VPP 内存节选省略进程虚拟地址，保留实际容量和使用量。

```text
<VortexROS> display cpu-usage history
100%|
 95%|
 90%|
 85%|
 80%|
 75%|
 70%|
 65%|
 60%|
 55%|
 50%|
 45%|
 40%|
 35%|
 30%|
 25%|
 20%|
 15%|
 10%|
  5%|
     ---------+---------+---------+---------+---------+---------+>
              10        20        30        40        50        60
        System CPU usage for the last 60 minutes (per minute)
```

```text
<VortexROS> display cpu-usage vpp verbose
CPU Usage Stat. Cycle: 0.5 (Second)
-------------------------------------------------------------------------------
Thread CPU samples are not available (VPP process not found).
Host Average CPU Usage   : 26.6%

Control-plane process usage
-------------------------------------------------------------------------------
CPU     Process                  Usage
-------------------------------------------------------------------------------
-       vortexrosd                 1.9%
-------------------------------------------------------------------------------

Worker  Vector-rate
-------------------------------------------------------------------------------
0       0
-------------------------------------------------------------------------------

Time 6.5, 10.000000 sec internal node vector rate 1.01 loops/sec 3503251.75
  vector rates in 4.7988e0, out 5.2632e0, drop 0.0000e0, punt 0.0000e0
             Name                 State         Calls          Vectors        Suspends      Packet-Clocks   Vectors/Call
GE0/0/1-output                   active                  4               4               0          1.28e3            1.00
GE0/0/1-tx                       active                  4               4               0          9.17e3            1.00
GE0/0/2-output                   active                 10              10               0          1.92e3            1.00
GE0/0/2-tx                       active                 10              10               0          1.18e4            1.00
GE0/0/3-output                   active                  8               8               0          1.44e3            1.00
GE0/0/3-tx                       active                  8               8               0          1.49e4            1.00
GE0/0/4-output                   active                 12              12               0          2.53e3            1.00
GE0/0/4-tx                       active                 12              12               0          1.19e4            1.00
acl-plugin-fa-cleaner-process "event wait"               0               0               1          1.57e4            0.00
admin-up-down-process         "event wait"               0               0               1          1.61e4            0.00
api-rx-from-ring                "running"                0               0             253          8.86e5            0.00
awg-timer-manager             "event wait"               0               0               1          1.43e4            0.00
bfd-process                   "event wait"               0               0               1          7.68e3            0.00
bond-process                  "event wait"               0               0               1          6.86e3            0.00
deleted-552                   "not started               1               0               0          2.56e4            0.00
dpdk-input                       polling          20778801               0               0          1.72e2            0.00
dpdk-process                   "any wait"                0               0               9          2.91e6            0.00
ethernet-input                   active                 31              31               0          6.42e3            1.00
fib-walk                       "any wait"                0               0               3          9.94e3            0.00
flow-report-process            "any wait"                0               0               1          7.67e3            0.00
gso-ip6                          active                  9              10               0          6.15e3            1.11
interface-output                 active                  9              10               0          1.31e3            1.11
ip-neighbor-event             "event wait"               0               0               1          1.64e4            0.00
ip4-full-reassembly-expire-wal "any wait"                0               0             107          2.59e3            0.00
ip4-neighbor-age-process       "any wait"                0               0               2          6.22e3            0.00
ip4-sv-reassembly-expire-walk  "any wait"                0               0               1          7.51e3            0.00
ip6-dad-process                "any wait"                0               0               1          7.48e3            0.00
ip6-full-reassembly-expire-wal "any wait"                0               0             107          2.51e3            0.00
ip6-input                        active                 31              31               0          2.44e3            1.00
ip6-mld-process                "any wait"                0               0               6          1.21e4            0.00
ip6-neighbor-age-process       "any wait"                0               0               2          4.88e3            0.00
ip6-ra-process                 "any wait"                0               0               6          4.84e3            0.00
ip6-rewrite-mcast                active                  3               3               0          1.04e4            1.00
ip6-rs-process                 "any wait"                0               0               1          7.04e3            0.00
ip6-sv-reassembly-expire-walk  "any wait"                0               0               1          8.56e3            0.00
l2-arp-term-publisher         "event wait"               0               0               1          7.04e3            0.00
l2fib-mac-age-scanner-process "event wait"               0               0               1          6.97e3            0.00
lcp-vrrp-reconcile             "any wait"                0               0             214          1.78e4            0.00
linux-cp-l2-events            "event wait"               0               0               1          7.20e3            0.00
linux-cp-native-mdb-process   "event wait"               0               0               1          1.94e4            0.00
linux-cp-netlink-process       "any wait"                0               0              42          6.10e5            0.00
linux-cp-xc-ip6                  active                 31              31               0          2.86e3            1.00
lldp-process                  "event wait"               0               0               1          1.47e5            0.00
memif-process                 "event wait"               0               0               1          1.77e4            0.00
nat-policy-dynamic-refresh-pro "any wait"                0               0               6          5.09e3            0.00
nat-policy-expire-process      "any wait"                0               0               2          4.61e4            0.00
rd-cp-process                  "any wait"                0               0               1          1.16e4            0.00
startup-config-process        "not started               1               0               1          1.21e4            0.00
statseg-collector-process      "suspended"               0               0               1          3.28e6            0.00
tap-input                        polling          20578925              31               0          7.64e7            0.00
vpe-link-state-process        "event wait"               0               0              11          1.15e4            0.00
wg-timer-manager              "event wait"               0               0               1          5.96e4            0.00

   Count                  Node                              Reason               Severity
```

```text
<VortexROS> display memory-usage vpp verbose
Memory usage
-------------------------------------------------------------------------------
Heap                 Total          Used           Free           Used%
-------------------------------------------------------------------------------
main-0               1.00 GB        95.63 MB       928.37 MB      9.3%
stat-0               128.00 MB      800.83 KB      127.21 MB      0.6%
Total                1.12 GB        96.41 MB       1.03 GB        8.4%
-------------------------------------------------------------------------------

Buffer pools
-------------------------------------------------------------------------------
Pool                 Available      Used           Cached
-------------------------------------------------------------------------------
default-numa-0       31519          2051           29
-------------------------------------------------------------------------------
API segment
  page stats: page-size 4K, total 4096, populated 67, not-populated 4029
    numa 0: 67 pages, 268k bytes
  total: 16.00M, used: 1.50M, free: 14.50M, trimmable: 14.50M
    free chunks 4 free fastbin blks 0
    max total allocated 16.00M
Stats segment
  page stats: page-size 4K, total 32767, populated 315, not-populated 32452
    numa 0: 315 pages, 1.23m bytes
  total: 128.00M, used: 803.92K, free: 127.21M, trimmable: 127.15M
    free chunks 65 free fastbin blks 0
    max total allocated 128.00M
    page stats: page-size 4K, total 262144, populated 21439, not-populated 240705
      numa 0: 21439 pages, 83.75m bytes
    total: 1.00G, used: 96.22M, free: 927.78M, trimmable: 927.76M
```

```text
<VortexROS> display dataplane cpu topological
CPU NODE SOCKET CORE ONLINE
  0    0      0    0    yes
  1    0      0    1    yes
  2    0      0    2    yes
  3    0      0    3    yes
Use CPU IDs for configuration. Same known SOCKET/CORE = SMT siblings.
```

```text
<VortexROS> display dataplane memory
NUMA memory (KiB)
  Node              Total           Free
  0               5020264        4138380

Hugepages by NUMA node
  Node     Page size      Configured        Total         Free
  0        2048kB                  -           48            7

Global hugepage pools
  Page size             Total       Free   Reserved
  2048kB                   48          7          0
```
