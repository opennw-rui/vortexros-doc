---
nav_title: 标记 TCP 流量并原位修改匹配条件
---

# 标记 TCP 流量并原位修改匹配条件

## 拓扑与配置条件

![客户端经R1的Ethernet0和Ethernet1访问服务器](example-3.svg)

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
traffic classifier WEB-MARK operator and
 if-match protocol-number 6
 if-match destination-port 12345 to 12346
#
traffic behavior SET-DSCP
 permit
 remark dscp 16
#
traffic policy MARK-IN
 classifier WEB-MARK behavior SET-DSCP precedence 20
#
interface Ethernet0
 traffic-policy MARK-IN inbound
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
display traffic classifier user-defined WEB-MARK
display traffic behavior user-defined SET-DSCP
display traffic policy user-defined MARK-IN
```

目的端口12345和12346的TCP流量在Ethernet1出口DSCP为16；使用其他端口的对照流保持原DSCP。

服务器执行`iperf3 -s -p 12345`并在接收接口抓包，客户端用`iperf3 -c 198.51.100.2 -p 12345 -t 3`创建新连接。用TCP/5201作未命中对照。

保持接口绑定，在分类器视图执行`undo if-match destination-port`和`if-match source-port 12000 to 12001`后提交。客户端使用`iperf3 --cport 12000`创建新连接，再读回分类条件及线侧DSCP。



### 对应配置的 r20 实测结果

```text
<VortexROS> display traffic classifier user-defined WEB-MARK
User Defined Classifier Information:
    Classifier: WEB-MARK
      Description:
      Operator: and
      Rule(s):
        if-match protocol-number 6
        if-match destination-port 12345 to 12346
```

```text
<VortexROS> display traffic behavior user-defined SET-DSCP
User Defined Behavior Information:
    Behavior: SET-DSCP
      Description:
      Remark:
        dscp cs2(16)
      Filter:
        permit
```

```text
<VortexROS> display traffic policy user-defined MARK-IN
User Defined Traffic Policy Information:
    Policy: MARK-IN
      Description:
      Step: 1
      Share-mode
      Classifier: WEB-MARK Precedence: 20
        Behavior: SET-DSCP
        Remark:
          dscp cs2(16)
        Filter:
          permit

      Classifier: default-class Precedence: 65535
        Behavior: be
        -none-
```


**按目的端口匹配，服务器抓包节选**：

```text
reading from file /tmp/manual-mark.pcap, link-type EN10MB (Ethernet), snapshot length 128
11:38:18.512868 IP (tos 0x40, ttl 63, id 24645, offset 0, flags [DF], proto TCP (6), length 60)
    192.0.2.2.36234 > 198.51.100.2.12345: Flags [S], cksum 0xc838 (correct), seq 2042521661, win 64240, options [mss 1460,sackOK,TS val 2957527188 ecr 0,nop,wscale 9], length 0
11:38:19.536508 IP (tos 0x40, ttl 63, id 24646, offset 0, flags [DF], proto TCP (6), length 60)
    192.0.2.2.36234 > 198.51.100.2.12345: Flags [S], cksum 0xc438 (correct), seq 2042521661, win 64240, options [mss 1460,sackOK,TS val 2957528212 ecr 0,nop,wscale 9], length 0
```

**原位修改为源端口 12000 后，服务器抓包节选**：

```text
reading from file /tmp/manual-hot.pcap, link-type EN10MB (Ethernet), snapshot length 128
11:41:14.642348 IP (tos 0x40, ttl 63, id 26747, offset 0, flags [DF], proto TCP (6), length 60)
    192.0.2.2.12000 > 198.51.100.2.12345: Flags [S], cksum 0xe865 (correct), seq 246553870, win 64240, options [mss 1460,sackOK,TS val 2223270161 ecr 0,nop,wscale 9], length 0
11:41:14.642917 IP (tos 0x40, ttl 63, id 26748, offset 0, flags [DF], proto TCP (6), length 52)
    192.0.2.2.12000 > 198.51.100.2.12345: Flags [.], cksum 0xe623 (correct), ack 1451488467, win 126, options [nop,nop,TS val 2223270161 ecr 849587576], length 0
```

**撤销策略后，服务器抓包节选**：

```text
reading from file /tmp/manual-unmarked.pcap, link-type EN10MB (Ethernet), snapshot length 128
11:41:31.819420 IP (tos 0x0, ttl 63, id 46069, offset 0, flags [DF], proto TCP (6), length 60)
    192.0.2.2.37924 > 198.51.100.2.12345: Flags [S], cksum 0x006b (correct), seq 1933005604, win 64240, options [mss 1460,sackOK,TS val 773498774 ecr 0,nop,wscale 9], length 0
11:41:31.820376 IP (tos 0x0, ttl 63, id 46070, offset 0, flags [DF], proto TCP (6), length 52)
    192.0.2.2.37924 > 198.51.100.2.12345: Flags [.], cksum 0xed74 (correct), ack 2367428536, win 126, options [nop,nop,TS val 773498775 ecr 2874272767], length 0
```

`tos 0x40` 表示 DSCP 16、ECN 0；撤销后的 `tos 0x0` 表示恢复原始标记。修改分类器时保留接口绑定，再用新的匹配条件发流，不能只看配置是否存在。


## 撤销与复查

在R1的Ethernet0视图执行`undo traffic-policy inbound`，退出接口后`commit`。再次发送相同业务，核对该方向不再受该策略影响。需要删除对象时，依次解除策略关联、删除策略、行为和分类器，最后删除已无引用的ACL；不要先删仍被引用的对象。
