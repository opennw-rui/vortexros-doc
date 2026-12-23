# VortexROS 全命令参考

本页列出当前版本实际提供的CLI。每条命令路径只出现一次；同一命令在不同视图中的合法写法会合并展示。配置命令先保存在当前登录会话中，执行 `commit` 成功后生效；显示命令不会改变设备配置。

本参考包含 **1289** 条规范命令路径。

## 阅读说明

- `视图`表示命令可以在哪些 CLI 视图中使用；`任意允许视图`表示命令可在多个合法视图中使用。
- 受管 SSH 用户按本地 AAA 角色访问 CLI，独立 Linux 救援入口使用 UID 0。
- `CLI 帮助`保留设备实际的 `?` 提示文字。
- 完整配置步骤、输出样例和故障处理请进入对应配置指南章节。

## CLI、Candidate 与配置管理

### `commit`

- 类别：即时运维命令
- 执行效果：检查并应用当前登录会话中尚未提交的配置。
- 视图：`任意允许视图`
- CLI 帮助：validate and apply the current session configuration
- 合法语法：

  ```text
  commit
  ```

### `commit check`

- 类别：即时运维命令
- 执行效果：立即执行受权限控制的运维动作，不写入配置。
- 视图：`任意允许视图`
- CLI 帮助：validate the merged candidate without applying or saving it
- 合法语法：

  ```text
  commit check
  ```

### `end`

- 类别：视图导航命令
- 执行效果：返回系统/用户视图；若存在未提交配置则按交互提示处理。
- 视图：`任意允许视图`
- CLI 帮助：return to the user view
- 合法语法：

  ```text
  end
  ```

### `export configuration`

- 类别：配置文件/恢复命令
- 执行效果：把已提交配置导出到指定文件，不改变设备状态。
- 视图：`用户视图`
- CLI 帮助：export protected committed configuration in CLI language
- 合法语法：

  ```text
  export configuration FILE
  ```

### `import configuration`

- 类别：即时运维命令
- 执行效果：立即执行受权限控制的运维动作，不写入配置。
- 视图：`用户视图`
- CLI 帮助：import a CFG from the current user's config inbox
- 合法语法：

  ```text
  import configuration FILE [sha256 HEX]
  ```

### `load configuration`

- 类别：Candidate管理命令
- 执行效果：检查配置文件并载入当前会话；执行 commit 前不会改变设备当前配置。
- 视图：`用户视图`
- CLI 帮助：load a managed configuration into candidate
- 合法语法：

  ```text
  load configuration FILE
  ```

### `quit`

- 类别：视图导航命令
- 执行效果：退出当前视图或用户会话；不会进入Linux shell。
- 视图：`任意允许视图`
- CLI 帮助：return to the previous view
- 合法语法：

  ```text
  quit
  ```

### `refresh configuration candidate`

- 类别：Candidate管理命令
- 执行效果：在保留本会话修改的前提下同步其他会话已经提交的配置；发生冲突时提示具体对象。
- 视图：`任意允许视图`
- CLI 帮助：rebase the private candidate onto the latest running configuration
- 合法语法：

  ```text
  refresh configuration candidate
  ```

### `refresh nat-policy interface-pat`

- 类别：即时运维命令
- 执行效果：立即执行受权限控制的运维动作，不写入配置。
- 视图：`任意允许视图`
- CLI 帮助：refresh dynamic PAT state after an interface address change
- 合法语法：

  ```text
  refresh nat-policy interface-pat INTERFACE
  ```

### `restore factory-configuration`

- 类别：配置文件/恢复命令
- 执行效果：确认后恢复出厂配置并重启相关网络服务；业务和管理连接可能中断。
- 视图：`用户视图`、`系统视图`
- CLI 帮助：erase running and saved configuration, reset managed services, and return the dataplane to Linux
- 合法语法：

  ```text
  restore factory-configuration
  ```

### `return`

- 类别：视图导航命令
- 执行效果：返回系统/用户视图；若存在未提交配置则按交互提示处理。
- 视图：`任意允许视图`
- CLI 帮助：return to the user view
- 合法语法：

  ```text
  return
  ```

### `save`

- 类别：配置文件/恢复命令
- 执行效果：将已经提交并生效的配置保存为下次启动配置，不包含其他会话尚未提交的修改。
- 视图：`用户视图`
- CLI 帮助：render the committed running configuration to a .cfg file
- 合法语法：

  ```text
  save [FILE.cfg]
  ```

### `startup saved-configuration`

- 类别：配置文件/恢复命令
- 执行效果：选择设备下次启动时读取的配置文件，不改变当前运行配置。
- 视图：`用户视图`
- CLI 帮助：select a .cfg file as the next startup configuration
- 合法语法：

  ```text
  startup saved-configuration FILE.cfg
  ```

### `startup system-software`

- 类别：即时运维命令
- 执行效果：立即执行受权限控制的运维动作，不写入配置。
- 视图：`用户视图`
- CLI 帮助：Select the software for the next startup
- 合法语法：

  ```text
  startup system-software { package NAME | HTTPS-URL | installed IMAGE-ID | backup } [discard-unsaved-aaa]
  ```

### `system-view`

- 类别：视图导航命令
- 执行效果：进入系统视图，本命令本身不修改配置。
- 视图：`用户视图`
- CLI 帮助：enter the system view
- 合法语法：

  ```text
  system-view
  ```

### `undo startup system-software`

- 类别：即时运维命令
- 执行效果：立即执行受权限控制的运维动作，不写入配置。
- 视图：`用户视图`
- CLI 帮助：Cancel the pending startup software selection
- 合法语法：

  ```text
  undo startup system-software
  ```

## 系统、健康与服务

### `aaa`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：Enter the local AAA configuration view
- 合法语法：

  ```text
  aaa
  ```

### `clock timezone`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`用户视图`、`系统视图`
- CLI 帮助：Set the system time zone
- 合法语法：

  ```text
  clock timezone TIMEZONE
  ```

### `display aaa authentication`

- 类别：只读显示命令
- 执行效果：显示设备配置或运行状态，不修改配置。
- 视图：`任意允许视图`
- CLI 帮助：display the local login authentication policy
- 合法语法：

  ```text
  display aaa authentication
  ```

### `display aaa user`

- 类别：只读显示命令
- 执行效果：显示设备配置或运行状态，不修改配置。
- 视图：`任意允许视图`
- CLI 帮助：display details for a local AAA account
- 合法语法：

  ```text
  display aaa user NAME
  ```

### `display aaa users`

- 类别：只读显示命令
- 执行效果：显示设备配置或运行状态，不修改配置。
- 视图：`任意允许视图`
- CLI 帮助：display local AAA accounts
- 合法语法：

  ```text
  display aaa users
  ```

### `display alarm active`

- 类别：只读显示命令
- 执行效果：显示设备配置或运行状态，不修改配置。
- 视图：`任意允许视图`
- CLI 帮助：display active alarms
- 合法语法：

  ```text
  display alarm active
  ```

### `display alarm history`

- 类别：只读显示命令
- 执行效果：显示设备配置或运行状态，不修改配置。
- 视图：`任意允许视图`
- CLI 帮助：display cleared alarm history
- 合法语法：

  ```text
  display alarm history [last N]
  ```

### `display configuration candidate`

- 类别：只读显示命令
- 执行效果：显示设备配置或运行状态，不修改配置。
- 视图：`任意允许视图`
- CLI 帮助：display uncommitted candidate configuration
- 合法语法：

  ```text
  display configuration candidate [merge | sessions]
  ```

### `display configuration storage`

- 类别：只读显示命令
- 执行效果：显示设备配置或运行状态，不修改配置。
- 视图：`任意允许视图`
- CLI 帮助：display running and saved configuration storage status
- 合法语法：

  ```text
  display configuration storage
  ```

### `display cpu-usage`

- 类别：只读显示命令
- 执行效果：显示设备配置或运行状态，不修改配置。
- 视图：`任意允许视图`
- CLI 帮助：display system CPU usage, history or VPP runtime
- 合法语法：

  ```text
  display cpu-usage [history | temperature | cache | vpp [verbose]]
  ```

### `display current-configuration`

- 类别：只读显示命令
- 执行效果：显示设备配置或运行状态，不修改配置。
- 视图：`任意允许视图`
- CLI 帮助：display the current configuration
- 合法语法：

  ```text
  display current-configuration [configuration TYPE [name NAME] | interface [TYPE [N]] | all]
  ```

### `display health`

- 类别：只读显示命令
- 执行效果：显示设备配置或运行状态，不修改配置。
- 视图：`任意允许视图`
- CLI 帮助：display control-plane health
- 合法语法：

  ```text
  display health [verbose]
  ```

### `display history`

- 类别：只读显示命令
- 执行效果：显示设备配置或运行状态，不修改配置。
- 视图：`任意允许视图`
- CLI 帮助：display command history for this connection
- 合法语法：

  ```text
  display history
  ```

### `display license`

- 类别：只读显示命令
- 执行效果：显示设备配置或运行状态，不修改配置。
- 视图：`任意允许视图`
- CLI 帮助：display local license and configuration access status
- 合法语法：

  ```text
  display license
  ```

### `display memory-usage`

- 类别：只读显示命令
- 执行效果：显示设备配置或运行状态，不修改配置。
- 视图：`任意允许视图`
- CLI 帮助：display system memory usage or VPP memory
- 合法语法：

  ```text
  display memory-usage [vpp [verbose]]
  ```

### `display service`

- 类别：只读显示命令
- 执行效果：显示设备配置或运行状态，不修改配置。
- 视图：`任意允许视图`
- CLI 帮助：display network service status
- 合法语法：

  ```text
  display service [verbose]
  ```

### `display users`

- 类别：只读显示命令
- 执行效果：显示设备配置或运行状态，不修改配置。
- 视图：`任意允许视图`
- CLI 帮助：display active management sessions
- 合法语法：

  ```text
  display users
  ```

### `display vpp api compatibility`

- 类别：只读显示命令
- 执行效果：显示设备配置或运行状态，不修改配置。
- 视图：`任意允许视图`
- CLI 帮助：display VPP binary API compatibility
- 合法语法：

  ```text
  display vpp api compatibility [verbose]
  ```

### `display vpp interface-ownership`

- 类别：只读显示命令
- 执行效果：显示设备配置或运行状态，不修改配置。
- 视图：`任意允许视图`
- CLI 帮助：display physical-interface dataplane ownership and recovery state
- 合法语法：

  ```text
  display vpp interface-ownership [verbose]
  ```

### `display vpp takeover transaction`

- 类别：只读显示命令
- 执行效果：显示设备配置或运行状态，不修改配置。
- 视图：`任意允许视图`
- CLI 帮助：display the current or most recent VPP takeover transaction
- 合法语法：

  ```text
  display vpp takeover transaction
  ```

### `dns domain`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：Configure a DNS suffix
- 合法语法：

  ```text
  dns domain DOMAIN
  ```

### `dns resolve`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：Configure dynamic DNS resolution
- 合法语法：

  ```text
  dns resolve
  ```

### `dns server`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：Configure a DNS server for use when dns resolve is enabled
- 合法语法：

  ```text
  dns server IP-ADDRESS
  ```

### `dns server ipv6`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：Configure a DNS server for use when dns resolve is enabled
- 合法语法：

  ```text
  dns server ipv6 IPV6-ADDRESS
  ```

### `ed25519 peer-public-key`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：Edit a named SSH public key
- 合法语法：

  ```text
  ed25519 peer-public-key KEY [encoding-type openssh]
  ```

### `enable lldp`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：enable LLDP globally and on all physical interfaces
- 合法语法：

  ```text
  enable lldp
  ```

### `enable switch`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：enable the L2 switch instance
- 合法语法：

  ```text
  enable switch
  ```

### `health check`

- 类别：即时运维命令
- 执行效果：立即执行受权限控制的运维动作，不写入配置。
- 视图：`任意允许视图`
- CLI 帮助：strict machine-readable control-plane readiness gate
- 合法语法：

  ```text
  health check [--wait] [--timeout DURATION] [--json] [--allow-weak-vpp] [--require-saved]
  ```

### `idle-timeout`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`ui-console0`、`ui-vty`
- CLI 帮助：Close idle sessions on this user interface
- 合法语法：

  ```text
  idle-timeout MINUTES [SECONDS]
  ```

### `import license`

- 类别：即时运维命令
- 执行效果：立即执行受权限控制的运维动作，不写入配置。
- 视图：`用户视图`
- CLI 帮助：verify and install a signed license from your inbox
- 合法语法：

  ```text
  import license FILE [sha256 HEX]
  ```

### `info-center enable`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：Control information center output for all terminals
- 合法语法：

  ```text
  info-center enable
  ```

### `key-code`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`peer-public-key`
- CLI 帮助：Add public key data
- 合法语法：

  ```text
  key-code DATA
  ```

### `license import`

- 类别：即时运维命令
- 执行效果：立即执行受权限控制的运维动作，不写入配置。
- 视图：`用户视图`
- CLI 帮助：verify and install an offline node license from your inbox
- 合法语法：

  ```text
  license import FILE [sha256 HEX]
  ```

### `license import terminal`

- 类别：即时运维命令
- 执行效果：立即执行受权限控制的运维动作，不写入配置。
- 视图：`用户视图`
- CLI 帮助：Import a signed license from the terminal
- 合法语法：

  ```text
  license import terminal
  ```

### `license import terminal base64`

- 类别：即时运维命令
- 执行效果：立即执行受权限控制的运维动作，不写入配置。
- 视图：`用户视图`
- CLI 帮助：Import a signed license from the terminal
- 合法语法：

  ```text
  license import terminal base64 DATA
  ```

### `license request export`

- 类别：即时运维命令
- 执行效果：立即执行受权限控制的运维动作，不写入配置。
- 视图：`用户视图`
- CLI 帮助：export an encrypted offline license request
- 合法语法：

  ```text
  license request export [FILE]
  ```

### `local-user`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`aaa`
- CLI 帮助：Create or configure a local user
- 合法语法：

  ```text
  local-user NAME [privilege level <1-3> | password irreversible-cipher [PASSWORD] | service-type { terminal | ssh } | state { active | block } | shell-access enable]
  ```

### `peer-public-key end`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`peer-public-key`
- CLI 帮助：Return to system view
- 合法语法：

  ```text
  peer-public-key end
  ```

### `public-key-code begin`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`peer-public-key`
- CLI 帮助：Begin entering an OpenSSH public key
- 合法语法：

  ```text
  public-key-code begin
  ```

### `public-key-code end`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`peer-public-key`
- CLI 帮助：Accept the public key
- 合法语法：

  ```text
  public-key-code end
  ```

### `rsa peer-public-key`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：Edit a named SSH public key
- 合法语法：

  ```text
  rsa peer-public-key KEY [encoding-type openssh]
  ```

### `run bash`

- 类别：即时运维命令
- 执行效果：立即执行受权限控制的运维动作，不写入配置。
- 视图：`用户视图`
- CLI 帮助：open the managed administrator's Linux shell
- 合法语法：

  ```text
  run bash
  ```

### `scp server enable`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：Set SSH service availability
- 合法语法：

  ```text
  scp server enable
  ```

### `screen-length`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`ui-console0`、`ui-vty`
- CLI 帮助：Set initial terminal output policy
- 合法语法：

  ```text
  screen-length LINES
  ```

### `ssh server port`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：Set the SSH server listening port
- 合法语法：

  ```text
  ssh server port PORT
  ```

### `ssh user`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：Configure an SSH user
- 合法语法：

  ```text
  ssh user USER [authentication-type { password | rsa | ed25519 | all | password-rsa } | service-type { stelnet | scp | all } | assign { rsa-key | ed25519-key } KEY]
  ```

### `stelnet server enable`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：Set SSH service availability
- 合法语法：

  ```text
  stelnet server enable
  ```

### `sysname`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：set the device name
- 合法语法：

  ```text
  sysname HOSTNAME
  ```

### `terminal monitor`

- 类别：即时运维命令
- 执行效果：立即执行受权限控制的运维动作，不写入配置。
- 视图：`用户视图`
- CLI 帮助：Control live logs on this terminal
- 合法语法：

  ```text
  terminal monitor
  ```

### `terminal monitor default`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`ui-console0`、`ui-vty`
- CLI 帮助：Set initial terminal output policy
- 合法语法：

  ```text
  terminal monitor default {enable | disable}
  ```

### `undo clock timezone`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`用户视图`、`系统视图`
- CLI 帮助：Set the system time zone to UTC
- 合法语法：

  ```text
  undo clock timezone
  ```

### `undo dns domain`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：Configure a DNS suffix
- 合法语法：

  ```text
  undo dns domain DOMAIN
  ```

### `undo dns resolve`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：Configure dynamic DNS resolution
- 合法语法：

  ```text
  undo dns resolve
  ```

### `undo dns server`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：Remove a configured DNS server
- 合法语法：

  ```text
  undo dns server IP-ADDRESS
  ```

### `undo dns server ipv6`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：Remove a configured DNS server
- 合法语法：

  ```text
  undo dns server ipv6 IPV6-ADDRESS
  ```

### `undo ed25519 peer-public-key`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：Delete an unassigned SSH public key
- 合法语法：

  ```text
  undo ed25519 peer-public-key KEY
  ```

### `undo enable lldp`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：disable LLDP globally
- 合法语法：

  ```text
  undo enable lldp
  ```

### `undo enable switch`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：disable the L2 switch instance
- 合法语法：

  ```text
  undo enable switch
  ```

### `undo idle-timeout`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`ui-console0`、`ui-vty`
- CLI 帮助：Restore the default idle policy
- 合法语法：

  ```text
  undo idle-timeout
  ```

### `undo info-center enable`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：Control information center output for all terminals
- 合法语法：

  ```text
  undo info-center enable
  ```

### `undo local-user`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`aaa`
- CLI 帮助：Remove a local account or restore its default settings
- 合法语法：

  ```text
  undo local-user NAME [password | shell-access | service-type | privilege level | state]
  ```

### `undo rsa peer-public-key`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：Delete an unassigned SSH public key
- 合法语法：

  ```text
  undo rsa peer-public-key KEY
  ```

### `undo scp server enable`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：Set SSH service availability
- 合法语法：

  ```text
  undo scp server enable
  ```

### `undo screen-length`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`ui-console0`、`ui-vty`
- CLI 帮助：Set initial terminal output policy
- 合法语法：

  ```text
  undo screen-length
  ```

### `undo ssh server port`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：Set the SSH server listening port
- 合法语法：

  ```text
  undo ssh server port
  ```

### `undo ssh user`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：Configure an SSH user
- 合法语法：

  ```text
  undo ssh user USER [authentication-type | service-type | assign { rsa-key | ed25519-key } [KEY]]
  ```

### `undo stelnet server enable`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：Set SSH service availability
- 合法语法：

  ```text
  undo stelnet server enable
  ```

### `undo sysname`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：restore the default device name
- 合法语法：

  ```text
  undo sysname
  ```

### `undo terminal monitor`

- 类别：即时运维命令
- 执行效果：立即执行受权限控制的运维动作，不写入配置。
- 视图：`用户视图`
- CLI 帮助：Control live logs on this terminal
- 合法语法：

  ```text
  undo terminal monitor
  ```

### `undo terminal monitor default`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`ui-console0`、`ui-vty`
- CLI 帮助：Set initial terminal output policy
- 合法语法：

  ```text
  undo terminal monitor default
  ```

### `undo user-interface maximum-vty`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：Restore the default VTY session limit
- 合法语法：

  ```text
  undo user-interface maximum-vty
  ```

### `undo vpp startup-config`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：restore default VPP startup configuration path
- 合法语法：

  ```text
  undo vpp startup-config
  ```

### `user-interface console 0`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：Configure the local Console
- 合法语法：

  ```text
  user-interface console 0
  ```

### `user-interface maximum-vty`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：Limit concurrent SSH CLI sessions
- 合法语法：

  ```text
  user-interface maximum-vty NUMBER
  ```

### `user-interface vty`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：Configure the shared VTY pool
- 合法语法：

  ```text
  user-interface vty
  ```

### `vpp startup-config`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：VPP process startup configuration file (-c)
- 合法语法：

  ```text
  vpp startup-config PATH
  ```

## 接口、二层与邻居

### `acl name`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`系统视图`（也可从其他配置视图直接调用）
- CLI 帮助：create an IP ACL and enter ACL view
- 合法语法：

  ```text
  acl name NAME [advance]
  ```

### `amneziawg profile`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`系统视图`（也可从其他配置视图直接调用）
- CLI 帮助：enter an AmneziaWG profile
- 合法语法：

  ```text
  amneziawg profile NAME
  ```

### `amneziawg-profile`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：bind an AmneziaWG profile
- 合法语法：

  ```text
  amneziawg-profile NAME
  ```

### `arp proxy`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：configure a Linux proxy-neighbour address range
- 合法语法：

  ```text
  arp proxy X.X.X.X X.X.X.X interface IFNAME
  ```

### `arp static`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：configure a static ARP entry in a bridge-domain
- 合法语法：

  ```text
  arp static IP MAC bridge-domain BD
  ```

### `arp timeout`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：set the dynamic IPv4 neighbor aging time
- 合法语法：

  ```text
  arp timeout INTEGER<60-86400>
  ```

### `bandwidth`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：Configure the logical interface bandwidth
- 合法语法：

  ```text
  bandwidth INTEGER<1-1000000>
  ```

### `bfd`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`系统视图`（也可从其他配置视图直接调用）
- CLI 帮助：enable BFD or configure a static session
- 合法语法：

  ```text
  bfd [NAME bind peer-ip PEER ...]
  ```

### `bgp`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`系统视图`（也可从其他配置视图直接调用）
- CLI 帮助：create a BGP instance and enter BGP view
- 合法语法：

  ```text
  bgp ASNUM
  ```

### `bridge-domain`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`系统视图`（也可从其他配置视图直接调用）
- CLI 帮助：add the interface to a bridge-domain；create a bridge-domain and enter its view
- 合法语法：

  ```text
  bridge-domain ID
  ```
  ```text
  bridge-domain { ID | vlan VID } [bvi]
  ```

### `bypass source`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：set a separate IPv4 source for EVPN VXLAN
- 合法语法：

  ```text
  bypass source IPV4
  ```

### `cpu isolation enable`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`dataplane`
- CLI 帮助：Isolate VPP CPUs at Linux boot
- 合法语法：

  ```text
  cpu isolation enable
  ```

### `cpu main-core`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`dataplane`
- CLI 帮助：Pin the VPP main thread
- 合法语法：

  ```text
  cpu main-core NUMBER
  ```

### `cpu worker-cores`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`dataplane`
- CLI 帮助：Pin VPP worker threads
- 合法语法：

  ```text
  cpu worker-cores CPU-LIST
  ```

### `dataplane`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：Configure dataplane startup
- 合法语法：

  ```text
  dataplane
  ```

### `description`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`系统视图`（也可从其他配置视图直接调用）
- CLI 帮助：NVE interface description；Set the rule description；bridge-domain description；configure ACL description；configure group description；configure the VLAN description；configure the VPN instance description；configure the interface description；configure the node description；set NAT policy description；set NAT rule description
- 合法语法：

  ```text
  description
  ```
  ```text
  description TEXT
  ```
  ```text
  description TEXT<1-80>
  ```

### `descriptors`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`dataplane-if`
- CLI 帮助：Set RX and TX descriptors
- 合法语法：

  ```text
  descriptors rx COUNT tx COUNT
  ```

### `destination`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`WireGuard Peer视图`、`amneziawg-peer`、`接口视图`
- CLI 帮助：set the peer endpoint and outer VPN；set the tunnel destination and optional underlay VPN
- 合法语法：

  ```text
  destination IP [vpn-instance NAME]
  ```
  ```text
  destination [vpn-instance VPN] [IP port PORT]
  ```

### `device`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`dataplane`
- CLI 帮助：Assign a physical PCI port to an Ethernet interface
- 合法语法：

  ```text
  device { PCI-BDF name PORT-NAME | name IFNAME }
  ```

### `dhcp client classless-route enable`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：install learned classless routes
- 合法语法：

  ```text
  dhcp client classless-route enable
  ```

### `dhcp client default-route enable`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：install the learned default route
- 合法语法：

  ```text
  dhcp client default-route enable
  ```

### `dhcp client default-route preference`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：set the DHCP default route preference
- 合法语法：

  ```text
  dhcp client default-route preference INTEGER<1-255>
  ```

### `dhcp client-relay shutdown`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：Suspend DHCP client and relay on this interface
- 合法语法：

  ```text
  dhcp client-relay shutdown
  ```

### `dhcp relay server-ip`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：add a DHCPv4 relay server
- 合法语法：

  ```text
  dhcp relay server-ip X.X.X.X
  ```

### `dhcp select`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：select the DHCPv4 interface role
- 合法语法：

  ```text
  dhcp select { global | interface | relay }
  ```

### `dhcp server dns-list`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：configure interface-pool DNS servers
- 合法语法：

  ```text
  dhcp server dns-list X.X.X.X [X.X.X.X]
  ```

### `dhcp server domain-name`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：configure the interface-pool domain name
- 合法语法：

  ```text
  dhcp server domain-name DOMAIN
  ```

### `dhcp server excluded-ip-address`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：exclude addresses from the interface pool
- 合法语法：

  ```text
  dhcp server excluded-ip-address START [END]
  ```

### `dhcp server gateway-list`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：configure interface-pool gateway addresses
- 合法语法：

  ```text
  dhcp server gateway-list { X.X.X.X [X.X.X.X] | disable }
  ```

### `dhcp server ip-range`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：configure the allocatable interface-pool range
- 合法语法：

  ```text
  dhcp server ip-range START END
  ```

### `dhcp server lease`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：configure the interface-pool lease time
- 合法语法：

  ```text
  dhcp server lease { unlimited | day DAYS [hour HOURS [minute MINUTES]] }
  ```

### `dhcp server static-bind ip-address`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：bind an interface-pool address to a client MAC
- 合法语法：

  ```text
  dhcp server static-bind ip-address X.X.X.X mac-address H-H-H
  ```

### `dhcpv6 client information-request`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：obtain non-address information by DHCPv6
- 合法语法：

  ```text
  dhcpv6 client information-request
  ```

### `dhcpv6 client pd`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：request an IPv6 delegated prefix
- 合法语法：

  ```text
  dhcpv6 client pd PREFIX-NAME
  ```

### `dhcpv6 client renew`

- 类别：即时运维命令
- 执行效果：立即执行受权限控制的运维动作，不写入配置。
- 视图：`接口视图`
- CLI 帮助：renew the DHCPv6 client lease now
- 合法语法：

  ```text
  dhcpv6 client renew
  ```

### `dhcpv6 duid`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`系统视图`（也可从其他配置视图直接调用）
- CLI 帮助：configure the DHCPv6 server identifier type
- 合法语法：

  ```text
  dhcpv6 duid { ll | llt }
  ```

### `dhcpv6 pool`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`系统视图`（也可从其他配置视图直接调用）
- CLI 帮助：create or enter an IPv6 address pool
- 合法语法：

  ```text
  dhcpv6 pool NAME
  ```

### `dhcpv6 relay destination`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：add a DHCPv6 relay destination
- 合法语法：

  ```text
  dhcpv6 relay destination X:X::X
  ```

### `dhcpv6 relay interface`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：set the DHCPv6 relay upper interface
- 合法语法：

  ```text
  dhcpv6 relay interface IF
  ```

### `dhcpv6 server`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：enable the DHCPv6 server on an interface
- 合法语法：

  ```text
  dhcpv6 server POOL
  ```

### `display arp`

- 类别：只读显示命令
- 执行效果：显示设备配置或运行状态，不修改配置。
- 视图：`任意允许视图`
- CLI 帮助：display the ARP table
- 合法语法：

  ```text
  display arp [IPV4 | all | interface IF | vpn-instance VRF | static | dynamic]
  ```

### `display arp proxy`

- 类别：只读显示命令
- 执行效果：显示设备配置或运行状态，不修改配置。
- 视图：`任意允许视图`
- CLI 帮助：display configured proxy-neighbour entries and Linux state
- 合法语法：

  ```text
  display arp proxy
  ```

### `display bridge-domain`

- 类别：只读显示命令
- 执行效果：显示设备配置或运行状态，不修改配置。
- 视图：`任意允许视图`
- CLI 帮助：display bridge-domains (service BD + VLAN domains)
- 合法语法：

  ```text
  display bridge-domain [ID]
  ```

### `display dataplane`

- 类别：只读显示命令
- 执行效果：显示设备配置或运行状态，不修改配置。
- 视图：`任意允许视图`
- CLI 帮助：Display active dataplane resources
- 合法语法：

  ```text
  display dataplane [verbose|interface [mapping|topological]|cpu [topological]|memory|iommu|tables]
  ```

### `display eth-trunk`

- 类别：只读显示命令
- 执行效果：显示设备配置或运行状态，不修改配置。
- 视图：`任意允许视图`
- CLI 帮助：display aggregate interface state
- 合法语法：

  ```text
  display eth-trunk [INTEGER<0-99>]
  ```

### `display flow-steering`

- 类别：只读显示命令
- 执行效果：显示设备配置或运行状态，不修改配置。
- 视图：`任意允许视图`
- CLI 帮助：display interface flow-steering configuration and runtime
- 合法语法：

  ```text
  display flow-steering [interface IF]
  ```

### `display interface`

- 类别：只读显示命令
- 执行效果：显示设备配置或运行状态，不修改配置。
- 视图：`任意允许视图`
- CLI 帮助：display interface information
- 合法语法：

  ```text
  display interface [IF [transceiver]]
  ```

### `display interface brief`

- 类别：只读显示命令
- 执行效果：显示设备配置或运行状态，不修改配置。
- 视图：`任意允许视图`
- CLI 帮助：display brief interface list
- 合法语法：

  ```text
  display interface brief
  ```

### `display interface description`

- 类别：只读显示命令
- 执行效果：显示设备配置或运行状态，不修改配置。
- 视图：`任意允许视图`
- CLI 帮助：display interface descriptions
- 合法语法：

  ```text
  display interface description [IF]
  ```

### `display interface hardware offload`

- 类别：只读显示命令
- 执行效果：显示设备配置或运行状态，不修改配置。
- 视图：`任意允许视图`
- CLI 帮助：display physical interface hardware offload capabilities and state
- 合法语法：

  ```text
  display interface hardware offload [IF]
  ```

### `display interface statistics`

- 类别：只读显示命令
- 执行效果：显示设备配置或运行状态，不修改配置。
- 视图：`任意允许视图`
- CLI 帮助：per-interface counters
- 合法语法：

  ```text
  display interface statistics [IF]
  ```

### `display lcp`

- 类别：只读显示命令
- 执行效果：显示设备配置或运行状态，不修改配置。
- 视图：`任意允许视图`
- CLI 帮助：show Linux Control Plane interface pairs
- 合法语法：

  ```text
  display lcp
  ```

### `display lldp local`

- 类别：只读显示命令
- 执行效果：显示设备配置或运行状态，不修改配置。
- 视图：`任意允许视图`
- CLI 帮助：display local LLDP information
- 合法语法：

  ```text
  display lldp local
  ```

### `display lldp neighbor brief`

- 类别：只读显示命令
- 执行效果：显示设备配置或运行状态，不修改配置。
- 视图：`任意允许视图`
- CLI 帮助：display LLDP neighbor brief information
- 合法语法：

  ```text
  display lldp neighbor brief
  ```

### `display lldp neighbor interface`

- 类别：只读显示命令
- 执行效果：显示设备配置或运行状态，不修改配置。
- 视图：`任意允许视图`
- CLI 帮助：display LLDP neighbor information on an interface
- 合法语法：

  ```text
  display lldp neighbor interface IF
  ```

### `display mac-address`

- 类别：只读显示命令
- 执行效果：显示设备配置或运行状态，不修改配置。
- 视图：`任意允许视图`
- CLI 帮助：display the MAC address table
- 合法语法：

  ```text
  display mac-address [MAC | vlan VLAN-ID | bridge-domain BD | interface IF [static | dynamic] | static | dynamic] [verbose]
  ```

