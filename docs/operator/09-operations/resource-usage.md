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

示例设备虚拟机在启动后不久查询。当前和五秒利用率已有读数，一分钟、五分钟的采样窗口尚未填满。内存量和比例以当前设备为准。

```text
<VortexROS> display cpu-usage
CPU utilization statistics at 2026-11-26 20:57:44.857
System CPU use rate is : 8%
CPU utilization for five seconds: 11%   one minute: --   five minutes: --
Max CPU Usage : 26%
Max CPU Usage Stat. Time : 2026-11-26 20:57:38.857
```

```text
<VortexROS> display memory-usage
Memory utilization statistics at 2026-11-26 20:57:45.466
System Total Memory Is: 5428592 kbytes
Total Memory Used Is: 2099168 kbytes
Memory Using Percentage Is: 39%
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

以下为同一台虚拟机的历史回显。

```text
<VortexROS> display cpu-usage
CPU utilization statistics at 2026-11-29 15:38:24.053
System CPU use rate is : 30%
CPU utilization for five seconds: 30%   one minute: 27%   five minutes: 26%
Max CPU Usage : 59%
Max CPU Usage Stat. Time : 2026-11-29 15:28:38.053
---------------------------
ServiceName      UseRate
---------------------------
SYSTEM               30%
---------------------------
CPU Usage Details
---------------------------------------------------------------------
CPU        Current  FiveSec   OneMin  FiveMin     Max  MaxTime
---------------------------------------------------------------------
cpu0            8%       7%       2%       1%     68%  2026-11-29 15:28:38
cpu1            2%       4%       4%       4%    100%  2026-11-29 15:23:13
cpu2          100%     100%     100%     100%    100%  2026-11-29 15:23:15
cpu3            6%       7%       2%       1%     88%  2026-11-29 15:25:34
---------------------------------------------------------------------
```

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
 25%|                                             HHHHHHHHHHHHHHH
 20%|                                             HHHHHHHHHHHHHHH
 15%|                                             HHHHHHHHHHHHHHH
 10%|                                             HHHHHHHHHHHHHHH
  5%|                                             HHHHHHHHHHHHHHH
     ---------+---------+---------+---------+---------+---------+>
              10        20        30        40        50        60
        System CPU usage for the last 60 minutes (per minute)
```

以下节选中，节点计数表带有 `Severity` 列。只读到汇总计数时，表中仅有 `Count`、`Node` 和 `Reason`。判断丢包时要看 `Reason`，例如 `processed` 记录已处理的报文。

