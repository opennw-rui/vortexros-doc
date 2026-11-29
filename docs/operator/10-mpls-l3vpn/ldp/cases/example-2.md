---
nav_title: 两端建立 MPLS 与 LDP 标签路径
---

# 两端建立 MPLS 与 LDP 标签路径

## 拓扑与配置条件

![R1 与 R2 的设备互联](example-2.svg)

R1 与 R2 的 Ethernet0 直连，分别以 LoopBack0 作为唯一 LSR ID，OSPF 发布环回和核心链路，LDP 在核心链路建邻。需要观察中转标签交换时，使用四节点 MPLS 业务案例。已完成[数据面激活](../../../../installation/05-vpp-startup.md)，两端使用独立 Console 管理；不要把正在使用的管理接口加入本例聚合或桥域。

## 完整配置

分别在系统视图录入以下配置，执行 `commit`、`return`，验证后再 `save`。

**R1**

```vortexros-config
mpls lsr-id 192.0.2.1
mpls
#
mpls ldp
#
interface LoopBack0
 ip address 192.0.2.1 32
#
interface Ethernet0
 ip address 198.51.100.1 30
 mpls
 mpls ldp
 ospf network-type p2p
#
ospf 1 router-id 192.0.2.1
 area 0.0.0.0
  network 192.0.2.1 0.0.0.0
  network 198.51.100.1 0.0.0.0
#
return
```

**R2**

```vortexros-config
mpls lsr-id 192.0.2.2
mpls
#
mpls ldp
#
interface LoopBack0
 ip address 192.0.2.2 32
#
interface Ethernet0
 ip address 198.51.100.2 30
 mpls
 mpls ldp
 ospf network-type p2p
#
ospf 1 router-id 192.0.2.2
 area 0.0.0.0
  network 192.0.2.2 0.0.0.0
  network 198.51.100.2 0.0.0.0
#
return
```

## Display 与业务实测结果

以下节选来自上述配置的 integrated-r20 实测。端口与地址未替换，动态计时和计数以自己的设备为准。

**R1**

```text
<VortexROS> ping -c 3 192.0.2.2
PING 192.0.2.2 (192.0.2.2) 56(84) bytes of data.
64 bytes from 192.0.2.2: icmp_seq=1 ttl=64 time=0.621 ms
64 bytes from 192.0.2.2: icmp_seq=2 ttl=64 time=0.756 ms
64 bytes from 192.0.2.2: icmp_seq=3 ttl=64 time=0.616 ms

--- 192.0.2.2 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2042ms
rtt min/avg/max/mdev = 0.616/0.664/0.756/0.064 ms
```

**R2**

```text
<VortexROS> ping -c 3 192.0.2.1
PING 192.0.2.1 (192.0.2.1) 56(84) bytes of data.
64 bytes from 192.0.2.1: icmp_seq=1 ttl=64 time=0.527 ms
64 bytes from 192.0.2.1: icmp_seq=2 ttl=64 time=0.657 ms
64 bytes from 192.0.2.1: icmp_seq=3 ttl=64 time=0.640 ms

--- 192.0.2.1 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2040ms
rtt min/avg/max/mdev = 0.527/0.608/0.657/0.057 ms
```

**R1**

```text
<VortexROS> display mpls interface
Interface  MPLS
-------------------------------------------------------------------------------
Ethernet0  enabled
-------------------------------------------------------------------------------
Total: 1
```

**R1**

```text
<VortexROS> display mpls ldp interface
Interface               Address-Family  State         Uptime       Hello/Hold  Adjacencies
Ethernet0               ipv4            ACTIVE        00:00:24         5/15             1
Total: 1
```

**R1**

```text
<VortexROS> display mpls ldp peer
Peer ID          Address-Family  Transport Address                State         Uptime
192.0.2.2        ipv4            192.0.2.2                        OPERATIONAL   00:00:05
Total: 1
```

**R1**

```text
<VortexROS> display mpls ldp binding
Address-Family  Prefix                                      Local Label  Remote Label  Peer ID          In-Use
ipv4            192.0.2.1/32                                imp-null     16            192.0.2.2        no
ipv4            192.0.2.2/32                                16           imp-null      192.0.2.2        yes
ipv4            198.51.100.0/30                             imp-null     imp-null      192.0.2.2        no
Total: 3
```

**R1**

```text
<VortexROS> display mpls lsp
In Label  Out Label  Type         Next Hop                        Interface               Distance  State
16        3          LDP          198.51.100.2                    Ethernet0               150       installed
Total: 1
```

**R1**

```text
<VortexROS> display mpls forwarding-table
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
-------------------------------------------------------------------------------
Total: 8
```

**R2**

```text
<VortexROS> display mpls interface
Interface  MPLS
-------------------------------------------------------------------------------
Ethernet0  enabled
-------------------------------------------------------------------------------
Total: 1
```

**R2**

```text
<VortexROS> display mpls ldp interface
Interface               Address-Family  State         Uptime       Hello/Hold  Adjacencies
Ethernet0               ipv4            ACTIVE        00:00:29         5/15             1
Total: 1
```

**R2**

```text
<VortexROS> display mpls ldp peer
Peer ID          Address-Family  Transport Address                State         Uptime
192.0.2.1        ipv4            192.0.2.1                        OPERATIONAL   00:00:10
Total: 1
```

**R2**

```text
<VortexROS> display mpls ldp binding
Address-Family  Prefix                                      Local Label  Remote Label  Peer ID          In-Use
ipv4            192.0.2.1/32                                16           imp-null      192.0.2.1        yes
ipv4            192.0.2.2/32                                imp-null     16            192.0.2.1        no
ipv4            198.51.100.0/30                             imp-null     imp-null      192.0.2.1        no
Total: 3
```

**R2**

```text
<VortexROS> display mpls lsp
In Label  Out Label  Type         Next Hop                        Interface               Distance  State
16        3          LDP          198.51.100.1                    Ethernet0               150       installed
Total: 1
```

**R2**

```text
<VortexROS> display mpls forwarding-table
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
-------------------------------------------------------------------------------
Total: 8
```

## 撤销与注意事项

撤销本例协议或接口功能后提交，重新查询同一邻居、路由或地址。先解除仍在引用的对象，再删除接口或 VPN。不要用进程已运行替代路由和实际业务验证。
