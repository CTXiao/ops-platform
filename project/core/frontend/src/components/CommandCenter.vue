<script setup lang="ts">
import { computed, nextTick, reactive, ref, watch } from "vue";
import { addEvidence, createProject, exportProjectTransfer, importProjectTransfer, ProjectTransferConflictError, refreshLanding, runFunction, updateCandidate } from "../lib/api";
import type { ProjectTransferConflict } from "../lib/api";
import { closeCommandProject, enterWorkspace, openCommandProject, reloadCommandCenter, state } from "../lib/store";
import AccessConfigPanel from "./AccessConfigPanel.vue";
import PageHeader from "./PageHeader.vue";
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
const transfer = reactive<{ mode: "" | "export" | "import"; projectId: string; projectName: string; passphrase: string; file: File | null; busy: boolean; error: string; conflict: ProjectTransferConflict | null; fileInputKey: number }>({ mode: "", projectId: "", projectName: "", passphrase: "", file: null, busy: false, error: "", conflict: null, fileInputKey: 0 });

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
      ? "配置已保存，请核对凭据绑定与运行条件。"
      : "尚未完成：" + missing.join("、") + " 或显式绑定。请在下方保存接入配置。";
    return { title: "完成接入配置", summary, cta: "填写接入配置", action: () => focusPanel(targetId) };
  }
  if (landing.status === "seeding") return { title: "启动一次性接入采集", summary: "接入配置已保存，可启动一次性采集。", cta: "查看接入运行", action: () => focusPanel("workbench-run") };
  if (landing.status === "discovering") {
    if (landing.counts.pending > 0) return { title: "核对并确认候选", summary: "有 " + landing.counts.pending + " 个候选待确认，确认后才进入落地范围。", cta: "查看候选", action: () => focusPanel("secondary-panel-discover", "discover") };
    if (landing.counts.unmatched > 0) return { title: "处理未匹配观测", summary: "有 " + landing.counts.unmatched + " 项未匹配，不计入落地范围。", cta: "查看未匹配项", action: () => focusPanel("secondary-panel-discover", "discover") };
    return { title: "补齐落地范围", summary: "暂无已确认对象，请继续采集或确认候选。", cta: "查看发现与确认", action: () => focusPanel("secondary-panel-discover", "discover") };
  }
  if (landing.status === "landing") return { title: "确认服务基线", summary: "已确认对象已落地，仍有待确认基线；逐项或批量确认。", cta: "查看待确认基线", action: () => focusPanel("secondary-panel-discover", "discover") };
  if (landing.status === "updating") return { title: "处理漂移、过期或缺口", summary: "已确认范围出现漂移、过期或缺失，请处理。", cta: "查看异常项", action: () => focusPanel("secondary-panel-discover", "discover") };
  return { title: "已确认范围已落地", summary: "当前没有待处理异常。", cta: "进入项目工作区", action: () => void enterWorkspace(landing.project.id) };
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

function resetTransferDialog(): void {
  transfer.mode = "";
  transfer.projectId = "";
  transfer.projectName = "";
  transfer.passphrase = "";
  transfer.file = null;
  transfer.busy = false;
  transfer.error = "";
  transfer.conflict = null;
  transfer.fileInputKey += 1;
}
function closeTransferDialog(): void {
  if (transfer.busy) return;
  resetTransferDialog();
}
function openExportDialog(projectId: string, projectName: string): void {
  resetTransferDialog();
  transfer.mode = "export";
  transfer.projectId = projectId;
  transfer.projectName = projectName;
  void nextTick(() => document.getElementById("transfer-passphrase")?.focus());
}
function openImportDialog(): void {
  resetTransferDialog();
  transfer.mode = "import";
  void nextTick(() => document.getElementById("transfer-passphrase")?.focus());
}
function onTransferFile(event: Event): void {
  const files = (event.target as HTMLInputElement).files;
  transfer.file = files && files.length ? files[0] : null;
  transfer.error = "";
  transfer.conflict = null;
}
async function submitExport(): Promise<void> {
  if (!transfer.passphrase.trim()) { transfer.error = "请输入迁移口令"; return; }
  transfer.busy = true; transfer.error = "";
  try {
    const result = await exportProjectTransfer(transfer.projectId, transfer.passphrase);
    const url = URL.createObjectURL(result.blob);
    const anchor = document.createElement("a");
    anchor.href = url;
    anchor.download = result.filename;
    document.body.appendChild(anchor);
    anchor.click();
    anchor.remove();
    URL.revokeObjectURL(url);
    resetTransferDialog();
  } catch (reason) { transfer.busy = false; transfer.error = String(reason); }
}
async function submitImport(overwrite: boolean): Promise<void> {
  if (!transfer.file) { transfer.error = "请选择迁移包文件"; return; }
  if (!transfer.passphrase.trim()) { transfer.error = "请输入迁移口令"; return; }
  transfer.busy = true; transfer.error = "";
  try {
    await importProjectTransfer(transfer.file, transfer.passphrase, overwrite);
    resetTransferDialog();
    await reloadCommandCenter();
  } catch (reason) {
    transfer.busy = false;
    if (reason instanceof ProjectTransferConflictError) {
      transfer.conflict = reason.conflict;
      transfer.error = "";
    } else {
      transfer.conflict = null;
      transfer.error = String(reason);
    }
  }
}
</script>

