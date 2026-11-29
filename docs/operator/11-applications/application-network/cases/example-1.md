---
nav_title: 创建内部双栈网络
---

# 创建内部双栈网络

## 拓扑

![两个容器接入同一台 VortexROS 的内部双栈网桥](example-1.svg)

## 配置条件

通过 `run bash` 进入 Linux 维护终端，执行 `sudo systemctl start docker`。使用运行中的原生 Docker。预先加载包含 `busybox:1.37` 的镜像。为容器选取不与设备现有网段重叠的 IPv4 和 IPv6 子网。

## 配置步骤

```sh
sudo docker network create --driver bridge --internal --ipv6 \
  --subnet 172.25.40.0/24 --subnet fd42:40::/64 example-net
sudo docker run -d --name box-a --network example-net \
  --ip 172.25.40.10 --ip6 fd42:40::10 busybox:1.37 sleep 600
sudo docker run -d --name box-b --network example-net \
  --ip 172.25.40.11 --ip6 fd42:40::11 busybox:1.37 sleep 600
```

## 验证方法与实测结果

```sh
sudo docker network inspect --format '{{.Internal}} {{.EnableIPv6}}' example-net
sudo docker exec box-a ping -c 2 172.25.40.11
sudo docker exec box-a ping6 -c 2 fd42:40::11
```

第一条命令的预期回显为 `true true`，两次 ping 应收到响应。主机防火墙控制外部访问边界。若设备默认关闭 Docker 防火墙，在要求网络隔离的部署中同时核对主机转发规则。

```sh
sudo docker stop box-a box-b
sudo docker rm box-a box-b
sudo docker network rm example-net
```

## r20 实测回显

以下是本案例在 integrated-r20 上的实际输出。Docker 使用原生命令查询，不提供 `display application` 命令。

```text
$ docker network inspect --format '{{.Internal}} {{.EnableIPv6}}' example-net
true true
```

```text
$ docker exec box-a ping -c 2 172.25.40.11
PING 172.25.40.11 (172.25.40.11): 56 data bytes
64 bytes from 172.25.40.11: seq=0 ttl=64 time=0.788 ms
64 bytes from 172.25.40.11: seq=1 ttl=64 time=0.092 ms

--- 172.25.40.11 ping statistics ---
2 packets transmitted, 2 packets received, 0% packet loss
round-trip min/avg/max = 0.092/0.440/0.788 ms
```

```text
$ docker exec box-a ping6 -c 2 fd42:40::11
PING fd42:40::11 (fd42:40::11): 56 data bytes
64 bytes from fd42:40::11: seq=0 ttl=64 time=0.127 ms
64 bytes from fd42:40::11: seq=1 ttl=64 time=0.089 ms

--- fd42:40::11 ping statistics ---
2 packets transmitted, 2 packets received, 0% packet loss
round-trip min/avg/max = 0.089/0.108/0.127 ms
```

本例在 Docker 的 `iptables` 和 `ip6tables` 均为 `false` 的默认设置下完成。`--internal` 配置可见不等于主机所有转发边界已经受控；隔离需求仍须核对主机防火墙与路由。
