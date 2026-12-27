<script setup lang="ts">
import { computed, nextTick, reactive, ref, watch } from "vue";
import { addEvidence, createProject, refreshLanding, runFunction, updateCandidate } from "../lib/api";
import { closeCommandProject, enterWorkspace, openCommandProject, reloadCommandCenter, state } from "../lib/store";
import AccessConfigPanel from "./AccessConfigPanel.vue";
import UiButton from "../ui/UiButton.vue";
import UiEmpty from "../ui/UiEmpty.vue";
import UiStatus from "../ui/UiStatus.vue";

const statusLabels: Record<string, string> = {
  initialization: "待配置", seeding: "待采集证据", discovering: "发现与确认中", landing: "落地确认中", updating: "需更新", landed: "已落地"
};
const stateLabels: Record<string, string> = {
  candidate: "待确认", unmatched: "未匹配", confirmed: "基线已确认", rejected: "已驳回", landed: "待确认基线", stale: "观测过期", drifted: "证据漂移", missing: "对象缺失"
};
const createForm = reactive({ name: "", code: "", owner: "", customer: "" });
const showCreate = ref(false);
const evidenceForm = reactive({ addresses: "", signals: "" });
const choices = reactive<Record<string, string>>({});
const actionError = ref("");
const busy = ref(false);

type SecondaryTab = "discover" | "records";
const secondaryTab = ref<SecondaryTab>("discover");
let lastSecondaryProject = "";

const pending = computed(() => state.candidates.filter((item) => item.status === "candidate"));
const unmatched = computed(() => state.candidates.filter((item) => item.status === "unmatched"));
const confirmed = computed(() => state.candidates.filter((item) => item.status === "confirmed"));
const rejected = computed(() => state.candidates.filter((item) => item.status === "rejected"));
const batchConfirmable = computed(() => confirmed.value.filter((item) => item.state === "landed"));
const secondaryTabs = computed<Array<{ id: SecondaryTab; label: string; badge: number }>>(() => [
  { id: "discover", label: "发现与确认", badge: (state.landing?.counts.pending ?? 0) + (state.landing?.counts.unmatched ?? 0) },
  { id: "records", label: "覆盖与记录", badge: state.landing?.domains.length ?? 0 }
]);

function labelStatus(value: string): string { return statusLabels[value] ?? value; }
function labelState(value: string): string { return stateLabels[value] ?? value; }
function candidateChoice(item: { id: string; object_type?: string; matches: Array<{ object_type: string }> }): string {
  return choices[item.id] || item.object_type || item.matches[0]?.object_type || "";
}
function choiceLabel(item: { id: string; object_type?: string; matches: Array<{ object_type: string; display_name: string }> }): string {
  const chosen = candidateChoice(item);
  return item.matches.find((match) => match.object_type === chosen)?.display_name ?? chosen ?? "对象";
}
function formatTime(value?: string | null): string {
  if (!value || value.startsWith("0001-01-01")) return "—";
  const date = new Date(value);
  return Number.isNaN(date.getTime()) ? value : date.toLocaleString();
}
function parseTokens(raw: string): string[] { return raw.split(/[\s,;，；|｜、]+/).map((item) => item.trim()).filter(Boolean); }
function domainSummary(domain: { confirmed: number; landed: number; stale: number; drifted: number; missing: number }): string {
  const parts: string[] = [];
  if (domain.confirmed) parts.push("已确认基线 " + domain.confirmed);
  if (domain.landed) parts.push("待确认基线 " + domain.landed);
  if (domain.stale) parts.push("过期 " + domain.stale);
  if (domain.drifted) parts.push("漂移 " + domain.drifted);
  if (domain.missing) parts.push("缺失 " + domain.missing);
  return parts.join(" · ") || "—";
}