<template>
  <section class="command-center command-v2" :class="{ 'is-detail': Boolean(state.commandProjectId) }">
    <template v-if="!state.commandProjectId">
      <PageHeader title="指挥台">
        <UiButton size="sm" :disabled="busy" @click="openImportDialog">导入项目</UiButton>
        <UiButton variant="primary" @click="showCreate = !showCreate">{{ showCreate ? "收起新建表单" : "新建项目" }}</UiButton>
      </PageHeader>
      <p v-if="actionError" class="error" role="alert">{{ actionError }}</p>
      <section v-if="showCreate" class="command-card project-create-card">
        <header class="command-card-head"><div><p class="eyebrow">新建项目</p><h2>建立接维范围</h2></div></header>
        <form class="project-create-form" @submit.prevent="submitCreate">
          <label>项目名称<input v-model="createForm.name" placeholder="例如：华东移动云接维" /></label>
          <label>项目编码<input v-model="createForm.code" placeholder="唯一编码，例如 PRJ-001" /></label>
          <label>负责人<input v-model="createForm.owner" placeholder="可选" /></label>
          <label>客户<input v-model="createForm.customer" placeholder="可选" /></label>
          <div class="action-row"><UiButton variant="primary" type="submit" :disabled="busy">{{ busy ? "创建中…" : "创建并进入接维" }}</UiButton></div>
        </form>
      </section>
      <UiEmpty v-if="state.projects.length === 0 && !showCreate" title="还没有项目" />
      <section v-else-if="state.projects.length > 0" class="command-section">
        <header class="command-card-head section-head"><div><p class="eyebrow">全部项目</p><h2>{{ state.projects.length }} 个项目</h2></div></header>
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
            <footer><UiButton variant="primary" size="sm" @click="openCommandProject(item.project.id)">打开接维</UiButton><UiButton size="sm" @click="enterWorkspace(item.project.id)">进入项目工作区</UiButton><UiButton size="sm" @click="openExportDialog(item.project.id, item.project.name)">导出</UiButton></footer>
          </article>
        </div>
      </section>
    </template>

    <template v-else>
      <PageHeader :title="state.landing?.project.name || '加载中…'" back-label="全部项目" @back="closeCommandProject">
        <UiButton size="sm" :disabled="busy" @click="openExportDialog(state.commandProjectId, state.landing?.project.name || '项目')">导出</UiButton>
        <span v-if="state.landing" class="state-pill" :data-status="state.landing.status">{{ labelStatus(state.landing.status) }}</span>
        <UiButton variant="primary" @click="enterWorkspace(state.commandProjectId)">进入项目工作区</UiButton>
      </PageHeader>
      <p v-if="actionError" class="error detail-error" role="alert">{{ actionError }}</p>

      <div v-if="state.landing" class="detail-body">
        <div class="command-grid command-focus compact-focus">
          <section class="next-action" :data-stage="state.landing.status">
            <div class="next-action-main">
              <div><p class="eyebrow">下一步</p><h2>{{ nextAction?.title }}</h2></div>
              <div class="action-row"><UiButton variant="primary" size="sm" @click="nextAction?.action()">{{ nextAction?.cta }}</UiButton><UiButton size="sm" :disabled="busy" @click="rematch">{{ busy ? "处理中…" : "重新匹配并更新" }}</UiButton></div>
            </div>
          </section>
          <section class="readiness-card compact-readiness">
            <div class="readiness-inline"><p class="eyebrow">证据与落地范围</p></div>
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
          </header>

          <div v-show="secondaryTab === 'discover'" id="secondary-panel-discover" class="secondary-body" role="tabpanel" aria-labelledby="secondary-tab-discover" tabindex="-1">
            <section id="landing-evidence" class="secondary-section">
              <header class="secondary-section-head"><strong>证据登记</strong><span class="muted">{{ state.evidence.length }} 条证据</span></header>
              <form class="evidence-form compact-evidence" @submit.prevent="submitEvidence">
                <label class="wide">IP 或地址<textarea v-model="evidenceForm.addresses" rows="2" placeholder="10.0.0.1, 10.0.0.2（仅 IP）" /></label>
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
              <p v-else class="ui-hint">尚无证据。</p>
            </section>
            <section id="landing-candidates" class="secondary-section">
              <header class="secondary-section-head"><strong>候选、未匹配与已确认对象</strong></header>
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
                  <p v-if="unmatched.length === 0" class="ui-hint">当前没有未匹配项。</p>
                  <article v-for="item in unmatched" :key="item.id" class="candidate-card unmatched">
                    <header><strong>{{ item.address }}</strong><span class="state-pill" :data-status="item.state">{{ labelState(item.state) }}</span></header>
                    <p class="candidate-evidence">最新信号：<template v-if="item.signals.length"><code v-for="signal in item.signals" :key="signal">{{ signal }} </code></template><template v-else>无（仅 IP 种子）</template></p>
                    <div class="action-row"><UiButton size="sm" :disabled="busy" @click="decide(item, 'rejected')">驳回该观测</UiButton></div>
                  </article>
                </section>
                <section class="candidate-column">
                  <h3>已确认范围 <span>{{ confirmed.length }}</span></h3>
                  <div v-if="batchConfirmable.length" class="action-row"><UiButton size="sm" :disabled="busy" @click="confirmAllBaselines">批量确认基线（{{ batchConfirmable.length }}）</UiButton></div>
                  <p v-if="confirmed.length === 0" class="ui-hint">尚未确认任何对象。</p>
                  <article v-for="item in confirmed" :key="item.id" class="candidate-card confirmed" :data-state="item.state">
                    <header><strong>{{ item.address }}</strong><span class="state-pill" :data-status="item.state">{{ labelState(item.state) }}</span></header>
                    <p><strong>{{ item.title || item.object_type }}</strong> <code>{{ item.object_type }}</code></p>
                    <p class="candidate-evidence">证据 {{ item.evidence_count }} 条 · 最近观测 {{ formatTime(item.last_observed_at) }}</p>
                    <div v-if="item.state === 'landed'" class="action-row"><UiButton variant="primary" size="sm" :disabled="busy" @click="confirmBaseline(item)">确认服务基线</UiButton></div>
                  </article>
                  <p v-if="rejected.length" class="ui-hint">已驳回 {{ rejected.length }} 项。</p>
                </section>
              </div>
            </section>
          </div>

          <div v-show="secondaryTab === 'records'" id="secondary-panel-records" class="secondary-body records-body" role="tabpanel" aria-labelledby="secondary-tab-records" tabindex="-1">
            <section class="records-card">
              <header class="secondary-section-head"><strong>逐域落地覆盖与更新</strong><span class="muted">{{ state.landing.domains.length }} 个对象类型</span></header>
              <div v-if="state.landing.domains.length" class="domain-list compact-domains">
                <article v-for="domain in state.landing.domains" :key="domain.object_type" class="domain-row" :data-status="domain.status">
                  <div><strong>{{ domain.title }}</strong><code>{{ domain.object_type }}</code></div>
                  <span>{{ domainSummary(domain) }}</span>
                </article>
              </div>
              <p v-else class="ui-hint">尚无已确认对象。</p>
            </section>
            <section class="records-card command-recent">
              <header class="secondary-section-head"><strong>本项目执行记录</strong><span class="muted">{{ state.commandExecutions.length }} 条</span></header>
              <ul v-if="state.commandExecutions.length" class="command-list compact-records">
                <li v-for="item in state.commandExecutions.slice(0, 8)" :key="item.id"><span class="command-list-main"><strong>{{ item.title }}</strong><small>{{ item.type }} · {{ formatTime(item.created_at) }} · {{ item.output_summary || "—" }}</small></span><UiStatus :status="item.status" /></li>
              </ul>
              <p v-else class="ui-hint">暂无活动记录。</p>
            </section>
          </div>
        </section>
      </div>
    </template>
    <Teleport to="body">
      <div v-if="transfer.mode" class="transfer-backdrop" @click.self="closeTransferDialog" @keydown.esc.stop.prevent="closeTransferDialog">
        <section class="transfer-dialog" role="dialog" aria-modal="true" aria-labelledby="transfer-dialog-title">
          <header class="transfer-head">
            <h2 id="transfer-dialog-title">{{ transfer.mode === "export" ? "导出项目" : "导入项目" }}</h2>
            <button type="button" class="transfer-close" aria-label="关闭" :disabled="transfer.busy" @click="closeTransferDialog">×</button>
          </header>
          <template v-if="transfer.mode === 'export'">
            <p class="transfer-target"><strong>{{ transfer.projectName }}</strong></p>
            <label class="transfer-field">迁移口令<input id="transfer-passphrase" v-model="transfer.passphrase" type="password" autocomplete="new-password" placeholder="至少 8 位" :disabled="transfer.busy" /></label>
            <p v-if="transfer.error" class="error" role="alert">{{ transfer.error }}</p>
            <footer class="transfer-actions"><UiButton :disabled="transfer.busy" @click="closeTransferDialog">取消</UiButton><UiButton variant="primary" :disabled="transfer.busy" @click="submitExport">{{ transfer.busy ? "导出中…" : "确认导出" }}</UiButton></footer>
          </template>
          <template v-else>
            <label class="transfer-field">迁移包<input :key="transfer.fileInputKey" type="file" accept=".opsproj,application/json" :disabled="transfer.busy" @change="onTransferFile" /></label>
            <label class="transfer-field">迁移口令<input id="transfer-passphrase" v-model="transfer.passphrase" type="password" autocomplete="new-password" placeholder="至少 8 位" :disabled="transfer.busy" /></label>
            <p v-if="transfer.error" class="error" role="alert">{{ transfer.error }}</p>
            <section v-if="transfer.conflict" class="transfer-conflict" aria-label="项目冲突">
              <p class="transfer-conflict-title">项目已存在：{{ transfer.conflict.existing.name }}（{{ transfer.conflict.existing.code }}）</p>
              <dl class="transfer-conflict-grid">
                <div><dt>现有网段 / 手工凭据 / 自动发现凭据</dt><dd>{{ transfer.conflict.existing.ranges }} / {{ transfer.conflict.existing.manual_credentials }} / {{ transfer.conflict.existing.discovered_credentials }}</dd></div>
                <div><dt>导入网段 / 手工凭据</dt><dd>{{ transfer.conflict.incoming.ranges }} / {{ transfer.conflict.incoming.manual_credentials }}</dd></div>
              </dl>
              <p class="transfer-warning">确认覆盖将替换该项目基本信息、全部网段和全部手工凭据；自动发现凭据将按冲突报告被移除，其他对象与执行记录保留。</p>
              <div class="transfer-actions"><UiButton :disabled="transfer.busy" @click="closeTransferDialog">取消</UiButton><UiButton variant="danger" :disabled="transfer.busy" @click="submitImport(true)">{{ transfer.busy ? "导入中…" : "确认覆盖" }}</UiButton></div>
            </section>
            <footer v-else class="transfer-actions"><UiButton :disabled="transfer.busy" @click="closeTransferDialog">取消</UiButton><UiButton variant="primary" :disabled="transfer.busy || !transfer.file" @click="submitImport(false)">{{ transfer.busy ? "导入中…" : "确认导入" }}</UiButton></footer>
          </template>
        </section>
      </div>
    </Teleport>
  </section>
