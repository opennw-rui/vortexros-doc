---
nav_title: 本机 DNS 解析
nav_overview: 介绍
nav_feature: true
---


(section-operator-02-system-services-dns-1)=
# 本机 DNS 解析

<span id="overview"></span>

动态 DNS 解析让设备通过主机名访问管理或网络服务。设备自身的 DNS 请求走默认路由表。

<span id="principles"></span>

(section-operator-02-system-services-dns-2)=
## 工作原理

`dns resolve` 控制设备是否向 DNS 服务器查询，出厂默认关闭。`dns server` 和 `dns server ipv6` 分别保存 IPv4 和 IPv6 服务器地址。启用解析并提交后，设备将已配置的服务器用于本机查询。`dns domain` 可为短主机名指定搜索后缀。

<span id="examples"></span>

(section-operator-02-system-services-dns-3)=
## 配置与验证

(case-conditions-02-system-services-dns)=
### 配置条件

确认至少一台 DNS 服务器在默认路由表中可达。已有服务器地址时，执行 `dns resolve` 和 `commit` 即可启用。解析已经启用时，可单独修改服务器地址并提交。

[查看配置案例](/examples/02-system-services-dns.md)，包括双栈服务器、搜索后缀和停用后的复查。

(case-verification-02-system-services-dns)=
### 通用验证

```vortexros-cli
display dns server
display dns domain
```

在 `display dns server` 中同时确认 `DNS resolution` 为 `enabled`、服务器地址正确。使用搜索后缀时检查 `display dns domain`，再从设备查询完整域名或短主机名。DNS 查询超时的话，先检查服务器的可达性。服务器返回 `NXDOMAIN` 时，核对域名和搜索后缀。

<span id="observed"></span>

(recorded-result-02-system-services-dns)=
(result-operator-02-system-services-dns)=
### 默认表 DNS 的实测结果

[双栈 DNS 与搜索后缀案例](dns/cases/example-2.md)展示同一设备使用 IPv4、IPv6 服务器的查询结果，包括短主机名和只保留 IPv6 服务器时的查询。

(r4-result-operator-02-system-services-dns)=
### 尚未启用 DNS 的实测回显

初次启动时解析状态为 `disabled`，服务器列表为空。仅添加服务器地址后，仍需启用解析。执行 `undo dns resolve` 并提交会停用解析，已配置的服务器地址和搜索后缀会保留。

```text
<VortexROS> display dns server
DNS resolution : disabled
No.   IP address
```

<span id="precautions"></span>

(section-operator-02-system-services-dns-4)=
## 注意事项

系统预装 SmartDNS Release48.5，默认不启动。管理员通过 Linux Bash 和 systemd 管理 SmartDNS，启用前先核对监听地址和端口。

系统提供 `smartdns.service`。启用前在 `/etc/smartdns/smartdns.conf` 中配置上游服务器，或确保系统已有有效 DNS 来源；仅安装程序不意味着已经具备可用的解析配置。先用 `systemctl start smartdns` 测试，确认能够实际解析后，再按需要执行 `systemctl enable smartdns`。`systemctl stop smartdns` 停止当前进程，`systemctl disable smartdns` 关闭开机启动，两者作用不同。

配置 DHCP 地址池的 DNS 选项只影响客户端。本机解析失败时，先验证默认路由表能到达 DNS 服务器。

<p data-legacy-id="id1" class="manual-previous-section" data-section-moved><a href="#overview">介绍</a></p>
<p data-legacy-id="id2" class="manual-previous-section" data-section-moved><a href="#case-conditions-02-system-services-dns">配置准备</a></p>
<p data-legacy-id="id3" class="manual-previous-section" data-section-moved><a href="#examples">配置案例</a></p>
<p data-legacy-id="id5" class="manual-previous-section" data-section-moved><a href="#case-verification-02-system-services-dns">验证配置</a></p>
<p data-legacy-id="id4" class="manual-previous-section" data-section-moved><a href="cases/example-2/">使用管理域名及搜索后缀</a></p>
