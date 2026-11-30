# 本地账户创建、查询与删除

## 拓扑与配置条件

![本地账户创建、查询与删除](delete-user.svg)

通过独立 Console 使用现有 Level 3 管理员。qa-cleanup 是本例临时账户；不能使用正在操作的唯一管理员替代。拓扑图右侧代表查询端，删除操作在 R1 进行，不依赖网络对端。

## 完整配置与操作


```cfg
aaa
 local-user qa-cleanup
 local-user qa-cleanup privilege level 1
#
return
```
设置口令时在 AAA 视图执行 `local-user qa-cleanup password irreversible-cipher`，按两次提示输入同一个符合要求的口令，不把明文写进命令历史。提交后查询；再进入 AAA 执行 `undo local-user qa-cleanup`，提交后再次查询。

## 实测结果


### 删除账户前后 · R1

```text
<VortexROS> display aaa user qa-cleanup
User: qa-cleanup
Level: 1
Active: true
Console enabled: true
SSH enabled: false
Password : Configured
Public keys: 0
Shell access: false
```

```text
$ getent passwd qa-cleanup
qa-cleanup:x:1001:989::/home/qa-cleanup:/usr/libexec/vortexros/ssh-gate
```

```text
<VortexROS> display aaa user qa-cleanup
vortexros: local user qa-cleanup does not exist

Error: read command failed
```

```text
$ getent passwd qa-cleanup

```

## 撤销与注意事项

删除后用户查询明确返回不存在，Linux getent 的退出状态为 2；这两项分别验证产品配置和受管系统账户清理。系统服务账户不属于 AAA 批量删除范围。

配置片段保留已有管理员凭据；新账户按本页口令或公钥步骤完成后再提交，不要把缺少凭据的片段作为独立空配置加载。