function focusPanel(id: string, secondary?: SecondaryTab): void {
  if (secondary) secondaryTab.value = secondary;
  void nextTick(() => document.getElementById(id)?.focus({ preventScroll: false }));
}
function selectSecondary(tab: SecondaryTab): void { secondaryTab.value = tab; }
function focusSecondaryTab(tab: SecondaryTab): void {
  selectSecondary(tab);
  void nextTick(() => document.getElementById("secondary-tab-" + tab)?.focus());
}
function moveSecondary(delta: number): void {
  const index = secondaryTabs.value.findIndex((tab) => tab.id === secondaryTab.value);
  const total = secondaryTabs.value.length;
  focusSecondaryTab(secondaryTabs.value[(index + delta + total) % total].id);
}

const nextAction = computed(() => {
  const landing = state.landing;
  if (!landing) return null;
  if (landing.status === "initialization") {
    const missing: string[] = [];
    if (!landing.readiness.credentials) missing.push("凭据");
    if (!landing.readiness.targets) missing.push("网段");
    const targetId = !landing.readiness.credentials ? "workbench-credentials" : "workbench-ranges";
    const summary = landing.readiness.configured
      ? "接入配置已保存，但还需要核对凭据绑定或运行条件。"
      : "尚未完成：" + missing.join("、") + " 或显式绑定。在下方先保存目标侧接入配置。";
    return { title: "完成接入配置", summary, cta: "填写接入配置", action: () => focusPanel(targetId) };
  }
  if (landing.status === "seeding") return { title: "启动一次性接入采集", summary: "接入配置已保存；由模块声明生成计划，一次启动并发采集。", cta: "查看接入运行", action: () => focusPanel("workbench-run") };
  if (landing.status === "discovering") {
    if (landing.counts.pending > 0) return { title: "核对并确认候选", summary: "有 " + landing.counts.pending + " 个候选匹配到声明信号，确认后才进入实际落地范围。", cta: "查看候选", action: () => focusPanel("secondary-panel-discover", "discover") };
    if (landing.counts.unmatched > 0) return { title: "处理未匹配观测", summary: "有 " + landing.counts.unmatched + " 项证据没有命中任何已启用模块的匹配声明；不会被当作已落地。", cta: "查看未匹配项", action: () => focusPanel("secondary-panel-discover", "discover") };
    return { title: "补齐落地范围", summary: "目前没有已确认对象，继续采集证据或确认候选。", cta: "查看发现与确认", action: () => focusPanel("secondary-panel-discover", "discover") };
  }
  if (landing.status === "landing") return { title: "确认服务基线", summary: "已确认对象已落为项目资源，仍有待确认基线的对象。逐项或批量确认后才会进入已落地。", cta: "查看待确认基线", action: () => focusPanel("secondary-panel-discover", "discover") };
  if (landing.status === "updating") return { title: "处理漂移、过期或缺口", summary: "已确认范围出现需要更新的对象：重新采集证据、核对漂移或处理缺失对象。", cta: "查看异常项", action: () => focusPanel("secondary-panel-discover", "discover") };
  return { title: "已确认范围已落地", summary: "当前未见待确认、未匹配、过期、漂移或缺失项。新证据和新模块仍可能继续扩展范围。", cta: "进入项目工作区", action: () => void enterWorkspace(landing.project.id) };
});

watch(
  () => [state.commandProjectId, state.landing?.status] as const,
  ([projectId, status]) => {
    if (!projectId) { lastSecondaryProject = ""; return; }
    if (projectId !== lastSecondaryProject) {
      lastSecondaryProject = projectId;
      secondaryTab.value = status === "landed" ? "records" : "discover";
    }
  },
  { immediate: true }
);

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

async function submitEvidence(): Promise<void> {
  const pid = state.commandProjectId;
  const addresses = parseTokens(evidenceForm.addresses);
  if (addresses.length === 0) { actionError.value = "至少输入一个 IP 或地址"; return; }
  const signals = parseTokens(evidenceForm.signals);
  busy.value = true; actionError.value = "";
  try {
    for (const address of addresses) await addEvidence(pid, { address, signals });
    await refreshLanding(pid);
    evidenceForm.addresses = ""; evidenceForm.signals = "";
    await reloadCommandCenter();
  } catch (error) { actionError.value = String(error); } finally { busy.value = false; }
}

