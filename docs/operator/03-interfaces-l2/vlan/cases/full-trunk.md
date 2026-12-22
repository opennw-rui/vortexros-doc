# 让两条 Trunk 同时承载 4094 个 VLAN

此案例用于核对 Trunk 批量配置、保存回放和高、低 VID 转发。请在独立测试设备或维护窗口执行。

## 拓扑与配置条件

![两个标签端点通过 R1 的 GE0/0/1、GE0/0/2 互连](full-trunk.svg)

终端 A 和终端 B 各连接一条 Trunk。两端均能发送和接收 802.1Q 帧，分别建立 VID 2 与 4094 的测试子接口。

| VLAN | 终端 A | 终端 B |
| --- | --- | --- |
| 2 | `198.51.100.1/24` | `198.51.100.2/24` |
| 4094 | `203.0.113.1/24` | `203.0.113.2/24` |

## 配置步骤

先在 R1 创建全部普通 VLAN。独立提交创建操作，可以区分 VLAN 是否创建成功与端口是否已放行。

```console
system-view
enable switch
vlan batch 1 to 4094
commit
```

再从系统视图配置两条 Trunk。

```cfg
interface GE0/0/1
 portswitch
 port link-type trunk
 port trunk allow-pass vlan all
#
interface GE0/0/2
 portswitch
 port link-type trunk
 port trunk allow-pass vlan all
#
return
```

```vortexros-cli
commit
return
```

## 终端完整配置

两端先使用干净的 Linux Ethernet0，分别创建带标签的测试子接口。不要在生产主机上清除已有地址。

**终端 A**：

```sh
sudo ip link set Ethernet0 up
sudo ip link add link Ethernet0 name Ethernet0.2 type vlan id 2
sudo ip link add link Ethernet0 name Ethernet0.4094 type vlan id 4094
sudo ip link set Ethernet0.2 up
sudo ip link set Ethernet0.4094 up
sudo ip address add 198.51.100.1/24 dev Ethernet0.2
sudo ip address add 203.0.113.1/24 dev Ethernet0.4094
```

**终端 B**：

```sh
sudo ip link set Ethernet0 up
sudo ip link add link Ethernet0 name Ethernet0.2 type vlan id 2
sudo ip link add link Ethernet0 name Ethernet0.4094 type vlan id 4094
sudo ip link set Ethernet0.2 up
sudo ip link set Ethernet0.4094 up
sudo ip address add 198.51.100.2/24 dev Ethernet0.2
sudo ip address add 203.0.113.2/24 dev Ethernet0.4094
```

## 验证

```vortexros-cli
display vlan summary
display vlan 2
display vlan 4094
```

```text
<VortexROS> display vlan 4094
--------------------------------------------------------------------------------------------
U: Up;         D: Down;         TG: Tagged;         UT: Untagged;         ST: VLAN Stacking;
--------------------------------------------------------------------------------------------

VID     Statistics    Description      Ports
--------------------------------------------------------------------------------------------
4094    disable       VLAN 4094        TG:GE0/0/1(U)  GE0/0/2(U)
--------------------------------------------------------------------------------------------
```

从两个终端分别对同 VLAN 的地址发起 Ping。两个 VID 均从 A 到 B 收到 3/3 应答，从 B 到 A 收到 2/2 应答。确认结果后执行 `save`。在维护窗口重启后，再次查询成员并测试两个 VID。

## 撤销和复查

先清除两端口的放行列表，再删除这次用于实验的 VLAN 2–4094。若同一设备上的其他业务也使用这些 VLAN，只撤除本案例的 Trunk 放行，保留相关 VLAN。

```cfg
interface GE0/0/1
 undo port trunk allow-pass vlan all
#
interface GE0/0/2
 undo port trunk allow-pass vlan all
#
undo vlan batch 2 to 4094
#
return
```

```vortexros-cli
commit
return
display vlan
```

本案例完成撤销后，实测 `The total number of vlans is : 1`，只保留默认 VLAN 1。两个测试 VLAN 的探测均没有应答。`undo port trunk allow-pass vlan all` 也清除对 VLAN 1 的默认放行，端口的 PVID 配置与放行列表分别检查。另需撤回原来的交换模式时，按现场原配置恢复接口。
