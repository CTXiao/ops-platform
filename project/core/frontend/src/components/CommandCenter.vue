<script setup lang="ts">
import { computed, reactive, ref, watch } from "vue";
import { addEvidence, createProject, refreshLanding, runFunction, updateCandidate } from "../lib/api";
import { closeCommandProject, enterWorkspace, onboardingActions, openCommandProject, reloadCommandCenter, state } from "../lib/store";
import type { LandingCandidate, LandingDomain, OrchestrationInfo } from "../types";
import WorkflowRunPanel from "./WorkflowRunPanel.vue";
import UiButton from "../ui/UiButton.vue";
import UiEmpty from "../ui/UiEmpty.vue";
import UiStatus from "../ui/UiStatus.vue";

const statusLabels: Record<string, string> = {
  initialization: "待初始化", seeding: "待采集证据", discovering: "发现与确认中", landing: "落地确认中", updating: "需更新", landed: "已落地"
};
const stateLabels: Record<string, string> = {
  candidate: "待确认", unmatched: "未匹配", confirmed: "基线已确认", rejected: "已驳回", landed: "待确认基线", stale: "观测过期", drifted: "证据漂移", missing: "对象缺失"
};
const createForm = reactive({ name: "", code: "", owner: "", customer: "" });
const showCreate = ref(false);
const credentialForm = reactive({ name: "", kind: "ssh", secret_ref: "" });
const targetForm = reactive({ address: "", kind: "网络范围" });
const evidenceForm = reactive({ addresses: "", signals: "", source: "" });
const choices = reactive<Record<string, string>>({});
const selectedOnboardingId = ref("");
const actionError = ref("");
const busy = ref(false);

const pending = computed(() => state.candidates.filter((item) => item.status === "candidate"));
const unmatched = computed(() => state.candidates.filter((item) => item.status === "unmatched"));
const confirmed = computed(() => state.candidates.filter((item) => item.status === "confirmed"));
const rejected = computed(() => state.candidates.filter((item) => item.status === "rejected"));
const selectedOnboarding = computed<OrchestrationInfo | null>(() => onboardingActions.value.find((item) => item.id === selectedOnboardingId.value) ?? null);

function openOnboardingAction(id: string): void {
  selectedOnboardingId.value = id;
  setTimeout(() => scrollTo("landing-action-run"), 0);
}

function onboardingInputCount(item: OrchestrationInfo): number {
  return item.inputs.filter((input) => input.required && input.name !== "project_id").length;
}

watch(
  () => state.candidates,
  (items) => {
    for (const item of items) {
      if (item.status === "candidate" && !choices[item.id]) choices[item.id] = item.object_type || item.matches[0]?.object_type || "";
    }
  },
  { immediate: true }
);

function labelStatus(value: string): string { return statusLabels[value] ?? value; }
function labelState(value: string): string { return stateLabels[value] ?? value; }
function choiceLabel(item: LandingCandidate): string {
  const chosen = choices[item.id];
  return item.matches.find((match) => match.object_type === chosen)?.display_name ?? chosen ?? "对象";
}
function formatTime(value?: string | null): string {
  if (!value || value.startsWith("0001-01-01")) return "—";
  const date = new Date(value);
  return Number.isNaN(date.getTime()) ? value : date.toLocaleString();
}
function scrollTo(id: string): void { document.getElementById(id)?.scrollIntoView({ behavior: "smooth", block: "start" }); }
function parseTokens(raw: string): string[] { return raw.split(/[\s,;，；]+/).map((item) => item.trim()).filter(Boolean); }
function domainSummary(domain: LandingDomain): string {
  const parts: string[] = [];
  if (domain.confirmed) parts.push("已确认基线 " + domain.confirmed);
  if (domain.landed) parts.push("待确认基线 " + domain.landed);
  if (domain.stale) parts.push("过期 " + domain.stale);
  if (domain.drifted) parts.push("漂移 " + domain.drifted);
  if (domain.missing) parts.push("缺失 " + domain.missing);
  return parts.join(" · ");
}

