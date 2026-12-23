<!--
status: active
owner: lead
scope: workspace/production
enforced_by: review
updated: 2026-12-24
confirmed_by: human
-->
# 现网部署流程

- 前置：human 提供目标主机、部署目录与凭据；确认 SSH 可达；用只读命令记录目录、进程、端口与磁盘现状。
- 构建：`make product-linux`；校验产物 9 项；本地跑通 `/healthz` 与首页。
- 上传：只上传到部署目录；先写临时文件，校验 sha256，再解压或替换；不写入其他目录。
- 启动：在部署目录内执行 `./ops-platform build ... -packaged` 与 `./ops-platform serve ...`；端口由 human 指定或选未占用高位端口；不注册系统服务。
- 验证：`/healthz`、`/api/v1/modules`、`/api/v1/workflows`、`/api/v1/ui/fragments`、`/`。
- 回滚：保留部署目录内旧版本；停止新进程，恢复旧启动命令。
- 禁止：`systemctl`、包安装、防火墙、`/etc`、其他服务、部署目录外写操作。
