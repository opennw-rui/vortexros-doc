---
nav_title: MPLS Uniform 与 Pipe TTL
---

# MPLS Uniform 与 Pipe TTL

## 拓扑与配置条件

![四节点 MPLS 骨干连接两个客户站点](example-2.svg)

| 设备 | LoopBack0 / LSR ID | 核心链路 | 客户侧或备用链路 |
| --- | --- | --- | --- |
| P1 | 1.1.1.1/32 | Ethernet0 10.0.12.1/30 | Ethernet1 192.0.2.1/24，2001:db8:1::1/64 |
| P2 | 2.2.2.2/32 | Ethernet0 10.0.12.2/30；Ethernet1 10.0.23.1/30 | 无客户 VPN |
| P3 | 3.3.3.3/32 | Ethernet0 10.0.23.2/30；Ethernet1 10.0.34.1/30 | 无客户 VPN |
| P4 | 4.4.4.4/32 | Ethernet0 10.0.34.2/30 | Ethernet1 198.51.100.1/24，2001:db8:4::1/64 |

两端客户接口属于 CUST-A；两个地址族使用 RT65000:100，RD 按 PE 和地址族区分。PE 的 LoopBack1 用于公网 6PE 业务，分别是 2001:db8:101::1/128、2001:db8:104::1/128。底层核心只有 IPv4 路由和 LDP，不依赖核心口 IPv6 地址。

各设备已完成接口准备和数据面激活。线性网络各节点至少需要两口；环网两端 PE 另需 Ethernet2。先开通 OSPF 与 LDP，再核对 MP-BGP 和两个客户地址族。别把公网 IPv6 前缀与 CUST-A 的 VPNv6 前缀混为同一张表。

本例只把 P1 的入口 MPLS TTL 模式改为 Pipe，P4 保持默认 Uniform。模式按各入口设备生效；不能用返回的 ICMP TTL 直接推断请求方向的标签 TTL。

## 全部设备配置

PE 和 P 节点分别录入相应配置后执行 `commit`、`return`，再配置 CE。图中使用产品物理端口名；省略了无关的空接口段。

**P1**

```vortexros-config
#
sysname P1
#
mpls lsr-id 1.1.1.1
mpls
 undo ttl propagate
#
mpls ldp
#
enable vpn-instance
#
ip vpn-instance CUST-A
 ipv4-family
  route-distinguisher 65000:101
  vpn-target 65000:100 export-extcommunity
  vpn-target 65000:100 import-extcommunity
 ipv6-family
  route-distinguisher 65000:201
  vpn-target 65000:100 export-extcommunity
  vpn-target 65000:100 import-extcommunity
#
interface Ethernet1
 ipv6 enable
 ip binding vpn-instance CUST-A
 ip address 192.0.2.1 255.255.255.0
 ipv6 address 2001:db8:1::1 64
#
interface Ethernet0
 ip address 10.0.12.1 255.255.255.252
 mpls
 mpls ldp
 ospf network-type p2p
#
interface LoopBack0
 ipv6 enable
 ip address 1.1.1.1 255.255.255.255
 ipv6 address 2001:db8:1ff::1 128
#
interface LoopBack1
 ipv6 enable
 ipv6 address 2001:db8:101::1 128
#
ospf 1 router-id 1.1.1.1
 area 0.0.0.0
  network 1.1.1.1 0.0.0.0 description LSR-ID
  network 10.0.12.1 0.0.0.0 description Core
#
bgp 65000
 router-id 1.1.1.1
 peer 4.4.4.4 as-number 65000
 peer 4.4.4.4 connect-interface LoopBack0
 peer 4.4.4.4 timer connect-retry 3
 #
 ipv4-family unicast
  undo peer 4.4.4.4 enable
 #
 ipv6-family unicast
  peer 4.4.4.4 enable
  peer 4.4.4.4 label-route-capability
  network 2001:db8:101::1 128
 #
 ipv4-family vpnv4
  peer 4.4.4.4 enable
 #
 ipv6-family vpnv6
  peer 4.4.4.4 enable
 #
 ipv4-family vpn-instance CUST-A
  import-route direct
 #
 ipv6-family vpn-instance CUST-A
  import-route direct
#
return
```

