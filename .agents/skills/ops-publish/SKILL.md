---
name: ops-publish
description: 发布指定版本；只写发布说明和 tag。
disable-model-invocation: true
user-invocable: true
---
# ops-publish

仅当前工作区。使用帽子 `release`（`hat: release`）。

## 输入

- `/ops-publish` 后的版本号；缺失即停。

## 执行

1. 校验工作区根、`AGENTS.md`、帽子 `release`。
2. 跑 `python project/platform/tooling/check/preflight.py publish --version <版本>`（工作树干净、quick 绿、tag 不存在、设计全 `active`）；非 0 即停。
3. 写 `AGENTS.d/project/platform/release_<topic>.md`，冻结纳入基线的文档。
4. 创建 annotated tag；不改代码、不改需求。
5. 输出 tag、commit、验证结果、已知问题。
