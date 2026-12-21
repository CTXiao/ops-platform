<!--
status: {{status}}
owner: {{owner}}
batch: {{batch}}
labels: {{labels}}
priority: {{priority}}
hats: {{hats}}
actions: {{actions}}
targets: {{targets}}
updated: {{updated}}
depends: {{depends}}
scope: {{scope}}
source: {{source}}
design: {{design}}
-->

# {{title}}

## 时间线

### R1 · {{timestamp}} · human

**原始表达（逐字）**

> TODO：逐字粘贴本轮 human 原话，多行逐行加 `>`，不改写、不删减。

**归纳**

- 背景：TODO
- 目的：TODO
- 要求：TODO
- 约束：—

**AI 分析**

```json
{
  "basis": ["TODO：引用本轮实际读过的规则、卡、代码、命令与结果"],
  "judgement": ["TODO：区分事实与推断"],
  "impact": ["TODO：受影响路径、契约、流程"],
  "open": ["TODO：必须问 human 的未决项"]
}
```

## 标准需求卡

```json
{
  "background": ["TODO：已确认的背景事实，注明来源轮次或路径"],
  "purpose": ["TODO：为什么做"],
  "goals": ["TODO：做什么"],
  "non_goals": ["TODO：明确不做什么；没有写“无”"],
  "hard_constraints": ["TODO：不可违反的边界"],
  "acceptance": ["TODO：可执行、可判定的验收"],
  "execution_items": [
    {"title": "TODO", "owner": "{{owner}}", "status": "open", "acceptance": "TODO"}
  ],
  "rounds": [{"id": "R1", "at": "{{timestamp}}", "actor": "human", "summary": "TODO"}],
  "open_questions": []
}
```