**P2**

```vortexros-config
#
sysname P2
#
mpls lsr-id 2.2.2.2
mpls
#
mpls ldp
#
interface Ethernet0
 ip address 10.0.12.2 255.255.255.252
 mpls
 mpls ldp
 ospf network-type p2p
#
interface Ethernet1
 ip address 10.0.23.1 255.255.255.252
 mpls
 mpls ldp
 ospf network-type p2p
#
interface LoopBack0
 ip address 2.2.2.2 255.255.255.255
#
ospf 1 router-id 2.2.2.2
 area 0.0.0.0
  network 10.0.12.2 0.0.0.0 description Core
  network 10.0.23.1 0.0.0.0 description Core
  network 2.2.2.2 0.0.0.0 description LSR-ID
#
return
```

**P3**

```vortexros-config
#
sysname P3
#
mpls lsr-id 3.3.3.3
mpls
#
mpls ldp
#
interface Ethernet0
 ip address 10.0.23.2 255.255.255.252
 mpls
 mpls ldp
 ospf network-type p2p
#
interface Ethernet1
 ip address 10.0.34.1 255.255.255.252
 mpls
 mpls ldp
 ospf network-type p2p
#
interface LoopBack0
 ip address 3.3.3.3 255.255.255.255
#
ospf 1 router-id 3.3.3.3
 area 0.0.0.0
  network 10.0.23.2 0.0.0.0 description Core
  network 10.0.34.1 0.0.0.0 description Core
  network 3.3.3.3 0.0.0.0 description LSR-ID
#
return
```

**P4**

```vortexros-config
#
sysname P4
#
mpls lsr-id 4.4.4.4
mpls
#
mpls ldp
#
enable vpn-instance
#
ip vpn-instance CUST-A
 ipv4-family
  route-distinguisher 65000:104
  vpn-target 65000:100 export-extcommunity
  vpn-target 65000:100 import-extcommunity
 ipv6-family
  route-distinguisher 65000:204
  vpn-target 65000:100 export-extcommunity
  vpn-target 65000:100 import-extcommunity
#
interface Ethernet1
 ipv6 enable
 ip binding vpn-instance CUST-A
 ip address 198.51.100.1 255.255.255.0
 ipv6 address 2001:db8:4::1 64
#
interface Ethernet0
 ip address 10.0.34.2 255.255.255.252
 mpls
 mpls ldp
 ospf network-type p2p
#
interface LoopBack0
 ipv6 enable
 ipv6 address 2001:db8:4ff::1 128
 ip address 4.4.4.4 255.255.255.255
#
interface LoopBack1
 ipv6 enable
 ipv6 address 2001:db8:104::1 128
#
ospf 1 router-id 4.4.4.4
 area 0.0.0.0
  network 10.0.34.2 0.0.0.0 description Core
  network 4.4.4.4 0.0.0.0 description LSR-ID
#
bgp 65000
 router-id 4.4.4.4
 peer 1.1.1.1 as-number 65000
 peer 1.1.1.1 connect-interface LoopBack0
 peer 1.1.1.1 timer connect-retry 3
 #
 ipv4-family unicast
  undo peer 1.1.1.1 enable
 #
 ipv6-family unicast
  peer 1.1.1.1 enable
  peer 1.1.1.1 label-route-capability
  network 2001:db8:104::1 128
 #
 ipv4-family vpnv4
  peer 1.1.1.1 enable
 #
 ipv6-family vpnv6
  peer 1.1.1.1 enable
 #
 ipv4-family vpn-instance CUST-A
  import-route direct
 #
 ipv6-family vpn-instance CUST-A
  import-route direct
#
return
```

**CE1（Linux 终端）**：

