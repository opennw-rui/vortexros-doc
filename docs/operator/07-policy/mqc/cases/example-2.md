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
acl name WEB-IN advance
 rule 10 permit tcp destination-port eq 5201
#
traffic classifier WEB-CLASS operator and
 if-match acl WEB-IN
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



### 对应配置的 r20 实测结果

```text
<VortexROS> display traffic behavior user-defined WEB-BEHAVIOR
User Defined Behavior Information:
    Behavior: WEB-BEHAVIOR
      Description:
      Redirecting:
        redirect vpn-instance BLUE
      Runtime:
        VPP state: unavailable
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

```text
<VortexROS> display ip routing-table vpn-instance BLUE
Route Flags: R - relay, D - download to fib, T - nexthop VPN instance, B - black hole route
-----------------------------------------------------------------------------------------------
Routing Table : BLUE
         Destinations : 3         Routes : 3

Destination/Mask   Proto   Pre  Cost    Flags  NextHop          Interface       VPN-Instance

    192.0.2.0/24   Static  60   0         DRT  192.0.2.2        Ethernet0       default
 198.51.100.0/24   Direct  0    0         D    -                Ethernet1       BLUE
 198.51.100.1/32   Direct  0    0         D    -                Ethernet1       BLUE
```

```text
<VortexROS> display ipv6 routing-table vpn-instance BLUE
Routing Table : BLUE
         Destinations : 3         Routes : 3

Destination  : 2001:db8:10::                           PrefixLength : 64
NextHop      : 2001:db8:10::2                          Preference   : 60
Cost         : 0                                       Protocol     : Static
RelayNextHop : 2001:db8:10::2                          Flags        : DRT
Interface    : Ethernet0                               VPN-Instance : default

Destination  : 2001:db8:20::                           PrefixLength : 64
NextHop      : -                                       Preference   : 0
Cost         : 0                                       Protocol     : Direct
RelayNextHop : -                                       Flags        : D
Interface    : Ethernet1                               VPN-Instance : BLUE

Destination  : 2001:db8:20::1                          PrefixLength : 128
NextHop      : -                                       Preference   : 0
Cost         : 0                                       Protocol     : Direct
RelayNextHop : -                                       Flags        : D
Interface    : Ethernet1                               VPN-Instance : BLUE
```

```text
<VortexROS> display traffic behavior user-defined WEB-BEHAVIOR
User Defined Behavior Information:
    Behavior: WEB-BEHAVIOR
      Description:
      Redirecting:
        redirect vpn-instance BLUE
      Runtime:
        VPP state: unavailable
```

匹配的 TCP/5201 会话在接收端收到 **178782208 字节**。未匹配的 TCP/5202 无法建立连接；撤销入方向策略后，原来匹配的 TCP/5201 也无法建立连接。此时默认 VPN 没有到服务器网段的路由，因而可区分策略选路与普通路由。


## 撤销与复查

在R1的Ethernet0视图执行`undo traffic-policy inbound`，退出接口后`commit`。再次发送相同业务，核对该方向不再受该策略影响。需要删除对象时，依次解除策略关联、删除策略、行为和分类器，最后删除已无引用的ACL；不要先删仍被引用的对象。
