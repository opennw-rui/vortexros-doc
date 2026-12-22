---
nav_title: 签名镜像升级
nav_overview: 介绍
nav_feature: true
---


(section-installation-software-upgrade-1)=
# 签名镜像升级

<span id="overview"></span>

设备可以在维护窗口试启动一份签名镜像。确认成功后，新镜像成为默认启动镜像，上一份确认镜像会保留为后备。

<span id="principles"></span>

(section-installation-software-upgrade-2)=
## 工作原理

系统先校验签名并准备目标镜像。重启后，系统根据启动和基础服务的恢复情况自动确认新镜像。确认完成后仍要核对协议邻接、接口归属和业务转发。

<span id="examples"></span>

(section-installation-software-upgrade-3)=
## 配置与验证

(section-installation-software-upgrade-4)=
### 操作流程

![设备和签名升级包 → 验签和试启动 → 确认版本和业务](software-upgrade/cases.svg)

(case-conditions-installation-software-upgrade)=
### 配置条件

准备与设备架构相符的签名升级包和独立 Console。保存已生效的配置，把升级包上传到 Level 3 管理员的 `~/install/`。下列 `IMAGE.tar` 应替换为实际文件名，可用问号和 Tab 补齐。

用 SCP 上传前，先启用对应账户和服务。导入后按受管文件名选择归档。参见{ref}`系统软件交换目录 <image-exchange-directory>`。

(license-authority-change)=
### 核对目标镜像的授权发行方

目标镜像更换设备授权发行方公钥时，按[首次安装](03-install-vortexros.md)流程从空盘安装。用新系统导出设备申请，再向新发行方取得授权。原发行方下的请求和授权文件不能用于切换后的系统。

(fixed-interface-and-cfg-check)=
### 用目标镜像核对启动配置

通过 `display current-configuration` 与 `display saved-configuration` 核对运行和启动配置，并保留完整 CFG。在使用目标签名镜像的虚拟机中，按[配置文件加载方法](../operator/01-cli/configuration-files.md)读取该 CFG，提交后核对管理登录及业务，再安排正式切换。在目标设备上用 `display dataplane interface mapping` 核对接线与[接口名称](../operator/03-interfaces-l2/physical-interfaces.md)。逐项检查物理口、子接口、VPN 绑定、策略引用和管理回程。`check system-software install/IMAGE.tar` 只校验升级包。还需单独检查 CFG 和业务。

(section-installation-software-upgrade-5)=
### 配置步骤

```vortexros-cli
save
check system-software install/IMAGE.tar
import system-software IMAGE.tar
startup system-software package IMAGE.tar
display system-software operation
display startup
```

选择设备上已导入的升级包时，`package` 后填写 `.tar` 文件名。从 HTTPS 下载时，使用 `startup system-software https://example.com/IMAGE.tar`，将示例地址换成升级包的下载地址。

准备作业完成且下次启动镜像正确后，执行 `reboot`。要在重启前取消，用 `undo startup system-software`。

(case-verification-installation-software-upgrade)=
### 验证方法

```vortexros-cli
display version
display startup
display system-software operation
display health
```

核对本次和默认启动的镜像，确认操作已完成，再测试管理连接与相关业务。若试启动未成功，通过 Console 检查设备选回的镜像与启动配置。

<span id="observed"></span>

(section-installation-software-upgrade-6)=
### 正常试启动的实测回显

示例设备导入新软件并确认后，运行、默认和下次启动均指向新软件，升级前的软件留作后备。下方镜像 ID 保留实际查询值，使用时以本机结果为准。

```text
<VortexROS> display startup
LocalDevice:
  Configured startup system software:      0.1.0-dev-rc2-r8-amd64
  Startup system software:                 0.1.0-dev-rc2-r8-amd64
  Next startup system software:            0.1.0-dev-rc2-r8-amd64
  Backup system software:                  0.1.0-dev-rc2-r7-amd64
  Startup saved-configuration file:        /vortexros/config/config.cfg
  Next startup saved-configuration file:   /vortexros/config/config.cfg
```

<span id="precautions"></span>

(section-installation-software-upgrade-7)=
## 注意事项

升级前保存配置和校验签名，并保留独立 Console。重启后核对运行、默认和后备镜像。完成升级后，可用 `delete system-software package IMAGE.tar` 删除导入的归档。已安装镜像和启动选择继续按 `display startup` 的结果管理。

<p data-legacy-id="id2" class="manual-previous-section" data-section-moved><a href="#overview">介绍</a></p>
<p data-legacy-id="id3" class="manual-previous-section" data-section-moved><a href="#case-conditions-installation-software-upgrade">配置准备</a></p>
<p data-legacy-id="id4" class="manual-previous-section" data-section-moved><a href="#examples">配置案例</a></p>
<p data-legacy-id="id5" class="manual-previous-section" data-section-moved><a href="#case-verification-installation-software-upgrade">验证配置</a></p>
