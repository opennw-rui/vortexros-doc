---
nav_title: 内侧客户端通过发布地址访问自身服务
---

# 内侧客户端通过发布地址访问自身服务

## 拓扑与配置条件

![PC-A 经 R1 访问发布地址或 R2](hairpin-published-service.svg)

R1、R2 使用当前版本和 DPDK 三层接口。PC-A 是独立 Linux 终端，Ethernet0 接 R1 Ethernet1；R1、R2 的 Ethernet0 直连。配置从独立 Console 录入。PC-A 同时运行客户端和 TCP/5201 服务端，本例请求先到 R1，再经同一个内侧端口返回 PC-A，不在 PC-A 本地直接访问服务。

## 完整配置

设备配置按 CFG 缩进逐层录入，`#` 是分节符。配置后在系统视图执行 `commit`，验证后再 `save`。

**R1**

```vortexros-config
interface Ethernet0
 ip address 198.18.10.1 24
#
interface Ethernet1
 ip address 198.18.20.1 24
#
nat-policy hairpin enable
#
nat-policy name PUBLISH
 hairpin enable
 rule 100
  destination address 198.18.10.1
  destination port 55201
  protocol tcp
  action dnat 198.18.20.100 port 5201
#
nat-policy name CLIENT-IN
#
interface Ethernet0
 nat-policy PUBLISH inbound
#
interface Ethernet1
 nat-policy CLIENT-IN inbound
#
return
```

**R2**

```vortexros-config
interface Ethernet0
 ip address 198.18.10.2 24
#
ip route-static 198.18.20.0 24 198.18.10.1
#
return
```

**PC-A**：网卡名按实际终端替换。

```sh
sudo ip link set Ethernet0 up
sudo ip address add 198.18.20.100/24 dev Ethernet0
sudo ip route replace default via 198.18.20.1
```

## 验证步骤

在 PC-A 的一个终端运行服务：

```sh
iperf3 -s -p 5201
```

在 PC-A 另一个终端访问发布地址，不要改成服务器自己的地址：

```sh
iperf3 -c 198.18.10.1 -p 55201 -t 1 -b 1M --connect-timeout 1500 -J
```

R1 两个 Hairpin 开关都应开启。内侧 Ethernet1 还要绑定 CLIENT-IN，让请求进入 NAT 处理入口；该空策略保留隐式 No-NAT，之后才查找允许回流的发布映射。回流自动使用内侧接口地址作源 PAT，避免服务器绕过 R1 直接回复客户端。

本例改变过接口地址。在使用回流前，R1 用户视图实际执行了以下刷新，再发送新连接；不把未刷新的失败当作已经成功：

```vortexros-cli
refresh nat-policy interface-pat Ethernet1
```

两种关闭对照分别进行：先在系统视图 `undo nat-policy hairpin enable` 并提交；恢复全局后，在 PUBLISH 视图 `undo hairpin enable` 并提交。每次都发起新连接。最后重新执行策略内 `hairpin enable` 并提交。

## Display 与实际业务结果

以下来自上述配置在当前版本的真实记录。iperf3 JSON 仅摘取原始 `end.sum_received` 或 `error` 字段，未把格式重排当作设备原生表格。其余查询和 Ping 保留实际值。

### 全局与策略均开启

**PC-A**

```json
{
  "end": {
    "sum_received": {
      "start": 0,
      "end": 1.00084,
      "seconds": 1.00084,
      "bytes": 131072,
      "bits_per_second": 1047695.9354142521,
      "sender": true
    }
  }
}
```

**R1**

```text
<VortexROS> display nat-policy sessions hairpin enable name PUBLISH
NAT policy sessions
Total: 2  TCP:2  UDP:0  ICMP:0  SCTP:0  Other:0
Scope: active stateful NAT translations; no-NAT and static NAT are stateless and are not listed
Session packet/byte statistics: disabled

Session 1  TCP(6) ESTABLISHED  Worker:1  Core:2  Expires:4.887s  Packets:--  Bytes:--
    Ethernet1/inbound  FIB:0 -> FIB:0  Policy:PUBLISH(1004805030)/100  Action:DNAT  Mode:hairpin
    198.18.20.100:41988 -> 198.18.10.1:55201  =>  198.18.20.1:29611 -> 198.18.20.100:5201

Session 2  TCP(6) ESTABLISHED  Worker:1  Core:2  Expires:4.887s  Packets:--  Bytes:--
    Ethernet1/inbound  FIB:0 -> FIB:0  Policy:PUBLISH(1004805030)/100  Action:DNAT  Mode:hairpin
    198.18.20.100:42004 -> 198.18.10.1:55201  =>  198.18.20.1:24258 -> 198.18.20.100:5201
```

**R1**

```text
<VortexROS> display nat-policy interfaces
Interface  Index  Inbound policy  Outbound policy
-------------------------------------------------------------------------------
Ethernet0  1      1004805030      --
Ethernet1  2      1876978584      --
-------------------------------------------------------------------------------
```

### 仅关闭全局

**PC-A**

```json
{
  "error": "unable to connect to server - server may have stopped running or use a different port, firewall issue, etc.: Connection refused"
}
```

### 仅关闭策略

**PC-A**

```json
{
  "error": "unable to connect to server - server may have stopped running or use a different port, firewall issue, etc.: Connection refused"
}
```

### 重新开启

**PC-A**

```json
{
  "end": {
    "sum_received": {
      "start": 0,
      "end": 1.000728,
      "seconds": 1.000728,
      "bytes": 131072,
      "bits_per_second": 1047813.1919962267,
      "sender": true
    }
  }
}
```

**R1**

```text
<VortexROS> display nat-policy sessions hairpin enable name PUBLISH
NAT policy sessions
Total: 2  TCP:2  UDP:0  ICMP:0  SCTP:0  Other:0
Scope: active stateful NAT translations; no-NAT and static NAT are stateless and are not listed
Session packet/byte statistics: disabled

Session 1  TCP(6) ESTABLISHED  Worker:1  Core:2  Expires:4.903s  Packets:--  Bytes:--
    Ethernet1/inbound  FIB:0 -> FIB:0  Policy:PUBLISH(1004805030)/100  Action:DNAT  Mode:hairpin
    198.18.20.100:49268 -> 198.18.10.1:55201  =>  198.18.20.1:32576 -> 198.18.20.100:5201

Session 2  TCP(6) ESTABLISHED  Worker:1  Core:2  Expires:4.902s  Packets:--  Bytes:--
    Ethernet1/inbound  FIB:0 -> FIB:0  Policy:PUBLISH(1004805030)/100  Action:DNAT  Mode:hairpin
    198.18.20.100:49274 -> 198.18.10.1:55201  =>  198.18.20.1:39818 -> 198.18.20.100:5201
```

## 撤销与注意事项

先解除两个接口的 NAT 策略绑定并提交，再删除 PUBLISH、CLIENT-IN；最后关闭全局 Hairpin。关闭开关只用新连接判断，已有会话按其正常生命周期结束。首次配置或修改内侧 IPv4 地址后核对接口 PAT 状态；本例显式刷新是实际验证步骤。
