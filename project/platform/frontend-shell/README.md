<!--
status: active
owner: dev
updated: 2026-12-15
-->
# Frontend Shell

Vue3 + Vite 的前端壳。当前提供能力注册表、示例任务、任务/节点/步骤进度和 SSE 事件列表。

```bash
npm install
npm run dev
npm run build
```

构建产物 `dist/` 由 Go 服务通过 `-web` 指定；离线部署时随二进制/目录交付，不在现网执行 npm。