```text
<VortexROS> display cpu-usage vpp verbose
CPU Usage Stat. Cycle: 0.5 (Second)
-------------------------------------------------------------------------------
CPU     Thread                   Usage
-------------------------------------------------------------------------------
1       dpdk-intr                  0.0%
1       vpp_main                  12.0%
2       vpp_wk_0                 100.0%
-------------------------------------------------------------------------------
VPP Thread Average Usage : 37.3%
Host Average CPU Usage   : 26.3%

Control-plane process usage
-------------------------------------------------------------------------------
CPU     Process                  Usage
-------------------------------------------------------------------------------
-       vortexrosd                 1.3%
-------------------------------------------------------------------------------

Worker  Vector-rate
-------------------------------------------------------------------------------
0       1
-------------------------------------------------------------------------------
Workers           : 1
Vector rate       : 0
Input rate        : 0
Forwarding load   : idle

Thread 0 vpp_main (lcore 1)
Time 919.1, 10.000000 sec internal node vector rate 0.00 loops/sec 659989.98
  vector rates in 0.0000e0, out 8.7540e-3, drop 0.0000e0, punt 0.0000e0
---more---                       Name                 State         Calls          Vectors        Suspends      Packet-Clocks   Vectors/Call
Ethernet0-output                 active                  6               6               0          3.94e6            1.00
Ethernet0-tx                     active                  6               6               0          9.60e4            1.00
Ethernet1-output                 active                  2               2               0          3.72e3            1.00
Ethernet1-tx                     active                  2               2               0          9.96e4            1.00
acl-plugin-fa-cleaner-process "event wait"               0               0               7          1.56e5            0.00
acl-plugin-fa-worker-cleaner-pinterrupt wa               6               0               0          1.61e5            0.00
admin-up-down-process         "event wait"               0               0               1          1.30e5            0.00
api-rx-from-ring                "running"                0               0            4031          3.03e5            0.00
awg-timer-manager              "any wait"                0               0           90644          3.16e3            0.00
bfd-process                   "event wait"               0               0               1          9.81e4            0.00
bond-process                  "event wait"               0               0               1          4.34e5            0.00
deleted-548                   "not started               1               0               0          1.62e5            0.00
dpdk-process                   "any wait"                0               0            1356          4.26e5            0.00
fib-walk                       "any wait"                0               0             457          1.34e4            0.00
flow-report-process            "any wait"                0               0               1          9.91e4            0.00
gso-ip6                          active                  4               4               0          5.04e3            1.00
interface-output                 active                  4               4               0          2.41e4            1.00
ip-neighbor-event             "event wait"               0               0               1          9.61e4            0.00
ip4-full-reassembly-expire-wal "any wait"                0               0           18243          5.45e3            0.00
ip4-neighbor-age-process       "any wait"                0               0               2          6.04e4            0.00
ip4-sv-reassembly-expire-walk  "any wait"                0               0              92          1.03e4            0.00
ip6-dad-process                "any wait"                0               0               1          4.68e5            0.00
ip6-full-reassembly-expire-wal "any wait"                0               0           18243          9.73e3            0.00
ip6-mld-process                "any wait"                0               0             913          6.18e3            0.00
ip6-neighbor-age-process       "any wait"                0               0               2          4.92e4            0.00
ip6-ra-process                 "any wait"                0               0             913          6.37e3            0.00
ip6-rewrite-mcast                active                  6               6               0          4.81e6            1.00
ip6-rs-process                 "any wait"                0               0               1          9.80e4            0.00
ip6-sv-reassembly-expire-walk  "any wait"                0               0              92          1.46e4            0.00
---more---          l2-arp-term-publisher         "event wait"               0               0               1          9.59e4            0.00
l2fib-mac-age-scanner-process "event wait"               0               0               1          1.05e5            0.00
lcp-vrrp-reconcile             "any wait"                0               0           36461          3.38e4            0.00
linux-cp-l2-events            "event wait"               0               0               1          1.21e5            0.00
linux-cp-native-mdb-process   "event wait"               0               0               1          1.15e5            0.00
linux-cp-netlink-process       "any wait"                0               0             132          2.37e6            0.00
lldp-process                  "event wait"               0               0               1          1.47e7            0.00
memif-process                 "event wait"               0               0               1          1.20e5            0.00
nat-policy-dynamic-refresh-pro "any wait"                0               0             913          6.83e3            0.00
nat-policy-expire-process      "any wait"                0               0             183          2.32e4            0.00
rd-cp-process                  "any wait"                0               0               1          1.15e5            0.00
startup-config-process        "not started               1               0               1          1.43e5            0.00
statseg-collector-process      "suspended"               0               0              92          4.40e6            0.00
unix-cli-new-session          "event wait"               0               0               7          1.04e4            0.00
unix-cli-process-0            "not started               2               0               4          3.84e5            0.00
vpe-link-state-process        "event wait"               0               0              18          6.45e4            0.00
wg-timer-manager               "any wait"                0               0           90644          3.17e3            0.00
---------------
Thread 1 vpp_wk_0 (lcore 2)
Time 919.1, 10.000000 sec internal node vector rate 0.00 loops/sec 5210477.31
  vector rates in 4.9058e2, out 4.9049e2, drop 3.7042e-2, punt 0.0000e0
             Name                 State         Calls          Vectors        Suspends      Packet-Clocks   Vectors/Call
Ethernet0-output                 active              10877           38200               0          2.55e2            3.51
Ethernet0-tx                     active              10877           38143               0          1.55e4            3.51
Ethernet1-output                 active             213230          412671               0          2.21e2            1.94
Ethernet1-tx                     active             213230          412671               0          4.87e3            1.94
acl-plugin-fa-worker-cleaner-pinterrupt wa               6               0               0          5.62e4            0.00
arp-input                        active                  6               6               0          2.41e4            1.00
arp-reply                        active                  6               6               0          3.83e4            1.00
dpdk-input                       polling        4525514084          450843               0          1.78e6            0.00
---more---          drop                             active                 34              34               0          2.03e4            1.00
error-drop                       active                 34              34               0          6.52e3            1.00
ethernet-input                   active             224139          450903               0          4.94e2            2.01
gso-ip4                          active             223585          450807               0          1.87e2            2.02
gso-ip6                          active                 23              23               0          1.05e4            1.00
icmp6-router-solicitation        active                  2               2               0          8.35e4            1.00
interface-output                 active             223616          450838               0          1.42e2            2.02
ip4-drop                         active                  4               4               0          2.63e4            1.00
ip4-glean                        active                  4               4               0          2.65e4            1.00
ip4-input                        active             222639          450811               0          2.64e2            2.02
ip4-lookup                       active             194918          393761               0          2.23e2            2.02
ip4-rewrite                      active             223585          450807               0          2.82e2            2.02
ip4-sv-reassembly-feature        active             104366          215719               0          2.63e2            2.07
ip6-dvr-dpo                      active                  2               2               0          9.71e3            1.00
ip6-dvr-reinject                 active                  2               2               0          7.95e3            1.00
ip6-icmp-input                   active                  2               2               0          1.00e4            1.00
ip6-input                        active                 83              86               0          1.29e4            1.04
ip6-mfib-forward-lookup          active                  2               2               0          7.97e4            1.00
ip6-mfib-forward-rpf             active                  2               2               0          4.33e4            1.00
ip6-not-enabled                  active                 24              24               0          7.04e3            1.00
ip6-punt                         active                  2               2               0          1.16e5            1.00
ip6-punt-redirect                active                  2               2               0          3.58e3            1.00
ip6-receive                      active                  2               2               0          1.67e5            1.00
ip6-replicate                    active                  2               2               0          4.65e4            1.00
linux-cp-arp-phy                 active                  6               6               0          1.05e5            1.00
linux-cp-punt-l3                 active                  2               2               0          6.67e4            1.00
linux-cp-ra-phy                  active                 26              26               0          1.65e4            1.00
linux-cp-xc-ip6                  active                 57              60               0          5.92e3            1.05
lookup-ip4-dst                   active              28671           57050               0          2.77e2            1.99
mqc-input-ip4                    active              28671           57050               0          8.62e2            1.99
---more---          nat-policy-ip4-in                active              75695          158669               0          5.22e2            2.10
nat-policy-ip4-out               active             187106          366420               0          7.09e2            1.96
tap-input                        polling        4525106182              60               0          6.69e9            0.00
tap4096-output                   active                  4               4               0          2.37e3            1.00
tap4096-tx                       active                  4               4               0          3.45e5            1.00
tap4097-output                   active                  4               4               0          7.24e3            1.00
tap4097-tx                       active                  4               4               0          9.85e4            1.00

   Count                  Node                              Reason               Severity
    366420         nat-policy-ip4-out                     processed                error
    118553         nat-policy-ip4-out                    session hit               error
     55814         nat-policy-ip4-out                   static-nat hit             error
         4         nat-policy-ip4-out                  session created             error
     55328         nat-policy-ip4-out                      rule hit                error
    247867         nat-policy-ip4-out             shared parse metadata fill       error
    158669         nat-policy-ip4-in                      processed                error
    149859         nat-policy-ip4-in                     session hit               error
      4600         nat-policy-ip4-in                    static-nat hit             error
         4         nat-policy-ip4-in                   session created             error
         4         nat-policy-ip4-in                       rule hit                error
      8810         nat-policy-ip4-in              shared parse metadata fill       error
     57050           mqc-input-ip4                      MQC processed              error
     57050           mqc-input-ip4                    MQC class matched            error
        24             dpdk-input                          no error                error
         6             arp-reply             ARP request IP4 source address lear   info
         4             ip4-glean                      ARP requests sent            info
        57            Ethernet0-tx            Tx packet drops (dpdk tx failure)    error
```

