# BGP 状态与 SSH 登录失败查询

## 拓扑与配置条件

![BGP 状态与 SSH 登录失败查询](bgp-ssh-audit.svg)

沿用前一案例的 192.0.2.1 / .2 直连地址与 OSPF、OSPFv3、BFD、VRRP 配置。R1 AS 64512，R2 AS 64513；SSH 由 R2 访问 R1。

## 完整配置与操作

**R1 新增**：
```cfg
bgp 64512
 router-id 192.0.2.1
 peer 192.0.2.2 as-number 64513
 ipv4-family unicast
  peer 192.0.2.2 enable
#
aaa
 local-user vortexros service-type terminal ssh
#
ssh user vortexros
ssh user vortexros authentication-type password
ssh user vortexros service-type stelnet
stelnet server enable
#
return
```
**R2 新增**：
```vortexros-config
bgp 64513
 router-id 192.0.2.2
 peer 192.0.2.1 as-number 64512
 ipv4-family unicast
  peer 192.0.2.1 enable
#
return
```
先提交，再从 R2 用原生 SSH 发起一次错误口令登录，确认 Permission denied。随后在 R1 使用专用 SSH 登录信息查询。普通服务日志用 `display logbuffer`，登录审计使用 `display ssh user vortexros login-info failed`，两者入口不同。

## 实测结果


### BGP 邻接建立 · R1

