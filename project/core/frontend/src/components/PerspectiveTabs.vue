<script setup lang="ts">
import { availablePerspectives, setPerspective, state } from "../lib/store";
</script>

<template>
  <div v-if="availablePerspectives.length > 1" class="perspective-tabs" role="tablist" aria-label="地图视角">
    <button
      v-for="item in availablePerspectives"
      :key="item.id"
      class="perspective-tab"
      :class="{ active: state.perspective === item.id }"
      :title="item.hint"
      @click="setPerspective(item.id)"
    >
      {{ item.title }}
    </button>
  </div>
</template>
