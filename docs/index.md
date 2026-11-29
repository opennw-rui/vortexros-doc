# VortexROS 用户手册

本手册面向 VortexROS `v0.1.0-dev` 设备管理员，功能与命令以 integrated-r20 为准。按业务功能查看原理、完整配置、实际查询结果和撤销方法。

## 开始使用

- [从 Live ISO 安装](installation/03-install-vortexros.md)
- [首次启动与管理接入](installation/06-first-start.md)
- [提交与保存配置](operator/01-cli/configuration.md)
- [签名镜像升级](installation/software-upgrade.md)

## 按功能查找

- [安装、升级与救援](installation/index.md)
- [命令行与配置管理](operator/01-cli.md)
- [基本系统设置](operator/02-system-services.md)
- [AAA 本地认证与用户权限](operator/02-system-services/local-aaa.md)
- [SSH、STelnet 与 SCP](operator/topics/management-access.md)
- [接口](operator/interfaces.md)
- [二层交换](operator/layer2-switching.md)
- [IP 接入](operator/ip-access.md)
- [ARP 与代理 ARP](operator/03-interfaces-l2/arp.md)
- [IPv6 邻居发现](operator/03-interfaces-l2/ipv6-neighbor-discovery.md)
- [IPv6 路由通告与 SLAAC](operator/04-ip-routing/ipv6-router-advertisement.md)
- [静态路由](operator/static-routing.md)
- [动态路由](operator/05-dynamic-routing.md)
- [VRRP 网关冗余](operator/05-dynamic-routing/vrrp.md)
- [BFD 快速故障检测](operator/05-dynamic-routing/bfd.md)
- [GRE Tunnel](operator/06-tunnels/gre.md)
- [IP-in-IP Tunnel](operator/06-tunnels/ip-in-ip.md)
- [WireGuard](operator/06-tunnels/wireguard.md)
- [AmneziaWG](operator/06-tunnels/amneziawg.md)
- [静态 VXLAN](operator/06-tunnels/vxlan-static.md)
- [EVPN](operator/06-tunnels/evpn.md)
- [访问控制列表](operator/topics/traffic-access.md)
- [接口 QoS 与 TCP MSS](operator/topics/traffic-qos.md)
- [MQC 分类与流量策略](operator/07-policy/mqc.md)
- [NAT](operator/nat.md)
- [双栈控制面策略](operator/07-policy/control-plane-policy.md)
- [DHCPv4](operator/topics/dhcpv4.md)
- [DHCPv6](operator/topics/dhcpv6.md)
- [本机 DNS 解析](operator/02-system-services/dns.md)
- [NTP 时间同步](operator/02-system-services/ntp.md)
- [LLDP 链路发现](operator/08-network-services/lldp.md)
- [SNMP 监控](operator/08-network-services/snmp.md)
- [日志中心](operator/operations/logs.md)
- [运行监控与维护](operator/09-operations.md)
- [MPLS](operator/10-mpls-l3vpn.md)
- [Docker 与 Compose](operator/11-applications.md)
- [全命令参考](operator/reference/commands.md)

```{toctree}
:maxdepth: 3
:hidden:

installation/index
operator/01-cli
operator/02-system-services
operator/02-system-services/local-aaa
operator/topics/management-access
operator/interfaces
operator/layer2-switching
operator/ip-access
operator/03-interfaces-l2/arp
operator/03-interfaces-l2/ipv6-neighbor-discovery
operator/04-ip-routing/ipv6-router-advertisement
operator/static-routing
operator/05-dynamic-routing
operator/05-dynamic-routing/vrrp
operator/05-dynamic-routing/bfd
operator/06-tunnels/gre
operator/06-tunnels/ip-in-ip
operator/06-tunnels/wireguard
operator/06-tunnels/amneziawg
operator/06-tunnels/vxlan-static
operator/06-tunnels/evpn
operator/topics/traffic-access
operator/topics/traffic-qos
operator/07-policy/mqc
operator/nat
operator/07-policy/control-plane-policy
operator/topics/dhcpv4
operator/topics/dhcpv6
operator/02-system-services/dns
operator/02-system-services/ntp
operator/08-network-services/lldp
operator/08-network-services/snmp
operator/operations/logs
operator/09-operations
operator/10-mpls-l3vpn
operator/11-applications
operator/reference/commands
```
