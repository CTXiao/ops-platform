<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from "vue";
import TaskProgress from "./components/TaskProgress.vue";
import {
  artifactLink,
  createAssociation,
  createDiscovery,
  createExecution,
  createObject,
  fetchArtifacts,
  fetchCapabilities,
  fetchExecutions,
  fetchObject,
  fetchObjectTypes,
  fetchObjects,
  fetchRelations,
  fetchTimeline,
  subscribeExecution
} from "./lib/api";
import type { ExecutionSubscription } from "./lib/api";
import type {
  ArtifactInfo,
  Asset,
  Capability,
  Execution,
  ExecutionEvent,
  ObjectDetail,
  ObjectTypeRef,
  RelationRef,
  TimelineEntry
} from "./types";

type Tab = "executions" | "objects" | "registry" | "discoveries";

const tab = ref<Tab>("executions");
const error = ref("");

const capabilities = ref<Capability[]>([]);
const executions = ref<Execution[]>([]);
const execution = ref<Execution | null>(null);
const events = ref<ExecutionEvent[]>([]);
let subscription: ExecutionSubscription | null = null;

const objectTypes = ref<ObjectTypeRef[]>([]);
const relations = ref<RelationRef[]>([]);

const objectTypeFilter = ref("");
const objects = ref<Asset[]>([]);
const selectedObject = ref<ObjectDetail | null>(null);
const timeline = ref<TimelineEntry[]>([]);
const newObject = ref({ object_type: "", identity_key: "", name: "" });
const newAssociation = ref({ target_id: "", kind: "" });

const artifactExecutionID = ref("");
const artifacts = ref<ArtifactInfo[]>([]);

const scenario = ref("");
const discoveryInput = ref('{"host":"10.0.0.1"}');

const scenarios = computed(() => {
  const seen = new Set<string>();
  const out: { name: string; steps: number }[] = [];
  for (const relation of relations.value) {
    if (!relation.scenario || seen.has(relation.scenario)) {
      continue;
    }
    seen.add(relation.scenario);
    out.push({
      name: relation.scenario,
      steps: relations.value.filter((item) => item.scenario === relation.scenario).length
    });
  }
  return out;
});

onMounted(async () => {
  try {
    const [caps, types, rels] = await Promise.all([fetchCapabilities(), fetchObjectTypes(), fetchRelations()]);
    capabilities.value = caps;
    objectTypes.value = types;
    relations.value = rels;
    await loadExecutions();
    await loadObjects();
  } catch (err) {
    error.value = String(err);
  }
});

onUnmounted(() => {
  subscription?.close();
  subscription = null;
});

function attachExecution(created: Execution) {
  subscription?.close();
  execution.value = created;
  events.value = [];
  subscription = subscribeExecution(
    created.id,
    (event) => {
      events.value = [event, ...events.value].slice(0, 50);
    },
    (snapshot) => {
      if (execution.value?.id === snapshot.id) {
        execution.value = snapshot;
      }
    }
  );
}

async function runDemo() {
  error.value = "";
  try {
    attachExecution(await createExecution("inspection", "示例深度巡检"));
  } catch (err) {
    error.value = String(err);
  }
}

async function submitAssociation() {
  if (!selectedObject.value) {
    return;
  }
  error.value = "";
  try {
    await createAssociation({
      source_id: selectedObject.value.asset.id,
      target_id: newAssociation.value.target_id.trim(),
      kind: newAssociation.value.kind
    });
    newAssociation.value = { target_id: "", kind: "" };
    await openObject(selectedObject.value.asset.id);
  } catch (err) {
    error.value = String(err);
  }
}

async function loadObjects() {
  objects.value = await fetchObjects(objectTypeFilter.value);
}

async function loadExecutions() {
  try {
    executions.value = await fetchExecutions();
  } catch (err) {
    error.value = String(err);
  }
}

async function openObject(id: string) {
  error.value = "";
  try {
    const [detail, entries] = await Promise.all([fetchObject(id), fetchTimeline(id)]);
    selectedObject.value = detail;
    timeline.value = entries;
  } catch (err) {
    error.value = String(err);
  }
}

async function submitObject() {
  error.value = "";
  try {
    await createObject({
      object_type: newObject.value.object_type,
      identity_key: newObject.value.identity_key,
      name: newObject.value.name
    });
    newObject.value = { object_type: "", identity_key: "", name: "" };
    await loadObjects();
  } catch (err) {
    error.value = String(err);
  }
}

async function loadArtifacts() {
  error.value = "";
  try {
    artifacts.value = await fetchArtifacts(artifactExecutionID.value.trim());
  } catch (err) {
    error.value = String(err);
  }
}