### `display vlan`

- 类别：只读显示命令
- 执行效果：显示设备配置或运行状态，不修改配置。
- 视图：`任意允许视图`
- CLI 帮助：display VLAN information
- 合法语法：

  ```text
  display vlan [VLAN-ID [statistics] | summary]
  ```

### `display vlan summary`

- 类别：只读显示命令
- 执行效果：显示设备配置或运行状态，不修改配置。
- 视图：`任意允许视图`
- CLI 帮助：display VLAN summary
- 合法语法：

  ```text
  display vlan summary
  ```

### `duplex`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：Configure physical link duplex
- 合法语法：

  ```text
  duplex { auto | half | full }
  ```

### `enable dhcp server`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`系统视图`（也可从其他配置视图直接调用）
- CLI 帮助：enable DHCP servers
- 合法语法：

  ```text
  enable dhcp server
  ```

### `encapsulation`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：configure sub-interface encapsulation
- 合法语法：

  ```text
  encapsulation { dot1q | dot1ad } vid VLAN-ID [ce-vid { VID [to VID] ... | any }] | encapsulation qinq vid PE-VID ce-vid { VID [to VID] ... | any }
  ```

### `esi`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：configure the Ethernet segment identifier
- 合法语法：

  ```text
  esi XXXX.XXXX.XXXX.XXXX.XXXX
  ```

### `eth-trunk`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：join an aggregate interface
- 合法语法：

  ```text
  eth-trunk INTEGER<0-99>
  ```

### `evpn`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`BD视图`
- CLI 帮助：enter the EVPN view for this bridge-domain
- 合法语法：

  ```text
  evpn
  ```

### `flow-steering enable`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：enable tunnel-aware ingress worker steering
- 合法语法：

  ```text
  flow-steering enable
  ```

### `gre key`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：set the GRE key (optional)
- 合法语法：

  ```text
  gre key KEY
  ```

### `hardware offload`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`dataplane-if`、`接口视图`
- CLI 帮助：restore default hardware offload use
- 合法语法：

  ```text
  hardware offload OFFLOAD [OFFLOAD ...]
  ```

### `icmp`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：configure locally generated IPv4 ICMP suppression
- 合法语法：

  ```text
  icmp name NAME | type TYPE [code CODE]
  ```

### `interface`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`系统视图`（也可从其他配置视图直接调用）
- CLI 帮助：Edit a set member；Match interface；enter the interface view
- 合法语法：

  ```text
  interface <VALUE>
  ```
  ```text
  interface [not] <VALUE>
  ```
  ```text
  interface { Eth-Trunk N | LoopBack N | Tunnel N | Vlanif N | Vbdif N | eth N | IFNAME }
  ```

### `interface range`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`系统视图`（也可从其他配置视图直接调用）
- CLI 帮助：enter a batch interface view
- 合法语法：

  ```text
  interface range IF1 to IF2
  ```

### `iommu enable`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`dataplane`
- CLI 帮助：Enable IOMMU at Linux boot
- 合法语法：

  ```text
  iommu enable
  ```

### `ip address`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：configure an IPv4 address
- 合法语法：

  ```text
  ip address IP MASK [sub]
  ```

### `ip address dhcp-alloc`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：obtain the IPv4 address by DHCP
- 合法语法：

  ```text
  ip address dhcp-alloc
  ```

### `ip bind vpn`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：bind the interface to a VPN instance
- 合法语法：

  ```text
  ip bind vpn NAME
  ```

### `ip pool`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`系统视图`（也可从其他配置视图直接调用）
- CLI 帮助：create or enter an IPv4 pool
- 合法语法：

  ```text
  ip pool NAME
  ```

### `ip urpf`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：configure ip uRPF on the interface
- 合法语法：

  ```text
  ip urpf { loose | strict | disable }
  ```

### `ip vpn-instance`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`系统视图`（也可从其他配置视图直接调用）
- CLI 帮助：create a VPN instance and enter its view
- 合法语法：

  ```text
  ip vpn-instance NAME
  ```

### `ipv6 address`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：configure an IPv6 address
- 合法语法：

  ```text
  ipv6 address IP PREFIXLEN
  ```

### `ipv6 address auto dhcp`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：obtain an IPv6 address by stateful DHCPv6
- 合法语法：

  ```text
  ipv6 address auto dhcp [hint X:X::X]
  ```

### `ipv6 address auto global`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：derive IPv6 addresses from router advertisements
- 合法语法：

  ```text
  ipv6 address auto global
  ```

### `ipv6 address auto global default`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：derive global IPv6 addresses and the default route from router advertisements
- 合法语法：

  ```text
  ipv6 address auto global default
  ```

### `ipv6 address auto link-local`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：generate a link-local address without a global address
- 合法语法：

  ```text
  ipv6 address auto link-local
  ```

### `ipv6 address dhcpv6-prefix`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：derive an interface address from a delegated prefix
- 合法语法：

  ```text
  ipv6 address dhcpv6-prefix PREFIX-NAME SUFFIX/PREFIXLEN
  ```

### `ipv6 enable`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：enable IPv6 on this Layer 3 interface
- 合法语法：

  ```text
  ipv6 enable
  ```

### `ipv6 nd autoconfig managed-address-flag`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：set the RA managed-address flag
- 合法语法：

  ```text
  ipv6 nd autoconfig managed-address-flag
  ```

### `ipv6 nd autoconfig other-flag`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：set the RA other-configuration flag
- 合法语法：

  ```text
  ipv6 nd autoconfig other-flag
  ```

### `ipv6 nd ra default-route enable`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：install default routes learned from router advertisements
- 合法语法：

  ```text
  ipv6 nd ra default-route enable
  ```

### `ipv6 nd ra halt`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：suppress router advertisements (default)
- 合法语法：

  ```text
  ipv6 nd ra halt
  ```

### `ipv6 nd ra lifetime`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：set the advertised router lifetime
- 合法语法：

  ```text
  ipv6 nd ra lifetime SECONDS
  ```

### `ipv6 nd ra prefix`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：configure a prefix advertised in RA
- 合法语法：

  ```text
  ipv6 nd ra prefix IP PREFIXLEN VALID PREFERRED [no-autoconfig] [off-link]
  ```

### `ipv6 urpf`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：configure ipv6 uRPF on the interface
- 合法语法：

  ```text
  ipv6 urpf { loose | strict | disable }
  ```

### `isis`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`系统视图`（也可从其他配置视图直接调用）
- CLI 帮助：create an IS-IS process and enter process view
- 合法语法：

  ```text
  isis INTEGER<1-65535> [vpn-instance NAME]
  ```

### `isis authentication-mode`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：Configure routing authentication
- 合法语法：

  ```text
  isis authentication-mode { simple | md5 } { plain | cipher } KEY
  ```

### `isis bfd`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：configure ISIS BFD timers
- 合法语法：

  ```text
  isis bfd {min-tx-interval INTEGER<100-1000> | min-rx-interval INTEGER<100-1000> | detect-multiplier INTEGER<3-50>} ...
  ```

### `isis bfd enable`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：enable ISIS BFD on this interface
- 合法语法：

  ```text
  isis bfd enable
  ```

### `isis circuit-level`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：set the IS-IS circuit level
- 合法语法：

  ```text
  isis circuit-level {level-1|level-1-2|level-2}
  ```

### `isis circuit-type p2p`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：set the IS-IS link to point-to-point
- 合法语法：

  ```text
  isis circuit-type p2p
  ```

### `isis cost`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：set IS-IS interface metric
- 合法语法：

  ```text
  isis cost INTEGER<1-16777215>
  ```

### `isis enable`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：enable IS-IS on an interface
- 合法语法：

  ```text
  isis enable INTEGER<1-65535>
  ```

### `isis ipv6-enable`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：enable IPv6 IS-IS on an interface
- 合法语法：

  ```text
  isis ipv6-enable INTEGER<1-65535>
  ```

### `isis passive`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：make IS-IS interface passive
- 合法语法：

  ```text
  isis passive
  ```

### `isis prefix-sid`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：Configure the loopback Prefix SID
- 合法语法：

  ```text
  isis prefix-sid { index INDEX | absolute LABEL } [ no-php | explicit-null ] [ node-disable ]
  ```

### `isis priority`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：Set IS-IS DIS priority
- 合法语法：

  ```text
  isis priority INTEGER<0-127> [level-1|level-2]
  ```

### `isis small-hello`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：Send IS-IS Hello packets without padding
- 合法语法：

  ```text
  isis small-hello
  ```

### `isis timer csnp`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：Set the IS-IS CSNP interval
- 合法语法：

  ```text
  isis timer csnp INTEGER<1-600> [level-1|level-2]
  ```

### `isis timer hello`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：Set the IS-IS Hello interval
- 合法语法：

  ```text
  isis timer hello INTEGER<1-600> [level-1|level-2]
  ```

### `isis timer psnp`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：Set the IS-IS PSNP interval
- 合法语法：

  ```text
  isis timer psnp INTEGER<1-120> [level-1|level-2]
  ```

### `l2 binding vlan`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`BD视图`
- CLI 帮助：bind a local VLAN into this bridge-domain
- 合法语法：

  ```text
  l2 binding vlan VLAN-ID
  ```

### `lcp host`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：create the Linux control-plane interface mapping
- 合法语法：

  ```text
  lcp host HOST-IF [tap|tun]
  ```

### `lldp enable`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：enable LLDP on this physical interface
- 合法语法：

  ```text
  lldp enable
  ```

### `log-threshold input-rate`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：Set or reset the bandwidth alarm threshold
- 合法语法：

  ```text
  log-threshold input-rate HIGH resume-rate LOW
  ```

### `log-threshold output-rate`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：Set or reset the bandwidth alarm threshold
- 合法语法：

  ```text
  log-threshold output-rate HIGH resume-rate LOW
  ```

### `mac-address`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`control-plane-set`、`接口视图`
- CLI 帮助：Edit a set member；set the interface MAC address
- 合法语法：

  ```text
  mac-address <VALUE>
  ```
  ```text
  mac-address MAC
  ```

### `mac-address aging-time`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：set the dynamic MAC address aging time
- 合法语法：

  ```text
  mac-address aging-time INTEGER<60-15300>
  ```

### `mac-address learn-limit`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`dataplane`
- CLI 帮助：Set the VPP global dynamic MAC learning limit
- 合法语法：

  ```text
  mac-address learn-limit INTEGER<1-2147483647>
  ```

### `mac-address static`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：configure a static MAC address
- 合法语法：

  ```text
  mac-address static MAC IF bridge-domain BD
  ```

### `memory hugepages`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`dataplane`
- CLI 帮助：Reserve huge pages at boot
- 合法语法：

  ```text
  memory hugepages size { 2M | 1G } count NUMBER [numa NODE]
  ```

### `mode`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`dataplane-if`、`接口视图`
- CLI 帮助：Select the physical port driver；set the aggregate working mode
- 合法语法：

  ```text
  mode { kernel | dpdk }
  ```
  ```text
  mode { lacp-static | manual }
  ```

### `mtu`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：set the interface MTU
- 合法语法：

  ```text
  mtu N
  ```

### `nat-policy`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：bind a NAT policy to this interface
- 合法语法：

  ```text
  nat-policy NAME { inbound | outbound }
  ```

### `nat-policy address-pool name`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`系统视图`（也可从其他配置视图直接调用）
- CLI 帮助：create/enter a NAT address-pool
- 合法语法：

  ```text
  nat-policy address-pool name NAME
  ```

### `nat-policy address-set name`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`系统视图`（也可从其他配置视图直接调用）
- CLI 帮助：create/enter a NAT address-set
- 合法语法：

  ```text
  nat-policy address-set name NAME
  ```

### `nat-policy name`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`系统视图`（也可从其他配置视图直接调用）
- CLI 帮助：create/enter a NAT policy
- 合法语法：

  ```text
  nat-policy name NAME
  ```

### `nat-policy port-set name`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`系统视图`（也可从其他配置视图直接调用）
- CLI 帮助：create/enter a NAT port-set
- 合法语法：

  ```text
  nat-policy port-set name NAME
  ```

### `negotiation auto`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：Enable link auto-negotiation
- 合法语法：

  ```text
  negotiation auto
  ```

### `neighbor ipv4 limit`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`dataplane`
- CLI 帮助：Set the Linux and VPP IPv4 neighbor limit
- 合法语法：

  ```text
  neighbor ipv4 limit INTEGER<4-2147483647>
  ```

### `neighbor ipv6 limit`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`dataplane`
- CLI 帮助：Set the Linux and VPP IPv6 neighbor limit
- 合法语法：

  ```text
  neighbor ipv6 limit INTEGER<4-2147483647>
  ```

### `ospf`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`系统视图`（也可从其他配置视图直接调用）
- CLI 帮助：create an OSPF process and enter OSPF view
- 合法语法：

  ```text
  ospf INTEGER<1-65535> [router-id X.X.X.X] [vpn-instance NAME]
  ```

### `ospf authentication-mode`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：Configure routing protocol authentication
- 合法语法：

  ```text
  ospf authentication-mode MODE
  ```

### `ospf bfd`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：configure OSPF BFD timers
- 合法语法：

  ```text
  ospf bfd {min-tx-interval INTEGER<100-1000> | min-rx-interval INTEGER<100-1000> | detect-multiplier INTEGER<3-50>} ...
  ```

### `ospf bfd enable`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：enable OSPF BFD on this interface
- 合法语法：

  ```text
  ospf bfd enable
  ```

### `ospf cost`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：set OSPF interface cost
- 合法语法：

  ```text
  ospf cost INTEGER<1-65535>
  ```

### `ospf dr-priority`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：set OSPF interface router priority
- 合法语法：

  ```text
  ospf dr-priority INTEGER<0-255>
  ```

### `ospf enable`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：enable OSPF on an interface
- 合法语法：

  ```text
  ospf enable INTEGER<1-65535> area X.X.X.X
  ```

### `ospf network-type`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：set OSPF interface network type
- 合法语法：

  ```text
  ospf network-type {broadcast|nbma|p2p|p2mp [non-broadcast]}
  ```

### `ospf passive`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：suppress OSPF Hellos on this interface
- 合法语法：

  ```text
  ospf passive
  ```

### `ospf timer dead`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：set OSPF interface dead
- 合法语法：

  ```text
  ospf timer dead INTEGER<1-65535>
  ```

### `ospf timer hello`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：set OSPF interface hello
- 合法语法：

  ```text
  ospf timer hello INTEGER<1-65535>
  ```

### `ospf timer retransmit`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：set OSPF interface retransmit
- 合法语法：

  ```text
  ospf timer retransmit INTEGER<1-65535>
  ```

### `ospf timer transmit-delay`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：set OSPF interface transmit-delay
- 合法语法：

  ```text
  ospf timer transmit-delay INTEGER<1-3600>
  ```

### `ospfv3`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`接口视图`、`系统视图`
- CLI 帮助：create an OSPFv3 process and enter its view；enable OSPFv3 on an interface
- 合法语法：

  ```text
  ospfv3 INTEGER<1-65535> [router-id X.X.X.X] [vpn-instance NAME]
  ```
  ```text
  ospfv3 INTEGER<1-65535> area X.X.X.X
  ```

### `ospfv3 authentication-mode`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：Configure routing protocol authentication
- 合法语法：

  ```text
  ospfv3 authentication-mode MODE
  ```

### `ospfv3 bfd`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：configure OSPFV3 BFD timers
- 合法语法：

  ```text
  ospfv3 bfd {min-tx-interval INTEGER<100-1000> | min-rx-interval INTEGER<100-1000> | detect-multiplier INTEGER<3-50>} ...
  ```

### `ospfv3 bfd enable`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：enable OSPFV3 BFD on this interface
- 合法语法：

  ```text
  ospfv3 bfd enable
  ```

### `ospfv3 cost`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：set OSPFv3 interface cost
- 合法语法：

  ```text
  ospfv3 cost INTEGER<1-65535>
  ```

### `ospfv3 dr-priority`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：set OSPFv3 interface router priority
- 合法语法：

  ```text
  ospfv3 dr-priority INTEGER<0-255>
  ```

### `ospfv3 network-type`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：set OSPFv3 interface network type
- 合法语法：

  ```text
  ospfv3 network-type {broadcast|p2p|p2mp [non-broadcast]}
  ```

### `ospfv3 peer`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：Configure an OSPFv3 static neighbor
- 合法语法：

  ```text
  ospfv3 peer X:X::X poll-interval INTEGER<1-65535>
  ```

### `ospfv3 timer dead`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：set OSPFV3 interface dead
- 合法语法：

  ```text
  ospfv3 timer dead INTEGER<1-65535>
  ```

### `ospfv3 timer hello`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：set OSPFV3 interface hello
- 合法语法：

  ```text
  ospfv3 timer hello INTEGER<1-65535>
  ```

### `ospfv3 timer retransmit`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：set OSPFV3 interface retransmit
- 合法语法：

  ```text
  ospfv3 timer retransmit INTEGER<1-65535>
  ```

### `ospfv3 timer transmit-delay`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：set OSPFV3 interface transmit-delay
- 合法语法：

  ```text
  ospfv3 timer transmit-delay INTEGER<1-3600>
  ```

### `port default vlan`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：set the access port default VLAN
- 合法语法：

  ```text
  port default vlan VLAN-ID
  ```

### `port hybrid pvid vlan`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：set Hybrid PVID
- 合法语法：

  ```text
  port hybrid pvid vlan VLAN-ID
  ```

### `port hybrid tagged vlan`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：configure Hybrid VLAN membership and egress tag mode
- 合法语法：

  ```text
  port hybrid tagged vlan VLAN-LIST
  ```

### `port hybrid untagged vlan`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：configure Hybrid VLAN membership and egress tag mode
- 合法语法：

  ```text
  port hybrid untagged vlan VLAN-LIST
  ```

### `port link-type`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：set the L2 port link type
- 合法语法：

  ```text
  port link-type { access | dot1q-tunnel | hybrid | trunk }
  ```

### `port trunk allow-pass vlan`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：allow VLANs on a trunk port
- 合法语法：

  ```text
  port trunk allow-pass vlan { VLAN-LIST | all }
  ```

### `port trunk pvid vlan`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：set the trunk native VLAN
- 合法语法：

  ```text
  port trunk pvid vlan VLAN-ID
  ```

### `port vlan-stacking vlan`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：map customer VLANs to a QinQ service VLAN
- 合法语法：

  ```text
  port vlan-stacking vlan VLAN-ID [to VLAN-ID] ... stack-vlan VLAN-ID
  ```

### `portswitch`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：switch the aggregate to Layer 2 mode；switch the interface to L2 mode
- 合法语法：

  ```text
  portswitch
  ```

### `privatekey`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：set or generate the AmneziaWG private key；set or generate the WireGuard private key
- 合法语法：

  ```text
  privatekey { STRING<44> | auto }
  ```

### `qos lr`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`VLAN视图`、`接口视图`
- CLI 帮助：configure interface or VLAN rate limit (2-rate 3-color)
- 合法语法：

  ```text
  qos lr { inbound | outbound } cir CIR [pir PIR] [cbs CBS] [pbs PBS] [green|yellow|red pass|discard]
  ```

### `queues`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`dataplane-if`
- CLI 帮助：Set RX and TX queues
- 合法语法：

  ```text
  queues rx COUNT tx COUNT
  ```

### `rewrite pop`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：select symmetric VLAN tag removal
- 合法语法：

  ```text
  rewrite pop { single | double | none }
  ```

### `rip`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`系统视图`（也可从其他配置视图直接调用）
- CLI 帮助：create a RIP process and enter process view
- 合法语法：

  ```text
  rip INTEGER<1-65535> [vpn-instance NAME]
  ```

### `rip authentication-mode`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：Configure routing authentication
- 合法语法：

  ```text
  rip authentication-mode { simple { plain | cipher } KEY | md5 nonstandard { plain | cipher } KEY KEY-ID | keychain KEYCHAIN-NAME }
  ```

### `rip bfd`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：configure RIP BFD timers
- 合法语法：

  ```text
  rip bfd {min-tx-interval INTEGER<100-1000> | min-rx-interval INTEGER<100-1000> | detect-multiplier INTEGER<3-50>} ...
  ```

### `rip bfd enable`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：enable RIP BFD on this interface
- 合法语法：

  ```text
  rip bfd enable
  ```

### `rip input`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：Receive RIP updates
- 合法语法：

  ```text
  rip input
  ```

### `rip output`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：Send RIP updates
- 合法语法：

  ```text
  rip output
  ```

### `rip poison-reverse`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：Enable poison reverse
- 合法语法：

  ```text
  rip poison-reverse
  ```

### `rip split-horizon`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：Enable split horizon
- 合法语法：

  ```text
  rip split-horizon
  ```

### `ripng`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`系统视图`（也可从其他配置视图直接调用）
- CLI 帮助：create a RIP process and enter process view
- 合法语法：

  ```text
  ripng INTEGER<1-65535> [vpn-instance NAME]
  ```

### `ripng poison-reverse`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：Enable poison reverse
- 合法语法：

  ```text
  ripng poison-reverse
  ```

### `ripng split-horizon`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：Enable split horizon
- 合法语法：

  ```text
  ripng split-horizon
  ```

### `route-policy`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`系统视图`（也可从其他配置视图直接调用）
- CLI 帮助：create a route policy node and enter its view
- 合法语法：

  ```text
  route-policy NAME {permit|deny} node INTEGER<1-65535>
  ```

### `route-static group`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`系统视图`（也可从其他配置视图直接调用）
- CLI 帮助：Enter an IPv4 or IPv6 static route group
- 合法语法：

  ```text
  route-static group [ipv6] GROUP
  ```

### `shutdown`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`BFD会话视图`、`接口视图`
- CLI 帮助：shut down the interface；shutdown
- 合法语法：

  ```text
  shutdown
  ```

### `source`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`WireGuard Peer视图`、`amneziawg-peer`、`接口视图`
- CLI 帮助：pin the peer outer source address；set AmneziaWG source and underlay VPN；set NVE source VTEP address and optional underlay VPN；set WireGuard source and underlay VPN；set the tunnel source IP address
- 合法语法：

  ```text
  source IP
  ```
  ```text
  source IP [vpn-instance NAME]
  ```
  ```text
  source vpn-instance NAME [IP]
  ```

### `source-port`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：set fixed AmneziaWG server listen port；set fixed WireGuard server listen port
- 合法语法：

  ```text
  source-port PORT
  ```

### `speed`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：Configure physical link speed
- 合法语法：

  ```text
  speed { auto | INTEGER<1-800000> }
  ```

### `statistic enable`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`NAT策略视图`、`NAT规则视图`、`VLAN视图`、`control-plane-rule`、`接口视图`
- CLI 帮助：Configure rule counters；enable counters for this NAT policy；enable counters for this NAT rule；enable detailed interface packet statistics；enable traffic statistics for this VLAN
- 合法语法：

  ```text
  statistic enable
  ```

### `tcp mss`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：clamp TCP SYN MSS on this interface
- 合法语法：

  ```text
  tcp mss { clamp | MSS }
  ```

### `traffic behavior`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`系统视图`（也可从其他配置视图直接调用）
- CLI 帮助：create a traffic behavior and enter its view
- 合法语法：

  ```text
  traffic behavior NAME
  ```

### `traffic classifier`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`系统视图`（也可从其他配置视图直接调用）
- CLI 帮助：create a traffic classifier and enter its view
- 合法语法：

  ```text
  traffic classifier NAME [operator and|or]
  ```

### `traffic policy`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`系统视图`（也可从其他配置视图直接调用）
- CLI 帮助：create a traffic policy and enter its view
- 合法语法：

  ```text
  traffic policy NAME
  ```

### `traffic-filter`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：apply an ACL to interface traffic
- 合法语法：

  ```text
  traffic-filter { inbound | outbound } acl NAME
  ```

### `traffic-policy`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`VLAN视图`、`接口视图`
- CLI 帮助：apply an MQC policy to traffic in this VLAN；apply an MQC traffic policy
- 合法语法：

  ```text
  traffic-policy NAME inbound
  ```
  ```text
  traffic-policy NAME { inbound | outbound }
  ```

### `trunkport`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：add physical member ports
- 合法语法：

  ```text
  trunkport INTERFACE [to INTERFACE]
  ```

### `tunnel-protocol`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：set the tunnel encapsulation protocol
- 合法语法：

  ```text
  tunnel-protocol { gre | ipv4-ipv4 | ipv6-ipv4 | ipv4-ipv6 | ipv6-ipv6 | dual-stack-ipv4 | dual-stack-ipv6 | wireguard | amneziawg }
  ```

### `undo amneziawg-profile`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：unbind an AmneziaWG profile
- 合法语法：

  ```text
  undo amneziawg-profile
  ```

### `undo arp proxy`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：delete a Linux proxy-neighbour address range
- 合法语法：

  ```text
  undo arp proxy X.X.X.X X.X.X.X interface IFNAME
  ```

### `undo arp static`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：delete a static ARP entry
- 合法语法：

  ```text
  undo arp static IP MAC bridge-domain BD
  ```

### `undo arp timeout`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：restore the default IPv4 neighbor aging time
- 合法语法：

  ```text
  undo arp timeout
  ```

### `undo bandwidth`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：Remove the logical interface bandwidth
- 合法语法：

  ```text
  undo bandwidth
  ```

### `undo bfd`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`系统视图`（也可从其他配置视图直接调用）
- CLI 帮助：delete a BFD session or disable BFD
- 合法语法：

  ```text
  undo bfd [NAME]
  ```

### `undo bridge-domain`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`接口视图`、`系统视图`
- CLI 帮助：delete a bridge-domain；remove the interface from a bridge-domain
- 合法语法：

  ```text
  undo bridge-domain
  ```
  ```text
  undo bridge-domain ID
  ```

### `undo bypass source`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：clear the EVPN VXLAN source
- 合法语法：

  ```text
  undo bypass source
  ```

### `undo cpu isolation enable`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`dataplane`
- CLI 帮助：Remove this dataplane setting
- 合法语法：

  ```text
  undo cpu isolation enable
  ```

### `undo cpu main-core`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`dataplane`
- CLI 帮助：Remove this dataplane setting
- 合法语法：

  ```text
  undo cpu main-core
  ```

### `undo cpu worker-cores`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`dataplane`
- CLI 帮助：Remove this dataplane setting
- 合法语法：

  ```text
  undo cpu worker-cores
  ```

### `undo description`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`系统视图`（也可从其他配置视图直接调用）
- CLI 帮助：Set the rule description；clear ACL description；clear NAT policy description；clear NAT rule description；clear NVE description；clear bridge-domain description；delete group description；delete the VLAN description；delete the VPN instance description；delete the interface description；remove the node description
- 合法语法：

  ```text
  undo description
  ```

### `undo descriptors`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`dataplane-if`
- CLI 帮助：Restore default descriptors
- 合法语法：

  ```text
  undo descriptors
  ```

### `undo destination`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`WireGuard Peer视图`、`amneziawg-peer`、`接口视图`
- CLI 帮助：clear the peer endpoint；clear the tunnel destination IP address
- 合法语法：

  ```text
  undo destination
  ```

### `undo device`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`dataplane`
- CLI 帮助：Remove a PCI port assignment
- 合法语法：

  ```text
  undo device PCI-BDF
  ```

### `undo dhcp client classless-route enable`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：do not install learned classless routes
- 合法语法：

  ```text
  undo dhcp client classless-route enable
  ```

### `undo dhcp client default-route enable`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：do not install the learned default route
- 合法语法：

  ```text
  undo dhcp client default-route enable
  ```

### `undo dhcp client default-route preference`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：restore the DHCP default route preference
- 合法语法：

  ```text
  undo dhcp client default-route preference
  ```

### `undo dhcp client-relay shutdown`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：Resume configured DHCP client and relay on this interface
- 合法语法：

  ```text
  undo dhcp client-relay shutdown
  ```

### `undo dhcp relay server-ip`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：remove a DHCPv4 relay server
- 合法语法：

  ```text
  undo dhcp relay server-ip X.X.X.X
  ```

### `undo dhcp select`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：disable the DHCPv4 server or relay role
- 合法语法：

  ```text
  undo dhcp select
  ```

### `undo dhcp server dns-list`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：remove interface-pool DNS servers
- 合法语法：

  ```text
  undo dhcp server dns-list [X.X.X.X]
  ```

### `undo dhcp server domain-name`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：remove the interface-pool domain name
- 合法语法：

  ```text
  undo dhcp server domain-name
  ```

### `undo dhcp server excluded-ip-address`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：remove an interface-pool exclusion
- 合法语法：

  ```text
  undo dhcp server excluded-ip-address START [END]
  ```

### `undo dhcp server gateway-list`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：restore the interface-address gateway default
- 合法语法：

  ```text
  undo dhcp server gateway-list [X.X.X.X]
  ```

### `undo dhcp server ip-range`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：restore allocation from the interface primary subnet
- 合法语法：

  ```text
  undo dhcp server ip-range
  ```

### `undo dhcp server lease`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：restore the default interface-pool lease
- 合法语法：

  ```text
  undo dhcp server lease
  ```

### `undo dhcp server static-bind ip-address`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：remove an interface-pool static binding
- 合法语法：

  ```text
  undo dhcp server static-bind ip-address X.X.X.X
  ```

### `undo dhcpv6 client information-request`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：disable DHCPv6 information requests
- 合法语法：

  ```text
  undo dhcpv6 client information-request
  ```

### `undo dhcpv6 client pd`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：disable DHCPv6 prefix delegation
- 合法语法：

  ```text
  undo dhcpv6 client pd
  ```

### `undo dhcpv6 duid`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`系统视图`（也可从其他配置视图直接调用）
- CLI 帮助：restore the default DHCPv6 server identifier
- 合法语法：

  ```text
  undo dhcpv6 duid
  ```

### `undo dhcpv6 pool`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`系统视图`（也可从其他配置视图直接调用）
- CLI 帮助：delete an IPv6 address pool
- 合法语法：

  ```text
  undo dhcpv6 pool NAME
  ```

### `undo dhcpv6 relay destination`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：remove a DHCPv6 relay destination
- 合法语法：

  ```text
  undo dhcpv6 relay destination X:X::X
  ```

### `undo dhcpv6 relay interface`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：remove a DHCPv6 relay upper interface
- 合法语法：

  ```text
  undo dhcpv6 relay interface IF
  ```

### `undo dhcpv6 server`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：disable the DHCPv6 server
- 合法语法：

  ```text
  undo dhcpv6 server
  ```

### `undo duplex`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：Allow all supported duplex modes
- 合法语法：

  ```text
  undo duplex
  ```

### `undo enable dhcp server`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`系统视图`（也可从其他配置视图直接调用）
- CLI 帮助：disable DHCP servers
- 合法语法：

  ```text
  undo enable dhcp server
  ```

### `undo encapsulation`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：remove the sub-interface encapsulation
- 合法语法：

  ```text
  undo encapsulation
  ```

### `undo esi`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：remove the Ethernet segment identifier
- 合法语法：

  ```text
  undo esi
  ```

### `undo eth-trunk`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：leave the aggregate interface
- 合法语法：

  ```text
  undo eth-trunk [INTEGER<0-99>]
  ```

### `undo flow-steering enable`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：disable ingress worker steering on the interface
- 合法语法：

  ```text
  undo flow-steering enable
  ```

### `undo gre key`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：clear the GRE key
- 合法语法：

  ```text
  undo gre key
  ```

### `undo hardware offload`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`dataplane-if`、`接口视图`
- CLI 帮助：disable hardware offload use
- 合法语法：

  ```text
  undo hardware offload OFFLOAD [OFFLOAD ...]
  ```

### `undo icmp`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：configure locally generated IPv4 ICMP suppression
- 合法语法：

  ```text
  undo icmp name NAME | type TYPE [code CODE]
  ```

### `undo iommu enable`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`dataplane`
- CLI 帮助：Remove this dataplane setting
- 合法语法：

  ```text
  undo iommu enable
  ```

### `undo ip address`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：delete an IPv4 address
- 合法语法：

  ```text
  undo ip address [IP MASK]
  ```

