---
nav_title: IPv4 骨干环网、双栈业务与链路切换
---

# IPv4 骨干环网、双栈业务与链路切换

## 拓扑与配置条件

![四节点 MPLS 骨干连接两个客户站点](ipv4-core-ring.svg)

| 设备 | LoopBack0 / LSR ID | 核心链路 | 客户侧或备用链路 |
| --- | --- | --- | --- |
| P1 | 1.1.1.1/32 | Ethernet0 10.0.12.1/30 | Ethernet1 192.0.2.1/24，2001:db8:1::1/64 |
| P2 | 2.2.2.2/32 | Ethernet0 10.0.12.2/30；Ethernet1 10.0.23.1/30 | 无客户 VPN |
| P3 | 3.3.3.3/32 | Ethernet0 10.0.23.2/30；Ethernet1 10.0.34.1/30 | 无客户 VPN |
| P4 | 4.4.4.4/32 | Ethernet0 10.0.34.2/30 | Ethernet1 198.51.100.1/24，2001:db8:4::1/64 |

两端客户接口属于 CUST-A；两个地址族使用 RT65000:100，RD 按 PE 和地址族区分。PE 的 LoopBack1 用于公网 6PE 业务，分别是 2001:db8:101::1/128、2001:db8:104::1/128。底层核心只有 IPv4 路由和 LDP，不依赖核心口 IPv6 地址。

各设备已完成接口准备和数据面激活。线性网络各节点至少需要两口；环网两端 PE 另需 Ethernet2。先开通 OSPF 与 LDP，再核对 MP-BGP 和两个客户地址族。别把公网 IPv6 前缀与 CUST-A 的 VPNv6 前缀混为同一张表。

P1 Ethernet2 为10.0.14.1/30，P4 Ethernet2 为10.0.14.2/30，OSPF成本1000。正常优先走三段主链路，主路中间链路失效后使用备用直连链路。

## 全部设备配置

PE 和 P 节点分别录入相应配置后执行 `commit`、`return`，再配置 CE。图中使用产品物理端口名；省略了无关的空接口段。

**P1**

```vortexros-config
#
sysname P1
#
#
mpls lsr-id 1.1.1.1
mpls
#
mpls ldp
#
interface LoopBack0
 ip address 1.1.1.1 255.255.255.255
#
interface Ethernet0
 ip address 10.0.12.1 255.255.255.252
 mpls
 mpls ldp
 ospf network-type p2p
#
interface Ethernet2
 ip address 10.0.14.1 255.255.255.252
 mpls
 mpls ldp
 ospf cost 1000
 ospf network-type p2p
#
ospf 1 router-id 1.1.1.1
 area 0.0.0.0
  network 1.1.1.1 0.0.0.0 description LSR-ID
  network 10.0.12.1 0.0.0.0 description Core
  network 10.0.14.1 0.0.0.0 description Core
#
#
interface LoopBack0
 ipv6 enable
 ipv6 address 2001:db8:1ff::1 128
#
interface LoopBack1
 ipv6 enable
 ipv6 address 2001:db8:101::1 128
#
enable vpn-instance
#
ip vpn-instance CUST-A
 ipv4-family
  route-distinguisher 65000:101
  vpn-target 65000:100 both
 ipv6-family
  route-distinguisher 65000:201
  vpn-target 65000:100 both
#
interface Ethernet1
 ip binding vpn-instance CUST-A
 ip address 192.0.2.1 255.255.255.0
 ipv6 enable
 ipv6 address 2001:db8:1::1 64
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
 ipv4-family vpnv4
  peer 4.4.4.4 enable
 #
 ipv6-family vpnv6
  peer 4.4.4.4 enable
 #
 ipv6-family unicast
  peer 4.4.4.4 enable
  peer 4.4.4.4 label-route-capability
  network 2001:db8:101::1 128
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
#
mpls lsr-id 4.4.4.4
mpls
#
mpls ldp
#
interface LoopBack0
 ip address 4.4.4.4 255.255.255.255
#
interface Ethernet0
 ip address 10.0.34.2 255.255.255.252
 mpls
 mpls ldp
 ospf network-type p2p
#
interface Ethernet2
 ip address 10.0.14.2 255.255.255.252
 mpls
 mpls ldp
 ospf cost 1000
 ospf network-type p2p
#
ospf 1 router-id 4.4.4.4
 area 0.0.0.0
  network 4.4.4.4 0.0.0.0 description LSR-ID
  network 10.0.34.2 0.0.0.0 description Core
  network 10.0.14.2 0.0.0.0 description Core
#
#
interface LoopBack0
 ipv6 enable
 ipv6 address 2001:db8:4ff::1 128
#
interface LoopBack1
 ipv6 enable
 ipv6 address 2001:db8:104::1 128
#
enable vpn-instance
#
ip vpn-instance CUST-A
 ipv4-family
  route-distinguisher 65000:104
  vpn-target 65000:100 both
 ipv6-family
  route-distinguisher 65000:204
  vpn-target 65000:100 both
#
interface Ethernet1
 ip binding vpn-instance CUST-A
 ip address 198.51.100.1 255.255.255.0
 ipv6 enable
 ipv6 address 2001:db8:4::1 64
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
 ipv4-family vpnv4
  peer 1.1.1.1 enable
 #
 ipv6-family vpnv6
  peer 1.1.1.1 enable
 #
 ipv6-family unicast
  peer 1.1.1.1 enable
  peer 1.1.1.1 label-route-capability
  network 2001:db8:104::1 128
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

**P1**

```text
<P1> display ip routing-table 4.4.4.4
Route Flags: R - relay, D - download to fib, T - nexthop VPN instance, B - black hole route
-----------------------------------------------------------------------------------------------
Routing Table : default
         Destinations : 1         Routes : 1

