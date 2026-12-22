# VortexROS 用户手册

本手册适用于 VortexROS `v0.1.0-dev`。首次安装使用 ISO，已安装的设备使用签名升级包。升级前请[核对启动配置](installation/software-upgrade.md)。

示例用 `GE0/0/1`、`GE0/0/2` 表示设备的前两个端口。用 `display dataplane interface mapping` 核对本机接口名，按接线替换。早期回显中的 `Ethernet0`、`Ethernet1` 依次对应示例中的这两个端口。Linux 终端命令使用终端自身的网卡名。

## 开始使用

- [从 Live ISO 安装](installation/03-install-vortexros.md)
- [首次启动与管理接入](installation/06-first-start.md)
- [提交与保存配置](operator/01-cli/configuration.md)
- [签名镜像升级](installation/software-upgrade.md)

## 配置案例

[按功能选择组网案例](examples/index.md)

## 按功能查找

- [安装、升级与救援](installation/index.md)
- [命令行与配置管理](operator/01-cli.md)
- [基本系统设置](operator/02-system-services.md)
- [本地 AAA 与用户权限](operator/02-system-services/local-aaa.md)
- [OpenSSH](operator/topics/management-access.md)
- [接口](operator/interfaces.md)
- [二层交换](operator/layer2-switching.md)
- [IP 接入](operator/ip-access.md)
- [ARP](operator/topics/arp.md)
- [IPv6](operator/topics/ipv6.md)
- [静态路由](operator/static-routing.md)
- [动态路由](operator/05-dynamic-routing.md)
- [VRRP](operator/05-dynamic-routing/vrrp.md)
- [BFD](operator/05-dynamic-routing/bfd.md)
- [IP Tunnel](operator/topics/ip-tunnel.md)
- [WireGuard](operator/06-tunnels/wireguard.md)
- [AmneziaWG](operator/06-tunnels/amneziawg.md)
- [MPLS](operator/10-mpls-l3vpn.md)
- [EVPN](operator/06-tunnels/evpn.md)
- [ACL](operator/07-policy/acl.md)
- [QOS](operator/topics/qos.md)
- [TCP MSS](operator/07-policy/tcp-mss.md)
- [MQC](operator/07-policy/mqc.md)
- [NAT](operator/07-policy/nat.md)
- [Control-Plane Policy](operator/07-policy/control-plane-policy.md)
- [DHCP](operator/topics/dhcp.md)
- [本机 DNS 解析](operator/02-system-services/dns.md)
- [NTP 时间同步](operator/02-system-services/ntp.md)
- [LLDP 邻居发现](operator/08-network-services/lldp.md)
- [SNMP 监控](operator/08-network-services/snmp.md)
- [日志中心](operator/operations/logs.md)
- [运行监控与维护](operator/09-operations.md)
- [Docker](operator/11-applications.md)
- [全命令参考](operator/reference/commands.md)

```{toctree}
:maxdepth: 4
:hidden:

examples/index
installation/index
operator/01-cli
operator/02-system-services
operator/02-system-services/local-aaa
operator/topics/management-access
operator/interfaces
operator/layer2-switching
operator/ip-access
operator/topics/arp
operator/topics/ipv6
operator/static-routing
operator/05-dynamic-routing
operator/05-dynamic-routing/vrrp
operator/05-dynamic-routing/bfd
operator/topics/ip-tunnel
operator/06-tunnels/wireguard
operator/06-tunnels/amneziawg
operator/10-mpls-l3vpn
operator/06-tunnels/evpn
operator/07-policy/acl
operator/topics/qos
operator/07-policy/tcp-mss
operator/07-policy/mqc
operator/07-policy/nat
operator/07-policy/control-plane-policy
operator/topics/dhcp
operator/02-system-services/dns
operator/02-system-services/ntp
operator/08-network-services/lldp
operator/08-network-services/snmp
operator/operations/logs
operator/09-operations
operator/11-applications
operator/reference/commands
```
