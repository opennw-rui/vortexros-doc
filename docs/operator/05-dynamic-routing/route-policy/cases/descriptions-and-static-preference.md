# 路由描述与静态路由默认优先级

## 拓扑与配置条件

![两台设备通过 Ethernet0 互联](descriptions-and-static-preference.svg)

R1 与 R2 的 Ethernet0 使用三层模式，已完成数据面配置。两端互联地址分别为 `198.18.220.1/24`、`198.18.220.254/24` 和 `2001:db8:220::1/64`、`2001:db8:220::fe/64`。R2 提供三个 IPv4、三个 IPv6 LoopBack 地址作为探测目标。

本案例验证列表与节点的独立描述，以及缺省优先级、单条路由显式优先级的关系。描述不参与选路；创建策略本身不会影响流量，只有在协议入口引用后才生效。

## 完整业务配置

以下使用 CFG 分节；`#` 不是交互返回命令。两端分别录入并提交。优先级数值越小，优先级越高；只有比较相同目的前缀的候选路由时才有意义。

**R1**

```vortexros-config
ip ip-prefix META4 index 10 permit 203.0.113.0 24
ip ip-prefix META4 description Changed IPv4 prefix description
#
ip ipv6-prefix META6 index 10 permit 2001:db8:240:: 48
ip ipv6-prefix META6 description Customer IPv6 routes
#
route-policy META permit node 10
 description Changed customer import
 if-match ip-prefix META4
 apply local-preference 140
#
route-policy META deny node 20
 description Reject the remaining routes
#
interface Ethernet0
 ip address 198.18.220.1 255.255.255.0
 ipv6 enable
 ipv6 address 2001:db8:220::1 64
#
ip route-static default-preference 120
ipv6 route-static default-preference 130
ip route-static 203.0.113.241 255.255.255.255 198.18.220.254 preference 60
ip route-static 203.0.113.242 255.255.255.255 198.18.220.254
ip route-static 203.0.113.243 255.255.255.255 198.18.220.254 preference 60
ipv6 route-static 2001:db8:240::1 128 2001:db8:220::fe preference 60
ipv6 route-static 2001:db8:240::2 128 2001:db8:220::fe
ipv6 route-static 2001:db8:240::3 128 2001:db8:220::fe preference 60
```

**R2**

```vortexros-config
interface Ethernet0
 ip address 198.18.220.254 255.255.255.0
 ipv6 enable
 ipv6 address 2001:db8:220::fe 64
#
interface LoopBack241
 ip address 203.0.113.241 255.255.255.255
 ipv6 enable
 ipv6 address 2001:db8:240::1 128
#
interface LoopBack242
 ip address 203.0.113.242 255.255.255.255
 ipv6 enable
 ipv6 address 2001:db8:240::2 128
#
interface LoopBack243
 ip address 203.0.113.243 255.255.255.255
 ipv6 enable
 ipv6 address 2001:db8:240::3 128
```

## 默认优先级的生效顺序

| 配置时机 | IPv4 路由 | IPv6 路由 | 生效值 |
| --- | --- | --- | --- |
| 调整全局缺省前创建，不指定 preference | 203.0.113.241/32 | 2001:db8:240::1/128 | 保持原值 60 |
| 设置全局缺省后创建，不指定 preference | 203.0.113.242/32 | 2001:db8:240::2/128 | 分别为 120、130 |
| 创建时显式 preference 60 | 203.0.113.243/32 | 2001:db8:240::3/128 | 使用显式值 60 |

上面的完整 CFG 为第一种情形显式保留 `preference 60`，因此直接加载也能恢复相同结果。修改全局缺省或撤销为 60，都不会改写已经存在的路由。

## Display 实测结果

以下来自两台设备同一次验证，保留实际字段与回显。

```text
<VortexROS> display route-policy META
Route-policy : META
  permit : 10
    Description : Changed customer import
    Match clauses :
      if-match ip-prefix META4
    Apply clauses :
      apply local-preference 140
  deny : 20
    Description : Reject the remaining routes
```

```text
<VortexROS> display ip ip-prefix META4
Prefix-list META4
Permitted 1
Denied 0
Description: Changed IPv4 prefix description
        index: 10               permit  203.0.113.0/24
```

```text
<VortexROS> display ip routing-table 203.0.113.242
Route Flags: R - relay, D - download to fib, T - nexthop VPN instance, B - black hole route
-----------------------------------------------------------------------------------------------
Routing Table : default
         Destinations : 1         Routes : 1

Destination/Mask   Proto   Pre  Cost    Flags  NextHop           Interface       VPN-Instance

203.0.113.242/32   Static  120  0         DR   198.18.220.254    Ethernet0       default
```

```text
<VortexROS> display ipv6 routing-table 2001:db8:240::2
Routing Table : default
         Destinations : 1         Routes : 1

Destination  : 2001:db8:240::2                         PrefixLength : 128
NextHop      : 2001:db8:220::fe                        Preference   : 130
Cost         : 0                                       Protocol     : Static
RelayNextHop : 2001:db8:220::fe                        Flags        : DR
Interface    : Ethernet0                               VPN-Instance : default
```

## 业务验证与恢复

R1 对三个 IPv4 和三个 IPv6 目标各发送三包，均收到三包，丢包率为 0%。验证命令如下：

```vortexros-cli
ping -c 3 203.0.113.241
ping -c 3 203.0.113.242
ping -c 3 203.0.113.243
ping ipv6 -c 3 2001:db8:240::1
ping ipv6 -c 3 2001:db8:240::2
ping ipv6 -c 3 2001:db8:240::3
```

保存配置后，本次还验证了撤销描述、加载已保存配置以及重新启动控制服务后的恢复。日常使用修改后执行 `commit`，需要下次启动保留时再执行 `save`。

## 注意事项

- 节点描述只属于当前 node；前缀列表描述属于整个列表。长度为 1～80 个字符。
- `undo description` 不删除节点的匹配条件与动作；`undo ip ip-prefix META4 description` 不删除列表条目。IPv6 使用对应的 `ip ipv6-prefix`。
- `display this` 显示已提交的当前视图；未提交修改通过 `display configuration candidate merge` 查看。
- 描述不能作为策略引用名，也不会改变协议属性。静态路由组仍使用自己的模板参数。
- 本案例使用普通三层静态路由，下一跳必须真实可达；仅看到配置项不能证明转发正常。