Destination/Mask   Proto   Pre  Cost    Flags  NextHop          Interface       VPN-Instance

      4.4.4.4/32   OSPF    10   40        D    10.0.12.2        Ethernet0       default
```

断开 P2 Ethernet1 — P3 Ethernet0，等待路由收敛后重查：

**P1**

```text
<P1> display ip routing-table 4.4.4.4
Route Flags: R - relay, D - download to fib, T - nexthop VPN instance, B - black hole route
-----------------------------------------------------------------------------------------------
Routing Table : default
         Destinations : 1         Routes : 1

Destination/Mask   Proto   Pre  Cost    Flags  NextHop          Interface       VPN-Instance

      4.4.4.4/32   OSPF    10   1010      D    10.0.14.2        Ethernet2       default
```

**P1**

```text
<P1> display mpls ldp peer
Peer ID          Address-Family  Transport Address                State         Uptime
4.4.4.4          ipv4            4.4.4.4                          OPERATIONAL   00:00:16
Total: 1
```

## 实际业务验证

| 阶段 | P1 核心下一跳 | P4 核心下一跳 | 公网6PE两向 | VPNv6两向 |
| --- | --- | --- | --- | --- |
| 主链路 | 10.0.12.2 | 10.0.34.1 | 各3/3 | 各3/3 |
| 中间断链并收敛 | 10.0.14.2 | 10.0.14.1 | 各3/3 | 各3/3 |
| 主链路恢复并收敛 | 10.0.12.2 | 10.0.34.1 | 各3/3 | 各3/3 |

**断链后的6PE**

```text
PING 2001:db8:104::1 (2001:db8:104::1) from 2001:db8:101::1 : 56 data bytes
64 bytes from 2001:db8:104::1: icmp_seq=1 ttl=62 time=10.8 ms
64 bytes from 2001:db8:104::1: icmp_seq=2 ttl=62 time=9.00 ms
64 bytes from 2001:db8:104::1: icmp_seq=3 ttl=62 time=8.33 ms

--- 2001:db8:104::1 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2002ms
rtt min/avg/max/mdev = 8.328/9.361/10.761/1.026 ms
```

**断链后的VPNv6**

```text
PING 2001:db8:4::2 (2001:db8:4::2) 56 data bytes
64 bytes from 2001:db8:4::2: icmp_seq=1 ttl=62 time=11.9 ms
64 bytes from 2001:db8:4::2: icmp_seq=2 ttl=62 time=14.0 ms
64 bytes from 2001:db8:4::2: icmp_seq=3 ttl=62 time=13.5 ms

--- 2001:db8:4::2 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2002ms
rtt min/avg/max/mdev = 11.904/13.139/13.986/0.893 ms
```

**恢复后的反向VPNv6**

```text
PING 2001:db8:1::2 (2001:db8:1::2) 56 data bytes
64 bytes from 2001:db8:1::2: icmp_seq=1 ttl=62 time=38.8 ms
64 bytes from 2001:db8:1::2: icmp_seq=2 ttl=62 time=30.6 ms
64 bytes from 2001:db8:1::2: icmp_seq=3 ttl=62 time=29.2 ms

--- 2001:db8:1::2 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2004ms
rtt min/avg/max/mdev = 29.191/32.875/38.846/4.260 ms
```

## 撤销与注意事项

先停止不再需要的业务发布，确认远端客户路由撤销，再删除客户接口、VPN和MP-BGP地址族。LDP和核心MPLS承载上层业务，应最后撤销。业务RT不匹配时，相应租户路由不能导入；不要通过修改默认表绕过VPN隔离。

撤销备用链路时，先确保主路恢复，在两端撤销 Ethernet2 对应的 OSPF 发布和 MPLS/LDP，再检查客户双栈仍可达。只删除备用链路配置，不删除客户VPN。
