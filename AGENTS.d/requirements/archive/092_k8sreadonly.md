<!--
status: done
owner: dev
batch: B56
labels: kubernetes,cluster,readonly,inventory,resources
priority: p1
hats: lead,dev,review
actions: design,implement,verify,commit
targets: project,workspace
updated: 2026-12-26
depends: —
scope: project/modules/cluster/children/k8s,AGENTS.d/rules/workspace/project/modules/cluster/children/k8s
source: human 2026-12-26 08:27：根据报告，整理需求卡；依据 outputs/output_agent/lead/probe_report.md
design: project/modules/cluster/children/k8s/k8s.md
-->

# Kubernetes 只读资源对象模型

## 时间线

### R1 · 2026-12-26 08:27 · human

**原始表达（逐字）**

> 根据报告，整理需求卡

**归纳**

- 背景：human 要求依据现网只读摸底报告整理需求卡。
- 目的：把报告中 K8s 仅确认进程/版本、缺少 API 资源对象的差距转为只读清单能力需求。
- 要求：扩展 cluster.k8s 只读资源模型，覆盖集群、节点、命名空间、工作负载与存储/服务资源。
- 约束：只读 kubeconfig 与 get/list；不写集群、不复用高危证书/滚动能力。

**AI 分析**

```json
{
  "basis": [
    "human R1：根据报告，整理需求卡。",
    "probe_report.md:109-113：24 台有 kubelet/kube-proxy/containerd；ECS-017～019 运行控制面组件；控制面 containerd 1.6.28，工作节点示例 containerd 1.5.7/kubelet v1.21.5-eki.2.10.1。",
    "probe_report.md:113：apps 下 kubectl/crictl 无权限；本阶段仅确认存在与版本，API 对象未取得。"
  ],
  "judgement": [
    "事实：现有 cluster.k8s 下有 cert/container/image/pod 等子树，但对象深度与只读资源清单不足；app 账号无 kubeconfig，实现可先用合成 API 夹具验收。",
    "推断：应补齐只读资源清单与关系，明确禁止复用 cert.replace/rollout 等写能力；真实集群验证需人类提供专用只读 kubeconfig。"
  ],
  "impact": [
    "project/modules/cluster/children/k8s 子树与规则；不修改父 cluster 清单（k8s 已存在）。",
    "新增只读能力，不改现有 pod/cert 极端能力；编排可后续引用。"
  ],
  "open": [
    "现网 K8s API 只读凭据/kubeconfig 尚未提供；实际资源种类与版本差异待联调确认。"
  ]
}
```

## 标准需求卡

