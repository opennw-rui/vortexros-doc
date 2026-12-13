---
nav_title: 基于 ACL 的分类、CAR 与接口绑定
---

# 基于 ACL 的分类、CAR 与接口绑定

## 拓扑与配置条件

![客户端经R1的Ethernet0和Ethernet1访问服务器](example-1.svg)

R1两口均为三层接口，已完成数据面激活。客户端和服务器分别位于两个网段，使用Linux终端并安装iperf3、tcpdump。以下终端网卡名均为Ethernet0，按实际系统替换；服务器接R1的Ethernet1。用独立Console操作R1。

## 完整配置

**R1**：在系统视图逐层录入以下配置，再执行`commit`和`return`。地址或VPN变化时先完成绑定，再配置接口地址。

```vortexros-config
interface Ethernet0
 ipv6 enable
 ip address 192.0.2.1 255.255.255.0
 ipv6 address 2001:db8:10::1 64
#
interface Ethernet1
 ipv6 enable
 ip address 198.51.100.1 255.255.255.0
 ipv6 address 2001:db8:20::1 64
#
acl name WEB-IN advance
 rule 10 permit udp destination 0.0.0.0 255.255.255.255 destination-port eq 5201
#
traffic classifier WEB-CLASS operator and
 if-match acl WEB-IN
#
traffic behavior WEB-BEHAVIOR
 car cir 10000 pir 10000 cbs 125000 pbs 125000 green pass yellow pass red discard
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
display traffic classifier user-defined WEB-CLASS
display traffic behavior user-defined WEB-BEHAVIOR
display traffic policy user-defined WEB-POLICY
```

UDP/5201 的接收速率应受到10 Mbit/s限制；TCP控制连接和其他未匹配端口不受这一条CAR限制。发送时间覆盖起始突发，比较接收端稳定区间。

服务器执行`iperf3 -s`，客户端执行`iperf3 -c 198.51.100.2 -u -b 50M -t 15`。再以低于10 Mbit/s的速率发送，并比较撤销策略后的同一方向。记录接收端速率，不能用发送速率替代。



### 实测结果

以下回显取自旧版验收。本页配置使用当前 ACL 语法，匹配范围仍是 IPv4 UDP 目的端口 5201。

```text
<VortexROS> display traffic classifier user-defined WEB-CLASS
User Defined Classifier Information:
    Classifier: WEB-CLASS
      Description:
      Operator: and
      Rule(s):
        if-match acl name WEB-IN
```

```text
<VortexROS> display traffic behavior user-defined WEB-BEHAVIOR
User Defined Behavior Information:
    Behavior: WEB-BEHAVIOR
      Description:
      Committed Access Rate:
        CIR 10000 (Kbps), PIR 10000 (Kbps), CBS 125000 (byte), PBS 125000 (byte)
        Conform Action: pass
        Yellow  Action: pass
        Exceed  Action: discard
        Color-aware: no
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
        Committed Access Rate:
          CIR 10000 (Kbps), PIR 10000 (Kbps), CBS 125000 (byte), PBS 125000 (byte)
          Conform Action: pass
          Yellow  Action: pass
          Exceed  Action: discard
          Color-aware: no

      Classifier: default-class Precedence: 65535
        Behavior: be
        -none-
```

客户端以 50 Mbit/s 发送 8 秒，接收端结果如下。数值来自接收端，未用发送速率代替。

| 条件 | 接收端平均速率 |
| --- | ---: |
| UDP/5201，命中 CAR | 9.917 Mbit/s |
| UDP/5202，未命中 | 49.993 Mbit/s |
| 撤销入方向策略后 UDP/5201 | 49.994 Mbit/s |

可复现的命令为 `iperf3 -c 198.51.100.2 -p 5201 -u -b 50M -t 8 -J`；对照服务另以 `iperf3 -s -p 5202` 监听并把客户端端口改为 5202。


## 撤销与复查

在R1的Ethernet0视图执行`undo traffic-policy inbound`，退出接口后`commit`。再次发送相同业务，核对该方向不再受该策略影响。需要删除对象时，依次解除策略关联、删除策略、行为和分类器，最后删除已无引用的ACL；不要先删仍被引用的对象。
