---
nav_title: 双栈静态 eBGP 路由服务器
---

# 双栈静态 eBGP 路由服务器

R2 与 R3 各与 R1 建立双栈 eBGP。R1 转发路由通告，两台客户端在同一二层网络直接转发业务。建立会话前，确认三台设备的 Ethernet0 位于同一个广播域。R2 和 R3 分别通告自己的环回前缀。

```text
                        R1 · AS 65215
                          Ethernet0
                              |
         +--------------------+--------------------+
         |              同一二层交换网络             |
      Ethernet0                                Ethernet0
      R2 · AS 65216                            R3 · AS 65217
```

| 设备 | Ethernet0 IPv4 | Ethernet0 IPv6 | 通告的环回前缀 |
| --- | --- | --- | --- |
| R1 | 198.18.215.1/24 | 2001:db8:215::1/64 | 无 |
| R2 | 198.18.215.2/24 | 2001:db8:215::2/64 | 192.0.2.215/32、2001:db8:215:1::2/128 |
| R3 | 198.18.215.3/24 | 2001:db8:215::3/64 | 192.0.2.216/32、2001:db8:215:1::3/128 |

## 配置 R1

```cfg
interface Ethernet0
 ip address 198.18.215.1 255.255.255.0
 ipv6 enable
 ipv6 address 2001:db8:215::1 64
#
bgp 65215
 router-id 198.18.215.1
 peer 198.18.215.2 as-number 65216
 peer 198.18.215.3 as-number 65217
 peer 2001:db8:215::2 as-number 65216
 peer 2001:db8:215::3 as-number 65217
 #
 ipv4-family unicast
  peer 198.18.215.2 enable
  peer 198.18.215.3 enable
  peer 198.18.215.2 route-server-client
  peer 198.18.215.3 route-server-client
 #
 ipv6-family unicast
  peer 2001:db8:215::2 enable
  peer 2001:db8:215::3 enable
  peer 2001:db8:215::2 route-server-client
  peer 2001:db8:215::3 route-server-client
 #
#
return
```

## 配置 R2

```cfg
interface Ethernet0
 ip address 198.18.215.2 255.255.255.0
 ipv6 enable
 ipv6 address 2001:db8:215::2 64
#
interface LoopBack216
 ip address 192.0.2.215 255.255.255.255
 ipv6 enable
 ipv6 address 2001:db8:215:1::2 128
#
bgp 65216
 router-id 198.18.215.2
 peer 198.18.215.1 as-number 65215
 peer 198.18.215.1 check-first-as disable
 peer 2001:db8:215::1 as-number 65215
 peer 2001:db8:215::1 check-first-as disable
 #
 ipv4-family unicast
  peer 198.18.215.1 enable
  network 192.0.2.215 32
 #
 ipv6-family unicast
  peer 2001:db8:215::1 enable
  network 2001:db8:215:1::2 128
 #
#
return
```

## 配置 R3

```cfg
interface Ethernet0
 ip address 198.18.215.3 255.255.255.0
 ipv6 enable
 ipv6 address 2001:db8:215::3 64
#
interface LoopBack217
 ip address 192.0.2.216 255.255.255.255
 ipv6 enable
 ipv6 address 2001:db8:215:1::3 128
#
bgp 65217
 router-id 198.18.215.3
 peer 198.18.215.1 as-number 65215
 peer 198.18.215.1 check-first-as disable
 peer 2001:db8:215::1 as-number 65215
 peer 2001:db8:215::1 check-first-as disable
 #
 ipv4-family unicast
  peer 198.18.215.1 enable
  network 192.0.2.216 32
 #
 ipv6-family unicast
  peer 2001:db8:215::1 enable
  network 2001:db8:215:1::3 128
 #
#
return
```

三台分别提交。使用交互 CLI 时按各自视图逐段输入，完成后执行 `commit`。

## 验证

在 R3 分别查询 R2 的 IPv4 和 IPv6 路由。实测两族的通告邻居均为 R1，AS_PATH 为 65216，下一跳均为 R2。

```text
<VortexROS> display bgp routing-table 192.0.2.215 32 verbose
BGP Local router ID is 198.18.215.3

 BGP routing table entry   : 192.0.2.215/32
 NextHop                   : 198.18.215.2
 Peer                      : 198.18.215.1
 AS Path                   : 65216
 Origin                    : IGP
 MED                       : 0

 Total Number of Routes: 1
```

```text
<VortexROS> display bgp ipv6 routing-table 2001:db8:215:1::2 128 verbose
BGP Local router ID is 198.18.215.3

 BGP routing table entry   : 2001:db8:215:1::2/128
 NextHop                   : 2001:db8:215::2
 Peer                      : 2001:db8:215::1
 AS Path                   : 65216
 Origin                    : IGP
 MED                       : 0

 Total Number of Routes: 1
```

在 R3 执行 `ping -c 3 192.0.2.215` 和 `ping ipv6 -c 3 2001:db8:215:1::2`。在 R2 对相反方向执行 `ping -c 3 192.0.2.216` 和 `ping ipv6 -c 3 2001:db8:215:1::3`。实测四次探测均为 3/3。

## 撤销

在 R1 对相应地址族下两个客户端分别执行 `undo peer PEER route-server-client`。在 R2 和 R3 的 BGP 视图执行 `undo peer PEER check-first-as`，恢复对服务器会话的默认首 AS 检查。修改服务器角色期间邻接可能短时重建。恢复普通 eBGP 后，实测 R3 路由的 AS_PATH 为 `65215 65216`。
