# 调整 DPDK 描述符并检查双向转发

本例在三台虚拟机之间核对调整描述符并重启前后的双栈转发。R2 使用 DPDK，R1、R3 使用 Linux 接口。通过独立 Console 操作 R2，并分别从 R1、R3 发起业务探测。

![R1 GE0/0/1 连接 R2 GE0/0/1，R2 GE0/0/2 连接 R3 GE0/0/1](queue-reset-recovery.svg)

## 配置准备

| 设备 | 接口 | IPv4 | IPv6 |
| --- | --- | --- | --- |
| R1 | GE0/0/1 | 198.18.1.2/24 | 2001:db8:1::2/64 |
| R2 | GE0/0/1 | 198.18.1.1/24 | 2001:db8:1::1/64 |
| R2 | GE0/0/2 | 198.18.2.1/24 | 2001:db8:2::1/64 |
| R3 | GE0/0/1 | 198.18.2.2/24 | 2001:db8:2::2/64 |

先按[数据面激活](../../05-vpp-startup.md)设置接口归属。R2 的两口在本例分别对应 `0000:00:10.0` 和 `0000:00:11.0`，初始收发均为单队列。PCI 地址和可用队列以实际设备为准。

## 网络配置

R1 配置本地接口，并经 R2 的 GE0/0/1 到达右侧网段。

```cfg
interface GE0/0/1
 ip address 198.18.1.2 24
 ipv6 enable
 ipv6 address 2001:db8:1::2 64
#
ip route-static 198.18.2.0 24 198.18.1.1
ipv6 route-static 2001:db8:2:: 64 2001:db8:1::1
#
return
```

R2 的两段网络均直连。

```cfg
interface GE0/0/1
 ip address 198.18.1.1 24
 ipv6 enable
 ipv6 address 2001:db8:1::1 64
#
interface GE0/0/2
 ip address 198.18.2.1 24
 ipv6 enable
 ipv6 address 2001:db8:2::1 64
#
return
```

R3 配置本地接口和返回左侧网段的路由。

```cfg
interface GE0/0/1
 ip address 198.18.2.2 24
 ipv6 enable
 ipv6 address 2001:db8:2::2 64
#
ip route-static 198.18.1.0 24 198.18.2.1
ipv6 route-static 2001:db8:1:: 64 2001:db8:2::1
#
return
```

分别提交、保存，并先从两端检查双栈连通。在 R2 将 GE0/0/1 的收发描述符改为 512。下面是系统视图中的配置片段。

```cfg
dataplane
 device 0000:00:10.0 name GE0/0/1
  descriptors rx 512 tx 512
#
```

返回系统视图执行 `commit`。再执行 `return`、`save`，确认保存后在维护窗口用 `reboot` 重启 R2。

## 复查端口与双向转发

在 R2 上执行以下命令，核对两口仍由 DPDK 管理、链路正常，保存的描述符配置与计划一致。调整描述符不改变请求的队列数。

```vortexros-cli
display saved-configuration
display dataplane interfaces
display interface brief
```

如果端口未按计划启用，从控制台核对设备支持的队列数和描述符范围。需要恢复原设置时，按变更前的记录修改，重新提交、保存并重启。R2 恢复后，从 R1 和 R3 分别发起探测。

| 设备 | IPv4 | IPv6 |
| --- | --- | --- |
| R1 | `ping -c 3 198.18.2.2` | `ping ipv6 -c 3 2001:db8:2::2` |
| R3 | `ping -c 3 198.18.1.2` | `ping ipv6 -c 3 2001:db8:1::2` |

以下保留同一拓扑早期测试中 R1 的两次 IPv4 探测结果。

```text
--- 198.18.2.2 ping statistics ---
3 packets transmitted, 2 received, 33.3333% packet loss, time 2021ms
```

```text
--- 198.18.2.2 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2026ms
```

两端抓包显示，首包到达 R2 时出接口仍在解析邻居。首次探测有丢包时，查看 ARP 或 IPv6 邻居表，待解析完成后再测。