```json
{
  "background": [
    "R1：根据报告，整理需求卡。",
    "报告实测：24 台运行 kubelet/kube-proxy/containerd；ECS-017～019 有 apiserver/controller-manager/scheduler/etcd 控制面。",
    "报告：控制面与工作节点运行时版本可不同，apps 账号无法直接读取 API 或 CRI。",
    "现有 cluster.k8s 子树仅覆盖证书替换、容器信息、镜像摘要、Pod 状态等有限能力。"
  ],
  "purpose": [
    "建立 Kubernetes 真实只读对象与关系模型，为后续集群接维与功能完善提供基础，而不引入任何集群写能力。"
  ],
  "goals": [
    "扩展 cluster.k8s 声明：只读接入凭据引用（kubeconfig/ServiceAccount）、集群身份与版本、节点角色/架构/kubelet 版本/容器运行时/健康状态/可分配资源摘要。",
    "建模命名空间、Deployment/StatefulSet/DaemonSet、Pod/容器/镜像引用、Service 类型、PV/PVC/StorageClass 等核心对象与归属关系。",
    "归一运行态摘要：Pod 阶段、重启总数、由控制器拥有情况、工作负载就绪/期望数、服务类型计数、PV 容量/回收策略摘要等。",
    "所有读取走 get/list 只读权限与有界分页/超时；部分 forbidden/partial 显式降级并记录缺项，不伪装完整。",
    "对无 kubeconfig、连接拒绝、未授权、权限不足返回可分类错误；既不回退匿名/猜测 localhost，也不尝试提权。"
  ],
  "non_goals": [
    "禁止 apply/create/delete/patch/update/scale/rollout/exec/attach/port-forward/cordon/drain/evict 等写或侵入操作。",
    "不复用或改造现有 cert.replace 与任何滚动重启能力；不读取 Secret 值、ConfigMap 业务内容、Pod 日志或环境变量。",
    "不实现集群安装、升级、调度或告警；不安装 agent/CRD。",
    "不在本卡承接 OpenStack/Ceph/虚拟化；不把进程存在推断为 API 可访问。"
  ],
  "hard_constraints": [
    "仅使用只读 kubeconfig/ServiceAccount 引用，秘密只经 vault/env/secret/ref 或受控边界注入，不写仓库/日志/证据/测试。",
    "读取动作白名单仅 get/list（不得 watch 长连接、不得 exec）；禁止读取 Secret 数据。",
    "必须使用服务端校验的项目与模块来源引用；不得用特权账号默认回退，不在权限不足时换账号重试。",
    "API 对象/版本/计数为运行态，不写死进模块静态定义；查询有超时、分页/大小上限和取消。",
    "合成 Kubernetes API 响应不能含真实现网名称、UID、IP、Token 或 kubeconfig。"
  ],
  "acceptance": [
    "资源模型验收：合成 API 夹具能归一集群/节点（控制面与工作节点不同版本、运行时/架构）、命名空间、工作负载、Pod/容器、Service、PV/PVC/StorageClass 对象与关系；静态/运行态字段分离。",
    "只读与脱敏验收：测试断言仅 get/list、不读取 Secret 值/日志/环境变量；kubeconfig/Token 不出现在日志/错误/证据/夹具；无写动词。",
    "异常降级验收：无配置、连接拒绝、401、403（某类资源部分禁止）、分页截断、超时分别返回明确状态或部分结果，不返回虚假成功。",
    "兼容与门禁验收：现有 k8s 子树模块清单/能力测试不回归；`go test -count=1 ./...`、`go vet ./...`、`python project/core/internal/build/check/consistency.py`、`python project/core/internal/build/check/gate.py` 通过；独立评审 PASS 无 blocker。"
  ],
  "execution_items": [
    {
      "title": "设计 cluster.k8s 只读资源对象与权限边界",
      "owner": "lead",
      "status": "done",
      "hat": "lead",
      "action": "design",
      "target": "workspace",
      "acceptance": "更新 k8s 规则，定义集群/节点/命名空间/工作负载/Pod/Service/存储对象字段、关系、只读动词白名单、禁止读取的资源、错误与降级语义；consistency.py 通过。"
    },
    {
      "title": "实现 Kubernetes 只读清单与归一能力",
      "owner": "dev",
      "status": "done",
      "hat": "dev",
      "action": "implement",
      "target": "project",
      "acceptance": "扩展 k8s 子树清单/后端，注册只读 get/list 能力并归一核心资源与关系；不得新增任何写能力或读取 Secret；现有能力行为不变。"
    },
    {
      "title": "合成 API 夹具与只读/降级测试",
      "owner": "dev",
      "status": "done",
      "hat": "dev",
      "action": "verify",
      "target": "project",
      "acceptance": "新增合成 Kubernetes API 响应夹具与表驱动测试，覆盖节点版本差异、工作负载/Pod/服务/存储摘要、401/403/部分缺项/超时；断言无写动词、无敏感数据输出。"
    },
    {
      "title": "独立评审与门禁",
      "owner": "review",
      "status": "done",
      "hat": "review",
      "action": "verify",
      "target": "project",
      "acceptance": "独立 review 核对 Kubernetes 只读模型、凭据边界、降级与既有 k8s 回归 的契约、只读边界、敏感信息、合成夹具、规则同步与测试证据，给出无 blocker 结论；`go test -count=1 ./...`、`go vet ./...`、`python project/core/internal/build/check/consistency.py`、`python project/core/internal/build/check/gate.py` 全部通过。"
    }
  ],
  "rounds": [
    {
      "id": "R1",
      "at": "2026-12-26 08:27",
      "actor": "human",
      "summary": "human 要求依据现网只读摸底报告整理需求卡。"
    }
  ],
  "rejected_options": [
    {
      "option": "用 apps 本地进程或 sudo crictl/kubelet 替代 API 对象清单",
      "why_rejected": "进程/容器本机权限不等价于集群对象，且提权违反只读最小权限；需专用只读 kubeconfig。"
    },
    {
      "option": "启用现有证书替换或滚动重启能力来顺带验证集群",
      "why_rejected": "它们是高危写能力，与本卡只读目标冲突。"
    }
  ],
  "rule_impact": [
    "project/modules/cluster/children/k8s/module.json",
    "AGENTS.d/rules/workspace/project/modules/cluster/children/k8s/k8s.md"
  ],
  "read_decision": {
    "targets": [
      "project",
      "workspace"
    ],
    "hats": [
      "lead",
      "dev",
      "review"
    ],
    "actions": [
      "design",
      "implement",
      "verify",
      "commit"
    ]
  },
  "plan": [
    "先建立只读对象契约与合成 API 夹具，设计评审冻结最小资源集合。",
    "待 human 提供只读凭据后另按只读验证流程采样现网 K8s 版本与资源，不把本卡实现等同于已连接现网。"
  ],
  "open_questions": [
    "现网 K8s API 只读凭据/kubeconfig 尚未提供；实际资源种类与版本差异待联调确认。"
  ]
}
```
