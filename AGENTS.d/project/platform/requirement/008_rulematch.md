<!--
owner: dev
batch: B04
updated: 2026-12-16
source: human 2026-12-15：版本强弱相关必须规则化，无匹配要明确报错
-->

# 规则匹配器与无适配报错

## 目标

按 applicability 匹配 feature；无匹配返回明确错误码。

## 范围

- 包含：`core/registry` 匹配逻辑。
- 不含：规则执行与结果入库。

## 验收

- 强相关无匹配必须报错；弱相关空维度通过。
- 不新增 match 表；命中写任务 artifact。

## 关联

- 文档：`spec/manifest.md` applicability
- backlog：D002