### `undo ip address dhcp-alloc`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：disable the DHCPv4 client
- 合法语法：

  ```text
  undo ip address dhcp-alloc
  ```

### `undo ip bind vpn`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：unbind the interface from a VPN instance
- 合法语法：

  ```text
  undo ip bind vpn NAME
  ```

### `undo ip pool`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`系统视图`（也可从其他配置视图直接调用）
- CLI 帮助：delete an IPv4 address pool
- 合法语法：

  ```text
  undo ip pool NAME
  ```

### `undo ip urpf`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：disable ip uRPF on the interface
- 合法语法：

  ```text
  undo ip urpf
  ```

### `undo ipv6 address`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：delete an IPv6 address
- 合法语法：

  ```text
  undo ipv6 address [IP PREFIXLEN]
  ```

### `undo ipv6 address auto dhcp`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：disable the stateful DHCPv6 client
- 合法语法：

  ```text
  undo ipv6 address auto dhcp
  ```

### `undo ipv6 address auto global`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：disable derive IPv6 addresses from router advertisements
- 合法语法：

  ```text
  undo ipv6 address auto global
  ```

### `undo ipv6 address auto global default`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：disable automatic global IPv6 addresses and RA default routes
- 合法语法：

  ```text
  undo ipv6 address auto global default
  ```

### `undo ipv6 address auto link-local`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：remove explicit link-local-only address generation
- 合法语法：

  ```text
  undo ipv6 address auto link-local
  ```

### `undo ipv6 address dhcpv6-prefix`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：remove an address derived from a delegated prefix
- 合法语法：

  ```text
  undo ipv6 address dhcpv6-prefix PREFIX-NAME
  ```

### `undo ipv6 enable`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：disable IPv6 after removing its dependent configuration
- 合法语法：

  ```text
  undo ipv6 enable
  ```

### `undo ipv6 nd autoconfig managed-address-flag`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：clear the RA managed-address flag
- 合法语法：

  ```text
  undo ipv6 nd autoconfig managed-address-flag
  ```

### `undo ipv6 nd autoconfig other-flag`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：clear the RA other-configuration flag
- 合法语法：

  ```text
  undo ipv6 nd autoconfig other-flag
  ```

### `undo ipv6 nd ra default-route enable`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：disable install default routes learned from router advertisements
- 合法语法：

  ```text
  undo ipv6 nd ra default-route enable
  ```

### `undo ipv6 nd ra halt`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：send router advertisements
- 合法语法：

  ```text
  undo ipv6 nd ra halt
  ```

### `undo ipv6 nd ra lifetime`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：restore the default 1800-second router lifetime
- 合法语法：

  ```text
  undo ipv6 nd ra lifetime
  ```

### `undo ipv6 nd ra prefix`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：remove an advertised prefix or all explicit RA prefixes
- 合法语法：

  ```text
  undo ipv6 nd ra prefix [IP PREFIXLEN]
  ```

### `undo ipv6 urpf`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：disable ipv6 uRPF on the interface
- 合法语法：

  ```text
  undo ipv6 urpf
  ```

### `undo isis authentication-mode`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：Disable routing authentication
- 合法语法：

  ```text
  undo isis authentication-mode
  ```

### `undo isis bfd`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：restore ISIS BFD timers
- 合法语法：

  ```text
  undo isis bfd {min-tx-interval | min-rx-interval | detect-multiplier} ...
  ```

### `undo isis bfd enable`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：disable ISIS BFD on this interface
- 合法语法：

  ```text
  undo isis bfd enable
  ```

### `undo isis circuit-level`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：restore the IS-IS circuit level
- 合法语法：

  ```text
  undo isis circuit-level
  ```

### `undo isis circuit-type`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：restore the IS-IS link type
- 合法语法：

  ```text
  undo isis circuit-type
  ```

### `undo isis cost`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：restore IS-IS interface metric
- 合法语法：

  ```text
  undo isis cost
  ```

### `undo isis enable`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：disable IS-IS on an interface
- 合法语法：

  ```text
  undo isis enable
  ```

### `undo isis ipv6-enable`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：disable IPv6 IS-IS on an interface
- 合法语法：

  ```text
  undo isis ipv6-enable INTEGER<1-65535>
  ```

### `undo isis passive`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：restore IS-IS interface
- 合法语法：

  ```text
  undo isis passive
  ```

### `undo isis prefix-sid`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：Withdraw the loopback Prefix SID
- 合法语法：

  ```text
  undo isis prefix-sid
  ```

### `undo isis priority`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：Restore the default IS-IS DIS priority
- 合法语法：

  ```text
  undo isis priority [level-1|level-2]
  ```

### `undo isis small-hello`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：Restore padding in IS-IS Hello packets
- 合法语法：

  ```text
  undo isis small-hello
  ```

### `undo isis timer csnp`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：Restore the default IS-IS CSNP interval
- 合法语法：

  ```text
  undo isis timer csnp [level-1|level-2]
  ```

### `undo isis timer hello`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：Restore the default IS-IS Hello interval
- 合法语法：

  ```text
  undo isis timer hello [level-1|level-2]
  ```

### `undo isis timer psnp`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：Restore the default IS-IS PSNP interval
- 合法语法：

  ```text
  undo isis timer psnp [level-1|level-2]
  ```

### `undo l2 binding vlan`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`BD视图`
- CLI 帮助：remove VLAN binding from this bridge-domain
- 合法语法：

  ```text
  undo l2 binding vlan
  ```

### `undo lcp host`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：delete the Linux control-plane interface mapping
- 合法语法：

  ```text
  undo lcp host
  ```

### `undo lldp enable`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：disable LLDP on this physical interface
- 合法语法：

  ```text
  undo lldp enable
  ```

### `undo log-threshold input-rate`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：Set or reset the bandwidth alarm threshold
- 合法语法：

  ```text
  undo log-threshold input-rate
  ```

### `undo log-threshold output-rate`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：Set or reset the bandwidth alarm threshold
- 合法语法：

  ```text
  undo log-threshold output-rate
  ```

### `undo mac-address`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`control-plane-set`、`接口视图`
- CLI 帮助：Edit a set member；restore the default interface MAC address
- 合法语法：

  ```text
  undo mac-address
  ```
  ```text
  undo mac-address <VALUE>
  ```

### `undo mac-address aging-time`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：restore the default dynamic MAC address aging time
- 合法语法：

  ```text
  undo mac-address aging-time
  ```

### `undo mac-address learn-limit`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`dataplane`
- CLI 帮助：Restore the default table limit
- 合法语法：

  ```text
  undo mac-address learn-limit
  ```

### `undo mac-address static`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：delete a static MAC address
- 合法语法：

  ```text
  undo mac-address static MAC IF bridge-domain BD
  ```

### `undo memory hugepages`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`dataplane`
- CLI 帮助：Remove a NUMA hugepage reservation
- 合法语法：

  ```text
  undo memory hugepages [numa NODE]
  ```

### `undo mode`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`dataplane-if`、`接口视图`
- CLI 帮助：Restore Linux kernel mode；restore manual aggregate mode
- 合法语法：

  ```text
  undo mode
  ```

### `undo mtu`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：restore the default interface MTU
- 合法语法：

  ```text
  undo mtu
  ```

### `undo nat-policy`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：unbind a NAT policy from this interface
- 合法语法：

  ```text
  undo nat-policy [NAME] [{ inbound | outbound }]
  ```

### `undo negotiation auto`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：Disable link auto-negotiation
- 合法语法：

  ```text
  undo negotiation auto
  ```

### `undo neighbor ipv4 limit`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`dataplane`
- CLI 帮助：Restore the default table limit
- 合法语法：

  ```text
  undo neighbor ipv4 limit
  ```

### `undo neighbor ipv6 limit`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`dataplane`
- CLI 帮助：Restore the default table limit
- 合法语法：

  ```text
  undo neighbor ipv6 limit
  ```

### `undo ospf authentication-mode`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：Restore inherited authentication
- 合法语法：

  ```text
  undo ospf authentication-mode
  ```

### `undo ospf bfd`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：restore OSPF BFD timers
- 合法语法：

  ```text
  undo ospf bfd {min-tx-interval | min-rx-interval | detect-multiplier} ...
  ```

### `undo ospf bfd enable`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：disable OSPF BFD on this interface
- 合法语法：

  ```text
  undo ospf bfd enable
  ```

### `undo ospf cost`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：restore OSPF interface cost
- 合法语法：

  ```text
  undo ospf cost
  ```

### `undo ospf dr-priority`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：restore the default OSPF interface router priority
- 合法语法：

  ```text
  undo ospf dr-priority
  ```

### `undo ospf enable`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：disable OSPF on an interface
- 合法语法：

  ```text
  undo ospf enable INTEGER<1-65535>
  ```

### `undo ospf network-type`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：restore the default OSPF interface network type
- 合法语法：

  ```text
  undo ospf network-type
  ```

### `undo ospf passive`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：restore OSPF Hellos on this interface
- 合法语法：

  ```text
  undo ospf passive
  ```

### `undo ospf timer dead`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：restore the default OSPF interface dead
- 合法语法：

  ```text
  undo ospf timer dead
  ```

### `undo ospf timer hello`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：restore the default OSPF interface hello
- 合法语法：

  ```text
  undo ospf timer hello
  ```

### `undo ospf timer retransmit`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：restore the default OSPF interface retransmit
- 合法语法：

  ```text
  undo ospf timer retransmit
  ```

### `undo ospf timer transmit-delay`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：restore the default OSPF interface transmit-delay
- 合法语法：

  ```text
  undo ospf timer transmit-delay
  ```

### `undo ospfv3`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`接口视图`、`系统视图`
- CLI 帮助：delete an OSPFv3 process；disable OSPFv3 on an interface
- 合法语法：

  ```text
  undo ospfv3 INTEGER<1-65535>
  ```
  ```text
  undo ospfv3 INTEGER<1-65535> area X.X.X.X
  ```

### `undo ospfv3 authentication-mode`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：Restore inherited authentication
- 合法语法：

  ```text
  undo ospfv3 authentication-mode
  ```

### `undo ospfv3 bfd`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：restore OSPFV3 BFD timers
- 合法语法：

  ```text
  undo ospfv3 bfd {min-tx-interval | min-rx-interval | detect-multiplier} ...
  ```

### `undo ospfv3 bfd enable`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：disable OSPFV3 BFD on this interface
- 合法语法：

  ```text
  undo ospfv3 bfd enable
  ```

### `undo ospfv3 cost`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：restore OSPFv3 interface cost
- 合法语法：

  ```text
  undo ospfv3 cost
  ```

### `undo ospfv3 dr-priority`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：restore OSPFv3 interface router priority
- 合法语法：

  ```text
  undo ospfv3 dr-priority
  ```

### `undo ospfv3 network-type`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：restore OSPFv3 interface network type
- 合法语法：

  ```text
  undo ospfv3 network-type
  ```

### `undo ospfv3 peer`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：Remove an OSPFv3 static neighbor
- 合法语法：

  ```text
  undo ospfv3 peer X:X::X
  ```

### `undo ospfv3 timer dead`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：restore the default OSPFV3 interface dead
- 合法语法：

  ```text
  undo ospfv3 timer dead
  ```

### `undo ospfv3 timer hello`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：restore the default OSPFV3 interface hello
- 合法语法：

  ```text
  undo ospfv3 timer hello
  ```

### `undo ospfv3 timer retransmit`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：restore the default OSPFV3 interface retransmit
- 合法语法：

  ```text
  undo ospfv3 timer retransmit
  ```

### `undo ospfv3 timer transmit-delay`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：restore the default OSPFV3 interface transmit-delay
- 合法语法：

  ```text
  undo ospfv3 timer transmit-delay
  ```

### `undo port default vlan`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：restore the access port default VLAN to 1
- 合法语法：

  ```text
  undo port default vlan
  ```

### `undo port hybrid pvid vlan`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：set Hybrid PVID
- 合法语法：

  ```text
  undo port hybrid pvid vlan
  ```

### `undo port hybrid tagged vlan`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：configure Hybrid VLAN membership and egress tag mode
- 合法语法：

  ```text
  undo port hybrid tagged vlan VLAN-LIST
  ```

### `undo port hybrid untagged vlan`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：configure Hybrid VLAN membership and egress tag mode
- 合法语法：

  ```text
  undo port hybrid untagged vlan VLAN-LIST
  ```

### `undo port link-type`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：restore portswitch-only L2 mode (access VLAN 1)
- 合法语法：

  ```text
  undo port link-type
  ```

### `undo port trunk allow-pass vlan`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：remove allowed VLANs from a trunk port
- 合法语法：

  ```text
  undo port trunk allow-pass vlan { VLAN-LIST | all }
  ```

### `undo port trunk pvid vlan`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：restore the trunk native VLAN to 1
- 合法语法：

  ```text
  undo port trunk pvid vlan [VLAN-ID]
  ```

### `undo port vlan-stacking vlan`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：map customer VLANs to a QinQ service VLAN
- 合法语法：

  ```text
  undo port vlan-stacking vlan VLAN-ID [to VLAN-ID] ... stack-vlan VLAN-ID
  ```

### `undo portswitch`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：return the aggregate to Layer 3 mode；return the interface to L3 mode
- 合法语法：

  ```text
  undo portswitch
  ```

### `undo privatekey`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：clear AmneziaWG key；clear WireGuard key
- 合法语法：

  ```text
  undo privatekey
  ```

### `undo qos lr`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`VLAN视图`、`接口视图`
- CLI 帮助：remove interface or VLAN rate limit
- 合法语法：

  ```text
  undo qos lr { inbound | outbound }
  ```

### `undo queues`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`dataplane-if`
- CLI 帮助：Restore default queues
- 合法语法：

  ```text
  undo queues
  ```

### `undo rewrite pop`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：restore the legacy default VLAN rewrite
- 合法语法：

  ```text
  undo rewrite pop
  ```

### `undo rip authentication-mode`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：Disable routing authentication
- 合法语法：

  ```text
  undo rip authentication-mode
  ```

### `undo rip bfd`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：restore RIP BFD timers
- 合法语法：

  ```text
  undo rip bfd {min-tx-interval | min-rx-interval | detect-multiplier} ...
  ```

### `undo rip bfd enable`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：disable RIP BFD on this interface
- 合法语法：

  ```text
  undo rip bfd enable
  ```

### `undo rip input`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：Stop receiving RIP updates
- 合法语法：

  ```text
  undo rip input
  ```

### `undo rip output`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：Stop sending RIP updates
- 合法语法：

  ```text
  undo rip output
  ```

### `undo rip poison-reverse`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：Disable poison reverse
- 合法语法：

  ```text
  undo rip poison-reverse
  ```

### `undo rip split-horizon`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：Disable split horizon
- 合法语法：

  ```text
  undo rip split-horizon
  ```

### `undo ripng poison-reverse`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：Disable poison reverse
- 合法语法：

  ```text
  undo ripng poison-reverse
  ```

### `undo ripng split-horizon`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：Disable split horizon
- 合法语法：

  ```text
  undo ripng split-horizon
  ```

### `undo route-static group`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`系统视图`（也可从其他配置视图直接调用）
- CLI 帮助：Delete an IPv4 or IPv6 static route group
- 合法语法：

  ```text
  undo route-static group [ipv6] GROUP
  ```

### `undo shutdown`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`BFD会话视图`、`接口视图`
- CLI 帮助：bring the interface up；undo shutdown
- 合法语法：

  ```text
  undo shutdown
  ```

### `undo source`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`WireGuard Peer视图`、`amneziawg-peer`、`接口视图`
- CLI 帮助：clear AmneziaWG source；clear NVE source address；clear WireGuard source；clear the tunnel source IP address；use automatic peer source selection
- 合法语法：

  ```text
  undo source
  ```

### `undo source-port`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：use a dynamic AmneziaWG client source port；use a dynamic WireGuard client source port
- 合法语法：

  ```text
  undo source-port
  ```

### `undo speed`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：Allow all supported speeds
- 合法语法：

  ```text
  undo speed
  ```

### `undo statistic enable`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`NAT策略视图`、`NAT规则视图`、`VLAN视图`、`control-plane-rule`、`接口视图`
- CLI 帮助：Configure rule counters；disable counters for this NAT policy；disable counters for this NAT rule；disable detailed interface packet statistics；disable traffic statistics for this VLAN
- 合法语法：

  ```text
  undo statistic enable
  ```

### `undo tcp mss`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：remove TCP MSS clamping from the interface
- 合法语法：

  ```text
  undo tcp mss
  ```

### `undo traffic-filter`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：remove an ACL from the interface
- 合法语法：

  ```text
  undo traffic-filter { inbound | outbound }
  ```

### `undo traffic-policy`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`VLAN视图`、`接口视图`
- CLI 帮助：remove an MQC traffic policy from the interface；remove the shared MQC policy from this VLAN
- 合法语法：

  ```text
  undo traffic-policy [inbound]
  ```
  ```text
  undo traffic-policy [inbound|outbound]
  ```

### `undo trunkport`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：remove physical member ports
- 合法语法：

  ```text
  undo trunkport INTERFACE [to INTERFACE]
  ```

### `undo tunnel-protocol`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：clear the tunnel encapsulation protocol
- 合法语法：

  ```text
  undo tunnel-protocol
  ```

### `undo vlan`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：delete a VLAN
- 合法语法：

  ```text
  undo vlan VLAN-ID [to VLAN-ID]
  ```

### `undo vlan batch`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：delete VLANs in a batch
- 合法语法：

  ```text
  undo vlan batch { VLAN-ID [to VLAN-ID] } *
  ```

### `undo vlan-type`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：remove the sub-interface VLAN binding
- 合法语法：

  ```text
  undo vlan-type
  ```

### `undo vni`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：remove a VNI or selected head-end peers
- 合法语法：

  ```text
  undo vni VNI [head-end peer-list PEER]
  ```

### `undo vrrp vrid`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：delete or reset an IPv4 VRRP group
- 合法语法：

  ```text
  undo vrrp vrid INTEGER<1-255> [...]
  ```

### `undo vrrp6 vrid`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：delete or reset an IPv6 VRRPv3 group
- 合法语法：

  ```text
  undo vrrp6 vrid INTEGER<1-255> [...]
  ```

### `undo vxlan anycast-gateway enable`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：disable the distributed VXLAN anycast gateway
- 合法语法：

  ```text
  undo vxlan anycast-gateway enable
  ```

### `undo vxlan vni`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`BD视图`、`VPN实例视图`
- CLI 帮助：clear the VXLAN VNI；remove the L3VNI from the VPN instance
- 合法语法：

  ```text
  undo vxlan vni
  ```

### `undo wireguard-profile`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：unbind a WireGuard profile
- 合法语法：

  ```text
  undo wireguard-profile
  ```

### `vlan`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`系统视图`（也可从其他配置视图直接调用）
- CLI 帮助：create a VLAN and enter VLAN view
- 合法语法：

  ```text
  vlan VLAN-ID [to VLAN-ID]
  ```

### `vlan batch`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：create VLANs in a batch
- 合法语法：

  ```text
  vlan batch { VLAN-ID [to VLAN-ID] } *
  ```

### `vlan-type dot1q`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：bind the sub-interface to a VLAN (dot1q)
- 合法语法：

  ```text
  vlan-type dot1q VLAN-ID [inner VLAN-ID]
  ```

### `vni`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：add a head-end peer for a VNI
- 合法语法：

  ```text
  vni VNI head-end peer-list PEER
  ```

### `vrrp vrid`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：configure an IPv4 VRRP group
- 合法语法：

  ```text
  vrrp vrid INTEGER<1-255> ...
  ```

### `vrrp6 vrid`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：configure an IPv6 VRRPv3 group
- 合法语法：

  ```text
  vrrp6 vrid INTEGER<1-255> ...
  ```

### `vxlan anycast-gateway enable`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：enable the distributed VXLAN anycast gateway
- 合法语法：

  ```text
  vxlan anycast-gateway enable
  ```

### `vxlan vni`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`BD视图`、`VPN实例视图`
- CLI 帮助：bind an L3VNI to the VPN instance；set the VXLAN VNI for this bridge-domain
- 合法语法：

  ```text
  vxlan vni VNI
  ```

### `wireguard profile`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`系统视图`（也可从其他配置视图直接调用）
- CLI 帮助：enter a WireGuard profile
- 合法语法：

  ```text
  wireguard profile NAME
  ```

### `wireguard-profile`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：bind a WireGuard profile
- 合法语法：

  ```text
  wireguard-profile NAME
  ```

## IP、VPN 与静态路由

### `auto-refresh enable`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`静态路由组视图`
- CLI 帮助：enable automatic remote-list refresh
- 合法语法：

  ```text
  auto-refresh enable
  ```

### `auto-refresh interval`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`静态路由组视图`
- CLI 帮助：set the remote-list refresh interval
- 合法语法：

  ```text
  auto-refresh interval INTEGER<5-10080>
  ```

### `display ip extcommunity-filter`

- 类别：只读显示命令
- 执行效果：显示设备配置或运行状态，不修改配置。
- 视图：`任意允许视图`
- CLI 帮助：display ordered route filters
- 合法语法：

  ```text
  display ip extcommunity-filter [NAME]
  ```

### `display ip fib`

- 类别：只读显示命令
- 执行效果：显示设备配置或运行状态，不修改配置。
- 视图：`任意允许视图`
- CLI 帮助：display the effective VPP IPv4 forwarding table
- 合法语法：

  ```text
  display ip fib [vpn-instance VRF] [ADDRESS [LENGTH | MASK] | PREFIX/LENGTH]
  ```

### `display ip interface brief`

- 类别：只读显示命令
- 执行效果：显示设备配置或运行状态，不修改配置。
- 视图：`任意允许视图`
- CLI 帮助：display IPv4 interface brief
- 合法语法：

  ```text
  display ip interface brief
  ```

### `display ip large-community-filter`

- 类别：只读显示命令
- 执行效果：显示设备配置或运行状态，不修改配置。
- 视图：`任意允许视图`
- CLI 帮助：display ordered route filters
- 合法语法：

  ```text
  display ip large-community-filter [NAME]
  ```

### `display ip pool`

- 类别：只读显示命令
- 执行效果：显示设备配置或运行状态，不修改配置。
- 视图：`用户视图`、`系统视图`
- CLI 帮助：display IPv4 address pools and server leases
- 合法语法：

  ```text
  display ip pool [name NAME | interface TYPE N] [all | used] [verbose]
  ```

### `display ip routing-table`

- 类别：只读显示命令
- 执行效果：显示设备配置或运行状态，不修改配置。
- 视图：`任意允许视图`
- CLI 帮助：display the IPv4 routing table
- 合法语法：

  ```text
  display ip routing-table [vpn-instance NAME | all-vpn-instance] [X.X.X.X [INTEGER<0-32> | X.X.X.X] [longer-match]] [protocol PROTO [inactive]] [statistics | route-number | verbose | all-routes] [limit N]
  ```

### `display ip routing-table group`

- 类别：只读显示命令
- 执行效果：显示设备配置或运行状态，不修改配置。
- 视图：`任意允许视图`
- CLI 帮助：display IPv4 static route group applications
- 合法语法：

  ```text
  display ip routing-table group [GROUP] [route PREFIX] [verbose]
  ```

### `display ip vpn-instance`

- 类别：只读显示命令
- 执行效果：显示设备配置或运行状态，不修改配置。
- 视图：`任意允许视图`
- CLI 帮助：display VPN-instance information
- 合法语法：

  ```text
  display ip vpn-instance [NAME | interface | verbose]
  ```

### `display ip vpn-instance interface`

- 类别：只读显示命令
- 执行效果：显示设备配置或运行状态，不修改配置。
- 视图：`任意允许视图`
- CLI 帮助：display interfaces bound to VPN instances
- 合法语法：

  ```text
  display ip vpn-instance interface
  ```

### `display ip vpn-instance verbose`

- 类别：只读显示命令
- 执行效果：显示设备配置或运行状态，不修改配置。
- 视图：`任意允许视图`
- CLI 帮助：display verbose VPN-instance information
- 合法语法：

  ```text
  display ip vpn-instance verbose
  ```

### `display ipv6 fib`

- 类别：只读显示命令
- 执行效果：显示设备配置或运行状态，不修改配置。
- 视图：`任意允许视图`
- CLI 帮助：display IPv6 FIB information
- 合法语法：

  ```text
  display ipv6 fib [vpn-instance VRF] [ADDRESS [LENGTH] | PREFIX/LENGTH]
  ```

### `display ipv6 interface`

- 类别：只读显示命令
- 执行效果：显示设备配置或运行状态，不修改配置。
- 视图：`任意允许视图`
- CLI 帮助：display IPv6 interface state and addresses
- 合法语法：

  ```text
  display ipv6 interface [IF | TYPE N]
  ```

### `display ipv6 interface brief`

- 类别：只读显示命令
- 执行效果：显示设备配置或运行状态，不修改配置。
- 视图：`任意允许视图`
- CLI 帮助：display IPv6 interface brief
- 合法语法：

  ```text
  display ipv6 interface brief
  ```

### `display ipv6 nd`

- 类别：只读显示命令
- 执行效果：显示设备配置或运行状态，不修改配置。
- 视图：`任意允许视图`
- CLI 帮助：display IPv6 neighbor discovery information
- 合法语法：

  ```text
  display ipv6 nd
  ```

### `display ipv6 neighbors`

- 类别：只读显示命令
- 执行效果：显示设备配置或运行状态，不修改配置。
- 视图：`任意允许视图`
- CLI 帮助：display IPv6 neighbor information
- 合法语法：

  ```text
  display ipv6 neighbors [IPV6 | interface IF | vpn-instance VRF | static | dynamic]
  ```

### `display ipv6 pathmtu`

- 类别：只读显示命令
- 执行效果：显示设备配置或运行状态，不修改配置。
- 视图：`任意允许视图`
- CLI 帮助：display IPv6 path MTU information
- 合法语法：

  ```text
  display ipv6 pathmtu [vpn-instance VRF]
  ```

### `display ipv6 pool`

- 类别：只读显示命令
- 执行效果：显示设备配置或运行状态，不修改配置。
- 视图：`用户视图`、`系统视图`
- CLI 帮助：display IPv6 pool information and server leases
- 合法语法：

  ```text
  display ipv6 pool [name NAME] [all | used] [verbose]
  ```

### `display ipv6 prefix`

- 类别：只读显示命令
- 执行效果：显示设备配置或运行状态，不修改配置。
- 视图：`任意允许视图`
- CLI 帮助：display IPv6 prefix-list information
- 合法语法：

  ```text
  display ipv6 prefix [NAME [verbose|first-match PREFIX]]
  ```

### `display ipv6 routing-table`

- 类别：只读显示命令
- 执行效果：显示设备配置或运行状态，不修改配置。
- 视图：`任意允许视图`
- CLI 帮助：display the IPv6 routing table
- 合法语法：

  ```text
  display ipv6 routing-table [vpn-instance NAME | all-vpn-instance] [X:X::X:X [INTEGER<0-128>] [longer-match]] [protocol PROTO [inactive]] [statistics | route-number | verbose | all-routes] [limit N]
  ```

### `display ipv6 routing-table group`

- 类别：只读显示命令
- 执行效果：显示设备配置或运行状态，不修改配置。
- 视图：`任意允许视图`
- CLI 帮助：display IPv6 static route group applications
- 合法语法：

  ```text
  display ipv6 routing-table group [GROUP] [route PREFIX] [verbose]
  ```

### `display ipv6 urpf`

- 类别：只读显示命令
- 执行效果：显示设备配置或运行状态，不修改配置。
- 视图：`任意允许视图`
- CLI 帮助：display IPv6 URPF information
- 合法语法：

  ```text
  display ipv6 urpf
  ```

### `display route-static group`

- 类别：只读显示命令
- 执行效果：显示设备配置或运行状态，不修改配置。
- 视图：`任意允许视图`
- CLI 帮助：Display IPv4/IPv6 static route groups
- 合法语法：

  ```text
  display route-static group { download | [ipv6] [GROUP] [verbose] }
  ```

### `import route-group ipv4`

- 类别：即时运维命令
- 执行效果：立即执行受权限控制的运维动作，不写入配置。
- 视图：`用户视图`
- CLI 帮助：import a CIDR list from the current user's route-groupd inbox
- 合法语法：

  ```text
  import route-group ipv4 FILE [sha256 HEX]
  ```

### `import route-group ipv6`

- 类别：即时运维命令
- 执行效果：立即执行受权限控制的运维动作，不写入配置。
- 视图：`用户视图`
- CLI 帮助：import a CIDR list from the current user's route-groupd inbox
- 合法语法：

  ```text
  import route-group ipv6 FILE [sha256 HEX]
  ```

### `ip extcommunity-filter advanced`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：configure an ordered route filter
- 合法语法：

  ```text
  ip extcommunity-filter advanced NAME [index INDEX] {permit|deny} EXPRESSION
  ```

### `ip extcommunity-filter basic`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：configure an ordered route filter
- 合法语法：

  ```text
  ip extcommunity-filter basic NAME [index INDEX] {permit|deny} EXPRESSION
  ```

### `ip large-community-filter advanced`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：configure an ordered route filter
- 合法语法：

  ```text
  ip large-community-filter advanced NAME [index INDEX] {permit|deny} EXPRESSION
  ```

### `ip large-community-filter basic`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：configure an ordered route filter
- 合法语法：

  ```text
  ip large-community-filter basic NAME [index INDEX] {permit|deny} EXPRESSION
  ```

### `ip route-static`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：configure a static IPv4 route
- 合法语法：

  ```text
  ip route-static [vpn-instance DEST-VPN] DEST MASK { NULL 0 | NH | TYPE N [NH] | vpn-instance NH-VRF [NH] } [preference PREF | tag TAG | track bfd-session NAME] * [description TEXT]
  ```

### `ip route-static default-preference`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：set the preference for subsequently configured static routes
- 合法语法：

  ```text
  ip route-static default-preference INTEGER<1-255>
  ```

### `ip route-static group`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：apply a static route group
- 合法语法：

  ```text
  ip route-static group [vpn-instance DEST-VPN] GROUP PATH
  ```

### `ipv4-family`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`VPN地址族视图`、`VPN实例视图`
- CLI 帮助：enter the IPv4 address-family view
- 合法语法：

  ```text
  ipv4-family
  ```

### `ipv6 nd max-number`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：set the IPv6 neighbor database capacity
- 合法语法：

  ```text
  ipv6 nd max-number INTEGER<1-4294967295>
  ```

### `ipv6 nd recycle`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：configure IPv6 neighbor recycling at capacity
- 合法语法：

  ```text
  ipv6 nd recycle { enable | disable }
  ```

### `ipv6 nd stale-timeout`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：set the dynamic IPv6 neighbor stale aging time
- 合法语法：

  ```text
  ipv6 nd stale-timeout INTEGER<60-172800>
  ```

### `ipv6 neighbor`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：configure a static IPv6 neighbor
- 合法语法：

  ```text
  ipv6 neighbor IPV6 MAC interface IF
  ```

### `ipv6 route-static`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：configure a static IPv6 route
- 合法语法：

  ```text
  ipv6 route-static [vpn-instance DEST-VPN] DEST PREFIXLEN { NULL 0 | NH | TYPE N [NH] | vpn-instance NH-VRF [NH] } [preference PREF | tag TAG | track bfd-session NAME] * [description TEXT]
  ```

### `ipv6 route-static default-preference`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：set the preference for subsequently configured static routes
- 合法语法：

  ```text
  ipv6 route-static default-preference INTEGER<1-255>
  ```

### `ipv6 route-static group`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：apply a static route group
- 合法语法：

  ```text
  ipv6 route-static group [vpn-instance DEST-VPN] GROUP PATH
  ```

### `ipv6-family`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`VPN地址族视图`、`VPN实例视图`
- CLI 帮助：enter the IPv6 address-family view
- 合法语法：

  ```text
  ipv6-family
  ```

### `route`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`静态路由组视图`
- CLI 帮助：add a route prefix
- 合法语法：

  ```text
  route PREFIX [MASK|PREFIXLEN]
  ```

