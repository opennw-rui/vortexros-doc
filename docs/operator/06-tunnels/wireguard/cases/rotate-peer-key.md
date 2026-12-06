---
nav_title: 更换一个 WireGuard 对端的密钥
---

# 更换一个 WireGuard 对端的密钥

## 拓扑与配置条件

![R2 通过两条底层链路分别与 R1、R3 建立 WireGuard](rotate-peer-key.svg)

R2 有一个 Tunnel159 和两个对端。更换 R1 的密钥时，从 R2 逐个验证 R1 和 R3。请保留可分别登录 R1、R2 的管理路径，因为更新公钥前，R1 的隧道业务会短暂停止。

| 设备 | 底层接口地址 | Tunnel159 IPv4 | Tunnel159 IPv6 |
| --- | --- | --- | --- |
| R1 | Ethernet0 192.0.2.2/24 | 198.18.159.2/24 | 2001:db8:159::2/64 |
| R2 | Ethernet0 192.0.2.1/24、Ethernet1 198.51.100.1/24 | 198.18.159.1/24 | 2001:db8:159::1/64 |
| R3 | Ethernet0 198.51.100.2/24 | 198.18.159.3/24 | 2001:db8:159::3/64 |

## 完整配置

先在三台设备各自配置底层接口、profile 和 Tunnel159。录入 `privatekey auto` 后回到系统视图，通过 `display configuration candidate` 记录 Tunnel159 的 `publickey` 值。保留候选配置，接着添加对端。

**R1**

```cfg
interface Ethernet0
 ip address 192.0.2.2 255.255.255.0
#
wireguard profile QAWG159
#
interface Tunnel159
 tunnel-protocol wireguard
 privatekey auto
 source-port 51959
 wireguard-profile QAWG159
 mtu 1380
 ip address 198.18.159.2 255.255.255.0
 ipv6 enable
 ipv6 address 2001:db8:159::2 64
#
```

**R2**

```cfg
interface Ethernet0
 ip address 192.0.2.1 255.255.255.0
#
interface Ethernet1
 ip address 198.51.100.1 255.255.255.0
#
wireguard profile QAWG159
#
interface Tunnel159
 tunnel-protocol wireguard
 privatekey auto
 source-port 51959
 wireguard-profile QAWG159
 mtu 1380
 ip address 198.18.159.1 255.255.255.0
 ipv6 enable
 ipv6 address 2001:db8:159::1 64
#
```

**R3**

```cfg
interface Ethernet0
 ip address 198.51.100.2 255.255.255.0
#
wireguard profile QAWG159
#
interface Tunnel159
 tunnel-protocol wireguard
 privatekey auto
 source-port 51959
 wireguard-profile QAWG159
 mtu 1380
 ip address 198.18.159.3 255.255.255.0
 ipv6 enable
 ipv6 address 2001:db8:159::3 64
#
```

再把对应设备的实际公钥填入下列片段，替换尖括号内的占位值。每台设备提交并验证连通后，执行 `save`。

**R1**

```cfg
wireguard profile QAWG159
 peer dut
  publickey <R2-PUBLIC-KEY>
  destination 192.0.2.1 port 51959
  allowd-ip 198.18.159.1 32
  allowd-ip 2001:db8:159::1 128
  keepalive 5
#
```

**R2**

```cfg
wireguard profile QAWG159
 peer peer
  publickey <R1-PUBLIC-KEY>
  destination 192.0.2.2 port 51959
  allowd-ip 198.18.159.2 32
  allowd-ip 2001:db8:159::2 128
  keepalive 5
 #
 peer ctrl
  publickey <R3-PUBLIC-KEY>
  destination 198.51.100.2 port 51959
  allowd-ip 198.18.159.3 32
  allowd-ip 2001:db8:159::3 128
  keepalive 5
#
```

**R3**

```cfg
wireguard profile QAWG159
 peer dut
  publickey <R2-PUBLIC-KEY>
  destination 198.51.100.1 port 51959
  allowd-ip 198.18.159.1 32
  allowd-ip 2001:db8:159::1 128
  keepalive 5
#
```

## 更换 R1 密钥

1. 在 R1 的 Tunnel159 视图执行 `privatekey auto` 并提交，使用 `display wireguard interface Tunnel159` 获取新公钥。
2. 在 R2 的 `wireguard profile QAWG159` 下进入 `peer peer`，执行 `publickey` 并填入 R1 的新公钥。提交后保留 `peer ctrl` 的原配置。
3. 复查两条隧道，再保存 R1、R2 的配置。完成验证前保留可恢复的原配置。

## Display 实测结果

R2 更新公钥后查询两个对端。节选保留对端、保活间隔和允许前缀。核对实际公钥时，将 `peer` 的公钥与 R1 的 Tunnel159 公钥比较。

```text
<VortexROS> display wireguard peer QAWG159
  Peer : ctrl
    Keepalive : 5
    Allowed-IP : 198.18.159.3/32,2001:db8:159::3/128
  Peer : peer
    Keepalive : 5
    Allowed-IP : 198.18.159.2/32,2001:db8:159::2/128
```

## 实际业务验证

在 R2 分别探测两个对端的 IPv4、IPv6 隧道地址。

```vortexros-cli
ping -c 3 -t 1000 198.18.159.2
ping ipv6 -c 3 2001:db8:159::2
ping -c 3 -t 1000 198.18.159.3
ping ipv6 -c 3 2001:db8:159::3
```

| 操作阶段 | R1 的 IPv4、IPv6 | R3 的 IPv4、IPv6 |
| --- | --- | --- |
| 更换前 | 各 3/3 | 各 3/3 |
| R1 已换密钥，R2 仍配置旧公钥 | 各 0/3 | 各 3/3 |
| R2 更新了 R1 的公钥 | 各 3/3 | 各 3/3 |

需要回退时，恢复 R1 保存的原密钥配置，并将 R2 的 `peer peer` 公钥恢复到对应的旧值。复查两个对端的配置和四组探测后保存。