</template>

<style scoped>
.command-center { gap: var(--panel-gap); }
.command-v2.is-detail { height: 100%; min-height: 0; overflow: hidden; display: flex; flex-direction: column; gap: var(--panel-gap); }
.detail-error { flex: 0 0 auto; margin: 0; padding: var(--space-1) var(--space-2); font-size: var(--text-sm); }
.detail-body { flex: 1 1 auto; min-height: 0; display: grid; grid-template-rows: auto minmax(0, 2fr) minmax(140px, .65fr); gap: var(--panel-gap); }
.compact-focus { grid-template-columns: minmax(0, 1.18fr) minmax(0, .82fr) !important; gap: var(--panel-gap); align-items: stretch; }
.next-action { padding: var(--space-2) var(--space-3); border-radius: var(--radius); gap: 0; border-top-width: 2px; }
.next-action-main { display: flex; align-items: center; justify-content: space-between; gap: var(--space-3); flex-wrap: wrap; min-width: 0; }
.next-action-main > div:first-child { min-width: 0; flex: 1 1 300px; }
.next-action h2 { margin: var(--space-0-5) 0 var(--space-0-5); font-size: var(--text-lg); line-height: var(--leading-tight); }
.next-action .action-row { margin-top: 0; flex: 0 0 auto; gap: var(--space-1); }
.compact-readiness { padding: var(--space-2) var(--space-3); display: grid; grid-template-columns: minmax(0, .72fr) minmax(0, 1.28fr); gap: var(--space-2); align-items: center; }
.readiness-inline { display: grid; gap: var(--space-0-5); min-width: 0; }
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
  .compact-readiness { grid-template-columns: minmax(0, .6fr) minmax(0, 1.4fr); }
  .compact-evidence { grid-template-columns: minmax(0, 1.2fr) minmax(0, 1fr); }
  .compact-evidence .action-row { grid-column: 1 / -1; }
}