async function runDiscovery() {
  error.value = "";
  try {
    const parsed = JSON.parse(discoveryInput.value) as unknown;
    const created = await createDiscovery(scenario.value, parsed);
    artifactExecutionID.value = created.id;
    attachExecution(created);
    tab.value = "executions";
  } catch (err) {
    error.value = String(err);
  }
}
</script>

<template>
  <main class="shell">
    <header class="hero">
      <div>
        <p class="eyebrow">V5 · offline ops workbench</p>
        <h1>Ops Platform</h1>
        <p class="muted">执行 · 对象 · 关系注册表 · 发现 · 证据</p>
      </div>
      <button class="primary" @click="runDemo">创建示例执行</button>
    </header>

    <nav class="tabs">
      <button class="tab" :class="{ active: tab === 'executions' }" @click="tab = 'executions'">执行</button>
      <button class="tab" :class="{ active: tab === 'objects' }" @click="tab = 'objects'">对象</button>
      <button class="tab" :class="{ active: tab === 'registry' }" @click="tab = 'registry'">注册表</button>
      <button class="tab" :class="{ active: tab === 'discoveries' }" @click="tab = 'discoveries'">发现</button>
    </nav>

    <p v-if="error" class="error">{{ error }}</p>

    <template v-if="tab === 'executions'">
      <section class="panel">
        <div class="panel-head">
          <h2>最近执行</h2>
          <button class="tab" @click="loadExecutions">刷新</button>
        </div>
        <table class="data-table">
          <thead><tr><th>标题</th><th>类型</th><th>状态</th><th>创建时间</th></tr></thead>
          <tbody>
            <tr v-for="item in executions" :key="item.id" @click="attachExecution(item)">
              <td>{{ item.title }}</td>
              <td>{{ item.type }}</td>
              <td><span class="status" :data-status="item.status">{{ item.status }}</span></td>
              <td class="muted">{{ item.created_at }}</td>
            </tr>
          </tbody>
        </table>
        <p v-if="!executions.length" class="muted">暂无执行记录。</p>
      </section>

      <section class="panel">
        <div class="panel-head">
          <h2>能力注册表</h2>
          <span class="muted">{{ capabilities.length }} capabilities</span>
        </div>
        <ul class="capability-list">
          <li v-for="capability in capabilities" :key="capability.id">
            <code>{{ capability.id }}</code>
            <span>{{ capability.title }}</span>
            <span class="tag">{{ capability.mode }}</span>
          </li>
        </ul>
      </section>

      <TaskProgress v-if="execution" :execution="execution" />

      <section v-if="events.length" class="panel">
        <div class="panel-head">
          <h2>实时事件</h2>
          <span class="muted">SSE / 断线降级轮询</span>
        </div>
        <ul class="event-list">
          <li v-for="(event, index) in events" :key="index">
            <span class="tag">{{ event.node_type }}</span>
            <span class="status" :data-status="event.status">{{ event.status }}</span>
            <span class="muted">{{ event.message }}</span>
          </li>
        </ul>
      </section>

      <section class="panel">
        <div class="panel-head">
          <h2>原始证据</h2>
          <span class="muted">按执行 id 查询 artifact</span>
        </div>
        <div class="form-row">
          <input v-model="artifactExecutionID" placeholder="execution id" />
          <button class="primary" @click="loadArtifacts">查询</button>
          <button v-if="execution" class="tab" @click="artifactExecutionID = execution.id">填入当前执行</button>
        </div>
        <ul v-if="artifacts.length" class="event-list">
          <li v-for="artifact in artifacts" :key="artifact.id">
            <span class="tag">{{ artifact.name || artifact.kind }}</span>
            <span class="muted">{{ artifact.bytes }} bytes</span>
            <a :href="artifactLink(artifact.id)" target="_blank" rel="noreferrer">下载</a>
          </li>
        </ul>
      </section>
    </template>

    <template v-else-if="tab === 'objects'">
      <section class="panel">
        <div class="panel-head">
          <h2>对象</h2>
          <div class="form-row">
            <select v-model="objectTypeFilter" @change="loadObjects">
              <option value="">全部类型</option>
              <option v-for="type in objectTypes" :key="type.name" :value="type.name">{{ type.display_name }}</option>
            </select>
            <button class="tab" @click="loadObjects">刷新</button>
          </div>
        </div>
        <table class="data-table">
          <thead>
            <tr><th>名称</th><th>类型</th><th>身份</th><th>最近采集</th></tr>
          </thead>
          <tbody>
            <tr v-for="asset in objects" :key="asset.id" @click="openObject(asset.id)">
              <td>{{ asset.name }}</td>
              <td>{{ asset.object_type }}</td>
              <td><code>{{ asset.identity_key || "-" }}</code></td>
              <td class="muted">{{ asset.last_seen_at || "-" }}</td>
            </tr>
          </tbody>
        </table>
        <p v-if="!objects.length" class="muted">暂无对象；可在下方录入或执行采集。</p>
      </section>

      <section class="panel">
        <div class="panel-head"><h2>录入对象</h2></div>
        <div class="form-row">
          <select v-model="newObject.object_type">
            <option value="">选择类型</option>
            <option v-for="type in objectTypes" :key="type.name" :value="type.name">{{ type.display_name }}</option>
          </select>
          <input v-model="newObject.identity_key" placeholder="identity_key" />
          <input v-model="newObject.name" placeholder="名称" />
          <button class="primary" @click="submitObject">写入</button>
        </div>
      </section>

      <section v-if="selectedObject" class="panel">
        <div class="panel-head">
          <h2>{{ selectedObject.asset.name }}</h2>
          <span class="tag">{{ selectedObject.asset.object_type }}</span>
        </div>
        <div class="meta-line">
          <span class="muted">id {{ selectedObject.asset.id }}</span>
          <span class="muted">identity {{ selectedObject.asset.identity_key || "-" }}</span>
          <span class="muted">ip {{ selectedObject.asset.ip || "-" }}</span>
          <span class="muted">version {{ selectedObject.asset.version || "-" }}</span>
        </div>
        <h3>关联</h3>
        <ul v-if="selectedObject.associations.length" class="event-list">
          <li v-for="association in selectedObject.associations" :key="association.id">
            <code>{{ association.kind }}</code>
            <span class="muted">{{ association.source_id }} → {{ association.target_id }}</span>
          </li>
        </ul>
        <p v-else class="muted">暂无关联。</p>
        <h3>时间线</h3>
        <ul v-if="timeline.length" class="event-list">
          <li v-for="entry in timeline" :key="entry.id">
            <span class="tag">{{ entry.kind }}</span>
            <span>{{ entry.message }}</span>
            <span class="muted">{{ entry.time }}</span>
            <span class="muted">{{ entry.execution_id || "-" }}</span>
          </li>
        </ul>
        <p v-else class="muted">暂无事件。</p>

        <h3>新增关系</h3>
        <div class="form-row">
          <input v-model="newAssociation.target_id" placeholder="目标对象 id" />
          <select v-model="newAssociation.kind">
            <option value="">选择语义</option>
            <option
              v-for="relation in relations.filter((item) => item.source_type === selectedObject?.asset.object_type)"
              :key="relation.target_type + relation.semantics"
              :value="relation.semantics"
            >
              {{ relation.semantics }} → {{ relation.target_type }}
            </option>
          </select>
          <button class="primary" @click="submitAssociation">写入</button>
        </div>
      </section>
    </template>

    <template v-else-if="tab === 'registry'">
      <section class="panel">
        <div class="panel-head"><h2>对象类型</h2><span class="muted">{{ objectTypes.length }}</span></div>
        <table class="data-table">
          <thead><tr><th>名称</th><th>显示名</th><th>身份</th><th>模块</th></tr></thead>
          <tbody>
            <tr v-for="type in objectTypes" :key="type.name">
              <td><code>{{ type.name }}</code></td>
              <td>{{ type.display_name }}</td>
              <td>{{ type.identity }}</td>
              <td class="muted">{{ type.module_id || "-" }}</td>
            </tr>
          </tbody>
        </table>
      </section>
      <section class="panel">
        <div class="panel-head"><h2>关系</h2><span class="muted">{{ relations.length }}</span></div>
        <table class="data-table">
          <thead><tr><th>源</th><th>目标</th><th>语义</th><th>基数</th><th>发现</th></tr></thead>
          <tbody>
            <tr v-for="relation in relations" :key="relation.source_type + relation.target_type + relation.semantics">
              <td>{{ relation.source_type }}</td>
              <td>{{ relation.target_type }}</td>
              <td><code>{{ relation.semantics }}</code></td>
              <td>{{ relation.cardinality }}</td>
              <td class="muted">{{ relation.scenario ? relation.scenario + " #" + relation.order : "-" }}</td>
            </tr>
          </tbody>
        </table>
      </section>
    </template>

    <template v-else>
      <section class="panel">
        <div class="panel-head"><h2>发起发现</h2></div>
        <div class="form-row">
          <select v-model="scenario">
            <option value="">选择场景</option>
            <option v-for="item in scenarios" :key="item.name" :value="item.name">
              {{ item.name }}（{{ item.steps }} 步）
            </option>
          </select>
          <button class="primary" @click="runDiscovery">执行</button>
        </div>
        <textarea v-model="discoveryInput" rows="4" spellcheck="false"></textarea>
        <p class="muted">执行后会自动切到执行页并订阅进度。</p>
      </section>
    </template>
  </main>
</template>