### `route-distinguisher`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`VPN地址族视图`、`VPN实例视图`、`bridge-domain-evpn`
- CLI 帮助：configure the route distinguisher；set the EVPN route distinguisher
- 合法语法：

  ```text
  route-distinguisher RD
  ```

### `source file`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`静态路由组视图`
- CLI 帮助：use an imported CIDR-list file
- 合法语法：

  ```text
  source file FILE
  ```

### `source url`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`静态路由组视图`
- CLI 帮助：set the remote CIDR-list source
- 合法语法：

  ```text
  source url URL [insecure] [vpn-instance NAME] [resolve-address IP]
  ```

### `undo auto-refresh enable`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`静态路由组视图`
- CLI 帮助：disable automatic remote-list refresh
- 合法语法：

  ```text
  undo auto-refresh enable
  ```

### `undo auto-refresh interval`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`静态路由组视图`
- CLI 帮助：restore the 4320-minute refresh interval
- 合法语法：

  ```text
  undo auto-refresh interval
  ```

### `undo ip extcommunity-filter`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：remove a route filter or an indexed rule
- 合法语法：

  ```text
  undo ip extcommunity-filter NAME [index INDEX]
  ```

### `undo ip large-community-filter`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：remove a route filter or an indexed rule
- 合法语法：

  ```text
  undo ip large-community-filter NAME [index INDEX]
  ```

### `undo ip route-static`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：delete a static IPv4 route
- 合法语法：

  ```text
  undo ip route-static [vpn-instance DEST-VPN] DEST MASK [NULL 0 | NH | TYPE N [NH] [vpn-instance NH-VRF] | vpn-instance NH-VRF [NH]] [track bfd-session]
  ```

### `undo ip route-static default-preference`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：restore the default static route preference of 60
- 合法语法：

  ```text
  undo ip route-static default-preference
  ```

### `undo ip route-static group`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：apply a static route group
- 合法语法：

  ```text
  undo ip route-static group [vpn-instance DEST-VPN] GROUP PATH
  ```

### `undo ip vpn-instance`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：delete a VPN instance
- 合法语法：

  ```text
  undo ip vpn-instance NAME
  ```

### `undo ipv4-family`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`VPN实例视图`
- CLI 帮助：delete the IPv4 address-family
- 合法语法：

  ```text
  undo ipv4-family
  ```

### `undo ipv6 nd max-number`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：restore the VPP default IPv6 neighbor capacity
- 合法语法：

  ```text
  undo ipv6 nd max-number
  ```

### `undo ipv6 nd recycle`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：restore the VPP default IPv6 neighbor recycle policy
- 合法语法：

  ```text
  undo ipv6 nd recycle
  ```

### `undo ipv6 nd stale-timeout`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：restore the default IPv6 neighbor stale aging time
- 合法语法：

  ```text
  undo ipv6 nd stale-timeout
  ```

### `undo ipv6 neighbor`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：delete a static IPv6 neighbor
- 合法语法：

  ```text
  undo ipv6 neighbor IPV6 MAC interface IF
  ```

### `undo ipv6 route-static`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：delete a static IPv6 route
- 合法语法：

  ```text
  undo ipv6 route-static [vpn-instance DEST-VPN] DEST PREFIXLEN [NULL 0 | NH | TYPE N [NH] [vpn-instance NH-VRF] | vpn-instance NH-VRF [NH]] [track bfd-session]
  ```

### `undo ipv6 route-static default-preference`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：restore the default static route preference of 60
- 合法语法：

  ```text
  undo ipv6 route-static default-preference
  ```

### `undo ipv6 route-static group`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：apply a static route group
- 合法语法：

  ```text
  undo ipv6 route-static group [vpn-instance DEST-VPN] GROUP PATH
  ```

### `undo ipv6-family`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`VPN实例视图`
- CLI 帮助：delete the IPv6 address-family
- 合法语法：

  ```text
  undo ipv6-family
  ```

### `undo route`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`静态路由组视图`
- CLI 帮助：delete a route prefix
- 合法语法：

  ```text
  undo route PREFIX [MASK|PREFIXLEN]
  ```

### `undo route-distinguisher`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`VPN地址族视图`、`VPN实例视图`、`bridge-domain-evpn`
- CLI 帮助：clear the EVPN route distinguisher；delete the route distinguisher
- 合法语法：

  ```text
  undo route-distinguisher
  ```

### `undo source file`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`静态路由组视图`
- CLI 帮助：remove the local CIDR-list source
- 合法语法：

  ```text
  undo source file
  ```

### `undo source url`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`静态路由组视图`
- CLI 帮助：remove the remote CIDR-list source
- 合法语法：

  ```text
  undo source url
  ```

### `undo vpn-target`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`VPN地址族视图`、`VPN实例视图`、`bridge-domain-evpn`
- CLI 帮助：configure an EVPN route target；delete a VPN target
- 合法语法：

  ```text
  undo vpn-target RT [ export-extcommunity | import-extcommunity | both ]
  ```
  ```text
  undo vpn-target RT { export-extcommunity | import-extcommunity }
  ```

### `vpn-target`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`VPN地址族视图`、`VPN实例视图`、`bridge-domain-evpn`
- CLI 帮助：configure a VPN target；configure an EVPN route target
- 合法语法：

  ```text
  vpn-target RT { export-extcommunity | import-extcommunity | both }
  ```
  ```text
  vpn-target RT { export-extcommunity | import-extcommunity }
  ```

## 动态路由、策略路由、BFD 与 VRRP

### `abr-summary`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`OSPF Area视图`、`ospfv3-area`
- CLI 帮助：configure an OSPFv3 area summary；configure an area summary
- 合法语法：

  ```text
  abr-summary X.X.X.X X.X.X.X [not-advertise | cost METRIC]
  ```
  ```text
  abr-summary X:X::X:X INTEGER<0-128> [not-advertise | cost METRIC]
  ```

### `advertise l2vpn evpn`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`BGP地址族视图`
- CLI 帮助：export VPN routes to the EVPN address family
- 合法语法：

  ```text
  advertise l2vpn evpn
  ```

### `aggregate`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`BGP地址族视图`
- CLI 帮助：configure a BGP aggregate route
- 合法语法：

  ```text
  aggregate ADDRESS MASK [as-set] [detail-suppressed | suppress-policy NAME] [attribute-policy NAME]
  ```

### `aggregate-address`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`RIPng视图`
- CLI 帮助：advertise a RIPng aggregate
- 合法语法：

  ```text
  aggregate-address X:X::X/M
  ```

### `algorithm`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`路由密钥视图`
- CLI 帮助：Set the key authentication algorithm
- 合法语法：

  ```text
  algorithm { hmac-sha-256 | md5 }
  ```

### `allow-as-set`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`BGP地址族视图`、`BGP视图`
- CLI 帮助：permit AS_SET for all peers and families while an as-set aggregate exists
- 合法语法：

  ```text
  allow-as-set
  ```

### `apply as-path`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`路由策略视图`
- CLI 帮助：Modify the BGP AS path
- 合法语法：

  ```text
  apply as-path {ASNUM [ASNUM ...] [additive] | exclude ASNUM [ASNUM ...]}
  ```

### `apply comm-filter`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`路由策略视图`
- CLI 帮助：remove community attributes selected by a filter
- 合法语法：

  ```text
  apply comm-filter NAME delete
  ```

### `apply community`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`路由策略视图`
- CLI 帮助：set BGP community values
- 合法语法：

  ```text
  apply community {none|VALUE [VALUE ...] [additive]}
  ```

### `apply cost`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`路由策略视图`
- CLI 帮助：set route metric
- 合法语法：

  ```text
  apply cost VALUE
  ```

### `apply extcommunity`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`路由策略视图`
- CLI 帮助：Add BGP route targets
- 合法语法：

  ```text
  apply extcommunity rt RT [rt RT ...] additive
  ```

### `apply extcommunity-filter`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`路由策略视图`
- CLI 帮助：remove extcommunity attributes selected by a filter
- 合法语法：

  ```text
  apply extcommunity-filter NAME delete
  ```

### `apply ip-address next-hop`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`路由策略视图`
- CLI 帮助：set an IPv4 next hop
- 合法语法：

  ```text
  apply ip-address next-hop X.X.X.X
  ```

### `apply ipv6 next-hop`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`路由策略视图`
- CLI 帮助：set an IPv6 next hop
- 合法语法：

  ```text
  apply ipv6 next-hop X:X::X
  ```

### `apply large-community`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`路由策略视图`
- CLI 帮助：set BGP large-community values
- 合法语法：

  ```text
  apply large-community {none|VALUE [VALUE ...] [additive]}
  ```

### `apply large-community-filter`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`路由策略视图`
- CLI 帮助：remove large-community attributes selected by a filter
- 合法语法：

  ```text
  apply large-community-filter NAME delete
  ```

### `apply local-preference`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`路由策略视图`
- CLI 帮助：set local preference
- 合法语法：

  ```text
  apply local-preference VALUE
  ```

### `apply origin`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`路由策略视图`
- CLI 帮助：set the BGP origin attribute
- 合法语法：

  ```text
  apply origin {igp|egp|incomplete}
  ```

### `apply route-policy`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`路由策略视图`
- CLI 帮助：Evaluate another route-policy
- 合法语法：

  ```text
  apply route-policy NAME
  ```

### `apply tag`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`路由策略视图`
- CLI 帮助：set route tag
- 合法语法：

  ```text
  apply tag INTEGER<0-4294967295>
  ```

### `area`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`OSPF Area视图`、`OSPF视图`、`ospfv3-area`、`ospfv3`
- CLI 帮助：enter an OSPF area view；enter an OSPFv3 area view
- 合法语法：

  ```text
  area X.X.X.X
  ```

### `area-authentication-mode`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`IS-IS视图`
- CLI 帮助：Configure routing authentication
- 合法语法：

  ```text
  area-authentication-mode { simple | md5 } { plain | cipher } KEY
  ```

### `asbr-summary`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`OSPF视图`、`ospfv3`
- CLI 帮助：Summarize external routes on the ASBR
- 合法语法：

  ```text
  asbr-summary X.X.X.X MASK [not-advertise | tag TAG]
  ```
  ```text
  asbr-summary X:X::X:X INTEGER<0-128> [not-advertise | tag TAG [cost COST] | cost COST]
  ```

### `authentication-mode`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`OSPF Area视图`、`ospfv3-area`
- CLI 帮助：Configure routing protocol authentication
- 合法语法：

  ```text
  authentication-mode MODE
  ```

### `auto-cost reference-bandwidth`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`OSPF视图`
- CLI 帮助：set the OSPF reference bandwidth
- 合法语法：

  ```text
  auto-cost reference-bandwidth INTEGER<1-4294967>
  ```

### `bandwidth-config enable`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`OSPF视图`、`ospfv3`
- CLI 帮助：Use configured bandwidth for automatic interface costs
- 合法语法：

  ```text
  bandwidth-config enable
  ```

### `bandwidth-reference`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`OSPF视图`、`ospfv3`
- CLI 帮助：set the OSPF reference bandwidth；set the OSPFv3 reference bandwidth
- 合法语法：

  ```text
  bandwidth-reference INTEGER<1-4294967>
  ```

### `bestroute as-path-ignore`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`BGP视图`
- CLI 帮助：Skip AS path length in best-path selection
- 合法语法：

  ```text
  bestroute as-path-ignore
  ```

### `bestroute med-none-as-maximum`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`BGP视图`
- CLI 帮助：Treat a missing MED as the least preferred value
- 合法语法：

  ```text
  bestroute med-none-as-maximum
  ```

### `bgp dynamic-session-limit`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`BGP视图`
- CLI 帮助：Set the maximum number of dynamic BGP sessions
- 合法语法：

  ```text
  bgp dynamic-session-limit INTEGER<1-65535>
  ```

### `compare-different-as-med`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`BGP视图`
- CLI 帮助：Compare MED across neighboring ASes
- 合法语法：

  ```text
  compare-different-as-med
  ```

### `continue node`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`路由策略视图`
- CLI 帮助：Continue evaluation at a later route-policy node
- 合法语法：

  ```text
  continue node INTEGER<1-65535>
  ```

### `cost-style`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`IS-IS视图`
- CLI 帮助：set IS-IS metric style
- 合法语法：

  ```text
  cost-style {narrow|wide|transition}
  ```

### `dampening`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`BGP地址族视图`
- CLI 帮助：Enable route-flap dampening
- 合法语法：

  ```text
  dampening [half-life MINUTES reuse PENALTY suppress PENALTY max-suppress-time MINUTES]
  ```

### `default ipv4-unicast`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`BGP视图`
- CLI 帮助：activate IPv4 unicast by default
- 合法语法：

  ```text
  default ipv4-unicast
  ```

### `default tcp-protected`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`BGP视图`
- CLI 帮助：protect the BGP TCP listener with configured peers
- 合法语法：

  ```text
  default tcp-protected
  ```

### `default-metric`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`OSPF视图`、`RIPng视图`、`RIP视图`
- CLI 帮助：set default metric；set the default metric for redistributed OSPF routes
- 合法语法：

  ```text
  default-metric INTEGER<1-16777214>
  ```
  ```text
  default-metric INTEGER<1-16>
  ```

### `default-route imported`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`BGP地址族视图`
- CLI 帮助：allow default routes selected by import-route
- 合法语法：

  ```text
  default-route imported
  ```

### `default-route originate`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`RIPng视图`、`RIP视图`
- CLI 帮助：originate a default route
- 合法语法：

  ```text
  default-route originate
  ```

### `default-route-advertise`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`IS-IS视图`、`OSPF视图`、`ospfv3`
- CLI 帮助：Advertise a default route；Advertise an IS-IS default route
- 合法语法：

  ```text
  default-route-advertise [always] [cost INTEGER<0-16777214>] [type {1|2}]
  ```
  ```text
  default-route-advertise {always|match default} [cost COST] {level-1|level-2|level-1-2}
  ```

### `default-route-advertise route-policy`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`OSPF视图`、`ospfv3`
- CLI 帮助：Condition default route advertisement on a route policy
- 合法语法：

  ```text
  default-route-advertise route-policy NAME [cost INTEGER<0-16777214>] [type {1|2}]
  ```

### `detect-multiplier`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`BFD会话视图`
- CLI 帮助：Detect multiplier
- 合法语法：

  ```text
  detect-multiplier INTEGER
  ```

### `deterministic-med`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`BGP视图`
- CLI 帮助：Select the best MED within each neighboring AS first
- 合法语法：

  ```text
  deterministic-med
  ```

### `display bfd`

- 类别：只读显示命令
- 执行效果：显示设备配置或运行状态，不修改配置。
- 视图：`任意允许视图`
- CLI 帮助：display BFD information
- 合法语法：

  ```text
  display bfd [configuration|session [all|NAME]|statistics]
  ```

### `display bgp`

- 类别：只读显示命令
- 执行效果：显示设备配置或运行状态，不修改配置。
- 视图：`任意允许视图`
- CLI 帮助：display BGP information
- 合法语法：

  ```text
  display bgp {peer|routing-table|ipv6|vpnv4|vpnv6|...}
  ```

### `display bgp tcp-protection`

- 类别：只读显示命令
- 执行效果：显示设备配置或运行状态，不修改配置。
- 视图：`任意允许视图`
- CLI 帮助：display BGP TCP listener source protection
- 合法语法：

  ```text
  display bgp tcp-protection [verbose]
  ```

### `display ip as-path-filter`

- 类别：只读显示命令
- 执行效果：显示设备配置或运行状态，不修改配置。
- 视图：`任意允许视图`
- CLI 帮助：display ordered route filters
- 合法语法：

  ```text
  display ip as-path-filter [NAME]
  ```

### `display ip community-filter`

- 类别：只读显示命令
- 执行效果：显示设备配置或运行状态，不修改配置。
- 视图：`任意允许视图`
- CLI 帮助：display ordered route filters
- 合法语法：

  ```text
  display ip community-filter [NAME]
  ```

### `display ip ip-prefix`

- 类别：只读显示命令
- 执行效果：显示设备配置或运行状态，不修改配置。
- 视图：`任意允许视图`
- CLI 帮助：display IP prefix lists
- 合法语法：

  ```text
  display ip ip-prefix [NAME [verbose|first-match PREFIX]]
  ```

### `display ip ipv6-prefix`

- 类别：只读显示命令
- 执行效果：显示设备配置或运行状态，不修改配置。
- 视图：`任意允许视图`
- CLI 帮助：display IPv6 prefix lists
- 合法语法：

  ```text
  display ip ipv6-prefix [NAME [verbose|first-match PREFIX]]
  ```

### `display isis`

- 类别：只读显示命令
- 执行效果：显示设备配置或运行状态，不修改配置。
- 视图：`任意允许视图`
- CLI 帮助：display IS-IS information
- 合法语法：

  ```text
  display isis [process-id | vpn-instance NAME] [brief | peer | lsdb | route [ipv4|ipv6] [PREFIX] [level-1|level-2] [verbose|statistics] | statistics | interface | traffic-eng]
  ```

### `display keychain`

- 类别：只读显示命令
- 执行效果：显示设备配置或运行状态，不修改配置。
- 视图：`任意允许视图`
- CLI 帮助：Display configured routing keychains and key validity
- 合法语法：

  ```text
  display keychain [KEYCHAIN-NAME]
  ```

### `display ospf`

- 类别：只读显示命令
- 执行效果：显示设备配置或运行状态，不修改配置。
- 视图：`任意允许视图`
- CLI 帮助：display OSPF information
- 合法语法：

  ```text
  display ospf [process-id] lsdb [area AREA-ID] [{router|network|summary|asbr|ase|nssa|opaque-*} [link-state-id]] [originate-router router-id|self-originate] [age {min-value|max-value} seconds]
  ```

### `display ospfv3`

- 类别：只读显示命令
- 执行效果：显示设备配置或运行状态，不修改配置。
- 视图：`任意允许视图`
- CLI 帮助：display OSPFv3 information
- 合法语法：

  ```text
  display ospfv3 [process-id|vpn-instance NAME] [brief|peer [IF|ROUTER-ID] [brief|verbose]|interface [area AREA-ID] [IF]|lsdb|routing [ADDRESS PREFIX-LENGTH]]
  ```

### `display rip`

- 类别：只读显示命令
- 执行效果：显示设备配置或运行状态，不修改配置。
- 视图：`任意允许视图`
- CLI 帮助：display RIP information
- 合法语法：

  ```text
  display rip [process-id] [database [PREFIX]|route [PREFIX]|interface [IF]|neighbor [verbose]|statistics]
  ```

### `display ripng`

- 类别：只读显示命令
- 执行效果：显示设备配置或运行状态，不修改配置。
- 视图：`任意允许视图`
- CLI 帮助：display RIPng information
- 合法语法：

  ```text
  display ripng [process-id] [database [PREFIX]|route [PREFIX]|interface [IF]|neighbor [verbose]|statistics]
  ```

### `display route-policy`

- 类别：只读显示命令
- 执行效果：显示设备配置或运行状态，不修改配置。
- 视图：`任意允许视图`
- CLI 帮助：display route policies
- 合法语法：

  ```text
  display route-policy [NAME [verbose]]
  ```

### `display vrrp`

- 类别：只读显示命令
- 执行效果：显示设备配置或运行状态，不修改配置。
- 视图：`任意允许视图`
- CLI 帮助：display IPv4 VRRP information
- 合法语法：

  ```text
  display vrrp [interface INTERFACE] [VRID] [brief|verbose|statistics|protocol-information]
  ```

### `domain-authentication-mode`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`IS-IS视图`
- CLI 帮助：Configure routing authentication
- 合法语法：

  ```text
  domain-authentication-mode { simple | md5 } { plain | cipher } KEY
  ```

### `ebgp-requires-policy`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`BGP地址族视图`、`BGP视图`
- CLI 帮助：require explicit import and export policies for eBGP across this instance (may withdraw routes)
- 合法语法：

  ```text
  ebgp-requires-policy
  ```

### `filter ip-prefix`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`OSPF Area视图`
- CLI 帮助：Filter inter-area summaries by prefix list
- 合法语法：

  ```text
  filter ip-prefix NAME {import|export}
  ```

### `filter ipv6-prefix`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`ospfv3-area`
- CLI 帮助：Filter inter-area summaries by prefix list
- 合法语法：

  ```text
  filter ipv6-prefix NAME {import|export}
  ```

### `filter-policy`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`OSPF视图`、`ospfv3`
- CLI 帮助：Filter OSPF routes installed in the local routing table
- 合法语法：

  ```text
  filter-policy route-policy NAME import
  ```

### `filter-policy ip-prefix`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`RIP视图`
- CLI 帮助：filter RIP routes by prefix list
- 合法语法：

  ```text
  filter-policy ip-prefix NAME {import|export} [IF]
  ```

### `filter-policy ipv6-prefix`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`RIPng视图`
- CLI 帮助：filter RIP routes by prefix list
- 合法语法：

  ```text
  filter-policy ipv6-prefix NAME {import|export} [IF]
  ```

### `goto next-node`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`路由策略视图`
- CLI 帮助：Continue evaluation after a permit match
- 合法语法：

  ```text
  goto next-node [INTEGER<1-65535>]
  ```

### `graceful-restart`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`BGP视图`、`OSPF视图`、`ospfv3`
- CLI 帮助：Enable OSPF restarting support；set BGP graceful-restart role
- 合法语法：

  ```text
  graceful-restart [grace-period INTEGER<1-1800>]
  ```
  ```text
  graceful-restart {enable|helper-only|disable}
  ```

### `graceful-restart helper-role`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`OSPF视图`、`ospfv3`
- CLI 帮助：Enable OSPF Graceful Restart helper
- 合法语法：

  ```text
  graceful-restart helper-role [planned-only]
  ```

### `graceful-restart timer long-lived-stale`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`BGP视图`
- CLI 帮助：set BGP graceful-restart long-lived-stale timer
- 合法语法：

  ```text
  graceful-restart timer long-lived-stale INTEGER<1-16777215>
  ```

### `graceful-restart timer restart`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`BGP视图`
- CLI 帮助：set BGP graceful-restart restart timer
- 合法语法：

  ```text
  graceful-restart timer restart INTEGER<0-4095>
  ```

### `graceful-restart timer wait-for-rib`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`BGP视图`
- CLI 帮助：set BGP graceful-restart wait-for-rib timer
- 合法语法：

  ```text
  graceful-restart timer wait-for-rib INTEGER<1-4095>
  ```

### `group`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`BGP地址族视图`、`BGP视图`
- CLI 帮助：create a case-sensitive BGP peer-group
- 合法语法：

  ```text
  group NAME [internal|external]
  ```

### `hostname dynamic`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`IS-IS视图`
- CLI 帮助：enable the IS-IS dynamic hostname
- 合法语法：

  ```text
  hostname dynamic
  ```

### `if-match acl`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`路由策略视图`
- CLI 帮助：Match the route prefix using an ACL
- 合法语法：

  ```text
  if-match acl {ACL-NUMBER|name ACL-NAME}
  ```

### `if-match as-path-filter`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`路由策略视图`
- CLI 帮助：match a route filter
- 合法语法：

  ```text
  if-match as-path-filter NAME
  ```

### `if-match community-filter`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`路由策略视图`
- CLI 帮助：match a route filter
- 合法语法：

  ```text
  if-match community-filter NAME
  ```

### `if-match cost`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`路由策略视图`
- CLI 帮助：set route metric
- 合法语法：

  ```text
  if-match cost INTEGER<0-4294967295>
  ```

### `if-match extcommunity-filter`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`路由策略视图`
- CLI 帮助：match a route filter
- 合法语法：

  ```text
  if-match extcommunity-filter NAME
  ```

### `if-match interface`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`路由策略视图`
- CLI 帮助：Match the route outgoing interface
- 合法语法：

  ```text
  if-match interface INTERFACE
  ```

### `if-match ip next-hop ip-prefix`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`路由策略视图`
- CLI 帮助：Match routes by next-hop address
- 合法语法：

  ```text
  if-match ip next-hop ip-prefix NAME
  ```

### `if-match ip-prefix`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`路由策略视图`
- CLI 帮助：match an IP prefix list
- 合法语法：

  ```text
  if-match ip-prefix NAME
  ```

### `if-match ipv6 acl`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`路由策略视图`
- CLI 帮助：Match the route prefix using an ACL
- 合法语法：

  ```text
  if-match ipv6 acl {ACL-NUMBER|name ACL-NAME}
  ```

### `if-match ipv6 address prefix-list`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`路由策略视图`
- CLI 帮助：match an IPv6 prefix list
- 合法语法：

  ```text
  if-match ipv6 address prefix-list NAME
  ```

### `if-match ipv6 next-hop prefix-list`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`路由策略视图`
- CLI 帮助：Match routes by next-hop address
- 合法语法：

  ```text
  if-match ipv6 next-hop prefix-list NAME
  ```

### `if-match large-community-filter`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`路由策略视图`
- CLI 帮助：match a route filter
- 合法语法：

  ```text
  if-match large-community-filter NAME
  ```

### `if-match protocol`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`路由策略视图`
- CLI 帮助：match the route source protocol
- 合法语法：

  ```text
  if-match protocol {direct|static|ospf|ospfv3|isis|rip|ripng|bgp}
  ```

### `if-match route-type`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`路由策略视图`
- CLI 帮助：Match an EVPN route type
- 合法语法：

  ```text
  if-match route-type {evpn-ad|evpn-mac|evpn-inclusive|evpn-es|evpn-prefix}
  ```

### `if-match tag`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`路由策略视图`
- CLI 帮助：set route tag
- 合法语法：

  ```text
  if-match tag INTEGER<1-4294967295>
  ```

### `import-route`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`BGP地址族视图`、`IS-IS视图`、`OSPF视图`、`RIPng视图`、`RIP视图`、`ospfv3`
- CLI 帮助：redistribute IPv6 routes into OSPFv3；redistribute routes into BGP；redistribute routes into IS-IS；redistribute routes into OSPF；redistribute routes into RIP
- 合法语法：

  ```text
  import-route PROTOCOL [route-policy NAME] [cost COST]
  ```
  ```text
  import-route PROTOCOL [route-policy NAME] [cost COST] [level-1|level-2|level-1-2]
  ```
  ```text
  import-route PROTOCOL [route-policy NAME] [cost COST] [type {1|2}]
  ```

### `ip as-path-filter`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：configure an ordered route filter
- 合法语法：

  ```text
  ip as-path-filter NAME [index INDEX] {permit|deny} EXPRESSION
  ```

### `ip community-filter`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：configure a numbered community filter
- 合法语法：

  ```text
  ip community-filter NUMBER [index INDEX] {permit|deny} EXPRESSION
  ```

### `ip community-filter advanced`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：configure an ordered route filter
- 合法语法：

  ```text
  ip community-filter advanced NAME [index INDEX] {permit|deny} EXPRESSION
  ```

### `ip community-filter basic`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：configure an ordered route filter
- 合法语法：

  ```text
  ip community-filter basic NAME [index INDEX] {permit|deny} EXPRESSION
  ```

### `ip ip-prefix`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`系统视图`（也可从其他配置视图直接调用）
- CLI 帮助：configure an IP prefix list entry or description
- 合法语法：

  ```text
  ip ip-prefix NAME {description TEXT<1-80> | [index SEQ] {permit|deny} IP MASK [greater-equal GE] [less-equal LE]}
  ```

### `ip ipv6-prefix`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`系统视图`（也可从其他配置视图直接调用）
- CLI 帮助：configure an IPv6 prefix list entry or description
- 合法语法：

  ```text
  ip ipv6-prefix NAME {description TEXT<1-80> | [index SEQ] {permit|deny} IPV6 PREFIX-LENGTH [greater-equal GE] [less-equal LE]}
  ```

### `ipv4-family unicast`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`BGP视图`
- CLI 帮助：enter the IPv4 unicast address family
- 合法语法：

  ```text
  ipv4-family unicast
  ```

### `ipv4-family vpn-instance`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`BGP视图`
- CLI 帮助：enter the IPv4 VPN address family
- 合法语法：

  ```text
  ipv4-family vpn-instance VPN
  ```

### `ipv4-family vpnv4`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`BGP视图`
- CLI 帮助：enter the VPNv4 address family
- 合法语法：

  ```text
  ipv4-family vpnv4
  ```

### `ipv6 default-route-advertise`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`IS-IS视图`
- CLI 帮助：Advertise an IS-IS default route
- 合法语法：

  ```text
  ipv6 default-route-advertise always [cost COST] {level-1|level-2|level-1-2}
  ```

### `ipv6 import-route`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`IS-IS视图`
- CLI 帮助：redistribute IPv6 routes into IS-IS
- 合法语法：

  ```text
  ipv6 import-route PROTOCOL [route-policy NAME] [cost COST] [level-1|level-2|level-1-2]
  ```

### `ipv6-family unicast`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`BGP视图`
- CLI 帮助：enter the IPv6 unicast address family
- 合法语法：

  ```text
  ipv6-family unicast
  ```

### `ipv6-family vpn-instance`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`BGP视图`
- CLI 帮助：enter the IPv6 VPN address family
- 合法语法：

  ```text
  ipv6-family vpn-instance VPN
  ```

### `ipv6-family vpnv6`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`BGP视图`
- CLI 帮助：enter the VPNv6 address family
- 合法语法：

  ```text
  ipv6-family vpnv6
  ```

### `is-level`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`IS-IS视图`
- CLI 帮助：set IS-IS level
- 合法语法：

  ```text
  is-level {level-1|level-2|level-1-2}
  ```

### `key-id`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`路由密钥链视图`
- CLI 帮助：Configure a key
- 合法语法：

  ```text
  key-id INTEGER<1-65535>
  ```

### `key-string`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`路由密钥视图`
- CLI 帮助：Set the authentication key
- 合法语法：

  ```text
  key-string {plain|cipher} KEY
  ```

### `keychain`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：Configure a routing keychain
- 合法语法：

  ```text
  keychain KEYCHAIN-NAME [mode absolute]
  ```

### `l2vpn-family evpn`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`BGP视图`
- CLI 帮助：enter the BGP EVPN address family
- 合法语法：

  ```text
  l2vpn-family evpn
  ```

### `load-balancing as-path-ignore`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`BGP视图`
- CLI 帮助：allow equal-length different AS paths in BGP ECMP
- 合法语法：

  ```text
  load-balancing as-path-ignore
  ```

### `log-adjacency-changes`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`IS-IS视图`、`OSPF视图`
- CLI 帮助：log IS-IS adjacency changes；set OSPF adjacency logging mode
- 合法语法：

  ```text
  log-adjacency-changes
  ```
  ```text
  log-adjacency-changes [detail]
  ```

### `log-session-changes`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`BFD会话视图`
- CLI 帮助：log-session-changes
- 合法语法：

  ```text
  log-session-changes
  ```

### `lsa-arrival-interval`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`OSPF视图`、`ospfv3`
- CLI 帮助：Set the minimum interval between receptions of the same LSA
- 合法语法：

  ```text
  lsa-arrival-interval INTEGER<0-10000>
  ```
  ```text
  lsa-arrival-interval INTEGER<0-5000>
  ```

### `lsa-originate-interval`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`OSPF视图`
- CLI 帮助：Disable the minimum interval between originations of the same LSA
- 合法语法：

  ```text
  lsa-originate-interval 0
  ```

### `maximum load-balancing`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`BGP地址族视图`、`BGP视图`、`RIPng视图`、`RIP视图`、`ospfv3`
- CLI 帮助：set the maximum OSPFv3 ECMP paths；set the maximum number of BGP equal-cost paths；set the maximum number of RIP equal-cost paths
- 合法语法：

  ```text
  maximum load-balancing INTEGER<1-32>
  ```
  ```text
  maximum load-balancing INTEGER<1-6>
  ```
  ```text
  maximum load-balancing [ebgp|ibgp] INTEGER<1-256>
  ```

### `maximum-paths`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`OSPF视图`
- CLI 帮助：set the maximum OSPF ECMP paths
- 合法语法：

  ```text
  maximum-paths INTEGER<1-256>
  ```

