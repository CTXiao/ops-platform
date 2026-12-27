<script setup lang="ts">
import { computed } from "vue";
import type { OrchestrationInfo, OrchestrationStep } from "../types";
import { state } from "../lib/store";

const props = defineProps<{ orchestration: OrchestrationInfo; selectedStepId?: string }>();
const emit = defineEmits<{ (event: "select", id: string): void }>();

interface Node { step: OrchestrationStep; x: number; y: number; group: string; }

const groups = computed(() => {
  const order: string[] = [];
  for (const step of props.orchestration.steps) {
    const group = step.group || "步骤";
    if (!order.includes(group)) order.push(group);
  }
  return order.map((group, groupIndex) => ({
    title: group,
    x: groupIndex * 290 + 140,
    steps: props.orchestration.steps.filter((step) => (step.group || "步骤") === group)
  }));
});

const nodes = computed<Node[]>(() => {
  const out: Node[] = [];
  for (const group of groups.value) {
    group.steps.forEach((step, index) => {
      out.push({ step, x: group.x, y: index * 120 + 100, group: group.title });
    });
  }
  return out;
});
const nodeById = computed(() => new Map(nodes.value.map((node) => [node.step.id, node])));
const edges = computed(() => {
  const out: { id: string; path: string }[] = [];
  for (const node of nodes.value) {
    for (const dependency of node.step.depends_on ?? []) {
      const source = nodeById.value.get(dependency);
      if (!source) continue;
      const x1 = source.x + 104;
      const y1 = source.y;
      const x2 = node.x - 104;
      const y2 = node.y;
      const bend = Math.max(40, Math.abs(x2 - x1) / 2);
      out.push({ id: dependency + "-" + node.step.id, path: "M " + x1 + " " + y1 + " C " + (x1 + bend) + " " + y1 + ", " + (x2 - bend) + " " + y2 + ", " + x2 + " " + y2 });
    }
  }
  return out;
});
const width = computed(() => Math.max(720, groups.value.length * 290 + 20));
const height = computed(() => Math.max(240, Math.max(1, ...groups.value.map((group) => group.steps.length)) * 120 + 120));

function shortTitle(value: string): string {
  return value.length > 16 ? value.slice(0, 15) + "…" : value;
}

function functionTitle(id?: string): string {
  if (!id) return "";
  return state.functions.find((item) => item.id === id)?.title || "";
}
</script>

<template>
  <svg class="orchestration-canvas" :viewBox="'0 0 ' + width + ' ' + height" role="img" aria-label="编排画布">
    <defs>
      <marker id="arrow" viewBox="0 0 10 10" refX="9" refY="5" markerWidth="7" markerHeight="7" orient="auto-start-reverse">
        <path d="M 0 0 L 10 5 L 0 10 z" fill="var(--canvas-edge)" />
      </marker>
    </defs>
    <text v-for="group in groups" :key="group.title" :x="group.x" y="38" text-anchor="middle" class="canvas-group">{{ group.title }}</text>
    <path v-for="edge in edges" :key="edge.id" :d="edge.path" class="canvas-edge" marker-end="url(#arrow)" />
    <g
      v-for="node in nodes"
      :key="node.step.id"
      class="canvas-node"
      :class="{ selected: node.step.id === selectedStepId, destructive: node.step.destructive }"
      :transform="'translate(' + node.x + ',' + node.y + ')'"
      role="button"
      tabindex="0"
      @click="emit('select', node.step.id)"
      @keydown.enter="emit('select', node.step.id)"
    >
      <title>{{ node.step.title }}</title>
      <rect x="-104" y="-34" width="208" height="68" rx="9" />
      <text y="-8" text-anchor="middle" class="canvas-title">{{ shortTitle(functionTitle(node.step.function) || node.step.title) }}</text>
      <text y="12" text-anchor="middle" class="canvas-sub">{{ node.step.function || node.step.capability || "未绑定" }}</text>
      <text v-if="node.step.confirm || node.step.destructive" y="28" text-anchor="middle" class="canvas-warn">
        {{ node.step.destructive ? "破坏性 · 需确认" : "需确认" }}
      </text>
    </g>
  </svg>
</template>
