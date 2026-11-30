# 委派前缀池与客户端租约查询

## 拓扑与配置条件

![委派前缀池与客户端租约查询](pd-pool-query.svg)

服务端 R1 Ethernet0 2001:db8:20::1/64，客户端 R2 Ethernet0 2001:db8:20::2/64；客户端仅请求 IA_PD，并在 LoopBack123 派生地址。

## 完整配置与操作

**R1**：
```vortexros-config
enable dhcp server
#
dhcpv6 pool PD
 prefix-delegation 2001:db8:100::/56 64 life-time 120 60
#
interface Ethernet0
 ipv6 enable
 ipv6 address 2001:db8:20::1 64
 dhcpv6 server PD
#
return
```
**R2**：
```vortexros-config
interface Ethernet0
 ipv6 enable
 ipv6 address 2001:db8:20::2 64
 dhcpv6 client pd CPE-PREFIX
#
interface LoopBack123
 ipv6 enable
 ipv6 address dhcpv6-prefix CPE-PREFIX ::1/64
#
return
```
两端提交后，在客户端使用 `display dhcpv6 client prefix` 查询已取得的实际前缀，在服务器用 `display dhcpv6 pool name PD` 核对池。完整租约、主动续租和停用过程见[PD-only 客户端案例](../../dhcpv6-client/cases/pd-only-renew-shutdown.md)。

## 实测结果


### 续租阶段 · R1

```text
<VortexROS> display dhcpv6 pool name PD
Pool name  VPN-Instance  Address-prefixes  PD-prefixes  DNS  Used
PD         default       0                 1            0    -
```

## 撤销与注意事项

`PD-prefixes 1` 表示配置了一个 PD 范围，不表示只分配了一条租约。当前 Used 为 `-`，表示没有提供该统计，不能解释成 0 或成功统计的租约数。客户端的前缀状态与派生接口地址应分别查询。删除时先撤销派生地址与客户端 PD，再撤销服务端监听和地址池。
