<!--
status: active
owner: lead
scope: workspace/requirement
enforced_by: consistency
updated: 2026-12-20
-->
# 批次与分组

- `batch` 必须是交付分组；组内顺序、并发与准入必须以组为单位判定。

- `B00`–`B05` 是历史批次（legacy，闭组、不再收新卡，允许既有 `accepted`/`doing` 卡收尾）。
- `B06` 及以后是会话分组；立契时写死 `depends`、`scope`。
- 组状态由卡派生，不单独存盘：`planning` 全 `proposed`；`ready` 有 `accepted` 无 `doing`；`landing` 有 `doing`；`landed` 全 `done`/`dropped`。
- 唯一 landing：`B06` 及以后同时最多 1 个组处于 `landing`；`ready` 组只排队，不得启动执行。
- 新组进 `landing` 前，前一组必须 `landed` 或显式 on-hold。
- 组内顺序按 `depends` 拓扑排序；同一波次要求 `depends` 已满足且 `scope` 不相交。
- 冲突判定：`scope` 相同、互为父子目录、或共享热点文件（`index.md`、`Makefile`、`execution.md`、`check.ps1`）都算冲突；冲突卡串行。
- `depends` 只能指向同组卡；跨组依赖由 `consistency.py` 报错。
- 挂起卡仍计入组与波次，但不作为“下一张可执行”。
- 视图：`python project/tooling/check/status.py --group <BNN>`；`index.md` 的“## 分组”随卡生成。