### `min-rx-interval`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`BFD会话视图`
- CLI 帮助：Minimum receive interval in milliseconds
- 合法语法：

  ```text
  min-rx-interval INTEGER
  ```

### `min-tx-interval`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`BFD会话视图`
- CLI 帮助：Minimum transmit interval in milliseconds
- 合法语法：

  ```text
  min-tx-interval INTEGER
  ```

### `network-entity`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`IS-IS视图`
- CLI 帮助：set an IS-IS network entity title
- 合法语法：

  ```text
  network-entity NET
  ```

### `nssa`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`OSPF Area视图`、`ospfv3-area`
- CLI 帮助：configure a not-so-stubby area；configure an OSPFv3 nssa area
- 合法语法：

  ```text
  nssa [no-summary] [default-route-advertise [cost INTEGER<0-16777214>] [type {1|2}]]
  ```
  ```text
  nssa [no-summary] [default-route-advertise] [translator-always] [suppress-forwarding-address]
  ```

### `offset-list`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`RIPng视图`
- CLI 帮助：adjust RIPng route metrics selected by an IPv6 ACL
- 合法语法：

  ```text
  offset-list ACL {in|out} INTEGER<0-16> [interface IF]
  ```

### `opaque-capability enable`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`OSPF视图`
- CLI 帮助：enable OSPF opaque LSA capability
- 合法语法：

  ```text
  opaque-capability enable
  ```

### `passive-interface default`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`RIPng视图`、`RIP视图`
- CLI 帮助：make all RIP interfaces passive
- 合法语法：

  ```text
  passive-interface default
  ```

### `passive-mode`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`BFD会话视图`
- CLI 帮助：passive-mode
- 合法语法：

  ```text
  passive-mode
  ```

### `policy vpn-target`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`BGP地址族视图`
- CLI 帮助：control VPN route-target filtering
- 合法语法：

  ```text
  policy vpn-target
  ```

### `preference`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`BGP地址族视图`、`OSPF视图`、`RIP视图`、`ospfv3`
- CLI 帮助：Set the preference of external, internal and local BGP routes；Set the preference of internal or external OSPF routes；set RIP route preference
- 合法语法：

  ```text
  preference INTEGER<1-255>
  ```
  ```text
  preference INTEGER<1-255> INTEGER<1-255> INTEGER<1-255>
  ```
  ```text
  preference [ase] INTEGER<1-255>
  ```

### `receive-time`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`路由密钥视图`
- CLI 帮助：Set the absolute key validity interval
- 合法语法：

  ```text
  receive-time START {to END|infinite}
  ```

### `reflect between-clients`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`BGP视图`
- CLI 帮助：allow route reflection between clients
- 合法语法：

  ```text
  reflect between-clients
  ```

### `reflector cluster-id`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`BGP视图`
- CLI 帮助：set the route-reflector cluster ID
- 合法语法：

  ```text
  reflector cluster-id X.X.X.X
  ```

### `router-id`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`BGP地址族视图`、`BGP视图`、`OSPF视图`、`ospfv3`
- CLI 帮助：set BGP router ID；set OSPF router ID；set the OSPFv3 router ID
- 合法语法：

  ```text
  router-id X.X.X.X
  ```

### `segment-routing global-block`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`IS-IS视图`
- CLI 帮助：Configure the Segment Routing Global Block
- 合法语法：

  ```text
  segment-routing global-block LOWER UPPER
  ```

### `segment-routing mpls`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`IS-IS视图`
- CLI 帮助：Enable SR-MPLS
- 合法语法：

  ```text
  segment-routing mpls
  ```

### `send-time`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`路由密钥视图`
- CLI 帮助：Set the absolute key validity interval
- 合法语法：

  ```text
  send-time START {to END|infinite}
  ```

### `set-overload on-startup`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`IS-IS视图`
- CLI 帮助：Advertise the overload bit while the IS-IS process starts
- 合法语法：

  ```text
  set-overload on-startup [INTEGER<5-86400>]
  ```

### `set-overload-bit`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`IS-IS视图`
- CLI 帮助：set the IS-IS overload bit
- 合法语法：

  ```text
  set-overload-bit
  ```

### `silent-interface`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`OSPF视图`、`RIPng视图`、`RIP视图`、`ospfv3`
- CLI 帮助：suppress OSPF Hellos on an interface；suppress OSPFv3 Hellos on an interface；suppress RIP updates on an interface
- 合法语法：

  ```text
  silent-interface INTERFACE
  ```

### `spf-delay-ietf`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`IS-IS视图`
- CLI 帮助：configure IETF SPF backoff timers
- 合法语法：

  ```text
  spf-delay-ietf init-delay MS short-delay MS long-delay MS holddown MS time-to-learn MS
  ```

### `spf-schedule-interval`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`OSPF视图`、`ospfv3`
- CLI 帮助：Set a fixed minimum interval between SPF calculations
- 合法语法：

  ```text
  spf-schedule-interval millisecond INTEGER<1-10000>
  ```

### `stub`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`OSPF Area视图`、`ospfv3-area`
- CLI 帮助：configure a stub area；configure an OSPFv3 stub area
- 合法语法：

  ```text
  stub [no-summary]
  ```

### `timer keepalive`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`BGP视图`
- CLI 帮助：set BGP keepalive and hold timers
- 合法语法：

  ```text
  timer keepalive INTEGER<0-21845> hold INTEGER<0-65535>
  ```

### `timer lsp-generation`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`IS-IS视图`
- CLI 帮助：Minimum interval between generations of the same LSP
- 合法语法：

  ```text
  timer lsp-generation INTEGER<1-120>
  ```

### `timer lsp-max-age`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`IS-IS视图`
- CLI 帮助：Maximum LSP lifetime
- 合法语法：

  ```text
  timer lsp-max-age INTEGER<350-65535>
  ```

### `timer lsp-refresh`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`IS-IS视图`
- CLI 帮助：LSP refresh interval
- 合法语法：

  ```text
  timer lsp-refresh INTEGER<2-65235>
  ```

### `timers rip`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`RIPng视图`、`RIP视图`
- CLI 帮助：set RIP update, timeout and garbage timers
- 合法语法：

  ```text
  timers rip INTEGER<1-32767> INTEGER<1-32767> INTEGER<1-32767>
  ```

### `traffic-eng`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`IS-IS视图`
- CLI 帮助：Enable IS-IS traffic engineering advertisements
- 合法语法：

  ```text
  traffic-eng { level-1 | level-1-2 | level-2 }
  ```

### `traffic-eng enable`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`OSPF视图`
- CLI 帮助：Enable OSPFv2 traffic engineering advertisements
- 合法语法：

  ```text
  traffic-eng enable
  ```

### `undo abr-summary`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`OSPF Area视图`、`ospfv3-area`
- CLI 帮助：delete an area summary；remove an OSPFv3 area summary
- 合法语法：

  ```text
  undo abr-summary X.X.X.X X.X.X.X
  ```
  ```text
  undo abr-summary X:X::X:X INTEGER<0-128>
  ```

### `undo advertise l2vpn evpn`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`BGP地址族视图`
- CLI 帮助：export VPN routes to the EVPN address family
- 合法语法：

  ```text
  undo advertise l2vpn evpn
  ```

### `undo aggregate`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`BGP地址族视图`
- CLI 帮助：delete a BGP aggregate route
- 合法语法：

  ```text
  undo aggregate ADDRESS MASK
  ```

### `undo aggregate-address`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`RIPng视图`
- CLI 帮助：withdraw a RIPng aggregate
- 合法语法：

  ```text
  undo aggregate-address X:X::X/M
  ```

### `undo allow-as-set`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`BGP地址族视图`、`BGP视图`
- CLI 帮助：withdraw instance-wide permission for AS_SET
- 合法语法：

  ```text
  undo allow-as-set
  ```

### `undo apply as-path`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`路由策略视图`
- CLI 帮助：Remove an AS-path action
- 合法语法：

  ```text
  undo apply as-path [exclude]
  ```

### `undo apply comm-filter`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`路由策略视图`
- CLI 帮助：remove the community deletion action
- 合法语法：

  ```text
  undo apply comm-filter [NAME delete]
  ```

### `undo apply community`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`路由策略视图`
- CLI 帮助：remove the BGP community action
- 合法语法：

  ```text
  undo apply community
  ```

### `undo apply cost`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`路由策略视图`
- CLI 帮助：restore default route metric
- 合法语法：

  ```text
  undo apply cost
  ```

### `undo apply extcommunity`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`路由策略视图`
- CLI 帮助：Remove route-target addition
- 合法语法：

  ```text
  undo apply extcommunity
  ```

### `undo apply extcommunity-filter`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`路由策略视图`
- CLI 帮助：remove the extcommunity deletion action
- 合法语法：

  ```text
  undo apply extcommunity-filter [NAME delete]
  ```

### `undo apply ip-address next-hop`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`路由策略视图`
- CLI 帮助：remove the IPv4 next-hop action
- 合法语法：

  ```text
  undo apply ip-address next-hop
  ```

### `undo apply ipv6 next-hop`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`路由策略视图`
- CLI 帮助：remove the IPv6 next-hop action
- 合法语法：

  ```text
  undo apply ipv6 next-hop
  ```

### `undo apply large-community`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`路由策略视图`
- CLI 帮助：remove the BGP large-community action
- 合法语法：

  ```text
  undo apply large-community
  ```

### `undo apply large-community-filter`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`路由策略视图`
- CLI 帮助：remove the large-community deletion action
- 合法语法：

  ```text
  undo apply large-community-filter [NAME delete]
  ```

### `undo apply local-preference`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`路由策略视图`
- CLI 帮助：restore default local preference
- 合法语法：

  ```text
  undo apply local-preference
  ```

### `undo apply origin`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`路由策略视图`
- CLI 帮助：remove the BGP origin action
- 合法语法：

  ```text
  undo apply origin
  ```

### `undo apply route-policy`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`路由策略视图`
- CLI 帮助：Remove the route-policy call
- 合法语法：

  ```text
  undo apply route-policy
  ```

### `undo apply tag`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`路由策略视图`
- CLI 帮助：remove route tag
- 合法语法：

  ```text
  undo apply tag
  ```

### `undo area-authentication-mode`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`IS-IS视图`
- CLI 帮助：Disable routing authentication
- 合法语法：

  ```text
  undo area-authentication-mode
  ```

### `undo asbr-summary`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`OSPF视图`、`ospfv3`
- CLI 帮助：Remove an ASBR external summary
- 合法语法：

  ```text
  undo asbr-summary X.X.X.X MASK
  ```
  ```text
  undo asbr-summary X:X::X:X INTEGER<0-128>
  ```

### `undo authentication-mode`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`OSPF Area视图`、`ospfv3-area`
- CLI 帮助：Restore inherited authentication
- 合法语法：

  ```text
  undo authentication-mode
  ```

### `undo auto-cost reference-bandwidth`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`OSPF视图`
- CLI 帮助：restore the OSPF reference bandwidth
- 合法语法：

  ```text
  undo auto-cost reference-bandwidth
  ```

### `undo bandwidth-config enable`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`OSPF视图`、`ospfv3`
- CLI 帮助：Use link speed for automatic interface costs
- 合法语法：

  ```text
  undo bandwidth-config enable
  ```

### `undo bandwidth-reference`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`OSPF视图`、`ospfv3`
- CLI 帮助：restore the OSPF reference bandwidth；restore the OSPFv3 reference bandwidth
- 合法语法：

  ```text
  undo bandwidth-reference
  ```

### `undo bestroute as-path-ignore`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`BGP视图`
- CLI 帮助：Restore the default setting for bestroute as-path-ignore
- 合法语法：

  ```text
  undo bestroute as-path-ignore
  ```

### `undo bestroute med-none-as-maximum`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`BGP视图`
- CLI 帮助：Restore the default setting for bestroute med-none-as-maximum
- 合法语法：

  ```text
  undo bestroute med-none-as-maximum
  ```

### `undo bgp`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：delete a BGP instance
- 合法语法：

  ```text
  undo bgp ASNUM
  ```

### `undo bgp dynamic-session-limit`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`BGP视图`
- CLI 帮助：Restore the default dynamic BGP session limit
- 合法语法：

  ```text
  undo bgp dynamic-session-limit
  ```

### `undo compare-different-as-med`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`BGP视图`
- CLI 帮助：Restore the default setting for compare-different-as-med
- 合法语法：

  ```text
  undo compare-different-as-med
  ```

### `undo continue`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`路由策略视图`
- CLI 帮助：Stop evaluation after this route-policy node
- 合法语法：

  ```text
  undo continue
  ```

### `undo dampening`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`BGP地址族视图`
- CLI 帮助：Disable route-flap dampening
- 合法语法：

  ```text
  undo dampening
  ```

### `undo default ipv4-unicast`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`BGP地址族视图`、`BGP视图`
- CLI 帮助：disable automatic IPv4-unicast peer activation
- 合法语法：

  ```text
  undo default ipv4-unicast
  ```

### `undo default tcp-protected`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`BGP视图`
- CLI 帮助：disable BGP TCP listener peer protection
- 合法语法：

  ```text
  undo default tcp-protected
  ```

### `undo default-metric`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`OSPF视图`、`RIPng视图`、`RIP视图`
- CLI 帮助：restore default metric；restore the default OSPF redistribution metric
- 合法语法：

  ```text
  undo default-metric
  ```

### `undo default-route imported`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`BGP地址族视图`
- CLI 帮助：exclude default routes from import-route
- 合法语法：

  ```text
  undo default-route imported
  ```

### `undo default-route originate`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`RIPng视图`、`RIP视图`
- CLI 帮助：stop originating a default route
- 合法语法：

  ```text
  undo default-route originate
  ```

### `undo default-route-advertise`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`IS-IS视图`、`OSPF视图`、`ospfv3`
- CLI 帮助：Stop advertising a default route；Withdraw an originated default route
- 合法语法：

  ```text
  undo default-route-advertise
  ```

### `undo detect-multiplier`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`BFD会话视图`
- CLI 帮助：restore the default Detect multiplier
- 合法语法：

  ```text
  undo detect-multiplier
  ```

### `undo deterministic-med`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`BGP视图`
- CLI 帮助：Restore the default setting for deterministic-med
- 合法语法：

  ```text
  undo deterministic-med
  ```

### `undo domain-authentication-mode`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`IS-IS视图`
- CLI 帮助：Disable routing authentication
- 合法语法：

  ```text
  undo domain-authentication-mode
  ```

### `undo ebgp-requires-policy`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`BGP地址族视图`、`BGP视图`
- CLI 帮助：restore the default eBGP policy requirement (disabled)
- 合法语法：

  ```text
  undo ebgp-requires-policy
  ```

### `undo filter`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`OSPF Area视图`、`ospfv3-area`
- CLI 帮助：Restore inter-area summary advertisement
- 合法语法：

  ```text
  undo filter {import|export}
  ```

### `undo filter-policy import`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`OSPF视图`、`ospfv3`
- CLI 帮助：Remove the local OSPF route installation filter
- 合法语法：

  ```text
  undo filter-policy import
  ```

### `undo filter-policy ip-prefix`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`RIP视图`
- CLI 帮助：remove a RIP route filter
- 合法语法：

  ```text
  undo filter-policy ip-prefix NAME {import|export} [IF]
  ```

### `undo filter-policy ipv6-prefix`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`RIPng视图`
- CLI 帮助：remove a RIP route filter
- 合法语法：

  ```text
  undo filter-policy ipv6-prefix NAME {import|export} [IF]
  ```

### `undo goto next-node`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`路由策略视图`
- CLI 帮助：Stop evaluation after this route-policy node
- 合法语法：

  ```text
  undo goto next-node
  ```

### `undo graceful-restart`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`BGP视图`、`OSPF视图`、`ospfv3`
- CLI 帮助：Disable OSPF restarting support；restore the default BGP graceful-restart helper role
- 合法语法：

  ```text
  undo graceful-restart
  ```

### `undo graceful-restart helper-role`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`OSPF视图`、`ospfv3`
- CLI 帮助：Disable OSPF Graceful Restart helper
- 合法语法：

  ```text
  undo graceful-restart helper-role
  ```

### `undo graceful-restart timer long-lived-stale`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`BGP视图`
- CLI 帮助：restore BGP graceful-restart long-lived-stale timer
- 合法语法：

  ```text
  undo graceful-restart timer long-lived-stale
  ```

### `undo graceful-restart timer restart`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`BGP视图`
- CLI 帮助：restore BGP graceful-restart restart timer
- 合法语法：

  ```text
  undo graceful-restart timer restart
  ```

### `undo graceful-restart timer wait-for-rib`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`BGP视图`
- CLI 帮助：restore BGP graceful-restart wait-for-rib timer
- 合法语法：

  ```text
  undo graceful-restart timer wait-for-rib
  ```

### `undo group`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`BGP地址族视图`、`BGP视图`
- CLI 帮助：delete an unused BGP peer-group
- 合法语法：

  ```text
  undo group NAME
  ```

### `undo hostname`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`IS-IS视图`
- CLI 帮助：restore the default IS-IS hostname
- 合法语法：

  ```text
  undo hostname
  ```

### `undo if-match acl`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`路由策略视图`
- CLI 帮助：Remove the route prefix ACL match
- 合法语法：

  ```text
  undo if-match acl
  ```

### `undo if-match as-path-filter`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`路由策略视图`
- CLI 帮助：remove a route filter match
- 合法语法：

  ```text
  undo if-match as-path-filter [NAME]
  ```

### `undo if-match community-filter`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`路由策略视图`
- CLI 帮助：remove a route filter match
- 合法语法：

  ```text
  undo if-match community-filter [NAME]
  ```

### `undo if-match cost`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`路由策略视图`
- CLI 帮助：remove route metric
- 合法语法：

  ```text
  undo if-match cost
  ```

### `undo if-match extcommunity-filter`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`路由策略视图`
- CLI 帮助：remove a route filter match
- 合法语法：

  ```text
  undo if-match extcommunity-filter [NAME]
  ```

### `undo if-match interface`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`路由策略视图`
- CLI 帮助：Remove the outgoing interface match
- 合法语法：

  ```text
  undo if-match interface
  ```

### `undo if-match ip next-hop ip-prefix`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`路由策略视图`
- CLI 帮助：Remove next-hop matching
- 合法语法：

  ```text
  undo if-match ip next-hop ip-prefix [NAME]
  ```

### `undo if-match ip-prefix`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`路由策略视图`
- CLI 帮助：remove an IP prefix match
- 合法语法：

  ```text
  undo if-match ip-prefix NAME
  ```

### `undo if-match ipv6 acl`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`路由策略视图`
- CLI 帮助：Remove the route prefix ACL match
- 合法语法：

  ```text
  undo if-match ipv6 acl
  ```

### `undo if-match ipv6 address prefix-list`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`路由策略视图`
- CLI 帮助：remove an IPv6 prefix match
- 合法语法：

  ```text
  undo if-match ipv6 address prefix-list NAME
  ```

### `undo if-match ipv6 next-hop prefix-list`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`路由策略视图`
- CLI 帮助：Remove next-hop matching
- 合法语法：

  ```text
  undo if-match ipv6 next-hop prefix-list [NAME]
  ```

### `undo if-match large-community-filter`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`路由策略视图`
- CLI 帮助：remove a route filter match
- 合法语法：

  ```text
  undo if-match large-community-filter [NAME]
  ```

### `undo if-match protocol`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`路由策略视图`
- CLI 帮助：remove the route source protocol match
- 合法语法：

  ```text
  undo if-match protocol
  ```

### `undo if-match route-type`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`路由策略视图`
- CLI 帮助：Remove the EVPN route type match
- 合法语法：

  ```text
  undo if-match route-type
  ```

### `undo if-match tag`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`路由策略视图`
- CLI 帮助：remove route tag
- 合法语法：

  ```text
  undo if-match tag
  ```

### `undo import-route`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`BGP地址族视图`、`IS-IS视图`、`OSPF视图`、`RIPng视图`、`RIP视图`、`ospfv3`
- CLI 帮助：stop redistributing routes into BGP；stop redistributing routes into IS-IS；stop redistributing routes into OSPF；stop redistributing routes into OSPFv3；stop redistributing routes into RIP
- 合法语法：

  ```text
  undo import-route PROTOCOL
  ```

### `undo ip as-path-filter`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：remove a route filter or an indexed rule
- 合法语法：

  ```text
  undo ip as-path-filter NAME [index INDEX]
  ```

### `undo ip community-filter`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：remove a route filter or an indexed rule
- 合法语法：

  ```text
  undo ip community-filter NAME [index INDEX]
  ```

### `undo ip ip-prefix`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：delete an IP prefix list entry, list or description
- 合法语法：

  ```text
  undo ip ip-prefix NAME [index SEQ | description]
  ```

### `undo ip ipv6-prefix`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：delete an IPv6 prefix list entry, list or description
- 合法语法：

  ```text
  undo ip ipv6-prefix NAME [index SEQ | description]
  ```

### `undo ipv4-family vpn-instance`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`BGP视图`
- CLI 帮助：remove an IPv4 VPN address family
- 合法语法：

  ```text
  undo ipv4-family vpn-instance VPN
  ```

### `undo ipv4-family vpnv4`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`BGP视图`
- CLI 帮助：remove the VPNv4 address family
- 合法语法：

  ```text
  undo ipv4-family vpnv4
  ```

### `undo ipv6 default-route-advertise`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`IS-IS视图`
- CLI 帮助：Withdraw an originated default route
- 合法语法：

  ```text
  undo ipv6 default-route-advertise
  ```

### `undo ipv6 import-route`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`IS-IS视图`
- CLI 帮助：stop redistributing IPv6 routes into IS-IS
- 合法语法：

  ```text
  undo ipv6 import-route PROTOCOL
  ```

### `undo ipv6-family unicast`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`BGP视图`
- CLI 帮助：remove the IPv6 unicast address family
- 合法语法：

  ```text
  undo ipv6-family unicast
  ```

### `undo ipv6-family vpn-instance`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`BGP视图`
- CLI 帮助：remove an IPv6 VPN address family
- 合法语法：

  ```text
  undo ipv6-family vpn-instance VPN
  ```

### `undo ipv6-family vpnv6`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`BGP视图`
- CLI 帮助：remove the VPNv6 address family
- 合法语法：

  ```text
  undo ipv6-family vpnv6
  ```

### `undo is-level`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`IS-IS视图`
- CLI 帮助：restore IS-IS level
- 合法语法：

  ```text
  undo is-level
  ```

### `undo isis`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：delete an IS-IS process
- 合法语法：

  ```text
  undo isis INTEGER<1-65535>
  ```

### `undo key-id`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`路由密钥链视图`
- CLI 帮助：Remove a key
- 合法语法：

  ```text
  undo key-id INTEGER<1-65535>
  ```

### `undo keychain`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：Remove a routing keychain
- 合法语法：

  ```text
  undo keychain KEYCHAIN-NAME
  ```

### `undo l2vpn-family evpn`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`BGP视图`
- CLI 帮助：remove the BGP EVPN address family
- 合法语法：

  ```text
  undo l2vpn-family evpn
  ```

### `undo load-balancing as-path-ignore`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`BGP视图`
- CLI 帮助：require identical AS paths for BGP ECMP
- 合法语法：

  ```text
  undo load-balancing as-path-ignore
  ```

### `undo log-adjacency-changes`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`IS-IS视图`、`OSPF视图`
- CLI 帮助：disable OSPF adjacency logging；stop logging IS-IS adjacency changes
- 合法语法：

  ```text
  undo log-adjacency-changes
  ```
  ```text
  undo log-adjacency-changes [detail]
  ```

### `undo log-session-changes`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`BFD会话视图`
- CLI 帮助：undo log-session-changes
- 合法语法：

  ```text
  undo log-session-changes
  ```

### `undo lsa-arrival-interval`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`OSPF视图`、`ospfv3`
- CLI 帮助：Restore the default LSA arrival interval
- 合法语法：

  ```text
  undo lsa-arrival-interval
  ```

### `undo lsa-originate-interval`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`OSPF视图`
- CLI 帮助：Restore the default LSA origination interval
- 合法语法：

  ```text
  undo lsa-originate-interval
  ```

### `undo maximum load-balancing`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`BGP地址族视图`、`BGP视图`、`RIPng视图`、`RIP视图`、`ospfv3`
- CLI 帮助：restore RIP path default；restore the OSPFv3 ECMP path limit；restore the default BGP equal-cost path count
- 合法语法：

  ```text
  undo maximum load-balancing
  ```
  ```text
  undo maximum load-balancing [ebgp|ibgp]
  ```

### `undo maximum-paths`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`OSPF视图`
- CLI 帮助：restore the default OSPF ECMP path count
- 合法语法：

  ```text
  undo maximum-paths
  ```

### `undo min-rx-interval`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`BFD会话视图`
- CLI 帮助：restore the default Minimum receive interval in milliseconds
- 合法语法：

  ```text
  undo min-rx-interval
  ```

### `undo min-tx-interval`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`BFD会话视图`
- CLI 帮助：restore the default Minimum transmit interval in milliseconds
- 合法语法：

  ```text
  undo min-tx-interval
  ```

### `undo network-entity`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`IS-IS视图`
- CLI 帮助：remove an IS-IS network entity title
- 合法语法：

  ```text
  undo network-entity NET
  ```

### `undo nssa`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`OSPF Area视图`、`ospfv3-area`
- CLI 帮助：restore a normal OSPF area；restore a normal OSPFv3 area
- 合法语法：

  ```text
  undo nssa
  ```

### `undo offset-list`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`RIPng视图`
- CLI 帮助：remove a RIPng metric offset
- 合法语法：

  ```text
  undo offset-list {in|out} [interface IF]
  ```

### `undo opaque-capability enable`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`OSPF视图`
- CLI 帮助：disable OSPF opaque LSA capability
- 合法语法：

  ```text
  undo opaque-capability enable
  ```

### `undo ospf`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：delete an OSPF process
- 合法语法：

  ```text
  undo ospf INTEGER<1-65535>
  ```

### `undo passive-interface default`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`RIPng视图`、`RIP视图`
- CLI 帮助：restore passive interface default
- 合法语法：

  ```text
  undo passive-interface default
  ```

### `undo passive-mode`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`BFD会话视图`
- CLI 帮助：undo passive-mode
- 合法语法：

  ```text
  undo passive-mode
  ```

### `undo policy vpn-target`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`BGP地址族视图`
- CLI 帮助：control VPN route-target filtering
- 合法语法：

  ```text
  undo policy vpn-target
  ```

### `undo preference`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`BGP地址族视图`、`OSPF视图`、`RIP视图`、`ospfv3`
- CLI 帮助：Restore the default BGP route preferences；Restore the default route preference；restore RIP route preference
- 合法语法：

  ```text
  undo preference
  ```
  ```text
  undo preference [ase]
  ```

### `undo receive-time`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`路由密钥视图`
- CLI 帮助：Remove the key validity interval
- 合法语法：

  ```text
  undo receive-time
  ```

### `undo reflect between-clients`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`BGP视图`
- CLI 帮助：disable route reflection between clients
- 合法语法：

  ```text
  undo reflect between-clients
  ```

### `undo reflector cluster-id`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`BGP视图`
- CLI 帮助：restore the router ID as the cluster ID
- 合法语法：

  ```text
  undo reflector cluster-id
  ```

### `undo rip`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：delete a RIP process
- 合法语法：

  ```text
  undo rip INTEGER<1-65535> [vpn-instance NAME]
  ```

### `undo ripng`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：delete a RIP process
- 合法语法：

  ```text
  undo ripng INTEGER<1-65535> [vpn-instance NAME]
  ```

### `undo route-policy`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：delete a route policy
- 合法语法：

  ```text
  undo route-policy NAME [permit|deny node INTEGER<1-65535>]
  ```

### `undo router-id`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`BGP地址族视图`、`BGP视图`、`OSPF视图`、`ospfv3`
- CLI 帮助：remove BGP router ID；remove OSPF router ID；remove the OSPFv3 router ID
- 合法语法：

  ```text
  undo router-id
  ```

### `undo segment-routing global-block`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`IS-IS视图`
- CLI 帮助：Restore the default Segment Routing Global Block
- 合法语法：

  ```text
  undo segment-routing global-block
  ```

### `undo segment-routing mpls`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`IS-IS视图`
- CLI 帮助：Disable SR-MPLS
- 合法语法：

  ```text
  undo segment-routing mpls
  ```

### `undo send-time`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`路由密钥视图`
- CLI 帮助：Remove the key validity interval
- 合法语法：

  ```text
  undo send-time
  ```

### `undo set-overload on-startup`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`IS-IS视图`
- CLI 帮助：Remove the startup overload timer
- 合法语法：

  ```text
  undo set-overload on-startup
  ```

### `undo set-overload-bit`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`IS-IS视图`
- CLI 帮助：clear the IS-IS overload bit
- 合法语法：

  ```text
  undo set-overload-bit
  ```

### `undo silent-interface`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`OSPF视图`、`RIPng视图`、`RIP视图`、`ospfv3`
- CLI 帮助：enable RIP updates on an interface；restore OSPF Hellos on an interface；restore OSPFv3 Hellos on an interface
- 合法语法：

  ```text
  undo silent-interface INTERFACE
  ```

### `undo spf-delay-ietf`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`IS-IS视图`
- CLI 帮助：disable IETF SPF backoff timers
- 合法语法：

  ```text
  undo spf-delay-ietf
  ```

### `undo spf-schedule-interval`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`OSPF视图`、`ospfv3`
- CLI 帮助：Restore default SPF scheduling
- 合法语法：

  ```text
  undo spf-schedule-interval
  ```

### `undo stub`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`OSPF Area视图`、`ospfv3-area`
- CLI 帮助：restore a normal OSPF area；restore a normal OSPFv3 area
- 合法语法：

  ```text
  undo stub
  ```

### `undo timer keepalive`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`BGP视图`
- CLI 帮助：restore BGP keepalive and hold timers
- 合法语法：

  ```text
  undo timer keepalive
  ```

### `undo timer lsp-generation`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`IS-IS视图`
- CLI 帮助：Restore the default lsp-generation timer
- 合法语法：

  ```text
  undo timer lsp-generation
  ```

### `undo timer lsp-max-age`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`IS-IS视图`
- CLI 帮助：Restore the default lsp-max-age timer
- 合法语法：

  ```text
  undo timer lsp-max-age
  ```

### `undo timer lsp-refresh`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`IS-IS视图`
- CLI 帮助：Restore the default lsp-refresh timer
- 合法语法：

  ```text
  undo timer lsp-refresh
  ```

### `undo timers rip`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`RIPng视图`、`RIP视图`
- CLI 帮助：restore RIP timers
- 合法语法：

  ```text
  undo timers rip
  ```

### `undo traffic-eng`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`IS-IS视图`
- CLI 帮助：Withdraw IS-IS traffic engineering advertisements
- 合法语法：

  ```text
  undo traffic-eng
  ```

### `undo traffic-eng enable`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`OSPF视图`
- CLI 帮助：Withdraw OSPFv2 traffic engineering advertisements
- 合法语法：

  ```text
  undo traffic-eng enable
  ```

### `undo vlink-peer`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`OSPF Area视图`
- CLI 帮助：Remove a virtual link
- 合法语法：

  ```text
  undo vlink-peer X.X.X.X [authentication-mode MODE]
  ```

### `undo vrrp version`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：Restore the default IPv4 VRRP version
- 合法语法：

  ```text
  undo vrrp version
  ```

### `version`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`RIP视图`
- CLI 帮助：set RIP version
- 合法语法：

  ```text
  version {1|2}
  ```

### `vlink-peer`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`OSPF Area视图`
- CLI 帮助：Configure a virtual link to another area border router
- 合法语法：

  ```text
  vlink-peer X.X.X.X [authentication-mode MODE]
  ```

### `vrrp version`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：Set the default IPv4 VRRP version
- 合法语法：

  ```text
  vrrp version { v2 | v3 }
  ```

## MPLS LDP 与 L3VPN

### `display mpls forwarding-table`

