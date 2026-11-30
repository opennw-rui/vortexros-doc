# 直连网络的 Tracert 与 MTR

## 拓扑与配置条件

![直连网络的 Tracert 与 MTR](tracert-mtr.svg)

R1 Ethernet0 192.0.2.1/24，R2 Ethernet0 192.0.2.2/24，直连。两端都已启用接口；本例只有一跳，不把一跳结果当作多跳丢包定位。

## 完整配置与操作

**R1**：
```vortexros-config
interface Ethernet0
 ip address 192.0.2.1 24
#
return
```
**R2**：
```vortexros-config
interface Ethernet0
 ip address 192.0.2.2 24
#
return
```
分别提交后，在 R1 执行下面的只读诊断。

## 实测结果


### 连通性诊断 · R1

```text
<VortexROS> ping -c 2 192.0.2.2
PING 192.0.2.2 (192.0.2.2) 56(84) bytes of data.
64 bytes from 192.0.2.2: icmp_seq=1 ttl=64 time=3.29 ms
64 bytes from 192.0.2.2: icmp_seq=2 ttl=64 time=0.726 ms

--- 192.0.2.2 ping statistics ---
2 packets transmitted, 2 received, 0% packet loss, time 1002ms
rtt min/avg/max/mdev = 0.726/2.007/3.289/1.281 ms
```

```text
<VortexROS> tracert -m 3 -w 1 192.0.2.2
traceroute to 192.0.2.2 (192.0.2.2), 3 hops max, 60 byte packets
 1  192.0.2.2  0.671 ms  0.563 ms  0.421 ms
```

```text
<VortexROS> mtr -r -c 3 192.0.2.2
Start: 2026-11-29T19:24:28+0000
HOST: VortexROS                   Loss%   Snt   Last   Avg  Best  Wrst StDev
  1.|-- 192.0.2.2                  0.0%     3    0.8   0.8   0.8   0.8   0.0
```

## 撤销与注意事项

MTR 的中间跳无应答不一定代表业务丢包，需结合后续跳和目的端结果判断。本例限制探测次数；无需更改接口配置即可结束诊断。恢复测试地址时按实际接口逐个撤销。
