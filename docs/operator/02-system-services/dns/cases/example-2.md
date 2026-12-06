---
nav_title: 双栈 DNS 与搜索后缀
---

# 使用管理域名及搜索后缀

## 拓扑与配置条件

![R1 的 Ethernet0 直连双栈 DNS 服务器](example-2.svg)

| 设备 | 接口 | IPv4 | IPv6 |
| --- | --- | --- | --- |
| R1 | Ethernet0 | 10.0.2.15/24 | 2001:db8:206::1/64 |
| DNS 服务器 | Linux 网卡 | 10.0.2.2/24 | 2001:db8:206::2/64 |

R1 通过默认路由表访问 DNS 服务器。使用自有服务器时，替换地址、记录和搜索后缀。案例中 `probe.qa-dns.test` 有一条 A 记录和一条 AAAA 记录。

## 完整配置

**DNS 服务器**使用 Linux 与 dnsmasq。下列命令在隔离链路上配置示例地址，并启动只回答本例域名的服务。把 `ens3` 换成接入 R1 的网卡，并确认该网卡的 53 端口可用。

```sh
sudo ip link set ens3 up
sudo ip address add 10.0.2.2/24 dev ens3
sudo ip -6 address add 2001:db8:206::2/64 dev ens3
sudo dnsmasq --keep-in-foreground --conf-file=/dev/null \
    --no-hosts --no-resolv --bind-interfaces \
    --listen-address=10.0.2.2,2001:db8:206::2 \
    --local=/qa-dns.test/ --local-ttl=90 \
    --address=/probe.qa-dns.test/192.0.2.106 \
    --address=/probe.qa-dns.test/2001:db8:106::106
```

**R1** 在系统视图配置并提交。先确认地址和解析状态，再执行 `save`。

```vortexros-config
interface Ethernet0
 ip address 10.0.2.15 255.255.255.0
 ipv6 enable
 ipv6 address 2001:db8:206::1 64
#
dns resolve
dns server 10.0.2.2
dns server ipv6 2001:db8:206::2
dns domain qa-dns.test
#
return
```

## Display 实测结果

```text
<VortexROS> display dns server
DNS resolution : enabled
No.   IP address
1     10.0.2.2
2     2001:db8:206::2

<VortexROS> display dns domain
No.   Domain-name
1     qa-dns.test
```

## 实际业务验证

在 R1 的 Linux Bash 中查询。前两条分别查询 A 和 AAAA 记录。第三条用短主机名验证搜索后缀。

```sh
dig probe.qa-dns.test A +time=2 +tries=1
dig +tcp probe.qa-dns.test AAAA +time=2 +tries=1
dig +search probe A +time=2 +tries=1
```

对应的 A、AAAA 回答和查询服务器节选如下。短名称查询返回同一条 A 记录。

```text
probe.qa-dns.test.	90	IN	A	192.0.2.106
;; SERVER: 10.0.2.2#53(10.0.2.2) (UDP)

probe.qa-dns.test.	90	IN	AAAA	2001:db8:106::106
;; SERVER: 10.0.2.2#53(10.0.2.2) (TCP)
```

查询 AAAA 记录仍可通过 IPv4 服务器。要验证向 IPv6 服务器发出查询，在系统视图临时执行 `undo dns server 10.0.2.2` 并提交，再执行第一条 `dig`。实际结果如下。

```text
probe.qa-dns.test.	90	IN	A	192.0.2.106
;; SERVER: 2001:db8:206::2#53(2001:db8:206::2) (UDP)
```

## 撤销与复查

在系统视图执行 `undo dns resolve` 并提交，停用本机 DNS 解析。下面是恢复了 IPv4 服务器地址后再停用解析的回显。

```text
<VortexROS> display dns server
DNS resolution : disabled
No.   IP address
1     2001:db8:206::2
2     10.0.2.2
```

恢复查询时执行 `dns resolve` 并提交。需要删除本例配置时，执行 `undo dns server 10.0.2.2`、`undo dns server ipv6 2001:db8:206::2` 和 `undo dns domain qa-dns.test`，提交后用两个 `display` 命令复查。
