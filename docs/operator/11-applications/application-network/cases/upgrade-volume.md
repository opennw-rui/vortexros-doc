# 原生 Docker 命名卷跨系统升级与回退

## 拓扑与配置条件

![原生 Docker 命名卷跨系统升级与回退](upgrade-volume.svg)

通过独立 Console 操作 R1。业务对端与 R1 Ethernet0 直连，升级前后用双栈探测核对网络；容器本身使用 --network none，卷的持久化不依赖 NAT 或 DNS。R1 Ethernet0 为 198.19.70.1/24、2001:db8:70::1/64；对端为 .2 / ::2。

## 完整配置与操作


```vortexros-config
interface Ethernet0
 ip address 198.19.70.1 24
 ipv6 enable
 ipv6 address 2001:db8:70::1 64
#
interface LoopBack45
 ip address 198.19.45.1 32
 ipv6 enable
 ipv6 address 2001:db8:45::1 128
#
return
```
提交并保存。预先离线导入内含 `/bin/sh`、`cat` 和 `sha256sum` 的测试容器镜像，本例命名为 vros-r21-qa。Docker 默认未启动，每次启动系统后需要使用原生服务命令显式启动。

```sh
sudo systemctl start docker
sudo docker volume create r21-volume
sudo docker run --rm --network none -v r21-volume:/data vros-r21-qa /bin/sh -ec 'printf "vortexros-native-volume-r21-persistent\n" > /data/marker'
sudo docker run --rm --network none -v r21-volume:/data vros-r21-qa /bin/sh -ec 'cat /data/marker; sha256sum /data/marker'
```

按[系统升级流程](../../../../installation/software-upgrade.md)选择已校验签名的新软件，重启并确认；然后用产品命令选择前一已安装软件、重启完成手动回退。每个阶段重新显式启动 Docker 并读同一命名卷。下面还包含隔离环境通过系统启动健康失败触发自动回退后的结果；不向生产设备提供人为破坏启动的操作步骤。

## 实测结果


### 升级前 · R1

```text
<VortexROS> display startup
LocalDevice:
  Configured startup system software:      0.1.0-dev-amd64-integrated-r20
  Startup system software:                 0.1.0-dev-amd64-integrated-r20
  Next startup system software:            0.1.0-dev-amd64-integrated-r20
  Backup system software:                  NULL
  Startup saved-configuration file:        /vortexros/config/config.cfg
  Next startup saved-configuration file:   /vortexros/config/config.cfg
```

```text
<VortexROS> display health
Health state              : ready
Running/Actual generation : 4/4
Reconcile state           : in-sync
VPP API state             : disconnected
Interface dataplane owner : linux
Takeover phase            : ready
Active alarms             : 0
Foundation recovery       : ready
Routing recovery          : ready
Services recovery         : ready
```

```text
<VortexROS> run bash
vortexros-native-volume-r21-persistent
8a04ef5306587bb1e4c6bcc35636aa71095f93276745982d2759e5646816f1cc  /data/marker
```

### 升级确认后 · R1

```text
<VortexROS> display startup
LocalDevice:
  Configured startup system software:      0.1.0-dev-amd64-integrated-r21
  Startup system software:                 0.1.0-dev-amd64-integrated-r21
  Next startup system software:            0.1.0-dev-amd64-integrated-r21
  Backup system software:                  0.1.0-dev-amd64-integrated-r20
  Startup saved-configuration file:        /vortexros/config/config.cfg
  Next startup saved-configuration file:   /vortexros/config/config.cfg
```

```text
<VortexROS> display health
Health state              : ready
Running/Actual generation : 1/1
Reconcile state           : in-sync
VPP API state             : disconnected
Interface dataplane owner : linux
Takeover phase            : ready
Active alarms             : 0
Foundation recovery       : ready
Routing recovery          : ready
Services recovery         : ready
```

```text
<VortexROS> run bash
vortexros-native-volume-r21-persistent
8a04ef5306587bb1e4c6bcc35636aa71095f93276745982d2759e5646816f1cc  /data/marker
```

### 手动回退后 · R1

```text
<VortexROS> display startup
LocalDevice:
  Configured startup system software:      0.1.0-dev-amd64-integrated-r20
  Startup system software:                 0.1.0-dev-amd64-integrated-r20
  Next startup system software:            0.1.0-dev-amd64-integrated-r20
  Backup system software:                  0.1.0-dev-amd64-integrated-r21
  Startup saved-configuration file:        /vortexros/config/config.cfg
  Next startup saved-configuration file:   /vortexros/config/config.cfg
```

```text
<VortexROS> display health
Health state              : ready
Running/Actual generation : 1/1
Reconcile state           : in-sync
VPP API state             : disconnected
Interface dataplane owner : linux
Takeover phase            : ready
Active alarms             : 0
Foundation recovery       : ready
Routing recovery          : ready
Services recovery         : ready
```

```text
<VortexROS> run bash
vortexros-native-volume-r21-persistent
8a04ef5306587bb1e4c6bcc35636aa71095f93276745982d2759e5646816f1cc  /data/marker
```

### 自动回退后 · R1

```text
<VortexROS> display startup
LocalDevice:
  Configured startup system software:      0.1.0-dev-amd64-integrated-r20
  Startup system software:                 0.1.0-dev-amd64-integrated-r20
  Next startup system software:            0.1.0-dev-amd64-integrated-r20
  Backup system software:                  0.1.0-dev-amd64-integrated-r21
  Startup saved-configuration file:        /vortexros/config/config.cfg
  Next startup saved-configuration file:   /vortexros/config/config.cfg
```

```text
<VortexROS> display health
Health state              : ready
Running/Actual generation : 1/1
Reconcile state           : in-sync
VPP API state             : disconnected
Interface dataplane owner : linux
Takeover phase            : ready
Active alarms             : 0
Foundation recovery       : ready
Routing recovery          : ready
Services recovery         : ready
```

```text
<VortexROS> run bash
vortexros-native-volume-r21-persistent
8a04ef5306587bb1e4c6bcc35636aa71095f93276745982d2759e5646816f1cc  /data/marker
```

## 撤销与注意事项

四个阶段的内容与 SHA-256 相同，证明这一组未更换 Docker 版本的系统切换保留了命名卷。不能据此保证任意 Docker 大版本数据格式降级。不要把应用数据放在容器可写层或单个系统镜像的只读根中；按原生 Docker 方法管理卷和备份。测试结束后，确认数据不再需要才删除卷和临时镜像。
