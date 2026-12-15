<!--
status: active
owner: dev
updated: 2026-12-15
-->
# Backend

Go 1.22+ 单二进制骨架。当前无第三方依赖；任务存储在内存中，SQLite 通过 `store.Store` 边界预留。

```bash
cd project/platform/backend
go run ./cmd/ops-platform -tree ../.. -web ../frontend-shell/dist
go test ./...
go build -o ../../bin/ops-platform ./cmd/ops-platform
```

## 接口

- `GET /healthz`
- `GET /api/v1/capabilities`
- `POST /api/v1/tasks`
- `GET /api/v1/tasks/{id}`
- `GET /api/v1/tasks/{id}/events`（SSE）

## 边界

- 所有执行挂 TaskContext；事件必须带 task/node/step 坐标。
- 任务/步骤状态与 `platform/db/schema/001_init.sql` 一致。
- 外部 AI 只能通过 `internal/ai` 的只读上下文接口取数，不能直接执行。