- 类别：只读显示命令
- 执行效果：显示设备配置或运行状态，不修改配置。
- 视图：`任意允许视图`
- CLI 帮助：display MPLS label forwarding entries
- 合法语法：

  ```text
  display mpls forwarding-table
  ```

### `display mpls interface`

- 类别：只读显示命令
- 执行效果：显示设备配置或运行状态，不修改配置。
- 视图：`任意允许视图`
- CLI 帮助：display MPLS-enabled interfaces
- 合法语法：

  ```text
  display mpls interface
  ```

### `display mpls ldp binding`

- 类别：只读显示命令
- 执行效果：显示设备配置或运行状态，不修改配置。
- 视图：`任意允许视图`
- CLI 帮助：display LDP label bindings
- 合法语法：

  ```text
  display mpls ldp binding
  ```

### `display mpls ldp interface`

- 类别：只读显示命令
- 执行效果：显示设备配置或运行状态，不修改配置。
- 视图：`任意允许视图`
- CLI 帮助：display LDP interface state
- 合法语法：

  ```text
  display mpls ldp interface
  ```

### `display mpls ldp peer`

- 类别：只读显示命令
- 执行效果：显示设备配置或运行状态，不修改配置。
- 视图：`任意允许视图`
- CLI 帮助：display LDP peers
- 合法语法：

  ```text
  display mpls ldp peer
  ```

### `display mpls lsp`

- 类别：只读显示命令
- 执行效果：显示设备配置或运行状态，不修改配置。
- 视图：`任意允许视图`
- CLI 帮助：display the Zebra MPLS forwarding table
- 合法语法：

  ```text
  display mpls lsp
  ```

### `mpls`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`接口视图`、`系统视图`
- CLI 帮助：enable MPLS and enter the MPLS view；enable MPLS forwarding on the interface
- 合法语法：

  ```text
  mpls
  ```

### `mpls ldp`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`接口视图`、`系统视图`
- CLI 帮助：enable LDP discovery on the interface；enable MPLS LDP globally
- 合法语法：

  ```text
  mpls ldp
  ```

### `mpls lsr-id`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：configure the MPLS label switching router ID
- 合法语法：

  ```text
  mpls lsr-id A.B.C.D
  ```

### `mpls te`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：enable traffic engineering parameters on the interface
- 合法语法：

  ```text
  mpls te
  ```

### `ttl`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match ttl
- 合法语法：

  ```text
  ttl [not] <VALUE>
  ```

### `ttl propagate`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`mpls`
- CLI 帮助：use uniform MPLS TTL propagation
- 合法语法：

  ```text
  ttl propagate
  ```

### `undo mpls`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`接口视图`、`系统视图`
- CLI 帮助：disable MPLS forwarding on the interface；disable MPLS globally
- 合法语法：

  ```text
  undo mpls
  ```

### `undo mpls ldp`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`接口视图`、`系统视图`
- CLI 帮助：disable LDP discovery on the interface；disable MPLS LDP globally
- 合法语法：

  ```text
  undo mpls ldp
  ```

### `undo mpls lsr-id`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：remove the MPLS label switching router ID
- 合法语法：

  ```text
  undo mpls lsr-id
  ```

### `undo mpls te`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`接口视图`
- CLI 帮助：withdraw traffic engineering parameters from the interface
- 合法语法：

  ```text
  undo mpls te
  ```

### `undo ttl`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match ttl
- 合法语法：

  ```text
  undo ttl [not] <VALUE>
  ```

### `undo ttl propagate`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`mpls`
- CLI 帮助：use pipe mode and hide MPLS transit hops
- 合法语法：

  ```text
  undo ttl propagate
  ```

## GRE、IP-in-IP、VXLAN、WireGuard 与 AmneziaWG

### `allowd-ip`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`WireGuard Peer视图`、`amneziawg-peer`
- CLI 帮助：add an allowed IP selector (longest prefix selects the peer)
- 合法语法：

  ```text
  allowd-ip IP LENGTH
  ```

### `disable-cookies enable`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`amneziawg-profile`
- CLI 帮助：enable cookie replies disabled
- 合法语法：

  ```text
  disable-cookies enable
  ```

### `display amneziawg`

- 类别：只读显示命令
- 执行效果：显示设备配置或运行状态，不修改配置。
- 视图：`任意允许视图`
- CLI 帮助：display AmneziaWG configuration and runtime
- 合法语法：

  ```text
  display amneziawg { profile [NAME] | peer [PROFILE [PEER]] | interface [TUNNEL] }
  ```

### `display vxlan statistics`

- 类别：只读显示命令
- 执行效果：显示设备配置或运行状态，不修改配置。
- 视图：`任意允许视图`
- CLI 帮助：display VXLAN tunnel traffic statistics
- 合法语法：

  ```text
  display vxlan statistics source IP peer IP [vni VNI]
  ```

### `display vxlan tunnel`

- 类别：只读显示命令
- 执行效果：显示设备配置或运行状态，不修改配置。
- 视图：`任意允许视图`
- CLI 帮助：display VXLAN tunnels and their configured origin
- 合法语法：

  ```text
  display vxlan tunnel [ID]
  ```

### `display wireguard`

- 类别：只读显示命令
- 执行效果：显示设备配置或运行状态，不修改配置。
- 视图：`任意允许视图`
- CLI 帮助：display WireGuard configuration and runtime
- 合法语法：

  ```text
  display wireguard { profile [NAME] | peer [PROFILE [PEER]] | interface [TUNNEL] }
  ```

### `evpn-overlay`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：enable EVPN as the VXLAN overlay control plane
- 合法语法：

  ```text
  evpn-overlay enable
  ```

### `header cookie`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`amneziawg-profile`
- CLI 帮助：set cookie message header range
- 合法语法：

  ```text
  header cookie LOW HIGH
  ```

### `header init`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`amneziawg-profile`
- CLI 帮助：set init message header range
- 合法语法：

  ```text
  header init LOW HIGH
  ```

### `header response`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`amneziawg-profile`
- CLI 帮助：set response message header range
- 合法语法：

  ```text
  header response LOW HIGH
  ```

### `header transport`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`amneziawg-profile`
- CLI 帮助：set transport message header range
- 合法语法：

  ```text
  header transport LOW HIGH
  ```

### `header-protection`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`amneziawg-profile`
- CLI 帮助：enable ChaCha20 message header protection
- 合法语法：

  ```text
  header-protection KEY
  ```

### `junk count`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`amneziawg-profile`
- CLI 帮助：set random junk packet count
- 合法语法：

  ```text
  junk count INTEGER<0-128>
  ```

### `junk size`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`amneziawg-profile`
- CLI 帮助：set random junk packet size range
- 合法语法：

  ```text
  junk size MIN MAX
  ```

### `junk-packet`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`amneziawg-profile`
- CLI 帮助：set a raw or dynamic handshake signature packet
- 合法语法：

  ```text
  junk-packet SLOT { BASE64 | expression EXPRESSION }
  ```

### `keepalive`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`WireGuard Peer视图`、`amneziawg-peer`
- CLI 帮助：set persistent keepalive
- 合法语法：

  ```text
  keepalive SECONDS
  ```

### `padding content`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`amneziawg-profile`
- CLI 帮助：set decrypted content padding range
- 合法语法：

  ```text
  padding content MIN MAX
  ```

### `padding cookie`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`amneziawg-profile`
- CLI 帮助：set cookie reply fixed padding
- 合法语法：

  ```text
  padding cookie INTEGER<0-1024>
  ```

### `padding init`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`amneziawg-profile`
- CLI 帮助：set handshake initiation fixed padding
- 合法语法：

  ```text
  padding init INTEGER<0-1024>
  ```

### `padding response`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`amneziawg-profile`
- CLI 帮助：set handshake response fixed padding
- 合法语法：

  ```text
  padding response INTEGER<0-1024>
  ```

### `padding transport`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`amneziawg-profile`
- CLI 帮助：set transport packet fixed padding
- 合法语法：

  ```text
  padding transport INTEGER<0-1024>
  ```

### `peer`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`BGP地址族视图`、`BGP视图`、`OSPF视图`、`WireGuard Profile视图`、`amneziawg-profile`
- CLI 帮助：Configure a static NBMA peer；configure a BGP neighbor；enter a WireGuard peer；enter an AmneziaWG peer
- 合法语法：

  ```text
  peer NAME
  ```
  ```text
  peer X.X.X.X [dr-priority INTEGER<0-255>]
  ```
  ```text
  peer X.X.X.X [option ...]
  ```

### `presharedkey`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`WireGuard Peer视图`、`amneziawg-peer`
- CLI 帮助：set AmneziaWG peer presharedkey；set WireGuard peer presharedkey
- 合法语法：

  ```text
  presharedkey KEY
  ```

### `publickey`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`WireGuard Peer视图`、`amneziawg-peer`、`接口视图`
- CLI 帮助：set AmneziaWG peer publickey；set WireGuard peer publickey；validate the derived AmneziaWG public key during configuration replay；validate the derived WireGuard public key during configuration replay
- 合法语法：

  ```text
  publickey KEY
  ```

### `random-trailers enable`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`amneziawg-profile`
- CLI 帮助：enable random packet trailers
- 合法语法：

  ```text
  random-trailers enable
  ```

### `timing keepalive`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`amneziawg-profile`
- CLI 帮助：set keepalive random range
- 合法语法：

  ```text
  timing keepalive LOW HIGH
  ```

### `timing max-handshakes`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`amneziawg-profile`
- CLI 帮助：set max-handshakes random range
- 合法语法：

  ```text
  timing max-handshakes LOW HIGH
  ```

### `timing reject-after`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`amneziawg-profile`
- CLI 帮助：set reject-after random range
- 合法语法：

  ```text
  timing reject-after LOW HIGH
  ```

### `timing rekey-after`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`amneziawg-profile`
- CLI 帮助：set rekey-after random range
- 合法语法：

  ```text
  timing rekey-after LOW HIGH
  ```

### `timing rekey-timeout`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`amneziawg-profile`
- CLI 帮助：set rekey-timeout random range
- 合法语法：

  ```text
  timing rekey-timeout LOW HIGH
  ```

### `undo allowd-ip`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`WireGuard Peer视图`、`amneziawg-peer`
- CLI 帮助：remove an allowed IP selector
- 合法语法：

  ```text
  undo allowd-ip IP LENGTH
  ```

### `undo amneziawg profile`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：delete an AmneziaWG profile
- 合法语法：

  ```text
  undo amneziawg profile NAME
  ```

### `undo disable-cookies enable`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`amneziawg-profile`
- CLI 帮助：disable cookie replies disabled
- 合法语法：

  ```text
  undo disable-cookies enable
  ```

### `undo evpn-overlay`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：disable EVPN as the VXLAN overlay control plane
- 合法语法：

  ```text
  undo evpn-overlay enable
  ```

### `undo header cookie`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`amneziawg-profile`
- CLI 帮助：restore the default cookie message header
- 合法语法：

  ```text
  undo header cookie
  ```

### `undo header init`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`amneziawg-profile`
- CLI 帮助：restore the default init message header
- 合法语法：

  ```text
  undo header init
  ```

### `undo header response`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`amneziawg-profile`
- CLI 帮助：restore the default response message header
- 合法语法：

  ```text
  undo header response
  ```

### `undo header transport`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`amneziawg-profile`
- CLI 帮助：restore the default transport message header
- 合法语法：

  ```text
  undo header transport
  ```

### `undo header-protection`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`amneziawg-profile`
- CLI 帮助：disable message header protection
- 合法语法：

  ```text
  undo header-protection
  ```

### `undo junk count`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`amneziawg-profile`
- CLI 帮助：restore the default junk packet count
- 合法语法：

  ```text
  undo junk count
  ```

### `undo junk size`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`amneziawg-profile`
- CLI 帮助：restore the default junk packet size
- 合法语法：

  ```text
  undo junk size
  ```

### `undo junk-packet`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`amneziawg-profile`
- CLI 帮助：delete a raw junk UDP payload slot
- 合法语法：

  ```text
  undo junk-packet SLOT
  ```

### `undo keepalive`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`WireGuard Peer视图`、`amneziawg-peer`
- CLI 帮助：clear persistent keepalive
- 合法语法：

  ```text
  undo keepalive
  ```

### `undo padding content`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`amneziawg-profile`
- CLI 帮助：restore the default content padding
- 合法语法：

  ```text
  undo padding content
  ```

### `undo padding cookie`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`amneziawg-profile`
- CLI 帮助：restore the default cookie reply padding
- 合法语法：

  ```text
  undo padding cookie
  ```

### `undo padding init`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`amneziawg-profile`
- CLI 帮助：restore the default handshake initiation padding
- 合法语法：

  ```text
  undo padding init
  ```

### `undo padding response`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`amneziawg-profile`
- CLI 帮助：restore the default handshake response padding
- 合法语法：

  ```text
  undo padding response
  ```

### `undo padding transport`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`amneziawg-profile`
- CLI 帮助：restore the default transport packet padding
- 合法语法：

  ```text
  undo padding transport
  ```

### `undo peer`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`BGP地址族视图`、`BGP视图`、`OSPF视图`、`WireGuard Profile视图`、`amneziawg-profile`
- CLI 帮助：Remove a static NBMA peer；delete a WireGuard peer；delete an AmneziaWG peer；remove or reset a BGP neighbor or peer-group
- 合法语法：

  ```text
  undo peer NAME
  ```
  ```text
  undo peer PEER [option]
  ```
  ```text
  undo peer X.X.X.X
  ```

### `undo presharedkey`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`WireGuard Peer视图`、`amneziawg-peer`
- CLI 帮助：clear AmneziaWG peer presharedkey；clear WireGuard peer presharedkey
- 合法语法：

  ```text
  undo presharedkey
  ```

### `undo publickey`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`WireGuard Peer视图`、`amneziawg-peer`
- CLI 帮助：clear AmneziaWG peer publickey；clear WireGuard peer publickey
- 合法语法：

  ```text
  undo publickey
  ```

### `undo random-trailers enable`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`amneziawg-profile`
- CLI 帮助：disable random packet trailers
- 合法语法：

  ```text
  undo random-trailers enable
  ```

### `undo timing keepalive`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`amneziawg-profile`
- CLI 帮助：restore the default keepalive timing
- 合法语法：

  ```text
  undo timing keepalive
  ```

### `undo timing max-handshakes`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`amneziawg-profile`
- CLI 帮助：restore the default max-handshakes timing
- 合法语法：

  ```text
  undo timing max-handshakes
  ```

### `undo timing reject-after`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`amneziawg-profile`
- CLI 帮助：restore the default reject-after timing
- 合法语法：

  ```text
  undo timing reject-after
  ```

### `undo timing rekey-after`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`amneziawg-profile`
- CLI 帮助：restore the default rekey-after timing
- 合法语法：

  ```text
  undo timing rekey-after
  ```

### `undo timing rekey-timeout`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`amneziawg-profile`
- CLI 帮助：restore the default rekey-timeout timing
- 合法语法：

  ```text
  undo timing rekey-timeout
  ```

### `undo wireguard profile`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：delete a WireGuard profile
- 合法语法：

  ```text
  undo wireguard profile NAME
  ```

## ACL、QoS、MQC、MSS 与 NAT

### `action`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Configure the rule action
- 合法语法：

  ```text
  action { permit | dnat IP-ADDRESS }
  ```
  ```text
  action { permit | drop | limit RATE pps [burst PACKETS] | limit rate RATE { kbps | mbps | gbps } [burst BYTES bytes] }
  ```
  ```text
  action { permit | drop | reject | conntrack permit | limit RATE pps [burst PACKETS] | limit rate RATE { kbps | mbps | gbps } [burst BYTES bytes] }
  ```
  ```text
  action { permit | snat { IP-ADDRESS | masquerade } }
  ```

### `action dnat`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`NAT规则视图`
- CLI 帮助：set DNAT action
- 合法语法：

  ```text
  action dnat IP [port PORT]
  ```

### `action no-nat`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`NAT规则视图`
- CLI 帮助：permit matching flows without translation
- 合法语法：

  ```text
  action no-nat
  ```

### `action snat`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`NAT规则视图`
- CLI 帮助：set SNAT action
- 合法语法：

  ```text
  action snat { pat | no-pat } { interface | address-pool NAME }
  ```

### `action static-nat`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`NAT规则视图`
- CLI 帮助：set static prefix translation
- 合法语法：

  ```text
  action static-nat PREFIX
  ```

### `action twice-nat`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`NAT规则视图`
- CLI 帮助：translate both source and destination
- 合法语法：

  ```text
  action twice-nat source IP [port PORT] destination IP [port PORT]
  ```

### `address`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`NAT地址池视图`、`NAT地址集视图`、`control-plane-address-set`
- CLI 帮助：Edit a set member；add an IPv4 prefix to this NAT address-pool；add an IPv4 prefix to this NAT address-set
- 合法语法：

  ```text
  address <VALUE>
  ```
  ```text
  address { IP | IP/LEN | IP MASK }
  ```

### `car`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`流行为视图`
- CLI 帮助：configure traffic policing (CAR)
- 合法语法：

  ```text
  car cir CIR [kbps|mbps] [pir PIR [kbps|mbps]] [cbs CBS [pbs PBS]] [green|yellow|red pass|discard|remark dscp DSCP] [shared]
  ```

### `chain`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`control-plane-policy`
- CLI 帮助：Enter a Linux policy chain
- 合法语法：

  ```text
  chain { ingress | egress }
  ```
  ```text
  chain { input | forward | output | prerouting | postrouting }
  ```

### `classifier`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`流策略视图`
- CLI 帮助：bind a classifier to a behavior
- 合法语法：

  ```text
  classifier C behavior B [precedence N]
  ```

### `control-plane address-set`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：Configure a control-plane set
- 合法语法：

  ```text
  control-plane address-set { ip | ipv6 } name NAME
  ```

### `control-plane ethertype-set`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：Configure a control-plane ethertype-set
- 合法语法：

  ```text
  control-plane ethertype-set name NAME
  ```

### `control-plane interface-set`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：Configure a control-plane interface-set
- 合法语法：

  ```text
  control-plane interface-set name NAME
  ```

### `control-plane mac-address-set`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：Configure a control-plane mac-address-set
- 合法语法：

  ```text
  control-plane mac-address-set name NAME
  ```

### `control-plane policy`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：Configure a control-plane policy
- 合法语法：

  ```text
  control-plane policy { ip | ipv6 | link }
  ```

### `control-plane port-set`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：Configure a control-plane set
- 合法语法：

  ```text
  control-plane port-set name NAME
  ```

### `control-plane protocol-set`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：Configure a control-plane protocol-set
- 合法语法：

  ```text
  control-plane protocol-set name NAME
  ```

### `default-action`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`control-plane-chain`
- CLI 帮助：Set the chain default action
- 合法语法：

  ```text
  default-action { permit | drop }
  ```

### `default-action conntrack permit`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`control-plane-chain`
- CLI 帮助：Permit established and related packets before numbered rules
- 合法语法：

  ```text
  default-action conntrack permit
  ```

### `deny`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`流行为视图`
- CLI 帮助：deny matching packets
- 合法语法：

  ```text
  deny
  ```

### `destination address`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`NAT规则视图`、`control-plane-rule`
- CLI 帮助：Match destination address；match destination address
- 合法语法：

  ```text
  destination address [not] <VALUE>
  ```
  ```text
  destination address { IP MASK | IP/LEN | IP | any }
  ```

### `destination address-set`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match a destination address set
- 合法语法：

  ```text
  destination address-set [not] name NAME
  ```

### `destination address-set name`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`NAT规则视图`
- CLI 帮助：match a reusable NAT address-set
- 合法语法：

  ```text
  destination address-set name NAME
  ```

### `destination port`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`NAT规则视图`、`control-plane-rule`
- CLI 帮助：Match destination port；match destination port
- 合法语法：

  ```text
  destination port [not] <VALUE>
  ```
  ```text
  destination port { PORT | LOW-HIGH }
  ```

### `destination port-set`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match a destination port set
- 合法语法：

  ```text
  destination port-set [not] name NAME
  ```

### `destination port-set name`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`NAT规则视图`
- CLI 帮助：match a reusable NAT port-set
- 合法语法：

  ```text
  destination port-set name NAME
  ```

### `destination vpn-instance`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`NAT规则视图`
- CLI 帮助：match an exact source/destination VPN instance
- 合法语法：

  ```text
  destination vpn-instance NAME
  ```

### `destination-mac`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match destination-mac
- 合法语法：

  ```text
  destination-mac [not] <VALUE>
  ```

### `destination-mac-set`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match destination-mac
- 合法语法：

  ```text
  destination-mac-set [not] <VALUE>
  ```

### `display acl`

- 类别：只读显示命令
- 执行效果：显示设备配置或运行状态，不修改配置。
- 视图：`任意允许视图`
- CLI 帮助：display ACLs and their rules
- 合法语法：

  ```text
  display acl [all | name NAME] [statistics] | display acl name NAME applied-record
  ```

### `display control-plane address-set ip`

- 类别：只读显示命令
- 执行效果：显示设备配置或运行状态，不修改配置。
- 视图：`任意允许视图`
- CLI 帮助：Display address sets
- 合法语法：

  ```text
  display control-plane address-set ip [name NAME]
  ```

### `display control-plane address-set ipv6`

- 类别：只读显示命令
- 执行效果：显示设备配置或运行状态，不修改配置。
- 视图：`任意允许视图`
- CLI 帮助：Display address sets
- 合法语法：

  ```text
  display control-plane address-set ipv6 [name NAME]
  ```

### `display control-plane ethertype-set`

- 类别：只读显示命令
- 执行效果：显示设备配置或运行状态，不修改配置。
- 视图：`任意允许视图`
- CLI 帮助：Display control-plane sets
- 合法语法：

  ```text
  display control-plane ethertype-set [name NAME]
  ```

### `display control-plane interface-set`

- 类别：只读显示命令
- 执行效果：显示设备配置或运行状态，不修改配置。
- 视图：`任意允许视图`
- CLI 帮助：Display control-plane sets
- 合法语法：

  ```text
  display control-plane interface-set [name NAME]
  ```

### `display control-plane mac-address-set`

- 类别：只读显示命令
- 执行效果：显示设备配置或运行状态，不修改配置。
- 视图：`任意允许视图`
- CLI 帮助：Display control-plane sets
- 合法语法：

  ```text
  display control-plane mac-address-set [name NAME]
  ```

### `display control-plane policy`

- 类别：只读显示命令
- 执行效果：显示设备配置或运行状态，不修改配置。
- 视图：`任意允许视图`
- CLI 帮助：Display configured control-plane chains
- 合法语法：

  ```text
  display control-plane policy
  ```

### `display control-plane policy ip chain`

- 类别：只读显示命令
- 执行效果：显示设备配置或运行状态，不修改配置。
- 视图：`任意允许视图`
- CLI 帮助：Display a policy chain or rule
- 合法语法：

  ```text
  display control-plane policy ip chain { input | forward | output | prerouting | postrouting } [rule RULE-ID]
  ```

### `display control-plane policy ip statistics`

- 类别：只读显示命令
- 执行效果：显示设备配置或运行状态，不修改配置。
- 视图：`任意允许视图`
- CLI 帮助：Display rule counters
- 合法语法：

  ```text
  display control-plane policy ip statistics [chain { input | forward | output | prerouting | postrouting } [rule RULE-ID]]
  ```

### `display control-plane policy ipv6 chain`

- 类别：只读显示命令
- 执行效果：显示设备配置或运行状态，不修改配置。
- 视图：`任意允许视图`
- CLI 帮助：Display a policy chain or rule
- 合法语法：

  ```text
  display control-plane policy ipv6 chain { input | forward | output | prerouting | postrouting } [rule RULE-ID]
  ```

### `display control-plane policy ipv6 statistics`

- 类别：只读显示命令
- 执行效果：显示设备配置或运行状态，不修改配置。
- 视图：`任意允许视图`
- CLI 帮助：Display rule counters
- 合法语法：

  ```text
  display control-plane policy ipv6 statistics [chain { input | forward | output | prerouting | postrouting } [rule RULE-ID]]
  ```

### `display control-plane policy link chain`

- 类别：只读显示命令
- 执行效果：显示设备配置或运行状态，不修改配置。
- 视图：`任意允许视图`
- CLI 帮助：Display a policy chain or rule
- 合法语法：

  ```text
  display control-plane policy link chain { ingress | egress } [rule RULE-ID]
  ```

### `display control-plane policy link statistics`

- 类别：只读显示命令
- 执行效果：显示设备配置或运行状态，不修改配置。
- 视图：`任意允许视图`
- CLI 帮助：Display rule counters
- 合法语法：

  ```text
  display control-plane policy link statistics [chain { ingress | egress } [rule RULE-ID]]
  ```

### `display control-plane policy statistics`

- 类别：只读显示命令
- 执行效果：显示设备配置或运行状态，不修改配置。
- 视图：`任意允许视图`
- CLI 帮助：Display control-plane rule statistics
- 合法语法：

  ```text
  display control-plane policy statistics
  ```

### `display control-plane port-set`

- 类别：只读显示命令
- 执行效果：显示设备配置或运行状态，不修改配置。
- 视图：`任意允许视图`
- CLI 帮助：Display port sets
- 合法语法：

  ```text
  display control-plane port-set [name NAME]
  ```

### `display control-plane protocol-set`

- 类别：只读显示命令
- 执行效果：显示设备配置或运行状态，不修改配置。
- 视图：`任意允许视图`
- CLI 帮助：Display control-plane sets
- 合法语法：

  ```text
  display control-plane protocol-set [name NAME]
  ```

### `display nat-policy`

- 类别：只读显示命令
- 执行效果：显示设备配置或运行状态，不修改配置。
- 视图：`任意允许视图`
- CLI 帮助：display NAT policy configuration and runtime state
- 合法语法：

  ```text
  display nat-policy { all | name NAME | address-set [NAME] | port-set [NAME] | address-pool [NAME] | runtime | objects | interfaces | statistics [name POLICY] | sessions [FILTERS] | configuration | workers }
  ```

### `display traffic behavior`

- 类别：只读显示命令
- 执行效果：显示设备配置或运行状态，不修改配置。
- 视图：`任意允许视图`
- CLI 帮助：display MQC traffic behaviors
- 合法语法：

  ```text
  display traffic behavior [user-defined [NAME]]
  ```

### `display traffic classifier`

- 类别：只读显示命令
- 执行效果：显示设备配置或运行状态，不修改配置。
- 视图：`任意允许视图`
- CLI 帮助：display MQC traffic classifiers
- 合法语法：

  ```text
  display traffic classifier [user-defined [NAME]]
  ```

### `display traffic policy`

- 类别：只读显示命令
- 执行效果：显示设备配置或运行状态，不修改配置。
- 视图：`任意允许视图`
- CLI 帮助：display MQC traffic policies
- 合法语法：

  ```text
  display traffic policy [user-defined [NAME]]
  ```

### `dscp`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match dscp
- 合法语法：

  ```text
  dscp [not] <VALUE>
  ```

### `ecn`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match ecn
- 合法语法：

  ```text
  ecn [not] <VALUE>
  ```

### `ethertype`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`、`control-plane-set`
- CLI 帮助：Edit a set member；Match ethertype
- 合法语法：

  ```text
  ethertype <VALUE>
  ```
  ```text
  ethertype [not] <VALUE>
  ```

### `ethertype arp`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match arp
- 合法语法：

  ```text
  ethertype arp
  ```

### `ethertype arp hardware-length`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match ethertype arp hardware-length
- 合法语法：

  ```text
  ethertype arp hardware-length [not] <VALUE>
  ```

### `ethertype arp hardware-type`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match ethertype arp hardware-type
- 合法语法：

  ```text
  ethertype arp hardware-type [not] <VALUE>
  ```

### `ethertype arp opcode`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match ethertype arp opcode
- 合法语法：

  ```text
  ethertype arp opcode [not] <VALUE>
  ```

### `ethertype arp protocol-length`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match ethertype arp protocol-length
- 合法语法：

  ```text
  ethertype arp protocol-length [not] <VALUE>
  ```

### `ethertype arp protocol-type`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match ethertype arp protocol-type
- 合法语法：

  ```text
  ethertype arp protocol-type [not] <VALUE>
  ```

### `ethertype arp sender-ip`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match ethertype arp sender-ip
- 合法语法：

  ```text
  ethertype arp sender-ip [not] <VALUE>
  ```

### `ethertype arp sender-ip-set`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match ethertype arp sender-ip
- 合法语法：

  ```text
  ethertype arp sender-ip-set [not] <VALUE>
  ```

### `ethertype arp sender-mac`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match ethertype arp sender-mac
- 合法语法：

  ```text
  ethertype arp sender-mac [not] <VALUE>
  ```

### `ethertype arp sender-mac-set`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match ethertype arp sender-mac
- 合法语法：

  ```text
  ethertype arp sender-mac-set [not] <VALUE>
  ```

### `ethertype arp target-ip`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match ethertype arp target-ip
- 合法语法：

  ```text
  ethertype arp target-ip [not] <VALUE>
  ```

### `ethertype arp target-ip-set`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match ethertype arp target-ip
- 合法语法：

  ```text
  ethertype arp target-ip-set [not] <VALUE>
  ```

### `ethertype arp target-mac`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match ethertype arp target-mac
- 合法语法：

  ```text
  ethertype arp target-mac [not] <VALUE>
  ```

### `ethertype arp target-mac-set`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match ethertype arp target-mac
- 合法语法：

  ```text
  ethertype arp target-mac-set [not] <VALUE>
  ```

### `ethertype slow-protocols`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match slow-protocols
- 合法语法：

  ```text
  ethertype slow-protocols
  ```

### `ethertype slow-protocols subtype`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match ethertype slow-protocols subtype
- 合法语法：

  ```text
  ethertype slow-protocols subtype [not] <VALUE>
  ```

### `ethertype-set`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match ethertype
- 合法语法：

  ```text
  ethertype-set [not] <VALUE>
  ```

### `fragment`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match fragment
- 合法语法：

  ```text
  fragment [not] <VALUE>
  ```

### `hairpin enable`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`NAT策略视图`
- CLI 帮助：allow this policy's published mappings to be used for NAT hairpin
- 合法语法：

  ```text
  hairpin enable
  ```

### `hop-limit`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match hop-limit
- 合法语法：

  ```text
  hop-limit [not] <VALUE>
  ```

### `if-match`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`流分类器视图`
- CLI 帮助：configure a classifier match rule
- 合法语法：

  ```text
  if-match [not] CONDITION
  ```

### `if-match any`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`流分类器视图`
- CLI 帮助：match any packet
- 合法语法：

  ```text
  if-match any
  ```

### `interface-set`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match interface
- 合法语法：

  ```text
  interface-set [not] <VALUE>
  ```

### `nat-policy hairpin enable`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：enable NAT hairpin translations
- 合法语法：

  ```text
  nat-policy hairpin enable
  ```

### `nat-policy interface-pat-range`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：set the interface-source PAT port range
- 合法语法：

  ```text
  nat-policy interface-pat-range LOW-HIGH
  ```

### `nat-policy sessions-per-worker`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：set the per-worker session capacity
- 合法语法：

  ```text
  nat-policy sessions-per-worker NUMBER
  ```

### `nat-policy timeout`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：set a nat-policy session timeout
- 合法语法：

  ```text
  nat-policy timeout CLASS SECONDS
  ```

### `nat-policy x86-tune expire-check-ms`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：set nat-policy maintenance interval
- 合法语法：

  ```text
  nat-policy x86-tune expire-check-ms 10..1000
  ```

### `nat-policy x86-tune lru-refresh-ms`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：set nat-policy maintenance interval
- 合法语法：

  ```text
  nat-policy x86-tune lru-refresh-ms 10..1000
  ```

### `packet-length`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match packet-length
- 合法语法：

  ```text
  packet-length [not] <VALUE>
  ```

### `pat-port-range`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`NAT地址池视图`
- CLI 帮助：set the address-pool PAT allocation range
- 合法语法：

  ```text
  pat-port-range LOW-HIGH
  ```

### `permit`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`流行为视图`
- CLI 帮助：permit matching packets
- 合法语法：

  ```text
  permit
  ```

