<!--
status: active
owner: lead
updated: 2026-12-15
source: docs/platform/v4_landing_plan.md
-->
# 校验器与 CI

## 运行

```bash
# 一键
cd project/platform && make check

# Windows 一键
# project/platform/tooling/check/check.ps1

# 分步
python project/platform/tooling/validator/validate.py --root project/platform
python -m unittest discover -s project/platform/tooling/validator -p "test_*.py"
```

## 检查内容

- `project/platform/` 根与叶子实体/维度 `00_manifest.json` 存在、路径/ID/父节点一致。
- 命名空间只允许 `core/module/flow/extension/tooling` 及其登记 context；无未登记命名空间。
- 路径段和 feature 名单 token；feature ID 全局唯一；feature 维度在 node `dimensions` 中声明且 manifest 存在。
- 维度引用存在；mode/progress 合法；interactive 需人工确认。
- workflow DAG 无环；能力引用存在；destructive 步骤必须 confirm。
- 输出 JSON 摘要，供 CI 采集。

## CI 建议

1. 先跑校验器，失败即拒绝合并。
2. 再跑 `cd project/platform/core && go test ./... && go build -o ../bin/ops-platform ./cmd/ops-platform`（需要 Go 1.26+），以及 `cd project/platform/core/shell && npm run build`。
3. 发布时只复制 `project/platform/` 内容到 `/opt/ops-platform/`。
