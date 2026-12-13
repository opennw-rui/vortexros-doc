# VortexROS 用户手册

本手册适用于 VortexROS `v0.1.0-dev` RC2。覆盖离线安装、设备配置、运行检查、签名镜像升级、回退与救援。

[在线手册](https://opennw-rui.github.io/vortexros-doc/)

- [安装、升级与救援](docs/installation/index.md)
- [操作手册](docs/operator/index.md)
- [全命令参考](docs/operator/reference/commands.md)

先把开发版部署到虚拟机或测试设备。真机启用 DPDK、改变管理接口或执行整机回退前，准备可用的独立控制台。

## 构建在线手册

```sh
python -m pip install -r docs/requirements.txt
sphinx-build -b dirhtml -W docs _site
```

构建依赖包含中文检索所需的 `jieba`。完整安装 `docs/requirements.txt` 后再构建，才能为“中继”“聚合”等中文关键词生成全文索引。

手册分为功能说明和独立的“配置案例”。功能页说明原理、配置条件与注意事项；案例按业务大类、协议或功能逐层展开，包含拓扑、完整配置和实际查询结果。原案例 URL 保持可用。

GitHub Pages 从 `gh-pages` 分支发布静态输出。构建产物根目录须有 `.nojekyll`。

代码块按用途区分：`vortexros-config` 是可独立解析、保存回放的完整 CFG；`cfg` 是依赖前文配置或需要替换密钥等占位值的片段/模板；`console` 是包含视图和口令录入的交互步骤；`vortexros-cli` 用于无需前置视图转换的运维命令；`text` 保留实测输出，`sh` 表示 Linux 终端。案例中的实际业务和结果仍须与原始记录核对，静态解析不能代替真实 CLI。