const nextAction = computed(() => {
  const landing = state.landing;
  if (!landing) return null;
  if (landing.status === "initialization") {
    const missing: string[] = [];
    if (!landing.readiness.credentials) missing.push("凭据引用");
    if (!landing.readiness.targets) missing.push("目标种子");
    return { title: "完成接入配置", summary: "尚未登记：" + missing.join("、") + "。先在指挥台补齐项目接入条件。", cta: "填写接入配置", action: () => scrollTo("landing-config") };
  }
  if (landing.status === "seeding") return { title: "登记 IP 种子或观测", summary: "已有接入配置，但还没有证据。录入 IP 即可留痕；有观测信号时才能自动匹配对象类型。", cta: "登记证据", action: () => scrollTo("landing-evidence") };
  if (landing.status === "discovering") {
    if (landing.counts.pending > 0) return { title: "核对并确认候选", summary: "有 " + landing.counts.pending + " 个候选匹配到声明信号，确认后才进入实际落地范围。", cta: "查看候选", action: () => scrollTo("landing-candidates") };
    if (landing.counts.unmatched > 0) return { title: "处理未匹配观测", summary: "有 " + landing.counts.unmatched + " 项证据没有命中任何已启用模块的匹配声明；不会被当作已落地。", cta: "查看未匹配项", action: () => scrollTo("landing-candidates") };
    return { title: "补齐落地范围", summary: "目前没有已确认对象，继续采集证据或确认候选。", cta: "登记更多证据", action: () => scrollTo("landing-evidence") };
  }
  if (landing.status === "landing") return { title: "确认服务基线", summary: "已确认对象已落为项目资源，仍有待确认基线的对象。逐项确认后才会进入已落地。", cta: "查看待确认基线", action: () => scrollTo("landing-candidates") };
  if (landing.status === "updating") return { title: "处理漂移、过期或缺口", summary: "已确认范围出现需要更新的对象：重新采集证据、核对漂移或处理缺失对象。", cta: "查看异常项", action: () => scrollTo("landing-candidates") };
  return { title: "已确认范围已落地", summary: "当前未见待确认、未匹配、过期、漂移或缺失项。新证据和新模块仍可能继续扩展范围。", cta: "进入项目工作区", action: () => void enterWorkspace(landing.project.id) };
});

async function submitCreate(): Promise<void> {
  if (!createForm.name.trim() || !createForm.code.trim()) { actionError.value = "项目名称和编码必填"; return; }
  busy.value = true; actionError.value = "";
  try {
    const created = await createProject({ name: createForm.name.trim(), code: createForm.code.trim(), owner: createForm.owner.trim(), customer: createForm.customer.trim() });
    createForm.name = ""; createForm.code = ""; createForm.owner = ""; createForm.customer = ""; showCreate.value = false;
    await reloadCommandCenter();
    await openCommandProject(created.project.id);
  } catch (error) { actionError.value = String(error); } finally { busy.value = false; }
}

async function addCredential(): Promise<void> {
  const pid = state.commandProjectId;
  if (!credentialForm.name.trim() || !credentialForm.secret_ref.trim()) { actionError.value = "凭据名称与引用必填"; return; }
  busy.value = true; actionError.value = "";
  try {
    await runFunction("system.credential.save", { project_id: pid, name: credentialForm.name.trim(), kind: credentialForm.kind.trim(), secret_ref: credentialForm.secret_ref.trim() }, undefined, pid);
    credentialForm.name = ""; credentialForm.secret_ref = "";
    await reloadCommandCenter();
  } catch (error) { actionError.value = String(error); } finally { busy.value = false; }
}

async function addTarget(): Promise<void> {
  const pid = state.commandProjectId;
  if (!targetForm.address.trim()) { actionError.value = "目标地址或范围必填"; return; }
  busy.value = true; actionError.value = "";
  try {
    await runFunction("system.target.add", { project_id: pid, address: targetForm.address.trim(), kind: targetForm.kind.trim() }, undefined, pid);
    targetForm.address = "";
    await reloadCommandCenter();
  } catch (error) { actionError.value = String(error); } finally { busy.value = false; }
}

async function submitEvidence(): Promise<void> {
  const pid = state.commandProjectId;
  const addresses = parseTokens(evidenceForm.addresses);
  if (addresses.length === 0) { actionError.value = "至少输入一个 IP 或地址"; return; }
  const signals = parseTokens(evidenceForm.signals);
  busy.value = true; actionError.value = "";
  try {
    for (const address of addresses) {
      await addEvidence(pid, { address, source: evidenceForm.source.trim() || (signals.length ? "observed" : "seed"), signals });
    }
    await refreshLanding(pid);
    evidenceForm.addresses = ""; evidenceForm.signals = ""; evidenceForm.source = "";
    await reloadCommandCenter();
  } catch (error) { actionError.value = String(error); } finally { busy.value = false; }
}

