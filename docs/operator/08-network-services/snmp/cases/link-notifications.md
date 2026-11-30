# 接收真实接口 LinkDown 与 LinkUp 通知

## 拓扑与配置条件

![接收真实接口 LinkDown 与 LinkUp 通知](link-notifications.svg)

R1 Ethernet0 为 192.0.2.1/24，接收端 Ethernet0 为 192.0.2.2/24，接收 UDP 1162。使用独立 Console 关闭、恢复 R1 的备用 Ethernet1；Ethernet0 始终承载通知。

## 完整配置与操作


```vortexros-config
interface Ethernet0
 ip address 192.0.2.1 24
#
snmp-agent
snmp-agent sys-info version v2c
snmp-agent community read ExampleRead2026
snmp-agent protocol source-interface Ethernet0
snmp-agent trap source Ethernet0
snmp-agent target-host trap address udp-domain 192.0.2.2 udp-port 1162 params securityname ExampleRead2026 v2c
snmp-agent trap enable standard
#
return
```
接收端配置 192.0.2.2/24、启用 Ethernet0 并放行本机 UDP 1162。可使用 SNMP Trap 接收器；本例使用[可下载的接收程序](trap-receiver.go)，在管理终端编译后传到接收端：

```sh
go build -o trap-receiver trap-receiver.go
./trap-receiver 192.0.2.2
```

本例接收程序用于一次测试，最长运行五分钟；持续监控使用正式网管接收器。

R1 提交后，将 Ethernet1 `shutdown` 并提交，保持超过 60 秒，再 `undo shutdown` 并提交。当前接口通知按约 60 秒轮询观察；不能用小于轮询周期的短暂抖动断言未发送通知。

## 实测结果


### trap-configured · R1

```text
<VortexROS> display snmp-agent target-host
Address: 192.0.2.2                               Port: 1162  Version: v2c Security name: ExampleRead2026
Total: 1
```

```text
<VortexROS> display snmp-agent target-host
Address: 192.0.2.2                               Port: 1162  Version: v2c Security name: ExampleRead2026
Total: 1
```

### interface-up · R2

```text
$ cat /var/tmp/r21-traps4.txt
LISTENING 192.0.2.2:1162
FROM 192.0.2.1 bytes=175 OID=1.3.6.1.2.1.1.3.0 OID=1.3.6.1.6.3.1.1.4.1.0 value=1.3.6.1.6.3.1.1.5.3 OID=1.3.6.1.2.1.2.2.1.1.1491378284 OID=1.3.6.1.2.1.2.2.1.7.1491378284 OID=1.3.6.1.2.1.2.2.1.8.1491378284 OID=1.3.6.1.6.3.1.1.4.3.0 value=1.3.6.1.4.1.8072.3.2.10
FROM 192.0.2.1 bytes=175 OID=1.3.6.1.2.1.1.3.0 OID=1.3.6.1.6.3.1.1.4.1.0 value=1.3.6.1.6.3.1.1.5.4 OID=1.3.6.1.2.1.2.2.1.1.1491378284 OID=1.3.6.1.2.1.2.2.1.7.1491378284 OID=1.3.6.1.2.1.2.2.1.8.1491378284 OID=1.3.6.1.6.3.1.1.4.3.0 value=1.3.6.1.4.1.8072.3.2.10
```

## 撤销与注意事项

接收结果的 1.3.6.1.6.3.1.1.5.3 / .4 分别是 linkDown / linkUp；OID 和接口索引来自实际报文。计数与通知不是同一种数据。测试后删除该 target-host 和测试 community，并提交；生产环境优先使用 SNMPv3。