### `port`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`NAT端口集视图`、`control-plane-port-set`
- CLI 帮助：Edit a set member；add a port or inclusive range to this NAT port-set
- 合法语法：

  ```text
  port <VALUE>
  ```
  ```text
  port { PORT | LOW-HIGH }
  ```

### `priority`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`NAT规则视图`
- CLI 帮助：set rule priority; lower values run first
- 合法语法：

  ```text
  priority 0..9998
  ```

### `protocol`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`NAT规则视图`、`control-plane-rule`、`control-plane-set`
- CLI 帮助：Edit a set member；Match an IP protocol；match an IP protocol
- 合法语法：

  ```text
  protocol <CP-PROTOCOL>
  ```
  ```text
  protocol <VALUE>
  ```
  ```text
  protocol { any | tcp | udp | icmp | NUMBER }
  ```

### `protocol ah`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match ah
- 合法语法：

  ```text
  protocol ah
  ```

### `protocol ah next-header`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match protocol ah next-header
- 合法语法：

  ```text
  protocol ah next-header [not] <VALUE>
  ```

### `protocol ah sequence`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match protocol ah sequence
- 合法语法：

  ```text
  protocol ah sequence [not] <VALUE>
  ```

### `protocol ah spi`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match protocol ah spi
- 合法语法：

  ```text
  protocol ah spi [not] <VALUE>
  ```

### `protocol esp`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match esp
- 合法语法：

  ```text
  protocol esp
  ```

### `protocol esp sequence`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match protocol esp sequence
- 合法语法：

  ```text
  protocol esp sequence [not] <VALUE>
  ```

### `protocol esp spi`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match protocol esp spi
- 合法语法：

  ```text
  protocol esp spi [not] <VALUE>
  ```

### `protocol icmp`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match icmp
- 合法语法：

  ```text
  protocol icmp
  ```

### `protocol icmp checksum`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match protocol icmp checksum
- 合法语法：

  ```text
  protocol icmp checksum [not] <VALUE>
  ```

### `protocol icmp code`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match protocol icmp code
- 合法语法：

  ```text
  protocol icmp code [not] <VALUE>
  ```

### `protocol icmp gateway`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match protocol icmp gateway
- 合法语法：

  ```text
  protocol icmp gateway [not] <VALUE>
  ```

### `protocol icmp id`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match protocol icmp id
- 合法语法：

  ```text
  protocol icmp id [not] <VALUE>
  ```

### `protocol icmp mtu`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match protocol icmp mtu
- 合法语法：

  ```text
  protocol icmp mtu [not] <VALUE>
  ```

### `protocol icmp sequence`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match protocol icmp sequence
- 合法语法：

  ```text
  protocol icmp sequence [not] <VALUE>
  ```

### `protocol icmp type`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match protocol icmp type
- 合法语法：

  ```text
  protocol icmp type [not] <VALUE>
  ```

### `protocol icmpv6`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match icmpv6
- 合法语法：

  ```text
  protocol icmpv6
  ```

### `protocol icmpv6 checksum`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match protocol icmpv6 checksum
- 合法语法：

  ```text
  protocol icmpv6 checksum [not] <VALUE>
  ```

### `protocol icmpv6 code`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match protocol icmpv6 code
- 合法语法：

  ```text
  protocol icmpv6 code [not] <VALUE>
  ```

### `protocol icmpv6 id`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match protocol icmpv6 id
- 合法语法：

  ```text
  protocol icmpv6 id [not] <VALUE>
  ```

### `protocol icmpv6 max-delay`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match protocol icmpv6 max-delay
- 合法语法：

  ```text
  protocol icmpv6 max-delay [not] <VALUE>
  ```

### `protocol icmpv6 mtu`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match protocol icmpv6 mtu
- 合法语法：

  ```text
  protocol icmpv6 mtu [not] <VALUE>
  ```

### `protocol icmpv6 parameter-pointer`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match protocol icmpv6 parameter-pointer
- 合法语法：

  ```text
  protocol icmpv6 parameter-pointer [not] <VALUE>
  ```

### `protocol icmpv6 redirect-address`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match protocol icmpv6 redirect-address
- 合法语法：

  ```text
  protocol icmpv6 redirect-address [not] <VALUE>
  ```

### `protocol icmpv6 sequence`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match protocol icmpv6 sequence
- 合法语法：

  ```text
  protocol icmpv6 sequence [not] <VALUE>
  ```

### `protocol icmpv6 target-address`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match protocol icmpv6 target-address
- 合法语法：

  ```text
  protocol icmpv6 target-address [not] <VALUE>
  ```

### `protocol icmpv6 type`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match protocol icmpv6 type
- 合法语法：

  ```text
  protocol icmpv6 type [not] <VALUE>
  ```

### `protocol igmp`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match igmp
- 合法语法：

  ```text
  protocol igmp
  ```

### `protocol igmp checksum`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match protocol igmp checksum
- 合法语法：

  ```text
  protocol igmp checksum [not] <VALUE>
  ```

### `protocol igmp group`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match protocol igmp group
- 合法语法：

  ```text
  protocol igmp group [not] <VALUE>
  ```

### `protocol igmp max-response-time`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match protocol igmp max-response-time
- 合法语法：

  ```text
  protocol igmp max-response-time [not] <VALUE>
  ```

### `protocol igmp type`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match protocol igmp type
- 合法语法：

  ```text
  protocol igmp type [not] <VALUE>
  ```

### `protocol sctp`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match sctp
- 合法语法：

  ```text
  protocol sctp
  ```

### `protocol sctp checksum`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match protocol sctp checksum
- 合法语法：

  ```text
  protocol sctp checksum [not] <VALUE>
  ```

### `protocol sctp chunk-type`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match protocol sctp chunk-type
- 合法语法：

  ```text
  protocol sctp chunk-type [not] <VALUE>
  ```

### `protocol sctp verification-tag`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match protocol sctp verification-tag
- 合法语法：

  ```text
  protocol sctp verification-tag [not] <VALUE>
  ```

### `protocol tcp`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match tcp
- 合法语法：

  ```text
  protocol tcp
  ```

### `protocol tcp ack-sequence`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match protocol tcp ack-sequence
- 合法语法：

  ```text
  protocol tcp ack-sequence [not] <VALUE>
  ```

### `protocol tcp flags`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match protocol tcp flags
- 合法语法：

  ```text
  protocol tcp flags [not] <VALUE>
  ```

### `protocol tcp header-length`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match protocol tcp header-length
- 合法语法：

  ```text
  protocol tcp header-length [not] <VALUE>
  ```

### `protocol tcp option`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match protocol tcp option
- 合法语法：

  ```text
  protocol tcp option [not] <VALUE>
  ```

### `protocol tcp option mss`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match protocol tcp option mss
- 合法语法：

  ```text
  protocol tcp option mss [not] <VALUE>
  ```

### `protocol tcp option window-scale`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match protocol tcp option window-scale
- 合法语法：

  ```text
  protocol tcp option window-scale [not] <VALUE>
  ```

### `protocol tcp sequence`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match protocol tcp sequence
- 合法语法：

  ```text
  protocol tcp sequence [not] <VALUE>
  ```

### `protocol tcp urgent-pointer`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match protocol tcp urgent-pointer
- 合法语法：

  ```text
  protocol tcp urgent-pointer [not] <VALUE>
  ```

### `protocol tcp window`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match protocol tcp window
- 合法语法：

  ```text
  protocol tcp window [not] <VALUE>
  ```

### `protocol udp`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match udp
- 合法语法：

  ```text
  protocol udp
  ```

### `protocol udp checksum`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match protocol udp checksum
- 合法语法：

  ```text
  protocol udp checksum [not] <VALUE>
  ```

### `protocol udp length`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match protocol udp length
- 合法语法：

  ```text
  protocol udp length [not] <VALUE>
  ```

### `protocol-set`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match a protocol set
- 合法语法：

  ```text
  protocol-set [not] NAME
  ```

### `redirect`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`流行为视图`
- CLI 帮助：configure PBR redirect
- 合法语法：

  ```text
  redirect ip-nexthop IP | ipv6-nexthop IPv6 [interface IF] [vpn-instance VRF] | interface IF | vpn-instance VRF
  ```

### `remark dscp`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`流行为视图`
- CLI 帮助：remark packet DSCP
- 合法语法：

  ```text
  remark dscp DSCP
  ```

### `rule`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`ACL视图`、`NAT策略视图`、`control-plane-chain`
- CLI 帮助：Configure or renumber a rule；configure an ACL rule；create/enter a NAT rule
- 合法语法：

  ```text
  rule <RULE-ID> [name NAME | renumber NEW-RULE-ID]
  ```
  ```text
  rule ID
  ```
  ```text
  rule renumber | rule ID description TEXT | rule [ID] [name NAME] {permit|deny} {ip|ipv6|PROTOCOL} [source ...] [destination ...] [source-port ...] [destination-port ...]
  ```

### `session-limit`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`NAT策略视图`
- CLI 帮助：set this policy's session quota
- 合法语法：

  ```text
  session-limit { unlimited | NUMBER }
  ```

### `source address`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`NAT规则视图`、`control-plane-rule`
- CLI 帮助：Match source address；match source address
- 合法语法：

  ```text
  source address [not] <VALUE>
  ```
  ```text
  source address { IP MASK | IP/LEN | IP | any }
  ```

### `source address-set`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match a source address set
- 合法语法：

  ```text
  source address-set [not] name NAME
  ```

### `source address-set name`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`NAT规则视图`
- CLI 帮助：match a reusable NAT address-set
- 合法语法：

  ```text
  source address-set name NAME
  ```

### `source port`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`NAT规则视图`、`control-plane-rule`
- CLI 帮助：Match source port；match source port
- 合法语法：

  ```text
  source port [not] <VALUE>
  ```
  ```text
  source port { PORT | LOW-HIGH }
  ```

### `source port-set`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match a source port set
- 合法语法：

  ```text
  source port-set [not] name NAME
  ```

### `source port-set name`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`NAT规则视图`
- CLI 帮助：match a reusable NAT port-set
- 合法语法：

  ```text
  source port-set name NAME
  ```

### `source vpn-instance`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`NAT规则视图`
- CLI 帮助：match an exact source/destination VPN instance
- 合法语法：

  ```text
  source vpn-instance NAME
  ```

### `source-mac`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match source-mac
- 合法语法：

  ```text
  source-mac [not] <VALUE>
  ```

### `source-mac-set`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match source-mac
- 合法语法：

  ```text
  source-mac-set [not] <VALUE>
  ```

### `step`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`ACL视图`
- CLI 帮助：Set the automatic ACL rule numbering step
- 合法语法：

  ```text
  step INTEGER
  ```

### `undo acl name`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：delete an ACL
- 合法语法：

  ```text
  undo acl name NAME
  ```

### `undo action`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`NAT规则视图`、`control-plane-rule`
- CLI 帮助：Remove the rule action；remove the translation action
- 合法语法：

  ```text
  undo action
  ```

### `undo action snat`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`NAT规则视图`
- CLI 帮助：remove SNAT action
- 合法语法：

  ```text
  undo action snat
  ```

### `undo address`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`NAT地址池视图`、`NAT地址集视图`、`control-plane-address-set`
- CLI 帮助：Edit a set member；remove an IPv4 prefix from this NAT address-pool；remove an IPv4 prefix from this NAT address-set
- 合法语法：

  ```text
  undo address <VALUE>
  ```
  ```text
  undo address { IP | IP/LEN | IP MASK }
  ```

### `undo car`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`流行为视图`
- CLI 帮助：remove traffic policing (CAR)
- 合法语法：

  ```text
  undo car
  ```

### `undo chain`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`control-plane-policy`
- CLI 帮助：Restore a chain to its default
- 合法语法：

  ```text
  undo chain { ingress | egress }
  ```
  ```text
  undo chain { input | forward | output | prerouting | postrouting }
  ```

### `undo classifier`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`流策略视图`
- CLI 帮助：unbind a classifier from the policy
- 合法语法：

  ```text
  undo classifier [NAME]
  ```

### `undo control-plane address-set`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：Configure a control-plane set
- 合法语法：

  ```text
  undo control-plane address-set { ip | ipv6 } name NAME
  ```

### `undo control-plane ethertype-set`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：Configure a control-plane ethertype-set
- 合法语法：

  ```text
  undo control-plane ethertype-set name NAME
  ```

### `undo control-plane interface-set`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：Configure a control-plane interface-set
- 合法语法：

  ```text
  undo control-plane interface-set name NAME
  ```

### `undo control-plane mac-address-set`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：Configure a control-plane mac-address-set
- 合法语法：

  ```text
  undo control-plane mac-address-set name NAME
  ```

### `undo control-plane policy`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：Remove rules and restore default actions
- 合法语法：

  ```text
  undo control-plane policy { ip | ipv6 | link }
  ```

### `undo control-plane port-set`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：Configure a control-plane set
- 合法语法：

  ```text
  undo control-plane port-set name NAME
  ```

### `undo control-plane protocol-set`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：Configure a control-plane protocol-set
- 合法语法：

  ```text
  undo control-plane protocol-set name NAME
  ```

### `undo default-action`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`control-plane-chain`
- CLI 帮助：Set the chain default action
- 合法语法：

  ```text
  undo default-action
  ```

### `undo default-action conntrack permit`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`control-plane-chain`
- CLI 帮助：Permit established and related packets before numbered rules
- 合法语法：

  ```text
  undo default-action conntrack permit
  ```

### `undo deny`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`流行为视图`
- CLI 帮助：undo deny
- 合法语法：

  ```text
  undo deny
  ```

### `undo destination address`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`NAT规则视图`、`control-plane-rule`
- CLI 帮助：Match destination address；remove destination address matches
- 合法语法：

  ```text
  undo destination address [not] <VALUE>
  ```
  ```text
  undo destination address [{ IP MASK | IP/LEN | IP }]
  ```

### `undo destination address-set`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match a destination address set
- 合法语法：

  ```text
  undo destination address-set [not] name NAME
  ```

### `undo destination address-set name`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`NAT规则视图`
- CLI 帮助：clear the reusable NAT address-set match
- 合法语法：

  ```text
  undo destination address-set name
  ```

### `undo destination port`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`NAT规则视图`、`control-plane-rule`
- CLI 帮助：Match destination port；remove destination port matches
- 合法语法：

  ```text
  undo destination port [not] <VALUE>
  ```
  ```text
  undo destination port [{ PORT | LOW-HIGH }]
  ```

### `undo destination port-set`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match a destination port set
- 合法语法：

  ```text
  undo destination port-set [not] name NAME
  ```

### `undo destination port-set name`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`NAT规则视图`
- CLI 帮助：clear the reusable NAT port-set match
- 合法语法：

  ```text
  undo destination port-set name
  ```

### `undo destination vpn-instance`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`NAT规则视图`
- CLI 帮助：restore ANY VPN match
- 合法语法：

  ```text
  undo destination vpn-instance
  ```

### `undo destination-mac`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match destination-mac
- 合法语法：

  ```text
  undo destination-mac [not] <VALUE>
  ```

### `undo destination-mac-set`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match destination-mac
- 合法语法：

  ```text
  undo destination-mac-set [not] <VALUE>
  ```

### `undo dscp`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match dscp
- 合法语法：

  ```text
  undo dscp [not] <VALUE>
  ```

### `undo ecn`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match ecn
- 合法语法：

  ```text
  undo ecn [not] <VALUE>
  ```

### `undo ethertype`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`、`control-plane-set`
- CLI 帮助：Edit a set member；Match ethertype
- 合法语法：

  ```text
  undo ethertype <VALUE>
  ```
  ```text
  undo ethertype [not] <VALUE>
  ```

### `undo ethertype arp`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match arp
- 合法语法：

  ```text
  undo ethertype arp
  ```

### `undo ethertype arp hardware-length`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match ethertype arp hardware-length
- 合法语法：

  ```text
  undo ethertype arp hardware-length [not] <VALUE>
  ```

### `undo ethertype arp hardware-type`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match ethertype arp hardware-type
- 合法语法：

  ```text
  undo ethertype arp hardware-type [not] <VALUE>
  ```

### `undo ethertype arp opcode`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match ethertype arp opcode
- 合法语法：

  ```text
  undo ethertype arp opcode [not] <VALUE>
  ```

### `undo ethertype arp protocol-length`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match ethertype arp protocol-length
- 合法语法：

  ```text
  undo ethertype arp protocol-length [not] <VALUE>
  ```

### `undo ethertype arp protocol-type`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match ethertype arp protocol-type
- 合法语法：

  ```text
  undo ethertype arp protocol-type [not] <VALUE>
  ```

### `undo ethertype arp sender-ip`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match ethertype arp sender-ip
- 合法语法：

  ```text
  undo ethertype arp sender-ip [not] <VALUE>
  ```

### `undo ethertype arp sender-ip-set`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match ethertype arp sender-ip
- 合法语法：

  ```text
  undo ethertype arp sender-ip-set [not] <VALUE>
  ```

### `undo ethertype arp sender-mac`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match ethertype arp sender-mac
- 合法语法：

  ```text
  undo ethertype arp sender-mac [not] <VALUE>
  ```

### `undo ethertype arp sender-mac-set`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match ethertype arp sender-mac
- 合法语法：

  ```text
  undo ethertype arp sender-mac-set [not] <VALUE>
  ```

### `undo ethertype arp target-ip`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match ethertype arp target-ip
- 合法语法：

  ```text
  undo ethertype arp target-ip [not] <VALUE>
  ```

### `undo ethertype arp target-ip-set`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match ethertype arp target-ip
- 合法语法：

  ```text
  undo ethertype arp target-ip-set [not] <VALUE>
  ```

### `undo ethertype arp target-mac`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match ethertype arp target-mac
- 合法语法：

  ```text
  undo ethertype arp target-mac [not] <VALUE>
  ```

### `undo ethertype arp target-mac-set`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match ethertype arp target-mac
- 合法语法：

  ```text
  undo ethertype arp target-mac-set [not] <VALUE>
  ```

### `undo ethertype slow-protocols`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match slow-protocols
- 合法语法：

  ```text
  undo ethertype slow-protocols
  ```

### `undo ethertype slow-protocols subtype`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match ethertype slow-protocols subtype
- 合法语法：

  ```text
  undo ethertype slow-protocols subtype [not] <VALUE>
  ```

### `undo ethertype-set`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match ethertype
- 合法语法：

  ```text
  undo ethertype-set [not] <VALUE>
  ```

### `undo fragment`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match fragment
- 合法语法：

  ```text
  undo fragment [not] <VALUE>
  ```

### `undo hairpin enable`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`NAT策略视图`
- CLI 帮助：prevent this policy's mappings from being used for NAT hairpin
- 合法语法：

  ```text
  undo hairpin enable
  ```

### `undo hop-limit`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match hop-limit
- 合法语法：

  ```text
  undo hop-limit [not] <VALUE>
  ```

### `undo if-match`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`流分类器视图`
- CLI 帮助：remove the classifier match rule
- 合法语法：

  ```text
  undo if-match [TYPE]
  ```

### `undo interface`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`、`control-plane-set`、`系统视图`
- CLI 帮助：Edit a set member；Match interface；delete an interface
- 合法语法：

  ```text
  undo interface <VALUE>
  ```
  ```text
  undo interface IFNAME
  ```
  ```text
  undo interface [not] <VALUE>
  ```

### `undo interface-set`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match interface
- 合法语法：

  ```text
  undo interface-set [not] <VALUE>
  ```

### `undo nat-policy address-pool name`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：delete a NAT address-pool
- 合法语法：

  ```text
  undo nat-policy address-pool name NAME
  ```

### `undo nat-policy address-set name`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：delete a NAT address-set
- 合法语法：

  ```text
  undo nat-policy address-set name NAME
  ```

### `undo nat-policy hairpin enable`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：disable NAT hairpin translations
- 合法语法：

  ```text
  undo nat-policy hairpin enable
  ```

### `undo nat-policy interface-pat-range`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：restore the default interface PAT range
- 合法语法：

  ```text
  undo nat-policy interface-pat-range
  ```

### `undo nat-policy name`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：delete a NAT policy
- 合法语法：

  ```text
  undo nat-policy name NAME
  ```

### `undo nat-policy port-set name`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：delete a NAT port-set
- 合法语法：

  ```text
  undo nat-policy port-set name NAME
  ```

### `undo nat-policy sessions-per-worker`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：restore the default per-worker session capacity
- 合法语法：

  ```text
  undo nat-policy sessions-per-worker
  ```

### `undo nat-policy timeout`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：restore one nat-policy session timeout
- 合法语法：

  ```text
  undo nat-policy timeout CLASS
  ```

### `undo nat-policy x86-tune expire-check-ms`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：restore the default maintenance interval
- 合法语法：

  ```text
  undo nat-policy x86-tune expire-check-ms
  ```

### `undo nat-policy x86-tune lru-refresh-ms`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：restore the default maintenance interval
- 合法语法：

  ```text
  undo nat-policy x86-tune lru-refresh-ms
  ```

### `undo packet-length`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match packet-length
- 合法语法：

  ```text
  undo packet-length [not] <VALUE>
  ```

### `undo pat-port-range`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`NAT地址池视图`
- CLI 帮助：restore the default address-pool PAT range
- 合法语法：

  ```text
  undo pat-port-range
  ```

### `undo permit`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`流行为视图`
- CLI 帮助：undo permit
- 合法语法：

  ```text
  undo permit
  ```

### `undo port`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`NAT端口集视图`、`control-plane-port-set`
- CLI 帮助：Edit a set member；remove a port or range from this NAT port-set
- 合法语法：

  ```text
  undo port <VALUE>
  ```
  ```text
  undo port { PORT | LOW-HIGH }
  ```

### `undo precedence`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`流策略视图`
- CLI 帮助：remove classifier precedence from the policy
- 合法语法：

  ```text
  undo precedence
  ```

### `undo priority`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`NAT规则视图`
- CLI 帮助：derive priority from rule ID
- 合法语法：

  ```text
  undo priority
  ```

### `undo protocol`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`NAT规则视图`、`control-plane-rule`、`control-plane-set`
- CLI 帮助：Edit a set member；Match an IP protocol；restore ANY protocol match
- 合法语法：

  ```text
  undo protocol
  ```
  ```text
  undo protocol <CP-PROTOCOL>
  ```
  ```text
  undo protocol <VALUE>
  ```

### `undo protocol ah`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match ah
- 合法语法：

  ```text
  undo protocol ah
  ```

### `undo protocol ah next-header`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match protocol ah next-header
- 合法语法：

  ```text
  undo protocol ah next-header [not] <VALUE>
  ```

### `undo protocol ah sequence`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match protocol ah sequence
- 合法语法：

  ```text
  undo protocol ah sequence [not] <VALUE>
  ```

### `undo protocol ah spi`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match protocol ah spi
- 合法语法：

  ```text
  undo protocol ah spi [not] <VALUE>
  ```

### `undo protocol esp`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match esp
- 合法语法：

  ```text
  undo protocol esp
  ```

### `undo protocol esp sequence`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match protocol esp sequence
- 合法语法：

  ```text
  undo protocol esp sequence [not] <VALUE>
  ```

### `undo protocol esp spi`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match protocol esp spi
- 合法语法：

  ```text
  undo protocol esp spi [not] <VALUE>
  ```

### `undo protocol icmp`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match icmp
- 合法语法：

  ```text
  undo protocol icmp
  ```

### `undo protocol icmp checksum`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match protocol icmp checksum
- 合法语法：

  ```text
  undo protocol icmp checksum [not] <VALUE>
  ```

### `undo protocol icmp code`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match protocol icmp code
- 合法语法：

  ```text
  undo protocol icmp code [not] <VALUE>
  ```

### `undo protocol icmp gateway`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match protocol icmp gateway
- 合法语法：

  ```text
  undo protocol icmp gateway [not] <VALUE>
  ```

### `undo protocol icmp id`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match protocol icmp id
- 合法语法：

  ```text
  undo protocol icmp id [not] <VALUE>
  ```

### `undo protocol icmp mtu`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match protocol icmp mtu
- 合法语法：

  ```text
  undo protocol icmp mtu [not] <VALUE>
  ```

### `undo protocol icmp sequence`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match protocol icmp sequence
- 合法语法：

  ```text
  undo protocol icmp sequence [not] <VALUE>
  ```

### `undo protocol icmp type`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match protocol icmp type
- 合法语法：

  ```text
  undo protocol icmp type [not] <VALUE>
  ```

### `undo protocol icmpv6`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match icmpv6
- 合法语法：

  ```text
  undo protocol icmpv6
  ```

### `undo protocol icmpv6 checksum`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match protocol icmpv6 checksum
- 合法语法：

  ```text
  undo protocol icmpv6 checksum [not] <VALUE>
  ```

### `undo protocol icmpv6 code`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match protocol icmpv6 code
- 合法语法：

  ```text
  undo protocol icmpv6 code [not] <VALUE>
  ```

### `undo protocol icmpv6 id`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match protocol icmpv6 id
- 合法语法：

  ```text
  undo protocol icmpv6 id [not] <VALUE>
  ```

### `undo protocol icmpv6 max-delay`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match protocol icmpv6 max-delay
- 合法语法：

  ```text
  undo protocol icmpv6 max-delay [not] <VALUE>
  ```

### `undo protocol icmpv6 mtu`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match protocol icmpv6 mtu
- 合法语法：

  ```text
  undo protocol icmpv6 mtu [not] <VALUE>
  ```

### `undo protocol icmpv6 parameter-pointer`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match protocol icmpv6 parameter-pointer
- 合法语法：

  ```text
  undo protocol icmpv6 parameter-pointer [not] <VALUE>
  ```

### `undo protocol icmpv6 redirect-address`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match protocol icmpv6 redirect-address
- 合法语法：

  ```text
  undo protocol icmpv6 redirect-address [not] <VALUE>
  ```

### `undo protocol icmpv6 sequence`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match protocol icmpv6 sequence
- 合法语法：

  ```text
  undo protocol icmpv6 sequence [not] <VALUE>
  ```

### `undo protocol icmpv6 target-address`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match protocol icmpv6 target-address
- 合法语法：

  ```text
  undo protocol icmpv6 target-address [not] <VALUE>
  ```

### `undo protocol icmpv6 type`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match protocol icmpv6 type
- 合法语法：

  ```text
  undo protocol icmpv6 type [not] <VALUE>
  ```

### `undo protocol igmp`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match igmp
- 合法语法：

  ```text
  undo protocol igmp
  ```

### `undo protocol igmp checksum`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match protocol igmp checksum
- 合法语法：

  ```text
  undo protocol igmp checksum [not] <VALUE>
  ```

### `undo protocol igmp group`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match protocol igmp group
- 合法语法：

  ```text
  undo protocol igmp group [not] <VALUE>
  ```

### `undo protocol igmp max-response-time`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match protocol igmp max-response-time
- 合法语法：

  ```text
  undo protocol igmp max-response-time [not] <VALUE>
  ```

### `undo protocol igmp type`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match protocol igmp type
- 合法语法：

  ```text
  undo protocol igmp type [not] <VALUE>
  ```

### `undo protocol sctp`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match sctp
- 合法语法：

  ```text
  undo protocol sctp
  ```

### `undo protocol sctp checksum`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match protocol sctp checksum
- 合法语法：

  ```text
  undo protocol sctp checksum [not] <VALUE>
  ```

### `undo protocol sctp chunk-type`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match protocol sctp chunk-type
- 合法语法：

  ```text
  undo protocol sctp chunk-type [not] <VALUE>
  ```

### `undo protocol sctp verification-tag`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match protocol sctp verification-tag
- 合法语法：

  ```text
  undo protocol sctp verification-tag [not] <VALUE>
  ```

### `undo protocol tcp`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match tcp
- 合法语法：

  ```text
  undo protocol tcp
  ```

### `undo protocol tcp ack-sequence`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match protocol tcp ack-sequence
- 合法语法：

  ```text
  undo protocol tcp ack-sequence [not] <VALUE>
  ```

### `undo protocol tcp flags`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match protocol tcp flags
- 合法语法：

  ```text
  undo protocol tcp flags [not] <VALUE>
  ```

### `undo protocol tcp header-length`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match protocol tcp header-length
- 合法语法：

  ```text
  undo protocol tcp header-length [not] <VALUE>
  ```

### `undo protocol tcp option`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match protocol tcp option
- 合法语法：

  ```text
  undo protocol tcp option [not] <VALUE>
  ```

### `undo protocol tcp option mss`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match protocol tcp option mss
- 合法语法：

  ```text
  undo protocol tcp option mss [not] <VALUE>
  ```

### `undo protocol tcp option window-scale`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match protocol tcp option window-scale
- 合法语法：

  ```text
  undo protocol tcp option window-scale [not] <VALUE>
  ```

### `undo protocol tcp sequence`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match protocol tcp sequence
- 合法语法：

  ```text
  undo protocol tcp sequence [not] <VALUE>
  ```

### `undo protocol tcp urgent-pointer`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match protocol tcp urgent-pointer
- 合法语法：

  ```text
  undo protocol tcp urgent-pointer [not] <VALUE>
  ```

### `undo protocol tcp window`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match protocol tcp window
- 合法语法：

  ```text
  undo protocol tcp window [not] <VALUE>
  ```

### `undo protocol udp`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match udp
- 合法语法：

  ```text
  undo protocol udp
  ```

### `undo protocol udp checksum`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match protocol udp checksum
- 合法语法：

  ```text
  undo protocol udp checksum [not] <VALUE>
  ```

### `undo protocol udp length`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match protocol udp length
- 合法语法：

  ```text
  undo protocol udp length [not] <VALUE>
  ```

### `undo protocol-set`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match a protocol set
- 合法语法：

  ```text
  undo protocol-set [not] NAME
  ```

### `undo redirect`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`流行为视图`
- CLI 帮助：remove PBR redirect
- 合法语法：

  ```text
  undo redirect
  ```

### `undo remark dscp`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`流行为视图`
- CLI 帮助：remove DSCP remarking
- 合法语法：

  ```text
  undo remark dscp
  ```

### `undo rule`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`ACL视图`、`NAT策略视图`、`control-plane-chain`
- CLI 帮助：Remove a rule；delete a NAT rule；delete an ACL rule
- 合法语法：

  ```text
  undo rule <RULE-ID>
  ```
  ```text
  undo rule ID
  ```
  ```text
  undo rule ID [description] | undo rule name NAME
  ```

### `undo session-limit`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`NAT策略视图`
- CLI 帮助：remove this policy's session quota
- 合法语法：

  ```text
  undo session-limit
  ```

### `undo source address`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`NAT规则视图`、`control-plane-rule`
- CLI 帮助：Match source address；remove source address matches
- 合法语法：

  ```text
  undo source address [not] <VALUE>
  ```
  ```text
  undo source address [{ IP MASK | IP/LEN | IP }]
  ```

### `undo source address-set`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match a source address set
- 合法语法：

  ```text
  undo source address-set [not] name NAME
  ```

### `undo source address-set name`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`NAT规则视图`
- CLI 帮助：clear the reusable NAT address-set match
- 合法语法：

  ```text
  undo source address-set name
  ```

### `undo source port`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`NAT规则视图`、`control-plane-rule`
- CLI 帮助：Match source port；remove source port matches
- 合法语法：

  ```text
  undo source port [not] <VALUE>
  ```
  ```text
  undo source port [{ PORT | LOW-HIGH }]
  ```

### `undo source port-set`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match a source port set
- 合法语法：

  ```text
  undo source port-set [not] name NAME
  ```

### `undo source port-set name`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`NAT规则视图`
- CLI 帮助：clear the reusable NAT port-set match
- 合法语法：

  ```text
  undo source port-set name
  ```

### `undo source vpn-instance`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`NAT规则视图`
- CLI 帮助：restore ANY VPN match
- 合法语法：

  ```text
  undo source vpn-instance
  ```

### `undo source-mac`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match source-mac
- 合法语法：

  ```text
  undo source-mac [not] <VALUE>
  ```