```text
<VortexROS> display logbuffer service frr last 30
20:01:00.547+00:00 INFO frr/bgp SERVICE_MESSAGE -- [M59KS-A3ZXZ] bgp_update_receive_eor: rcvd End-of-RIB for IPv4 Unicast from 192.0.2.2 in vrf default
20:00:59.497+00:00 INFO frr/bgp BGP_PEER_UP -- %ADJCHANGE: neighbor 192.0.2.2(VortexROS) in vrf default Up
20:00:52.711+00:00 INFO frr/bgp SERVICE_MESSAGE -- [GNTN9-G7K6J] BGP-LS: Module initialized for instance VRF default
19:53:44.964+00:00 NOTICE frr/bfd BFD_SESSION_STATE -- Session-Change: [mhop:no peer:fe80::5054:ff:fe56:100 local:fe80::5054:ff:fe56:0 vrf:default ifname:Ethernet0] init -> up
19:53:44.034+00:00 NOTICE frr/bfd BFD_SESSION_STATE -- Session-Change: [mhop:no peer:192.0.2.2 local:192.0.2.1 vrf:default ifname:Ethernet0] init -> up
19:53:43.074+00:00 NOTICE frr/ospfv3 OSPF_NEIGHBOR_STATE -- AdjChg: Nbr 192.0.2.2(default) on 192.0.2.2%Ethernet0: Loading -> Full (LoadingDone)
19:53:38.310+00:00 WARN frr/vrrp SERVICE_MESSAGE -- [P485H-A79BW] [CORE] [VRID 31] [IPv6] Refusing to start Virtual Router: Already running
19:53:38.310+00:00 WARN frr/vrrp SERVICE_MESSAGE -- [P485H-A79BW] [CORE] [VRID 31] [IPv4] Refusing to start Virtual Router: Already running
19:53:38.310+00:00 WARN frr/vrrp SERVICE_MESSAGE -- [P485H-A79BW] [CORE] [VRID 31] [IPv6] Refusing to start Virtual Router: Already running
19:53:38.310+00:00 WARN frr/vrrp SERVICE_MESSAGE -- [P485H-A79BW] [CORE] [VRID 31] [IPv4] Refusing to start Virtual Router: Already running
19:53:38.310+00:00 WARN frr/vrrp SERVICE_MESSAGE -- [P485H-A79BW] [CORE] [VRID 31] [IPv6] Refusing to start Virtual Router: Already running
19:53:38.310+00:00 WARN frr/vrrp SERVICE_MESSAGE -- [P485H-A79BW] [CORE] [VRID 31] [IPv4] Refusing to start Virtual Router: Already running
19:53:38.310+00:00 ERR frr/vrrp SERVICE_MESSAGE -- [G8DMY-6AMS0] [CORE] [VRID 31] [IPv6] Failed to find address to bind on vr683f47eca1a2e
19:53:38.310+00:00 WARN frr/vrrp SERVICE_MESSAGE -- [P485H-A79BW] [CORE] [VRID 31] [IPv6] Refusing to start Virtual Router: Already running
19:53:38.310+00:00 WARN frr/vrrp SERVICE_MESSAGE -- [P485H-A79BW] [CORE] [VRID 31] [IPv4] Refusing to start Virtual Router: Already running
19:53:38.308+00:00 WARN frr/vrrp SERVICE_MESSAGE -- [P485H-A79BW] [CORE] [VRID 31] [IPv6] Refusing to start Virtual Router: Already running
19:53:38.308+00:00 WARN frr/vrrp SERVICE_MESSAGE -- [P485H-A79BW] [CORE] [VRID 31] [IPv4] Refusing to start Virtual Router: Already running
19:53:38.308+00:00 WARN frr/vrrp SERVICE_MESSAGE -- [P485H-A79BW] [CORE] [VRID 31] [IPv6] Refusing to start Virtual Router: Already running
19:53:38.308+00:00 WARN frr/vrrp SERVICE_MESSAGE -- [P485H-A79BW] [CORE] [VRID 31] [IPv4] Refusing to start Virtual Router: Already running
19:53:38.305+00:00 WARN frr/vrrp SERVICE_MESSAGE -- [P485H-A79BW] [CORE] [VRID 31] [IPv6] Refusing to start Virtual Router: Already running
19:53:38.304+00:00 WARN frr/vrrp SERVICE_MESSAGE -- [P485H-A79BW] [CORE] [VRID 31] [IPv4] Refusing to start Virtual Router: Already running
19:53:38.303+00:00 WARN frr/vrrp SERVICE_MESSAGE -- [P485H-A79BW] [CORE] [VRID 31] [IPv6] Refusing to start Virtual Router: Already running
19:53:38.303+00:00 WARN frr/vrrp SERVICE_MESSAGE -- [P485H-A79BW] [CORE] [VRID 31] [IPv4] Refusing to start Virtual Router: Already running
19:53:38.302+00:00 INFO frr/zebra SERVICE_MESSAGE -- [WQ6SQ-2NQYM] Setting protodown off - interface vr683f47eca1a2e (12): reason bitfield change from 0x8 --> 0x0
19:53:38.302+00:00 INFO frr/zebra SERVICE_MESSAGE -- [WQ6SQ-2NQYM] Setting protodown off - interface vr48eee7f1f4f9f (11): reason bitfield change from 0x8 --> 0x0
19:53:38.301+00:00 INFO frr/vrrp VRRP_STATE interface=Ethernet0 vrf=default vrid=31 family=IPv6 previous=Backup state=Master -- VRRP role changed
19:53:38.301+00:00 INFO frr/vrrp SERVICE_MESSAGE -- [SN55S-ESQ86] [CORE] [VRID 31] [IPv6] Master_Down_Timer expired
19:53:38.301+00:00 INFO frr/vrrp VRRP_STATE interface=Ethernet0 vrf=default vrid=31 family=IPv4 previous=Backup state=Master -- VRRP role changed
19:53:38.301+00:00 INFO frr/vrrp SERVICE_MESSAGE -- [SN55S-ESQ86] [CORE] [VRID 31] [IPv4] Master_Down_Timer expired
19:53:36.107+00:00 WARN frr/vrrp SERVICE_MESSAGE -- [P485H-A79BW] [CORE] [VRID 31] [IPv6] Refusing to start Virtual Router: Already running
```

### SSH 登录失败 · R1

```text
<VortexROS> display ssh user vortexros login-info failed
Time                     Source           User       Method    Result  Reason
2026-11-29 20:01:13 UTC  192.0.2.2:47322  vortexros  password  failed  Password rejected
```

### 登录审计查询 · R1

```text
<VortexROS> display ssh user vortexros login-info failed
Time                     Source           User       Method    Result  Reason
2026-11-29 20:01:13 UTC  192.0.2.2:47322  vortexros  password  failed  Password rejected
```

本例的底层与其他协议完整配置见[路由、BFD 与 VRRP 日志](routing-bfd-vrrp.md)。

## 撤销与注意事项

错误口令不会进入普通日志；测试也核对了混合来源日志中没有测试口令和 SNMP community。不要将错误口令填入运维工单。BGP 会话状态和 SSH 鉴权是独立功能，日志的时间接近不表示因果关系。

配置片段保留已有管理员凭据；新账户按本页口令或公钥步骤完成后再提交，不要把缺少凭据的片段作为独立空配置加载。
