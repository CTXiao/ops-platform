<!--
status: done
owner: human
batch: B04
labels: security, api
priority: p0
targets: project
updated: 2026-12-18
source: human 2026-12-16：认证需要，方法默认反向代理鉴权优先
decisions: D0008
-->

# 认证与鉴权方式

## 目标

确定认证与鉴权模型，避免各模块自建登录。

## 范围

- 包含：访问入口与权限判定。
- 不含：业务权限细粒度。

## 验收

- 只有一处鉴权实现；未登录被拒；权限不足报错可审计。

## 执行项

- [x] 反向代理鉴权接入 | owner=dev | 状态=done | 验收=未登录 401、越权 403、审计可查
  - 分类：type（在既有访问控制概念下选择实现方式）；只允许一处鉴权实现。
  - 复用：`core/api` 中间件；禁止模块各自实现登录。
  - 反例：代理鉴权与内建鉴权不得并存两套权限模型。

## 关联

- 文档：`requirements/013_v4compliance.md`、`decision.md` D0008