```sh
sudo ip link set Ethernet0 up
sudo ip address add 192.0.2.2/24 dev Ethernet0
sudo ip -6 address add 2001:db8:1::2/64 dev Ethernet0
sudo ip route replace default via 192.0.2.1
sudo ip -6 route replace default via 2001:db8:1::1
```

**CE4（Linux 终端）**：

```sh
sudo ip link set Ethernet0 up
sudo ip address add 198.51.100.2/24 dev Ethernet0
sudo ip -6 address add 2001:db8:4::2/64 dev Ethernet0
sudo ip route replace default via 198.51.100.1
sudo ip -6 route replace default via 2001:db8:4::1
```

## Display 实测结果

以下节选来自 integrated-r20 的上述业务拓扑。原始记录中的物理端口名按图整理为 EthernetX，地址、标签、计数和状态保留实测值；标签编号与邻居运行时间可能随启动顺序变化。

**P1**（节选）

```text
<P1> display current-configuration
#
sysname P1
#
mpls lsr-id 1.1.1.1
mpls
 undo ttl propagate
#
mpls ldp
#
enable vpn-instance
```

**P1**

```text
<P1> display mpls forwarding-table
Table  Incoming label      Bottom of stack  Forwarding action
-------------------------------------------------------------------------------
0      ip4-explicit-null   no               MPLS lookup
0      ip4-explicit-null   yes              IPv4 lookup
0      router-alert        no               Local delivery
0      router-alert        yes              Local delivery
0      ipv6-explicit-null  no               MPLS lookup
0      ipv6-explicit-null  yes              IPv6 lookup
0      16                  no               Pop
0      16                  yes              Pop
0      17                  no               Pop
0      17                  yes              Pop
0      18                  no               Swap to 17
0      18                  yes              Swap to 17
0      19                  no               Swap to 18
0      19                  yes              Swap to 18
0      20                  no               Swap to 19
0      20                  yes              Swap to 19
0      80                  yes              Pop, IPv4/IPv6 lookup
0      81                  yes              Pop, IPv4/IPv6 lookup
-------------------------------------------------------------------------------
Total: 18
```

## 实际业务验证

已分别核对 Pipe 和恢复 Uniform 后的转发路径属性。下面的探测只证明业务持续可达；两段回显的返回 Hop Limit 相同，不能将其写成两种模式没有区别。

**P1 Pipe**

```text
PING 2001:db8:104::1 (2001:db8:104::1) from 2001:db8:101::1 : 56 data bytes
64 bytes from 2001:db8:104::1: icmp_seq=1 ttl=62 time=34.4 ms
64 bytes from 2001:db8:104::1: icmp_seq=2 ttl=62 time=29.0 ms
64 bytes from 2001:db8:104::1: icmp_seq=3 ttl=62 time=29.2 ms

--- 2001:db8:104::1 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2002ms
rtt min/avg/max/mdev = 29.031/30.876/34.363/2.466 ms
```

**P1恢复Uniform**

```text
PING 2001:db8:104::1 (2001:db8:104::1) from 2001:db8:101::1 : 56 data bytes
64 bytes from 2001:db8:104::1: icmp_seq=1 ttl=62 time=27.7 ms
64 bytes from 2001:db8:104::1: icmp_seq=2 ttl=62 time=31.9 ms
64 bytes from 2001:db8:104::1: icmp_seq=3 ttl=62 time=25.5 ms

--- 2001:db8:104::1 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2003ms
rtt min/avg/max/mdev = 25.536/28.378/31.890/2.636 ms
```

## 撤销与注意事项

先停止不再需要的业务发布，确认远端客户路由撤销，再删除客户接口、VPN和MP-BGP地址族。LDP和核心MPLS承载上层业务，应最后撤销。业务RT不匹配时，相应租户路由不能导入；不要通过修改默认表绕过VPN隔离。

恢复默认模式时，在 P1 的 MPLS 视图执行 `ttl propagate`、退出后提交，并重查当前配置与业务；入口和出口的传播行为应分别观察。
