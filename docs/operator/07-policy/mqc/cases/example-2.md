---
nav_title: 按 TCP 端口选择 VPN 的出口
---

# 按 TCP 端口选择 VPN 的出口

## 拓扑与配置条件

![客户端经R1的Ethernet0和Ethernet1访问服务器](example-2.svg)

R1两口均为三层接口，已完成数据面激活。客户端和服务器分别位于两个网段，使用Linux终端并安装iperf3、tcpdump。以下终端网卡名均为Ethernet0，按实际系统替换；服务器接R1的Ethernet1。用独立Console操作R1。

## 完整配置

**R1**：在系统视图逐层录入以下配置，再执行`commit`和`return`。地址或VPN变化时先完成绑定，再配置接口地址。

```vortexros-config
ip vpn-instance BLUE
 ipv4-family
 ipv6-family
#
interface Ethernet0
 ipv6 enable
 ip address 192.0.2.1 255.255.255.0
 ipv6 address 2001:db8:10::1 64
#
interface Ethernet1
 ip binding vpn-instance BLUE
 ipv6 enable
 ip address 198.51.100.1 255.255.255.0
 ipv6 address 2001:db8:20::1 64
#
ip route-static vpn-instance BLUE 192.0.2.0 24 vpn-instance default 192.0.2.2
ipv6 route-static vpn-instance BLUE 2001:db8:10:: 64 vpn-instance default 2001:db8:10::2
#
traffic classifier WEB-CLASS operator and
 if-match protocol-number 6
 if-match destination-port 5201
#
traffic behavior WEB-BEHAVIOR
 redirect vpn-instance BLUE
#
traffic policy WEB-POLICY
 classifier WEB-CLASS behavior WEB-BEHAVIOR precedence 10
#
interface Ethernet0
 traffic-policy WEB-POLICY inbound
#
return
```

**客户端（Linux）**：

```sh
sudo ip link set Ethernet0 up
sudo ip address add 192.0.2.2/24 dev Ethernet0
sudo ip -6 address add 2001:db8:10::2/64 dev Ethernet0
sudo ip route replace default via 192.0.2.1
sudo ip -6 route replace default via 2001:db8:10::1
```

**服务器（Linux）**：

```sh
sudo ip link set Ethernet0 up
sudo ip address add 198.51.100.2/24 dev Ethernet0
sudo ip -6 address add 2001:db8:20::2/64 dev Ethernet0
sudo ip route replace default via 198.51.100.1
sudo ip -6 route replace default via 2001:db8:20::1
```

## 查询与业务验证

```vortexros-cli
display traffic behavior user-defined WEB-BEHAVIOR
display traffic policy user-defined WEB-POLICY
display ip routing-table vpn-instance BLUE
display ipv6 routing-table vpn-instance BLUE
```

TCP/5201 命中后进入BLUE查路，并从Ethernet1到服务器。BLUE中的跨VPN回程把回复送回客户端。未匹配端口仍查默认表，默认表没有服务器网段时不能到达。



### 对应配置的当前版本实测结果

以下是同一配置在当前签名安装系统上的实测。分类器直接匹配 TCP 协议号和目的端口，因而同时适用于 IPv4、IPv6；不是使用 IPv4 ACL 去推断 IPv6 也命中。正常查询由管理员账户直接执行。

#### 配置后

```text
<VortexROS> display traffic behavior user-defined WEB-BEHAVIOR
User Defined Behavior Information:
    Behavior: WEB-BEHAVIOR
      Description:
      Redirecting:
        redirect vpn-instance BLUE
      Runtime:
        IPv4 table-id: 1024 (available)
        IPv6 table-id: 1024 (available)
        Redirect hits: 0
        FIB misses: 0
```

#### 双栈业务后

```text
<VortexROS> display traffic behavior user-defined WEB-BEHAVIOR
User Defined Behavior Information:
    Behavior: WEB-BEHAVIOR
      Description:
      Redirecting:
        redirect vpn-instance BLUE
      Runtime:
        IPv4 table-id: 1024 (available)
        IPv6 table-id: 1024 (available)
        Redirect hits: 1872
        FIB misses: 0
```

#### 数据面恢复后

```text
<VortexROS> display traffic behavior user-defined WEB-BEHAVIOR
User Defined Behavior Information:
    Behavior: WEB-BEHAVIOR
      Description:
      Redirecting:
        redirect vpn-instance BLUE
      Runtime:
        IPv4 table-id: 1024 (available)
        IPv6 table-id: 1024 (available)
        Redirect hits: 0
        FIB misses: 0
```

```text
<VortexROS> display traffic classifier user-defined WEB-CLASS
User Defined Classifier Information:
    Classifier: WEB-CLASS
      Description:
      Operator: and
      Rule(s):
        if-match protocol-number 6
        if-match destination-port 5201
```

```text
<VortexROS> display traffic policy user-defined WEB-POLICY
User Defined Traffic Policy Information:
    Policy: WEB-POLICY
      Description:
      Step: 1
      Share-mode
      Classifier: WEB-CLASS Precedence: 10
        Behavior: WEB-BEHAVIOR
        Redirecting:
          redirect vpn-instance BLUE

      Classifier: default-class Precedence: 65535
        Behavior: be
        -none-
```

客户端分别运行：

```sh
iperf3 -c 198.51.100.2 -p 5201 -t 2 -b 5M -J
iperf3 -c 2001:db8:20::2 -p 5201 -t 2 -b 5M -J
```

| 服务器地址 | 接收端实收字节 |
| --- | ---: |
| 198.51.100.2 | 1310720 |
| 2001:db8:20::2 | 1310720 |

`Redirect hits` 从业务前的值增长。数据面恢复后，两种地址族再次建立连接并收到业务。查询实际失败时会报告错误，不以 unavailable 或零计数表示读取成功。

## 撤销与复查

在 R1 Ethernet0 视图撤销入方向绑定，提交后检查新连接：

```cfg
interface Ethernet0
 undo traffic-policy inbound
#
return
```

本例默认 VPN 没有服务器网段路由；撤销后，新建 IPv4 TCP/5201 连接失败。撤销绑定不会自动删除分类器、行为、策略或 BLUE 实例，仍可查询这些对象。删除对象时先解除引用，再删除不再使用的对象。

本页的增量与撤销片段依赖前文已创建的接口、对象和功能，按所述视图追加并提交；它们不代表空设备的完整配置文件。