.transfer-backdrop { position: fixed; inset: 0; z-index: 70; background: var(--overlay-scrim); display: flex; align-items: center; justify-content: center; padding: var(--space-4); }
.transfer-dialog { width: min(520px, 100%); max-height: 80vh; overflow: auto; display: grid; gap: var(--space-3); border: 1px solid var(--line); border-radius: var(--radius); background: var(--surface); color: var(--ink); padding: var(--space-4); box-shadow: var(--shadow-card); }
.transfer-head { display: flex; align-items: center; justify-content: space-between; gap: var(--space-2); }
.transfer-head h2 { margin: 0; font-size: var(--text-lg); }
.transfer-close { width: var(--control-height-sm); height: var(--control-height-sm); border: 1px solid var(--line); border-radius: var(--radius-sm); background: var(--surface); color: var(--ink-soft); cursor: pointer; font-size: var(--text-md); line-height: 1; padding: 0; }
.transfer-close:hover:not(:disabled) { border-color: var(--ink-soft); color: var(--ink); }
.transfer-target { margin: 0; font-size: var(--text-md); }
.transfer-field { display: grid; gap: var(--space-1); font-size: var(--text-sm); color: var(--ink-soft); }
.transfer-actions { display: flex; justify-content: flex-end; gap: var(--space-2); flex-wrap: wrap; margin-top: var(--space-2); }
.transfer-conflict { display: grid; gap: var(--space-2); border: 1px solid var(--yellow-border); background: var(--yellow); color: var(--yellow-ink); border-radius: var(--radius-sm); padding: var(--space-3); }
.transfer-conflict-title { margin: 0; font-weight: var(--weight-bold); }
.transfer-conflict-grid { display: grid; gap: var(--space-1-5); margin: 0; }
.transfer-conflict-grid div { display: flex; gap: var(--space-2); justify-content: space-between; flex-wrap: wrap; }
.transfer-conflict-grid dt { color: var(--yellow-ink); }
.transfer-conflict-grid dd { margin: 0; font-weight: var(--weight-bold); }
.transfer-warning { margin: 0; font-size: var(--text-sm); line-height: var(--leading-normal); }
</style>