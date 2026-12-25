<!--
status: active
owner: lead
scope: workspace/project/core/internal/secretbox
enforced_by: review
updated: 2026-12-25
confirmed_by: human
-->
# 接入凭据加密

- 只使用 32 字节主密钥与 AEAD（AES-256-GCM）；每次加密使用新的随机 nonce，密文包含 nonce。
- 主密钥来自 `OPS_ACCESS_KEY`（base64 或 hex 编码的 32 字节）或 `OPS_ACCESS_KEY_FILE`/`conf/access-master.key`；密钥文件权限必须为 0600，且不得与业务数据库、源码或日志同存。
- 首次初始化只允许显式 `access-init`；正常启动时密钥缺失或权限过宽必须失败，禁止自动生成或继续使用新密钥读取旧密文。
- 文件密钥只允许在能校验 POSIX 权限的非 Windows 平台使用；Windows 本地/部署必须用 `OPS_ACCESS_KEY` 注入，拒绝无法验证 ACL 的密钥文件。
- 解密失败、密文篡改或密钥缺失必须返回错误，不得回退为明文或空值。
- 加密模块不得记录明文、密钥、nonce 或密文内容到日志、错误消息或输出。
