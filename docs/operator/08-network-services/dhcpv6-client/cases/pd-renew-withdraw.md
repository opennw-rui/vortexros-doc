# PD-only 自动续租与服务端撤销前缀

## 拓扑与配置条件

![DHCPv6 服务端与前缀委派客户端](pd-renew-withdraw.svg)

本例使用一个可控 DHCPv6 服务端和一台 VortexROS 客户端，GE0/0/1 直连。管理使用独立 Console。服务端委派 `2001:db8:120:100::/56`，客户端不请求 IA_NA；LoopBack123 从该前缀派生地址。正常 Reply 的有效期为 120 秒，首选期为 90 秒，T1 为 30 秒，T2 为 60 秒。撤销时，服务端在 Renew 的 Reply 中将该前缀的两种寿命均置为零。

本例通过有效期为零的回复撤销前缀。关闭服务器或断开链路时，应按已有租约的剩余有效期复查。

## 客户端完整配置

```vortexros-config
interface GE0/0/1
 ipv6 enable
 dhcpv6 client pd R15-PD
#
interface LoopBack123
 ipv6 enable
 ipv6 address dhcpv6-prefix R15-PD ::1/64
#
return
```

按 CFG 缩进录入并 `commit`。`R15-PD` 是本例前缀名称，不是软件版本。上联没有 `ipv6 address auto dhcp`，因此仅申请 IA_PD。首次获得前缀后保持运行，等待自动 Renew，不执行人工续租命令。

## 服务端配置与撤销方法

为复现相同的协议条件，可在隔离 Linux 终端使用[可控服务端脚本](pd-lease-server.py)。脚本只适用于本例单客户端网络，不作为生产 DHCPv6 服务器。示例将终端接口名统一为 Ethernet0，实际使用时替换接口名：

```sh
sudo ip link set Ethernet0 up
sudo ip -6 address add fe80::15/64 dev Ethernet0
mkdir -p /var/tmp/pd-lease
sudo python3 pd-lease-server.py /var/tmp/pd-lease
```

保持该终端运行。客户端取得前缀并完成一次自动续租后，在服务端另一终端执行：

```sh
sudo touch /var/tmp/pd-lease/withdraw
```

接下来的 Renew 收到相同 IAID、相同委派前缀且有效期为零的 Reply。正常续租与撤销的服务端真实记录如下：

```text
READY PD peer on private TAP
input=1, xid=95632a, prefix=2001:db8:120:100::/56, valid=120, ia_na=False, destination=ff02::1:2
input=3, xid=95632a, prefix=2001:db8:120:100::/56, valid=120, ia_na=False, destination=ff02::1:2
input=5, xid=95632a, prefix=2001:db8:120:100::/56, valid=120, ia_na=False, destination=fe80::15
input=5, xid=95632a, prefix=2001:db8:120:100::/56, valid=0, ia_na=False, destination=fe80::15
```

`input=5` 表示 Renew；两次 Renew 均不包含 IA_NA。第二次的 `valid=0` 是明确撤销，不是因为停止服务器而等到租约过期。

## 实测结果

下面的查询展示客户端续租前后的前缀，以及服务端撤销前缀后客户端的清理结果。

### 有效租约期间

```text
<VortexROS> display dhcpv6 client prefix
Prefix-Name  Interface  Delegated-Prefix       VPN-Instance  State
R15-PD       Ethernet0  2001:db8:120:100::/56  default       running
```

以下接口详情保留旧版格式。当前三层接口的 MTU 以字节为单位，见 `The Maximum Transmit Unit`。

```text
<VortexROS> display interface LoopBack123
LoopBack123 current state : UP
Line protocol current state : UP
Description:
Route Port,The Maximum Transmit Unit is 1500
IPv6 Address is 2001:db8:120:100::1/64
IPv6 Address is fe80::d4d1:2fff:feb4:4e1a/64 Sub
IP Sending Frames' Format is PKTFMT_ETHNT_2, Hardware address is 7283-f867-b93c
Last physical up time   : -
Last physical down time : -
Physical is Loopback
VPN-Instance Name is default
Current system time: 2026-11-28 18:30:16+00:00
Current input rate 0 bits/sec, 0 packets/sec
Current output rate 0 bits/sec, 0 packets/sec
Last 300 seconds input rate -- bits/sec, -- packets/sec
Last 300 seconds output rate -- bits/sec, -- packets/sec

Input:  0 packets, 0 bytes
  Unicast:                        -    Multicast:                      -
  Broadcast:                      -    Discard:                        0
  Total Error:                    0    CRC:                            0

Output: 0 packets, 0 bytes
  Unicast:                        -    Multicast:                      -
  Broadcast:                      -    Total Error:                    0

    Input bandwidth utilization  : --
    Output bandwidth utilization : --
```

### 收到零寿命 Reply 后

```text
<VortexROS> display dhcpv6 client prefix
Prefix-Name  Interface  Delegated-Prefix  VPN-Instance  State
R15-PD       Ethernet0  -                 default       running
```

```text
<VortexROS> display interface LoopBack123
LoopBack123 current state : UP
Line protocol current state : UP
Description:
Route Port,The Maximum Transmit Unit is 1500
IPv6 Address is fe80::d4d1:2fff:feb4:4e1a/64
IP Sending Frames' Format is PKTFMT_ETHNT_2, Hardware address is 7283-f867-b93c
Last physical up time   : -
Last physical down time : -
Physical is Loopback
VPN-Instance Name is default
Current system time: 2026-11-28 18:32:15+00:00
Current input rate 0 bits/sec, 0 packets/sec
Current output rate 0 bits/sec, 0 packets/sec
Last 300 seconds input rate -- bits/sec, -- packets/sec
Last 300 seconds output rate -- bits/sec, -- packets/sec

Input:  0 packets, 0 bytes
  Unicast:                        -    Multicast:                      -
  Broadcast:                      -    Discard:                        0
  Total Error:                    0    CRC:                            0

Output: 0 packets, 0 bytes
  Unicast:                        -    Multicast:                      -
  Broadcast:                      -    Total Error:                    0

    Input bandwidth utilization  : --
    Output bandwidth utilization : --
```

客户端的委派前缀和 LoopBack123 派生地址均消失。上联链路本地地址不属于委派地址，不应随 PD 删除。需要恢复服务时，先移除服务端撤销标记，再按现有客户端操作重新申请；不要通过残留静态地址模拟恢复。

## 注意事项

多 IA 申请可能部分成功，不能用某个 IA 的失败直接覆盖其他 IA 的有效结果。本例专门覆盖仅 IA_PD 的自动续租和零寿命撤销；普通地址租约、客户端主动停用和中继分别参见对应案例。