async function rematch(): Promise<void> {
  busy.value = true;
  try { await refreshLanding(state.commandProjectId); await reloadCommandCenter(); } catch (error) { actionError.value = String(error); } finally { busy.value = false; }
}

async function decide(candidate: { id: string; object_type?: string; matches: Array<{ object_type: string }> }, status: "confirmed" | "rejected"): Promise<void> {
  busy.value = true;
  try {
    const chosen = status === "confirmed" ? candidateChoice(candidate) : undefined;
    await updateCandidate(candidate.id, state.commandProjectId, status, chosen);
    await reloadCommandCenter();
  } catch (error) { actionError.value = String(error); } finally { busy.value = false; }
}

async function confirmOneBaseline(candidate: { asset_id?: string; id: string; address: string; signals: string[] }): Promise<void> {
  if (!candidate.asset_id) return;
  const observed = Object.fromEntries(candidate.signals.map((signal) => [signal, true]));
  const evaluated = await runFunction("system.baseline.evaluate", { object_id: candidate.asset_id, identity_anchor: candidate.address, observed, expected: {} }, undefined, state.commandProjectId);
  const output = (evaluated.output ?? {}) as Record<string, unknown>;
  const assessment = (output.assessment ?? output) as Record<string, unknown>;
  if (assessment.status !== "corroborated") throw new Error("基线证据尚不足：当前观测特征未达到相互佐证条件，请继续补充采集证据");
  await runFunction("system.baseline.confirm", { object_id: candidate.asset_id, assessment }, undefined, state.commandProjectId);
}
async function confirmBaseline(candidate: { asset_id?: string; id: string; address: string; signals: string[] }): Promise<void> {
  busy.value = true;
  try { await confirmOneBaseline(candidate); await reloadCommandCenter(); }
  catch (error) { actionError.value = String(error); } finally { busy.value = false; }
}
async function confirmAllBaselines(): Promise<void> {
  busy.value = true; actionError.value = "";
  try {
    for (const candidate of batchConfirmable.value) await confirmOneBaseline(candidate);
    await reloadCommandCenter();
  } catch (error) { actionError.value = String(error); await reloadCommandCenter(); } finally { busy.value = false; }
}
</script>

