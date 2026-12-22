# 查询实际卸载能力并关闭、恢复 GSO

## 拓扑与配置条件

![查询实际卸载能力并关闭、恢复 GSO](gso-lifecycle.svg)

使用上一 GRE 案例的相同两端和双栈地址。本例设备通告 scatter、multi-segs 和软件 GSO，没有通告 TX checksum / TSO；没有列出的能力不能假定支持。

## 完整配置与操作

完整两端配置见[GRE 内层多流](../../flow-steering/cases/gre-inner-flow.md)。先查询能力，再在 R1 GE0/0/1 视图执行 `undo hardware offload gso`、提交并探测；之后执行 `hardware offload gso`、提交并再次探测。两种状态各使用四条 TCP 流验证 IPv4/IPv6 GRE，实际均收到数据。

## 实测结果

两段回显保留旧版格式。当前{ref}`卸载查询 <section-operator-03-interfaces-l2-physical-interfaces-6>`将方向写在 `Offload` 列中。查看 `Software GSO` 行，关闭后 `Control` 和 `Active` 应分别为 `disabled` 和 `no`，恢复后应为 `online` 和 `yes`。

### GSO 已关闭 · R1

```vortexros-cli
display interface hardware offload GE0/0/1
```

```text
Interface: Ethernet0
Direction   Offload           Supported    Active    Control
-------------------------------------------------------------------------------
receive     vlan-strip        yes          no        driver
receive     vlan-filter       yes          no        driver
receive     scatter           yes          yes       online
transmit    vlan-insert       yes          no        driver
transmit    multi-segs        yes          yes       online
software    gso               yes          no        disabled
-------------------------------------------------------------------------------
```

### GSO 已恢复 · R1

```vortexros-cli
display interface hardware offload GE0/0/1
```

```text
Interface: Ethernet0
Direction   Offload           Supported    Active    Control
-------------------------------------------------------------------------------
receive     vlan-strip        yes          no        driver
receive     vlan-filter       yes          no        driver
receive     scatter           yes          yes       online
transmit    vlan-insert       yes          no        driver
transmit    multi-segs        yes          yes       online
software    gso               yes          yes       online
-------------------------------------------------------------------------------
```

## 撤销与注意事项

`Supported` 表示接口能力，`Active` 表示当前运行状态。本例检查 GSO 的启用、关闭与恢复。配置其他卸载项前，先查看接口的 `Supported` 字段。
