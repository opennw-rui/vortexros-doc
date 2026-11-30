# 查询实际卸载能力并关闭、恢复 GSO

## 拓扑与配置条件

![查询实际卸载能力并关闭、恢复 GSO](gso-lifecycle.svg)

使用上一 GRE 案例的相同两端和双栈地址。当前设备通告 scatter、multi-segs 和软件 GSO，没有通告 TX checksum / TSO；没有列出的能力不能假定支持。

## 完整配置与操作

完整两端配置见[GRE 内层多流](../../flow-steering/cases/gre-inner-flow.md)。先查询能力，再在 R1 Ethernet0 视图执行 `undo hardware offload gso`、提交并探测；之后执行 `hardware offload gso`、提交并再次探测。两种状态各使用四条 TCP 流验证 IPv4/IPv6 GRE，实际均收到数据。

## 实测结果


### GSO 已关闭 · R1

```text
<VortexROS> display interface hardware offload Ethernet0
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

```text
<VortexROS> display interface hardware offload Ethernet0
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

Supported 与 Active 分别表示能力和运行状态，不能仅由配置存在推断实际开启。不支持的 checksum / TSO 不在本例成功范围。GSO 是软件分段功能，关闭后不能用本例限速流量断言性能不变；本例只验证功能及恢复。