```text
<VortexROS> display memory-usage
Memory utilization statistics at 2026-11-29 15:38:28.701
System Total Memory Is: 3226988 kbytes
Total Memory Used Is: 561604 kbytes
Memory Using Percentage Is: 17%
```

```text
<VortexROS> display memory-usage vpp verbose
Memory usage
-------------------------------------------------------------------------------
Heap                 Total          Used           Free           Used%
-------------------------------------------------------------------------------
main-0               1.00 GB        105.91 MB      918.09 MB      10.3%
stat-0               128.00 MB      852.14 KB      127.16 MB      0.7%
Total                1.12 GB        106.74 MB      1.02 GB        9.3%
-------------------------------------------------------------------------------
Process RSS        : 143.35 MB
Process VSZ        : 81.30 GB

Buffer pools
-------------------------------------------------------------------------------
Pool                 Available      Used           Cached
-------------------------------------------------------------------------------
default-numa-0       31541          2046           12
-------------------------------------------------------------------------------
API segment
base 0x13004b000, size 16m, locked, name 'svm data'
  page stats: page-size 4K, total 4096, populated 102, not-populated 3994
    numa 0: 102 pages, 408k bytes
  total: 16.00M, used: 1.50M, free: 14.50M, trimmable: 14.50M
    free chunks 4 free fastbin blks 0
    max total allocated 16.00M
Stats segment
base 0x7f29e4508000, size 128.00m, locked, name 'stat segment'
  page stats: page-size 4K, total 32767, populated 315, not-populated 32452
    numa 0: 315 pages, 1.23m bytes
  total: 128.00M, used: 852.14K, free: 127.16M, trimmable: 127.15M
    free chunks 70 free fastbin blks 0
---more---              max total allocated 128.00M
  base 0x7f29eff7f000, size 1g, locked, unmap-on-destroy, name 'main heap'
    page stats: page-size 4K, total 262144, populated 24074, not-populated 238070
      numa 0: 24074 pages, 94.04m bytes
    total: 1.00G, used: 106.03M, free: 917.97M, trimmable: 917.47M
```

```text
<EDGE-01> display dataplane cpu topological
CPU NODE SOCKET CORE ONLINE
  0    0      0    0    yes
  1    0      0    1    yes
  2    0      0    2    yes
  3    0      0    3    yes
Use CPU IDs for configuration. Same known SOCKET/CORE = SMT siblings.
```

```text
<EDGE-01> display dataplane memory
NUMA memory (KiB)
  Node              Total           Free
  0               3226992        2157288

Hugepages by NUMA node
  Node     Page size      Configured        Total         Free
  0        2048kB                128          128           87

Global hugepage pools
  Page size             Total       Free   Reserved
  2048kB                  128         87          0
```