### `undo source-mac-set`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`control-plane-rule`
- CLI 帮助：Match source-mac
- 合法语法：

  ```text
  undo source-mac-set [not] <VALUE>
  ```

### `undo step`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`ACL视图`
- CLI 帮助：Set the automatic ACL rule numbering step
- 合法语法：

  ```text
  undo step
  ```

### `undo traffic behavior`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：delete a traffic behavior
- 合法语法：

  ```text
  undo traffic behavior NAME
  ```

### `undo traffic classifier`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：delete a traffic classifier
- 合法语法：

  ```text
  undo traffic classifier NAME
  ```

### `undo traffic policy`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：delete a traffic policy
- 合法语法：

  ```text
  undo traffic policy NAME
  ```

### `undo vpn-instance`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`DHCPv6地址池视图`、`IPv4地址池视图`、`OSPF视图`、`control-plane-rule`
- CLI 帮助：Match vpn-instance；bind the pool to the default network instance；remove OSPF VPN binding
- 合法语法：

  ```text
  undo vpn-instance
  ```
  ```text
  undo vpn-instance [not] <VALUE>
  ```

### `vpn-instance`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`DHCPv6地址池视图`、`IPv4地址池视图`、`OSPF视图`、`control-plane-rule`
- CLI 帮助：Match vpn-instance；bind OSPF process to a VPN instance；bind the pool to a VPN instance
- 合法语法：

  ```text
  vpn-instance NAME
  ```
  ```text
  vpn-instance [not] <VALUE>
  ```

## DHCP、LLDP、NTP 与 SNMP

### `address prefix`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`DHCPv6地址池视图`
- CLI 帮助：configure a stateful IPv6 allocation prefix
- 合法语法：

  ```text
  address prefix X:X::X/M [life-time VALID PREFERRED]
  ```

### `display dhcp client`

- 类别：只读显示命令
- 执行效果：显示设备配置或运行状态，不修改配置。
- 视图：`用户视图`、`系统视图`
- CLI 帮助：display DHCPv4 client state
- 合法语法：

  ```text
  display dhcp client [interface IF]
  ```

### `display dhcp configuration`

- 类别：只读显示命令
- 执行效果：显示设备配置或运行状态，不修改配置。
- 视图：`用户视图`、`系统视图`
- CLI 帮助：display DHCP configuration summary
- 合法语法：

  ```text
  display dhcp configuration
  ```

### `display dhcp relay`

- 类别：只读显示命令
- 执行效果：显示设备配置或运行状态，不修改配置。
- 视图：`用户视图`、`系统视图`
- CLI 帮助：display DHCPv4 relay state
- 合法语法：

  ```text
  display dhcp relay [interface IF]
  ```

### `display dhcp service`

- 类别：只读显示命令
- 执行效果：显示设备配置或运行状态，不修改配置。
- 视图：`用户视图`、`系统视图`
- CLI 帮助：display DHCP service status
- 合法语法：

  ```text
  display dhcp service [verbose]
  ```

### `display dhcpv6 client`

- 类别：只读显示命令
- 执行效果：显示设备配置或运行状态，不修改配置。
- 视图：`用户视图`、`系统视图`
- CLI 帮助：display DHCPv6 client state
- 合法语法：

  ```text
  display dhcpv6 client [interface IF]
  ```

### `display dhcpv6 client prefix`

- 类别：只读显示命令
- 执行效果：显示设备配置或运行状态，不修改配置。
- 视图：`用户视图`、`系统视图`
- CLI 帮助：display DHCPv6 delegated-prefix state
- 合法语法：

  ```text
  display dhcpv6 client prefix [name PREFIX-NAME]
  ```

### `display dhcpv6 pool`

- 类别：只读显示命令
- 执行效果：显示设备配置或运行状态，不修改配置。
- 视图：`用户视图`、`系统视图`
- CLI 帮助：display IPv6 address pools and server leases
- 合法语法：

  ```text
  display dhcpv6 pool [name NAME] [all | used] [verbose]
  ```

### `display dhcpv6 relay`

- 类别：只读显示命令
- 执行效果：显示设备配置或运行状态，不修改配置。
- 视图：`用户视图`、`系统视图`
- CLI 帮助：display DHCPv6 relay state
- 合法语法：

  ```text
  display dhcpv6 relay [interface IF]
  ```

### `display snmp-agent community`

- 类别：只读显示命令
- 执行效果：显示设备配置或运行状态，不修改配置。
- 视图：`任意允许视图`
- CLI 帮助：display SNMPv2c read communities
- 合法语法：

  ```text
  display snmp-agent community
  ```

### `display snmp-agent sys-info`

- 类别：只读显示命令
- 执行效果：显示设备配置或运行状态，不修改配置。
- 视图：`任意允许视图`
- CLI 帮助：display SNMP system information
- 合法语法：

  ```text
  display snmp-agent sys-info
  ```

### `display snmp-agent target-host`

- 类别：只读显示命令
- 执行效果：显示设备配置或运行状态，不修改配置。
- 视图：`任意允许视图`
- CLI 帮助：display SNMP trap receivers
- 合法语法：

  ```text
  display snmp-agent target-host
  ```

### `display snmp-agent usm-user`

- 类别：只读显示命令
- 执行效果：显示设备配置或运行状态，不修改配置。
- 视图：`任意允许视图`
- CLI 帮助：display SNMPv3 users
- 合法语法：

  ```text
  display snmp-agent usm-user
  ```

### `dns-domain-name`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`DHCPv6地址池视图`
- CLI 帮助：configure DNS domain name
- 合法语法：

  ```text
  dns-domain-name VALUE
  ```

### `dns-list`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`IPv4地址池视图`
- CLI 帮助：configure IPv4 DNS server
- 合法语法：

  ```text
  dns-list X.X.X.X [X.X.X.X ...]
  ```

### `dns-server`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`DHCPv6地址池视图`
- CLI 帮助：configure IPv6 DNS server
- 合法语法：

  ```text
  dns-server VALUE
  ```

### `domain-name`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`IPv4地址池视图`
- CLI 帮助：configure the DHCP domain name
- 合法语法：

  ```text
  domain-name DOMAIN
  ```

### `excluded-address`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`DHCPv6地址池视图`
- CLI 帮助：exclude an IPv6 address or range from allocation
- 合法语法：

  ```text
  excluded-address START [END]
  ```

### `excluded-ip-address`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`IPv4地址池视图`
- CLI 帮助：exclude an IPv4 address or range from allocation
- 合法语法：

  ```text
  excluded-ip-address START [END]
  ```

### `gateway-list`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`IPv4地址池视图`
- CLI 帮助：configure IPv4 gateway address
- 合法语法：

  ```text
  gateway-list X.X.X.X [X.X.X.X ...]
  ```

### `information-refresh`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`DHCPv6地址池视图`
- CLI 帮助：set the DHCPv6 information refresh interval
- 合法语法：

  ```text
  information-refresh INTEGER<600-4294967295>
  ```

### `lease`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`IPv4地址池视图`
- CLI 帮助：configure the IPv4 lease time
- 合法语法：

  ```text
  lease { unlimited | day DAYS [hour HOURS [minute MINUTES]] }
  ```

### `network`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`BGP地址族视图`、`IPv4地址池视图`、`OSPF Area视图`、`RIPng视图`、`RIP视图`
- CLI 帮助：add an OSPF network；advertise a RIPng network；advertise a classful RIP network；configure the IPv4 pool network；originate a BGP network
- 合法语法：

  ```text
  network ADDRESS MASK [route-policy NAME]
  ```
  ```text
  network X.X.X.X
  ```
  ```text
  network X.X.X.X X.X.X.X [description TEXT]
  ```
  ```text
  network X.X.X.X mask { X.X.X.X | INTEGER<0-32> }
  ```
  ```text
  network X:X::X/M
  ```

### `ntp-service disable`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：Set NTP client administrative state
- 合法语法：

  ```text
  ntp-service disable
  ```

### `ntp-service enable`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：Set NTP client administrative state
- 合法语法：

  ```text
  ntp-service enable
  ```

### `ntp-service ipv6 unicast-server`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：Configure a unicast time source
- 合法语法：

  ```text
  ntp-service ipv6 unicast-server ADDRESS [vpn-instance VPN]
  ```

### `ntp-service unicast-server`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：Configure a unicast time source
- 合法语法：

  ```text
  ntp-service unicast-server ADDRESS [vpn-instance VPN]
  ```

### `prefix-delegation`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`DHCPv6地址池视图`
- CLI 帮助：configure an IPv6 delegated-prefix pool
- 合法语法：

  ```text
  prefix-delegation X:X::X/M INTEGER<1-128> [life-time VALID PREFERRED]
  ```

### `section`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`IPv4地址池视图`
- CLI 帮助：configure an allocatable IPv4 address range
- 合法语法：

  ```text
  section INTEGER<0-255> START [END]
  ```

### `snmp-agent`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：enable the SNMP agent
- 合法语法：

  ```text
  snmp-agent
  ```

### `snmp-agent community read`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：configure an SNMPv2c read community
- 合法语法：

  ```text
  snmp-agent community read COMMUNITY
  ```

### `snmp-agent protocol source-interface`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：bind the SNMP agent to an interface address
- 合法语法：

  ```text
  snmp-agent protocol source-interface { all-interface | IFNAME | vpn-instance VPN IFNAME }
  ```

### `snmp-agent protocol source-status all-interface`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：listen on all IPv4 interfaces in public and VPN instances
- 合法语法：

  ```text
  snmp-agent protocol source-status all-interface
  ```

### `snmp-agent sys-info contact`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：set SNMP system contact
- 合法语法：

  ```text
  snmp-agent sys-info contact TEXT
  ```

### `snmp-agent sys-info location`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：set SNMP system location
- 合法语法：

  ```text
  snmp-agent sys-info location TEXT
  ```

### `snmp-agent sys-info version v2c`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：enable SNMP v2c
- 合法语法：

  ```text
  snmp-agent sys-info version v2c
  ```

### `snmp-agent sys-info version v3`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：enable SNMP v3
- 合法语法：

  ```text
  snmp-agent sys-info version v3
  ```

### `snmp-agent target-host trap address udp-domain`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：configure an SNMP trap receiver
- 合法语法：

  ```text
  snmp-agent target-host trap address udp-domain ADDRESS udp-port PORT params securityname NAME { v2c | v3 }
  ```

### `snmp-agent trap enable standard`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：enable standard startup and interface traps
- 合法语法：

  ```text
  snmp-agent trap enable standard
  ```

### `snmp-agent trap source`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：select the trap source interface
- 合法语法：

  ```text
  snmp-agent trap source IFNAME
  ```

### `snmp-agent usm-user v3`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：configure an SNMPv3 authPriv user
- 合法语法：

  ```text
  snmp-agent usm-user v3 USER authentication-mode sha2-256 AUTH privacy-mode aes128 PRIV
  ```

### `static-bind ip-address`

- 类别：配置命令
- 执行效果：修改当前会话配置；执行 commit 成功后生效。
- 视图：`IPv4地址池视图`
- CLI 帮助：bind an IPv4 address to a client MAC
- 合法语法：

  ```text
  static-bind ip-address X.X.X.X mac-address H-H-H
  ```

### `undo address prefix`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`DHCPv6地址池视图`
- CLI 帮助：remove a stateful IPv6 allocation prefix
- 合法语法：

  ```text
  undo address prefix X:X::X/M
  ```

### `undo dns-domain-name`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`DHCPv6地址池视图`
- CLI 帮助：remove DNS domain name
- 合法语法：

  ```text
  undo dns-domain-name VALUE
  ```

### `undo dns-list`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`IPv4地址池视图`
- CLI 帮助：remove IPv4 DNS server
- 合法语法：

  ```text
  undo dns-list [VALUE]
  ```

### `undo dns-server`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`DHCPv6地址池视图`
- CLI 帮助：remove IPv6 DNS server
- 合法语法：

  ```text
  undo dns-server VALUE
  ```

### `undo domain-name`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`IPv4地址池视图`
- CLI 帮助：remove the DHCP domain name
- 合法语法：

  ```text
  undo domain-name
  ```

### `undo excluded-address`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`DHCPv6地址池视图`
- CLI 帮助：remove an excluded address or range
- 合法语法：

  ```text
  undo excluded-address START [END]
  ```

### `undo excluded-ip-address`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`IPv4地址池视图`
- CLI 帮助：remove an excluded address or range
- 合法语法：

  ```text
  undo excluded-ip-address START [END]
  ```

### `undo gateway-list`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`IPv4地址池视图`
- CLI 帮助：remove IPv4 gateway address
- 合法语法：

  ```text
  undo gateway-list [VALUE]
  ```

### `undo information-refresh`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`DHCPv6地址池视图`
- CLI 帮助：restore the default DHCPv6 information refresh interval
- 合法语法：

  ```text
  undo information-refresh
  ```

### `undo lease`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`IPv4地址池视图`
- CLI 帮助：restore the default lease time
- 合法语法：

  ```text
  undo lease
  ```

### `undo network`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`BGP地址族视图`、`IPv4地址池视图`、`OSPF Area视图`、`RIPng视图`、`RIP视图`
- CLI 帮助：remove a BGP network；remove a RIP network；remove a RIPng network；remove an OSPF network；remove the IPv4 pool network
- 合法语法：

  ```text
  undo network
  ```
  ```text
  undo network ADDRESS MASK
  ```
  ```text
  undo network X.X.X.X
  ```
  ```text
  undo network X.X.X.X X.X.X.X
  ```
  ```text
  undo network X:X::X/M
  ```

### `undo ntp-service disable`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：Set NTP client administrative state
- 合法语法：

  ```text
  undo ntp-service disable
  ```

### `undo ntp-service enable`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：Set NTP client administrative state
- 合法语法：

  ```text
  undo ntp-service enable
  ```

### `undo ntp-service ipv6 unicast-server`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：Configure a unicast time source
- 合法语法：

  ```text
  undo ntp-service ipv6 unicast-server ADDRESS [vpn-instance VPN]
  ```

### `undo ntp-service unicast-server`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：Configure a unicast time source
- 合法语法：

  ```text
  undo ntp-service unicast-server ADDRESS [vpn-instance VPN]
  ```

### `undo prefix-delegation`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`DHCPv6地址池视图`
- CLI 帮助：remove an IPv6 delegated-prefix pool
- 合法语法：

  ```text
  undo prefix-delegation X:X::X/M INTEGER<1-128>
  ```

### `undo section`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`IPv4地址池视图`
- CLI 帮助：remove an allocatable IPv4 address range
- 合法语法：

  ```text
  undo section INTEGER<0-255>
  ```

### `undo snmp-agent`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：remove all SNMP configuration and stop the agent
- 合法语法：

  ```text
  undo snmp-agent
  ```

### `undo snmp-agent community read`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：delete an SNMPv2c read community
- 合法语法：

  ```text
  undo snmp-agent community read COMMUNITY
  ```

### `undo snmp-agent protocol source-interface`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：remove the SNMP source interface
- 合法语法：

  ```text
  undo snmp-agent protocol source-interface
  ```

### `undo snmp-agent sys-info contact`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：clear SNMP system contact
- 合法语法：

  ```text
  undo snmp-agent sys-info contact
  ```

### `undo snmp-agent sys-info location`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：clear SNMP system location
- 合法语法：

  ```text
  undo snmp-agent sys-info location
  ```

### `undo snmp-agent sys-info version v2c`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：disable SNMP v2c
- 合法语法：

  ```text
  undo snmp-agent sys-info version v2c
  ```

### `undo snmp-agent sys-info version v3`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：disable SNMP v3
- 合法语法：

  ```text
  undo snmp-agent sys-info version v3
  ```

### `undo snmp-agent target-host trap address udp-domain`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：delete all trap targets at an address
- 合法语法：

  ```text
  undo snmp-agent target-host trap address udp-domain ADDRESS
  ```

### `undo snmp-agent trap enable standard`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：disable standard traps
- 合法语法：

  ```text
  undo snmp-agent trap enable standard
  ```

### `undo snmp-agent trap source`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：remove the trap source interface
- 合法语法：

  ```text
  undo snmp-agent trap source
  ```

### `undo snmp-agent usm-user v3`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`系统视图`
- CLI 帮助：delete an SNMPv3 user
- 合法语法：

  ```text
  undo snmp-agent usm-user v3 USER
  ```

### `undo static-bind ip-address`

- 类别：配置命令
- 执行效果：在当前会话中撤销对应配置；执行 commit 成功后生效。
- 视图：`IPv4地址池视图`
- CLI 帮助：remove a static IPv4 client binding
- 合法语法：

  ```text
  undo static-bind ip-address X.X.X.X
  ```

## 诊断、清理与恢复

### `check system-software`

- 类别：即时运维命令
- 执行效果：立即执行受权限控制的运维动作，不写入配置。
- 视图：`用户视图`
- CLI 帮助：Verify a signed system software package
- 合法语法：

  ```text
  check system-software FILE
  ```

### `clear configuration candidate`

- 类别：Candidate管理命令
- 执行效果：仅丢弃当前会话尚未提交的修改。
- 视图：`系统视图`（也可从其他配置视图直接调用）
- CLI 帮助：clear uncommitted configuration (two-stage)
- 合法语法：

  ```text
  clear configuration candidate
  ```

### `clear interface`

- 类别：即时运维命令
- 执行效果：立即执行受权限控制的运维动作，不写入配置。
- 视图：`任意允许视图`
- CLI 帮助：clear interface traffic and error counters
- 合法语法：

  ```text
  clear interface TYPE N counter
  ```

### `clear nat-policy counters`

- 类别：即时运维命令
- 执行效果：立即执行受权限控制的运维动作，不写入配置。
- 视图：`任意允许视图`
- CLI 帮助：clear nat-policy runtime counters without removing sessions
- 合法语法：

  ```text
  clear nat-policy counters
  ```

### `clear nat-policy sessions`

- 类别：即时运维命令
- 执行效果：立即执行受权限控制的运维动作，不写入配置。
- 视图：`任意允许视图`
- CLI 帮助：clear nat-policy sessions
- 合法语法：

  ```text
  clear nat-policy sessions [name POLICY [rule RULE-ID]]
  ```

### `delete system-software`

- 类别：即时运维命令
- 执行效果：立即执行受权限控制的运维动作，不写入配置。
- 视图：`用户视图`
- CLI 帮助：Delete retained system software
- 合法语法：

  ```text
  delete system-software IMAGE-ID
  ```

### `delete system-software package`

- 类别：即时运维命令
- 执行效果：立即执行受权限控制的运维动作，不写入配置。
- 视图：`用户视图`
- CLI 帮助：Delete an imported software package
- 合法语法：

  ```text
  delete system-software package NAME
  ```

### `display clock`

- 类别：只读显示命令
- 执行效果：显示设备配置或运行状态，不修改配置。
- 视图：`任意允许视图`
- CLI 帮助：Display the current system time and time zone
- 合法语法：

  ```text
  display clock
  ```

### `display device`

- 类别：只读显示命令
- 执行效果：显示设备配置或运行状态，不修改配置。
- 视图：`任意允许视图`
- CLI 帮助：display device hardware
- 合法语法：

  ```text
  display device [fan | power]
  ```

### `display dns domain`

- 类别：只读显示命令
- 执行效果：显示设备配置或运行状态，不修改配置。
- 视图：`任意允许视图`
- CLI 帮助：Display DNS domain configuration
- 合法语法：

  ```text
  display dns domain
  ```

### `display dns server`

- 类别：只读显示命令
- 执行效果：显示设备配置或运行状态，不修改配置。
- 视图：`任意允许视图`
- CLI 帮助：Display DNS server configuration
- 合法语法：

  ```text
  display dns server
  ```

### `display icmp interface`

- 类别：只读显示命令
- 执行效果：显示设备配置或运行状态，不修改配置。
- 视图：`任意允许视图`
- CLI 帮助：display actual locally generated IPv4 ICMP send policy
- 合法语法：

  ```text
  display icmp interface IF | TYPE N
  ```

### `display logbuffer`

- 类别：只读显示命令
- 执行效果：显示设备配置或运行状态，不修改配置。
- 视图：`任意允许视图`
- CLI 帮助：display managed service journal entries
- 合法语法：

  ```text
  display logbuffer [service SERVICE] [last N] [since MINUTES] [reverse]
  ```

### `display ntp-service sessions`

- 类别：只读显示命令
- 执行效果：显示设备配置或运行状态，不修改配置。
- 视图：`任意允许视图`
- CLI 帮助：Display time synchronization sessions
- 合法语法：

  ```text
  display ntp-service sessions
  ```

### `display ntp-service status`

- 类别：只读显示命令
- 执行效果：显示设备配置或运行状态，不修改配置。
- 视图：`任意允许视图`
- CLI 帮助：Display time synchronization status
- 合法语法：

  ```text
  display ntp-service status
  ```

### `display process listen`

- 类别：只读显示命令
- 执行效果：显示设备配置或运行状态，不修改配置。
- 视图：`任意允许视图`
- CLI 帮助：Display listening sockets and their process
- 合法语法：

  ```text
  display process listen
  ```

### `display process tcp listen`

- 类别：只读显示命令
- 执行效果：显示设备配置或运行状态，不修改配置。
- 视图：`任意允许视图`
- CLI 帮助：Display listening sockets and their process
- 合法语法：

  ```text
  display process tcp listen
  ```

### `display process udp listen`

- 类别：只读显示命令
- 执行效果：显示设备配置或运行状态，不修改配置。
- 视图：`任意允许视图`
- CLI 帮助：Display listening sockets and their process
- 合法语法：

  ```text
  display process udp listen
  ```

### `display resource-mapping`

- 类别：只读显示命令
- 执行效果：显示设备配置或运行状态，不修改配置。
- 视图：`任意允许视图`
- CLI 帮助：display current runtime resource mappings
- 合法语法：

  ```text
  display resource-mapping [vpp|linux|frr]
  ```

### `display saved-configuration`

- 类别：只读显示命令
- 执行效果：显示设备配置或运行状态，不修改配置。
- 视图：`用户视图`
- CLI 帮助：display the active startup CFG or a named CFG
- 合法语法：

  ```text
  display saved-configuration [FILE.cfg]
  ```

### `display ssh server status`

- 类别：只读显示命令
- 执行效果：显示设备配置或运行状态，不修改配置。
- 视图：`任意允许视图`
- CLI 帮助：Display enabled SSH services
- 合法语法：

  ```text
  display ssh server status
  ```

### `display ssh user`

- 类别：只读显示命令
- 执行效果：显示设备配置或运行状态，不修改配置。
- 视图：`任意允许视图`
- CLI 帮助：Display SSH login history
- 合法语法：

  ```text
  display ssh user [USER] login-info [failed | succeeded]
  ```

### `display ssh user-information`

- 类别：只读显示命令
- 执行效果：显示设备配置或运行状态，不修改配置。
- 视图：`任意允许视图`
- CLI 帮助：Display configured SSH users
- 合法语法：

  ```text
  display ssh user-information [USER]
  ```

### `display startup`

- 类别：只读显示命令
- 执行效果：显示设备配置或运行状态，不修改配置。
- 视图：`任意允许视图`
- CLI 帮助：display the configuration file selected for the next start
- 合法语法：

  ```text
  display startup
  ```

### `display system mac-address`

- 类别：只读显示命令
- 执行效果：显示设备配置或运行状态，不修改配置。
- 视图：`任意允许视图`
- CLI 帮助：display the system MAC address
- 合法语法：

  ```text
  display system mac-address
  ```

### `display system-software`

- 类别：只读显示命令
- 执行效果：显示设备配置或运行状态，不修改配置。
- 视图：`任意允许视图`
- CLI 帮助：Display installed system software
- 合法语法：

  ```text
  display system-software
  ```

### `display system-software operation`

- 类别：只读显示命令
- 执行效果：显示设备配置或运行状态，不修改配置。
- 视图：`任意允许视图`
- CLI 帮助：Display a software operation
- 合法语法：

  ```text
  display system-software operation [ID]
  ```

### `display this`

- 类别：只读显示命令
- 执行效果：显示设备配置或运行状态，不修改配置。
- 视图：`任意允许视图`
- CLI 帮助：display committed configuration of the current view
- 合法语法：

  ```text
  display this
  ```

### `display traffic-policy applied-record`

- 类别：只读显示命令
- 执行效果：显示设备配置或运行状态，不修改配置。
- 视图：`任意允许视图`
- CLI 帮助：Display actual MQC attachments and match counters
- 合法语法：

  ```text
  display traffic-policy applied-record
  ```

### `display urpf`

- 类别：只读显示命令
- 执行效果：显示设备配置或运行状态，不修改配置。
- 视图：`任意允许视图`
- CLI 帮助：show per-interface uRPF mode
- 合法语法：

  ```text
  display urpf
  ```

### `display user-interface`

- 类别：只读显示命令
- 执行效果：显示设备配置或运行状态，不修改配置。
- 视图：`任意允许视图`
- CLI 帮助：Display active terminal policies
- 合法语法：

  ```text
  display user-interface [vty | console 0]
  ```

### `display version`

- 类别：只读显示命令
- 执行效果：显示设备配置或运行状态，不修改配置。
- 视图：`任意允许视图`
- CLI 帮助：display vortexros, system, VPP, DPDK and FRRouting version information
- 合法语法：

  ```text
  display version [verbose]
  ```

### `display vrrp6`

- 类别：只读显示命令
- 执行效果：显示设备配置或运行状态，不修改配置。
- 视图：`任意允许视图`
- CLI 帮助：display IPv6 VRRPv3 information
- 合法语法：

  ```text
  display vrrp6 [interface INTERFACE] [VRID] [brief|verbose|statistics|protocol-information]
  ```

### `import system-software`

- 类别：即时运维命令
- 执行效果：立即执行受权限控制的运维动作，不写入配置。
- 视图：`用户视图`
- CLI 帮助：import software from the current user's install inbox
- 合法语法：

  ```text
  import system-software FILE [sha256 HEX]
  ```

### `mtr`

- 类别：即时运维命令
- 执行效果：立即执行受权限控制的运维动作，不写入配置。
- 视图：`任意允许视图`
- CLI 帮助：run mtr with numeric output (default -n)
- 合法语法：

  ```text
  mtr [OPTIONS] HOST
  ```

### `ping`

- 类别：即时运维命令
- 执行效果：立即执行受权限控制的运维动作，不写入配置。
- 视图：`任意允许视图`
- CLI 帮助：send ICMP echo requests (default 5 packets)
- 合法语法：

  ```text
  ping [OPTIONS] HOST
  ```

### `poweroff`

- 类别：即时运维命令
- 执行效果：立即执行受权限控制的运维动作，不写入配置。
- 视图：`用户视图`
- CLI 帮助：poweroff the system
- 合法语法：

  ```text
  poweroff
  ```

### `reboot`

- 类别：即时运维命令
- 执行效果：立即执行受权限控制的运维动作，不写入配置。
- 视图：`用户视图`
- CLI 帮助：reboot the system
- 合法语法：

  ```text
  reboot
  ```

### `reset aaa user`

- 类别：即时运维命令
- 执行效果：立即执行受权限控制的运维动作，不写入配置。
- 视图：`用户视图`
- CLI 帮助：disconnect sessions for a managed user
- 合法语法：

  ```text
  reset aaa user NAME sessions
  ```

### `reset ip arp`

- 类别：即时运维命令
- 执行效果：立即执行受权限控制的运维动作，不写入配置。
- 视图：`任意允许视图`
- CLI 帮助：reset dynamic IPv4 ARP entries
- 合法语法：

  ```text
  reset ip arp [interface TYPE N] [ip X.X.X.X]
  ```

### `reset ipv6 route-static group`

- 类别：即时运维命令
- 执行效果：立即执行受权限控制的运维动作，不写入配置。
- 视图：`任意允许视图`
- CLI 帮助：reload an IPv6 route-static group external list
- 合法语法：

  ```text
  reset ipv6 route-static group {GROUP|all}
  ```

### `reset mac-address`

- 类别：即时运维命令
- 执行效果：立即执行受权限控制的运维动作，不写入配置。
- 视图：`任意允许视图`
- CLI 帮助：reset dynamically learned MAC addresses
- 合法语法：

  ```text
  reset mac-address [interface TYPE N] [mac-address H-H-H]
  ```

### `reset ospf`

- 类别：即时运维命令
- 执行效果：立即执行受权限控制的运维动作，不写入配置。
- 视图：`用户视图`、`系统视图`
- CLI 帮助：reset the OSPFv2 process only when one OSPFv2 process is configured
- 合法语法：

  ```text
  reset ospf INTEGER<1-65535> process
  ```

### `reset ospfv3`

- 类别：即时运维命令
- 执行效果：立即执行受权限控制的运维动作，不写入配置。
- 视图：`用户视图`、`系统视图`
- CLI 帮助：reset one ospfv3 process so pending runtime settings take effect
- 合法语法：

  ```text
  reset ospfv3 INTEGER<1-65535> process
  ```

### `reset route-static group`

- 类别：即时运维命令
- 执行效果：立即执行受权限控制的运维动作，不写入配置。
- 视图：`任意允许视图`
- CLI 帮助：reload an IPv4 route-static group external list
- 合法语法：

  ```text
  reset route-static group {GROUP|all}
  ```

### `reset running-configuration`

- 类别：即时运维命令
- 执行效果：立即执行受权限控制的运维动作，不写入配置。
- 视图：`用户视图`、`系统视图`
- CLI 帮助：clear running configuration and restart enabled VPP; keep the saved CFG
- 合法语法：

  ```text
  reset running-configuration
  ```

### `reset saved-configuration`

- 类别：即时运维命令
- 执行效果：立即执行受权限控制的运维动作，不写入配置。
- 视图：`用户视图`
- CLI 帮助：replace the active startup CFG or a named CFG with factory configuration
- 合法语法：

  ```text
  reset saved-configuration [FILE.cfg]
  ```

### `reset service bfd`

- 类别：即时运维命令
- 执行效果：立即执行受权限控制的运维动作，不写入配置。
- 视图：`用户视图`、`系统视图`
- CLI 帮助：restart the managed bfd routing service
- 合法语法：

  ```text
  reset service bfd
  ```

### `reset service bgp`

- 类别：即时运维命令
- 执行效果：立即执行受权限控制的运维动作，不写入配置。
- 视图：`用户视图`、`系统视图`
- CLI 帮助：restart the managed bgp routing service
- 合法语法：

  ```text
  reset service bgp
  ```

### `reset service frr`

- 类别：即时运维命令
- 执行效果：立即执行受权限控制的运维动作，不写入配置。
- 视图：`用户视图`、`系统视图`
- CLI 帮助：restart a network service
- 合法语法：

  ```text
  reset service frr
  ```

### `reset service isis`

- 类别：即时运维命令
- 执行效果：立即执行受权限控制的运维动作，不写入配置。
- 视图：`用户视图`、`系统视图`
- CLI 帮助：restart the managed isis routing service
- 合法语法：

  ```text
  reset service isis
  ```

### `reset service ospf`

- 类别：即时运维命令
- 执行效果：立即执行受权限控制的运维动作，不写入配置。
- 视图：`用户视图`、`系统视图`
- CLI 帮助：restart the managed ospf routing service
- 合法语法：

  ```text
  reset service ospf [ipv4|ipv6|all]
  ```

### `reset service rip`

- 类别：即时运维命令
- 执行效果：立即执行受权限控制的运维动作，不写入配置。
- 视图：`用户视图`、`系统视图`
- CLI 帮助：restart the managed rip routing service
- 合法语法：

  ```text
  reset service rip [ipv4|ipv6|all]
  ```

### `reset service vpp`

- 类别：即时运维命令
- 执行效果：立即执行受权限控制的运维动作，不写入配置。
- 视图：`用户视图`、`系统视图`
- CLI 帮助：restart a network service
- 合法语法：

  ```text
  reset service vpp
  ```

### `tracert`

- 类别：即时运维命令
- 执行效果：立即执行受权限控制的运维动作，不写入配置。
- 视图：`任意允许视图`
- CLI 帮助：trace the path with ICMP numeric probes (default -In)
- 合法语法：

  ```text
  tracert [OPTIONS] HOST
  ```

