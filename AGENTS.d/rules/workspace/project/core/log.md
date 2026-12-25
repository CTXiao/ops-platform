<!--
status: active
owner: lead
scope: workspace/project/core
enforced_by: review
updated: 2026-12-23
-->
# 日志与链路

## 单一信封

- 所有日志只有一个信封：`id`、`time`、`level`、`kind`、`trace_id`、`span_id`、`parent_span_id`、`module`、`capability`、`execution_id`、`stage_id`、`task_id`、`action_id`、`actor`、`remote_ip`、`user_agent`、`message`、`attrs`、`duration_ms`、`error_code`、`error_message`。
- `kind` 只能是 `access`、`execution`、`system`、`audit`；`level` 只能是 `debug`、`info`、`warn`、`error`。
- 同一事件只写一条；禁止一个事件同时写 access 与 execution 两条同义记录。
- `attrs` 只放结构化键值；禁止把整段 payload、SQL、命令输出原文塞进 `message`。
- 访问类事件必须带 `remote_ip`、`user_agent`、`actor`；所有事件必须带 `duration_ms`，用于排查与容量分析。
- 时间一律 RFC3339 UTC；`duration_ms` 由记录方计算，不由读取方估算。

## 链路

- 一次外部请求生成一个 `trace_id`；入口缺失时由服务端生成，并回写 `X-Trace-Id` 响应头；创建执行的响应另回写 `X-Execution-Id`。
- 入口请求记为根 span；每个下游动作新增 span，`parent_span_id` 指向上游。
- 执行入口必须继承请求的 `trace_id`，并以入口 span 作为父 span；Stage/Task/Action 各自一个 span，形成“请求 → 执行 → 阶段 → 任务 → 动作”的单棵树。
- 递归取链路只能按 `trace_id` 一次查出后按 `parent_span_id` 组树；禁止逐层 N+1 查询。
- 深度超 32 层或单 trace 超 10000 条时截断并在返回体标注 `truncated: true`。

## 层级与去重

- 每层只记本层事实：Execution 记目标与总状态，Stage 记阶段，Task 记能力，Action 记命令与结果。
- 父层只记子层汇总与引用，不复制子层正文。
- 同一字段不在多层重复；需要聚合时由读取侧按树计算。
- 模块特有字段只放 `attrs`，不新增信封字段。

## 存储

- 热数据：SQLite `log_entry`，保留 7 天；按 `trace_id`、`execution_id`、`kind` 建索引。
- 温数据：`data/logs/platform-YYYYMMDD.jsonl`，按天轮转，保留 30 天，gzip 归档；不按模块/维度拆子目录。
- 冷数据：归档目录只保留 `error` 级与 `audit`，其余按保留期删除。
- 日志目录与数据库都在 `data/` 下，不入库；`.gitignore` 覆盖。
- 轮转与清理由定时任务调用 `maintain` 子命令执行；失败必须写 `system` 级错误，禁止静默跳过。
- artifact 保留默认 720 小时；`maintain -retention 720h` 先删文件再删记录，失败/超时执行永久保留，`-dry-run` 只报告。

## 脱敏

- 禁止记录密码、token、私钥、`/etc/shadow`、完整 kubeconfig、完整环境变量。
- 凭据只允许出现引用与掩码；`attrs` 中的敏感键必须替换为 `[redacted]`。
- 命令记录必须去掉 `--password=`、`-p` 等明文参数；只记模板与参数名。

## 查询与 AI 数据集

- 链路查询接口为 `GET /api/v1/traces/{trace_id}`，返回 `{trace_id, truncated, tree}`；`tree` 节点为 `{entry, children}`。
- AI 数据集为 JSONL，一行一个 trace，字段固定为 `trace_id`、`kind`、`status`、`duration_ms`、`error_code`、`steps[]`（每步 `span_id`、`parent_span_id`、`module`、`capability`、`message`、`duration_ms`）。
- 数据集只导出白名单字段，禁止原始日志全文、命令输出、凭据与个人数据。
- 指标口径固定：请求耗时取 access 的 `duration_ms`；执行耗时取 execution span；慢请求阈值与错误率按 `trace_id` 聚合。
- 单条 trace 超过 64KB 时只导出摘要与失败步骤；导出必须记录导出人、时间与用途。