async function rematch(): Promise<void> {
  busy.value = true; actionError.value = "";
  try { await refreshLanding(state.commandProjectId); await reloadCommandCenter(); } catch (error) { actionError.value = String(error); } finally { busy.value = false; }
}

async function decide(candidate: LandingCandidate, status: "confirmed" | "rejected"): Promise<void> {
  busy.value = true; actionError.value = "";
  try {
    const chosen = status === "confirmed" ? choices[candidate.id] || candidate.object_type : undefined;
    await updateCandidate(candidate.id, state.commandProjectId, status, chosen);
    await reloadCommandCenter();
  } catch (error) { actionError.value = String(error); } finally { busy.value = false; }
}

async function confirmBaseline(candidate: LandingCandidate): Promise<void> {
  if (!candidate.asset_id) return;
  busy.value = true; actionError.value = "";
  try {
    const observed = Object.fromEntries(candidate.signals.map((signal) => [signal, true]));
    const evaluated = await runFunction("system.baseline.evaluate", {
      object_id: candidate.asset_id,
      identity_anchor: candidate.address,
      observed,
      expected: {}
    }, undefined, state.commandProjectId);
    const output = (evaluated.output ?? {}) as Record<string, unknown>;
    const assessment = (output.assessment ?? output) as Record<string, unknown>;
    if (assessment.status !== "corroborated") {
      throw new Error("基线证据尚不足：当前观测特征未达到相互佐证条件，请继续补充采集证据");
    }
    await runFunction("system.baseline.confirm", { object_id: candidate.asset_id, assessment }, undefined, state.commandProjectId);
    await reloadCommandCenter();
  } catch (error) { actionError.value = String(error); } finally { busy.value = false; }
}
</script>

