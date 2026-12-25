<!--
status: active
owner: lead
scope: workspace/project/modules/org
enforced_by: review
updated: 2026-12-23
-->
# org

- 只声明对象类型与关系，不提供能力、不采集。
- 省份、客户、项目、人员各自拥有身份键，禁止互相内联为字符串。
- 层级边单向：customer→project→province、personnel→project。
- 新增组织类型必须先声明 identity，再改 manifest。