<template>
  <section class="command-center command-v2" :class="{ 'is-detail': Boolean(state.commandProjectId) }">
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
        <header class="command-card-head"><div><p class="eyebrow">新建项目</p><h2>建立接维范围</h2></div><span class="muted">创建后从目标侧接入配置开始发现</span></header>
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
              <div><dt>接入配置</dt><dd>{{ item.readiness.configured ? "已就绪" : "待补齐" }}</dd></div>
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
        </div>
        <div class="command-status">
          <span v-if="state.landing" class="state-pill" :data-status="state.landing.status">{{ labelStatus(state.landing.status) }}</span>
          <UiButton variant="primary" @click="enterWorkspace(state.commandProjectId)">进入项目工作区</UiButton>
        </div>
      </header>
      <p v-if="actionError" class="error detail-error" role="alert">{{ actionError }}</p>

      <div v-if="state.landing" class="detail-body">
        <div class="command-grid command-focus compact-focus">
          <section class="next-action" :data-stage="state.landing.status">
            <div class="next-action-main">
              <div><p class="eyebrow">下一步</p><h2>{{ nextAction?.title }}</h2><p class="next-action-summary">{{ nextAction?.summary }}</p></div>
              <div class="action-row"><UiButton variant="primary" size="sm" @click="nextAction?.action()">{{ nextAction?.cta }}</UiButton><UiButton size="sm" :disabled="busy" @click="rematch">{{ busy ? "处理中…" : "重新匹配并更新" }}</UiButton></div>
            </div>
          </section>
          <section class="readiness-card compact-readiness">
            <div class="readiness-inline"><p class="eyebrow">证据与落地范围</p><p class="ui-hint">完成度只按已确认范围计算；待确认和未匹配不折算为完成。</p></div>
            <dl class="landing-counts">
              <div><dt>证据</dt><dd>{{ state.landing.counts.evidence }}</dd></div>
              <div><dt>待确认</dt><dd>{{ state.landing.counts.pending }}</dd></div>
              <div><dt>未匹配</dt><dd>{{ state.landing.counts.unmatched }}</dd></div>
              <div><dt>已确认</dt><dd>{{ state.landing.counts.confirmed }}</dd></div>
              <div><dt>已驳回</dt><dd>{{ state.landing.counts.rejected }}</dd></div>
            </dl>
          </section>
        </div>

        <AccessConfigPanel :project-id="state.commandProjectId" />

        <section class="secondary-context" aria-label="发现与记录">
          <header class="secondary-head">
            <div class="secondary-tabs" role="tablist" aria-label="接维次级上下文">
              <button
                v-for="tab in secondaryTabs"
                :id="'secondary-tab-' + tab.id"
                :key="tab.id"
                type="button"
                role="tab"
                class="secondary-tab"
                :class="{ active: secondaryTab === tab.id }"
                :aria-selected="secondaryTab === tab.id"
                :aria-controls="'secondary-panel-' + tab.id"
                :tabindex="secondaryTab === tab.id ? 0 : -1"
                @click="selectSecondary(tab.id)"
                @keydown.right.prevent="moveSecondary(1)"
                @keydown.left.prevent="moveSecondary(-1)"
                @keydown.home.prevent="focusSecondaryTab('discover')"
                @keydown.end.prevent="focusSecondaryTab('records')"
              >
                <span>{{ tab.label }}</span><span class="secondary-badge">{{ tab.badge }}</span>
              </button>
            </div>
            <span class="muted secondary-hint">凭据、网段、接入运行始终同屏；这里查看确认与落地结果</span>
          </header>

          <div v-show="secondaryTab === 'discover'" id="secondary-panel-discover" class="secondary-body" role="tabpanel" aria-labelledby="secondary-tab-discover" tabindex="-1">
            <section id="landing-evidence" class="secondary-section">
              <header class="secondary-section-head"><strong>证据登记</strong><span class="muted">{{ state.evidence.length }} 条证据 · 来源由后端按模块关联自动写入</span></header>
              <form class="evidence-form compact-evidence" @submit.prevent="submitEvidence">
                <label class="wide">IP 或地址<textarea v-model="evidenceForm.addresses" rows="2" placeholder="10.0.0.1, 10.0.0.2（可混用空格、逗号、顿号、换行与 |；仅 IP 作为种子）" /></label>
                <label>观测信号<input v-model="evidenceForm.signals" placeholder="可选：bmc, ssh, mysql" /></label>
                <div class="action-row"><UiButton variant="primary" size="sm" type="submit" :disabled="busy">{{ busy ? "登记中…" : "登记证据并重新匹配" }}</UiButton></div>
              </form>
              <div v-if="state.evidence.length" class="evidence-list compact-evidence-list">
                <article v-for="item in state.evidence.slice(-8).reverse()" :key="item.id" class="evidence-row">
                  <code>{{ item.address }}</code><span class="tag">{{ item.source }}</span>
                  <span class="signal-list"><span v-for="signal in item.signals" :key="signal" class="meta-chip">{{ signal }}</span><em v-if="!item.signals.length">仅种子</em></span>
                  <small>{{ formatTime(item.observed_at) }}</small>
                </article>
              </div>
              <p v-else class="ui-hint">尚无证据。录入已知 IP 后登记，再按需补充采集得到的观测信号。</p>
            </section>
            <section id="landing-candidates" class="secondary-section">
              <header class="secondary-section-head"><strong>候选、未匹配与已确认对象</strong><span class="muted">匹配规则来自已启用模块树声明</span></header>
              <div class="candidate-columns compact-candidates">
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
                  <div v-if="batchConfirmable.length" class="action-row"><UiButton size="sm" :disabled="busy" @click="confirmAllBaselines">批量确认基线（{{ batchConfirmable.length }}）</UiButton></div>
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
          </div>

          <div v-show="secondaryTab === 'records'" id="secondary-panel-records" class="secondary-body records-body" role="tabpanel" aria-labelledby="secondary-tab-records" tabindex="-1">
            <section class="records-card">
              <header class="secondary-section-head"><strong>逐域落地覆盖与更新</strong><span class="muted">{{ state.landing.domains.length }} 个声明对象类型</span></header>
              <div v-if="state.landing.domains.length" class="domain-list compact-domains">
                <article v-for="domain in state.landing.domains" :key="domain.object_type" class="domain-row" :data-status="domain.status">
                  <div><strong>{{ domain.title }}</strong><code>{{ domain.object_type }}</code></div>
                  <span>{{ domainSummary(domain) }}</span>
                </article>
              </div>
              <p v-else class="ui-hint">尚无已确认对象。确认候选后会按对象类型显示逐域落地、基线与新鲜度。</p>
            </section>
            <section class="records-card command-recent">
              <header class="secondary-section-head"><strong>本项目执行记录</strong><span class="muted">{{ state.commandExecutions.length }} 条</span></header>
              <ul v-if="state.commandExecutions.length" class="command-list compact-records">
                <li v-for="item in state.commandExecutions.slice(0, 8)" :key="item.id"><span class="command-list-main"><strong>{{ item.title }}</strong><small>{{ item.type }} · {{ formatTime(item.created_at) }} · {{ item.output_summary || "—" }}</small></span><UiStatus :status="item.status" /></li>
              </ul>
              <p v-else class="ui-hint">暂无活动。保存配置、登记证据、接入执行或确认候选后会留下项目执行记录。</p>
            </section>
          </div>
        </section>
      </div>
    </template>
  </section>