<template>
  <section class="command-center command-v2">
    <template v-if="!state.commandProjectId">
      <header class="command-hero">
        <div class="command-hero-main">
          <p class="eyebrow">指挥台 · 项目之外</p>
          <h1>项目组合与接维指挥</h1>
          <p class="command-sub">指挥台负责新建项目，以及把项目数据建起来、确认下来、持续更新。按真实证据推进，不预设未知的厂商、云平台或中间件范围。</p>
        </div>
        <UiButton variant="primary" @click="showCreate = !showCreate">{{ showCreate ? "收起新建表单" : "新建项目" }}</UiButton>
      </header>
      <p v-if="actionError" class="error" role="alert">{{ actionError }}</p>
      <section v-if="showCreate" class="command-card project-create-card">
        <header class="command-card-head"><div><p class="eyebrow">新建项目</p><h2>建立接维范围</h2></div><span class="muted">创建后从 IP 种子与观测证据开始发现</span></header>
        <form class="project-create-form" @submit.prevent="submitCreate">
          <label>项目名称<input v-model="createForm.name" placeholder="例如：华东移动云接维" /></label>
          <label>项目编码<input v-model="createForm.code" placeholder="唯一编码，例如 PRJ-001" /></label>
          <label>负责人<input v-model="createForm.owner" placeholder="可选" /></label>
          <label>客户<input v-model="createForm.customer" placeholder="可选" /></label>
          <div class="action-row"><UiButton variant="primary" type="submit" :disabled="busy">{{ busy ? "创建中…" : "创建并进入接维" }}</UiButton></div>
        </form>
      </section>
      <UiEmpty v-if="state.projects.length === 0 && !showCreate" title="还没有项目" description="点击“新建项目”开始接维。指挥台始终是项目之外的入口。" />
      <section v-else-if="state.projects.length > 0" class="command-section">
        <header class="command-card-head section-head"><div><p class="eyebrow">全部项目</p><h2>{{ state.projects.length }} 个项目</h2></div><span class="muted">状态来自项目真实证据、确认与覆盖</span></header>
        <div class="project-portfolio">
          <article v-for="item in state.projects" :key="item.project.id" class="portfolio-card">
            <header><div><h3>{{ item.project.name }}</h3><code>{{ item.project.identity_key }}</code></div><span class="state-pill" :data-status="item.status">{{ labelStatus(item.status) }}</span></header>
            <p class="portfolio-owner">{{ item.project.labels?.customer || "未填写客户" }} · {{ item.project.labels?.owner || "未指定负责人" }}</p>
            <dl class="portfolio-stats">
              <div><dt>接入配置</dt><dd>{{ item.readiness.configured ? "已登记" : "待补齐" }}</dd></div>
              <div><dt>观测证据</dt><dd>{{ item.counts.evidence }}</dd></div>
              <div><dt>待确认</dt><dd>{{ item.counts.pending }}</dd></div>
              <div><dt>未匹配</dt><dd>{{ item.counts.unmatched }}</dd></div>
              <div><dt>已确认</dt><dd>{{ item.counts.confirmed }}</dd></div>
            </dl>
            <footer><UiButton variant="primary" size="sm" @click="openCommandProject(item.project.id)">打开接维</UiButton><UiButton size="sm" @click="enterWorkspace(item.project.id)">进入项目工作区</UiButton></footer>
          </article>
        </div>
      </section>
    </template>

    <template v-else>
      <header class="command-hero detail-hero">
        <div class="command-hero-main">
          <button class="text-link back-link" @click="closeCommandProject">← 全部项目</button>
          <p class="eyebrow">指挥台 · 项目接维</p>
          <h1>{{ state.landing?.project.name || "加载中…" }}</h1>
          <p class="command-sub">项目数据基础的发现、确认与更新；日常项目内变更作业不在这里。</p>
        </div>
        <div class="command-status">
          <span v-if="state.landing" class="state-pill" :data-status="state.landing.status">{{ labelStatus(state.landing.status) }}</span>
          <UiButton variant="primary" @click="enterWorkspace(state.commandProjectId)">进入项目工作区</UiButton>
        </div>
      </header>
      <p v-if="actionError" class="error" role="alert">{{ actionError }}</p>

      <div v-if="state.landing" class="command-grid command-focus">
        <section class="next-action" :data-stage="state.landing.status">
          <p class="eyebrow">下一步</p>
          <h2>{{ nextAction?.title }}</h2>
          <p class="next-action-summary">{{ nextAction?.summary }}</p>
          <div class="action-row"><UiButton variant="primary" @click="nextAction?.action()">{{ nextAction?.cta }}</UiButton><UiButton :disabled="busy" @click="rematch">{{ busy ? "处理中…" : "重新匹配并更新" }}</UiButton></div>
        </section>
        <section class="readiness-card">
          <header class="command-card-head"><div><p class="eyebrow">真实计数</p><h2>证据与落地范围</h2></div></header>
          <dl class="landing-counts">
            <div><dt>观测证据</dt><dd>{{ state.landing.counts.evidence }}</dd></div>
            <div><dt>待确认候选</dt><dd>{{ state.landing.counts.pending }}</dd></div>
            <div><dt>未匹配</dt><dd>{{ state.landing.counts.unmatched }}</dd></div>
            <div><dt>已确认对象</dt><dd>{{ state.landing.counts.confirmed }}</dd></div>
            <div><dt>已驳回</dt><dd>{{ state.landing.counts.rejected }}</dd></div>
          </dl>
          <p class="ui-hint">完成度只按已确认范围计算；待确认和未匹配不折算为完成。</p>
        </section>
      </div>

      <div v-if="state.landing" class="command-grid command-secondary">
        <section id="landing-config" class="command-card">
          <header class="command-card-head"><div><p class="eyebrow">接入配置</p><h2>凭据引用与目标种子</h2></div><span class="muted">凭据 {{ state.landing.readiness.credentials }} · 目标 {{ state.landing.readiness.targets }}</span></header>
          <p class="ui-hint">只保存引用，不保存明文；目标种子用于范围与后续采集。</p>
          <form class="inline-config-form" @submit.prevent="addCredential">
            <input v-model="credentialForm.name" placeholder="凭据名称" aria-label="凭据名称" />
            <input v-model="credentialForm.kind" placeholder="类型，如 ssh" aria-label="凭据类型" />
            <input v-model="credentialForm.secret_ref" placeholder="引用 env:// / vault:// / secret:// / ref://" aria-label="凭据引用" />
            <UiButton size="sm" type="submit" :disabled="busy">登记凭据</UiButton>
          </form>
          <form class="inline-config-form" @submit.prevent="addTarget">
            <input v-model="targetForm.address" placeholder="目标地址、网段或标识" aria-label="目标地址" />
            <input v-model="targetForm.kind" placeholder="目标类型" aria-label="目标类型" />
            <UiButton size="sm" type="submit" :disabled="busy">登记目标</UiButton>
          </form>
        </section>
        <section class="command-card">
          <header class="command-card-head"><div><p class="eyebrow">覆盖与更新</p><h2>按声明对象类型逐域落地</h2></div></header>
          <div v-if="state.landing.domains.length" class="domain-list">
            <article v-for="domain in state.landing.domains" :key="domain.object_type" class="domain-row" :data-status="domain.status">
              <div><strong>{{ domain.title }}</strong><code>{{ domain.object_type }}</code></div>
              <span>{{ domainSummary(domain) }}</span>
            </article>
          </div>
          <p v-else class="ui-hint">尚无已确认对象。确认候选后会按对象类型显示逐域落地、基线与新鲜度。</p>
        </section>
      </div>

      <section v-if="state.landing" id="landing-actions" class="command-section">
        <header class="command-card-head section-head"><div><p class="eyebrow">接维编排 · 声明投影</p><h2>按 action_scope 可用的项目基础动作</h2></div><span class="muted">{{ onboardingActions.length }} 条 onboarding 声明</span></header>
        <p v-if="onboardingActions.length === 0" class="ui-hint">当前没有声明为 onboarding 的编排；新增声明后无需改前端即可出现在这里。</p>
        <div v-else class="orchestration-cards">
          <button v-for="item in onboardingActions" :key="item.id" class="orchestration-card" :class="{ active: selectedOnboardingId === item.id }" @click="openOnboardingAction(item.id)">
            <span class="card-top"><strong>{{ item.title }}</strong><span class="tag">{{ item.category_title }}</span></span>
            <code class="card-id">{{ item.id }}</code>
            <span class="card-steps">{{ item.description || item.steps.map((step) => step.title).join(" → ") }}</span>
            <span class="card-meta"><span class="meta-chip">{{ item.steps.length }} 步</span><span class="meta-chip">需填 {{ onboardingInputCount(item) }} 项</span><span class="meta-chip">onboarding</span></span>
            <small>{{ selectedOnboardingId === item.id ? "运行面板已展开" : "打开运行面板" }}</small>
          </button>
        </div>
        <div v-if="selectedOnboarding" id="landing-action-run" class="onboarding-action-panel">
          <WorkflowRunPanel
            :key="selectedOnboarding.id"
            :orchestration="selectedOnboarding"
            :project-id="state.commandProjectId"
            :project-name="state.landing?.project.name"
            embedded
            @finished="reloadCommandCenter"
          />
        </div>
      </section>

      <section v-if="state.landing" id="landing-evidence" class="command-section">
        <header class="command-card-head section-head"><div><p class="eyebrow">证据输入</p><h2>只填已知信息，未知留给发现与匹配</h2></div><span class="muted">{{ state.evidence.length }} 条观测证据</span></header>
        <form class="evidence-form" @submit.prevent="submitEvidence">
          <label class="wide">IP 或地址（每行/逗号分隔）<textarea v-model="evidenceForm.addresses" rows="2" placeholder="10.0.0.1, 10.0.0.2&#10;只填 IP 时作为种子证据，不会猜对象类型" /></label>
          <label>观测信号<input v-model="evidenceForm.signals" placeholder="可选：bmc, ssh, mysql；来自采集/分析结果" /></label>
          <label>来源<input v-model="evidenceForm.source" placeholder="可选：seed / passive-scan / cmdb" /></label>
          <div class="action-row wide"><UiButton variant="primary" type="submit" :disabled="busy">{{ busy ? "登记中…" : "登记证据并重新匹配" }}</UiButton></div>
        </form>
        <div v-if="state.evidence.length" class="evidence-list">
          <article v-for="item in state.evidence.slice(-8).reverse()" :key="item.id" class="evidence-row">
            <code>{{ item.address }}</code><span class="tag">{{ item.source }}</span>
            <span class="signal-list"><span v-for="signal in item.signals" :key="signal" class="meta-chip">{{ signal }}</span><em v-if="!item.signals.length">仅种子 · 未推断信号</em></span>
            <small>{{ formatTime(item.observed_at) }}</small>
          </article>
        </div>
        <p v-else class="ui-hint">还没有证据。录入已知 IP 后点击登记，再根据需要补充观测信号。</p>
      </section>

      <section v-if="state.landing" id="landing-candidates" class="command-section">
        <header class="command-card-head section-head"><div><p class="eyebrow">发现与确认</p><h2>候选、未匹配与已确认对象</h2></div><span class="muted">匹配规则只来自已启用模块、子模块与孙模块声明</span></header>
        <div class="candidate-columns">
          <section class="candidate-column">
            <h3>待确认 <span>{{ pending.length }}</span></h3>
            <p v-if="pending.length === 0" class="ui-hint">没有待确认候选。</p>
            <article v-for="item in pending" :key="item.id" class="candidate-card">
              <header><strong>{{ item.address }}</strong><span class="state-pill" :data-status="item.state">{{ labelState(item.state) }}</span></header>
              <p class="candidate-evidence">最新信号：<template v-if="item.signals.length"><code v-for="signal in item.signals" :key="signal">{{ signal }} </code></template><template v-else>无（仅种子）</template></p>
              <div class="match-list"><button v-for="match in item.matches" :key="match.object_type" class="match-option" :class="{ active: choices[item.id] === match.object_type }" @click="choices[item.id] = match.object_type"><strong>{{ match.display_name }}</strong><small>{{ match.object_type }} · {{ match.module_id }} · 命中 {{ match.matched_signals.join("、") }}</small></button></div>
              <div class="action-row"><UiButton variant="primary" size="sm" :disabled="busy" @click="decide(item, 'confirmed')">确认 {{ choiceLabel(item) }}</UiButton><UiButton size="sm" :disabled="busy" @click="decide(item, 'rejected')">驳回</UiButton></div>
            </article>
          </section>
          <section class="candidate-column">
            <h3>未匹配 <span>{{ unmatched.length }}</span></h3>
            <p v-if="unmatched.length === 0" class="ui-hint">当前所有证据都已匹配到声明或已处理。</p>
            <article v-for="item in unmatched" :key="item.id" class="candidate-card unmatched">
              <header><strong>{{ item.address }}</strong><span class="state-pill" :data-status="item.state">{{ labelState(item.state) }}</span></header>
              <p class="candidate-evidence">最新信号：<template v-if="item.signals.length"><code v-for="signal in item.signals" :key="signal">{{ signal }} </code></template><template v-else>无（仅 IP 种子）</template></p>
              <p class="ui-hint">没有命中已启用声明；保留为未知项，不计入完成度。新模块声明启用后重新匹配即可出现候选。</p>
              <div class="action-row"><UiButton size="sm" :disabled="busy" @click="decide(item, 'rejected')">驳回该观测</UiButton></div>
            </article>
          </section>
          <section class="candidate-column">
            <h3>已确认范围 <span>{{ confirmed.length }}</span></h3>
            <p v-if="confirmed.length === 0" class="ui-hint">尚未确认任何对象。只有确认后的对象才进入落地覆盖。</p>
            <article v-for="item in confirmed" :key="item.id" class="candidate-card confirmed" :data-state="item.state">
              <header><strong>{{ item.address }}</strong><span class="state-pill" :data-status="item.state">{{ labelState(item.state) }}</span></header>
              <p><strong>{{ item.title || item.object_type }}</strong> <code>{{ item.object_type }}</code></p>
              <p class="candidate-evidence">证据 {{ item.evidence_count }} 条 · 最近观测 {{ formatTime(item.last_observed_at) }}</p>
              <p v-if="item.state === 'drifted'" class="ui-hint">最新观测信号已不再命中已确认类型，保留人工确认并标记漂移。</p>
              <p v-if="item.state === 'stale'" class="ui-hint">最近观测超过 24 小时，需要重新采集更新。</p>
              <div v-if="item.state === 'landed'" class="action-row"><UiButton variant="primary" size="sm" :disabled="busy" @click="confirmBaseline(item)">确认服务基线</UiButton></div>
            </article>
            <p v-if="rejected.length" class="ui-hint">另有 {{ rejected.length }} 项已驳回，不作为落地范围。</p>
          </section>
        </div>
      </section>

      <section v-if="state.landing" class="command-card command-recent">
        <header class="command-card-head"><div><p class="eyebrow">接维活动</p><h2>本项目执行记录</h2></div><span class="muted">{{ state.commandExecutions.length }} 条</span></header>
        <ul v-if="state.commandExecutions.length" class="command-list">
          <li v-for="item in state.commandExecutions.slice(0, 8)" :key="item.id"><span class="command-list-main"><strong>{{ item.title }}</strong><small>{{ item.type }} · {{ formatTime(item.created_at) }} · {{ item.output_summary || "—" }}</small></span><UiStatus :status="item.status" /></li>
        </ul>
        <p v-else class="ui-hint">暂无活动。登记证据、重新匹配或确认候选后会留下项目执行记录。</p>
      </section>
    </template>
  </section>
</template>