# 串口救援、验签与日志导出

## 拓扑与配置条件

![串口救援、验签与日志导出](offline-verification.svg)

R1 已安装当前版本，安装介质已移除，使用独立串口控制台。救援使用已保存的 Level 3 管理员口令，必须已经完成首次改密；不是免认证入口。图中右侧代表 Console 管理终端。

## 完整配置与操作

重启后，在 GRUB 选择 `VortexROS recovery (serial)`。输入管理员名称和口令。进入 `Recovery>` 后，先使用 `status` 读取实际系统软件编号，再把该编号传给 `verify-image`。示例文件名可自行选择。

```console
status
verify-image 0.1.0-dev-amd64-integrated-r21
logs r21-rescue.log
support-bundle r21-support.tar.gz
reboot
```

`logs FILE` 保存系统 journal，`support-bundle FILE` 导出镜像状态和日志元数据；两者用途不同。下面是该设备真实救援回显及恢复正常启动后的查询。

## 实测结果


### 串口救援 · R1

```text
status
Booted image  0.1.0-dev-amd64-integrated-r21
Default image 0.1.0-dev-amd64-integrated-r21
Recovery image 
  0.1.0-dev-amd64-integrated-r21  Ready: true  Successful: true
Available system storage  29878 MiB
Recovery>
```

```text
verify-image 0.1.0-dev-amd64-integrated-r21
Image 0.1.0-dev-amd64-integrated-r21 verified.
Recovery>
```

```text
logs r21-rescue.log
Journal saved to /vortexros/install/r21-rescue.log.
Recovery>
```

```text
support-bundle r21-support.tar.gz
Support bundle saved to /vortexros/install/r21-support.tar.gz.
Recovery>
```

### 操作结果 · R1

```text
$ stat -c "%a %n" /vortexros/install/r21-rescue.log /vortexros/install/r21-support.tar.gz; tar -tzf /vortexros/install/r21-support.tar.gz
600 /vortexros/install/r21-rescue.log
600 /vortexros/install/r21-support.tar.gz
system.json
journal-timeline.txt
```

```text
<VortexROS> display startup
LocalDevice:
  Configured startup system software:      0.1.0-dev-amd64-integrated-r21
  Startup system software:                 0.1.0-dev-amd64-integrated-r21
  Next startup system software:            0.1.0-dev-amd64-integrated-r21
  Backup system software:                  NULL
  Startup saved-configuration file:        /vortexros/config/qa-empty.cfg
  Next startup saved-configuration file:   /vortexros/config/qa-empty.cfg
```

```text
<VortexROS> display users
User-Intf   Delay      Type  Network Address  AuthenStatus  AuthorcmdFlag
+  1   CON 1   00:00:00   CON   -                pass          yes            Username : vortexros
```

## 撤销与注意事项

验签通过只证明所选载荷的完整性，不代表业务配置一定正确。导出文件实际权限为 0600，应经管理员处理后安全传出；不要为下载而开放整个 install 目录。正常启动后再核对 health 和业务。需要回退时，从 status 读取可用镜像，使用对应产品流程；本例没有通过破坏系统制造救援条件。