</template>

<style scoped>
.command-center { gap: var(--panel-gap); }
.command-v2.is-detail { height: 100%; min-height: 0; overflow: hidden; display: flex; flex-direction: column; gap: var(--space-2); }
.detail-hero { flex: 0 0 auto; align-items: center; padding: 0; gap: var(--space-3); }
.detail-hero h1 { margin: var(--space-0-5) 0 0; font-size: var(--text-xl); line-height: var(--leading-tight); }
.detail-hero .back-link { margin-bottom: 0; font-size: var(--text-xs); }
.detail-error { flex: 0 0 auto; margin: 0; padding: var(--space-1) var(--space-2); font-size: var(--text-sm); }
.detail-body { flex: 1 1 auto; min-height: 0; display: grid; grid-template-rows: auto minmax(0, 2fr) minmax(140px, .65fr); gap: var(--panel-gap); }
.compact-focus { grid-template-columns: minmax(0, 1.18fr) minmax(0, .82fr) !important; gap: var(--panel-gap); align-items: stretch; }
.next-action { padding: var(--space-2) var(--space-3); border-radius: var(--radius); gap: 0; border-top-width: 2px; }
.next-action-main { display: flex; align-items: center; justify-content: space-between; gap: var(--space-3); flex-wrap: wrap; min-width: 0; }
.next-action-main > div:first-child { min-width: 0; flex: 1 1 300px; }
.next-action h2 { margin: var(--space-0-5) 0 var(--space-0-5); font-size: var(--text-lg); line-height: var(--leading-tight); }
.next-action-summary { margin: 0; font-size: var(--text-sm); line-height: var(--leading-normal); max-width: none; }
.next-action .action-row { margin-top: 0; flex: 0 0 auto; gap: var(--space-1); }
.compact-readiness { padding: var(--space-2) var(--space-3); display: grid; grid-template-columns: minmax(0, .72fr) minmax(0, 1.28fr); gap: var(--space-2); align-items: center; }
.readiness-inline { display: grid; gap: var(--space-0-5); min-width: 0; }
.readiness-inline .ui-hint { margin: 0; font-size: var(--text-2xs); line-height: var(--leading-normal); }
.compact-readiness .landing-counts { margin: 0; gap: var(--space-1); }
.compact-readiness .landing-counts > div { padding: var(--space-1) var(--space-1-5); }
.compact-readiness .landing-counts dt { font-size: var(--text-2xs); }
.compact-readiness .landing-counts dd { font-size: var(--text-md); margin-top: 0; }
.secondary-context { min-height: 0; display: flex; flex-direction: column; border: 1px solid var(--line); border-radius: var(--radius); background: var(--surface); overflow: hidden; }
.secondary-head { flex: 0 0 auto; display: flex; align-items: center; justify-content: space-between; gap: var(--space-3); padding: 0 var(--space-3); border-bottom: 1px solid var(--line-soft); min-height: 34px; }
.secondary-tabs { display: flex; align-items: center; gap: var(--space-0-5); align-self: stretch; }
.secondary-tab { display: inline-flex; align-items: center; gap: var(--space-1-5); border: 0; border-bottom: 2px solid transparent; background: transparent; color: var(--ink-soft); padding: 0 var(--space-2); font: inherit; font-size: var(--text-sm); font-weight: var(--weight-semibold); cursor: pointer; white-space: nowrap; }
.secondary-tab.active { color: var(--ink); border-bottom-color: var(--cyan-solid); }
.secondary-tab:focus-visible { outline: 2px solid var(--cyan-solid); outline-offset: -2px; }
.secondary-badge { min-width: 18px; padding: 0 var(--space-1-5); border-radius: var(--radius-pill); background: var(--line-soft); color: var(--ink-soft); font-size: var(--text-2xs); text-align: center; }
.secondary-tab.active .secondary-badge { background: var(--cyan); color: var(--cyan-ink); }
.secondary-hint { font-size: var(--text-2xs); overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.secondary-body { flex: 1 1 auto; min-height: 0; overflow: auto; overscroll-behavior: contain; padding: var(--space-2) var(--space-3); display: grid; gap: var(--space-3); align-content: start; }
.secondary-body:focus { outline: none; }
.secondary-body:focus-visible { outline: 2px solid var(--cyan-solid); outline-offset: -2px; }
.secondary-section { display: grid; gap: var(--space-2); min-width: 0; }
.secondary-section + .secondary-section { border-top: 1px solid var(--line-soft); padding-top: var(--space-2); }
.secondary-section-head { display: flex; align-items: baseline; justify-content: space-between; gap: var(--space-2); flex-wrap: wrap; }
.secondary-section-head strong { font-size: var(--text-md); }
.secondary-section-head .muted { font-size: var(--text-xs); }
.compact-evidence { display: grid; grid-template-columns: minmax(220px, 1.4fr) minmax(180px, 1fr) auto; gap: var(--space-2); align-items: end; margin: 0; }
.compact-evidence label { display: grid; gap: var(--space-0-5); font-size: var(--text-xs); color: var(--ink-soft); }
.compact-evidence label.wide { min-width: 0; }
.compact-evidence textarea { margin-top: 0; }
.compact-evidence .action-row { margin-top: 0; }
.compact-evidence-list { display: grid; gap: var(--space-1); }
.compact-candidates { gap: var(--space-3); align-items: start; }
.compact-candidates h3 { margin-top: 0; font-size: var(--text-base); }
.compact-candidates .candidate-card { padding: var(--space-2); }
.records-body { grid-template-columns: repeat(2, minmax(0, 1fr)); align-items: start; }
.records-card { border: 1px solid var(--line-soft); border-radius: var(--radius-sm); padding: var(--space-2); display: grid; gap: var(--space-2); min-width: 0; }
.compact-domains { max-height: none; }
.compact-records { margin-top: 0; }
@media (max-width: 1100px) {
  .secondary-hint { display: none; }
  .compact-readiness { grid-template-columns: minmax(0, .6fr) minmax(0, 1.4fr); }
  .compact-evidence { grid-template-columns: minmax(0, 1.2fr) minmax(0, 1fr); }
  .compact-evidence .action-row { grid-column: 1 / -1; }
}
</style>