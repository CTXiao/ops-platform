<script setup lang="ts">
import { computed } from "vue";
import { mappableObjects, setObjectMode, state } from "../lib/store";
import ObjectList from "./ObjectList.vue";
import ObjectMap from "./ObjectMap.vue";
import PageHeader from "./PageHeader.vue";

const isMap = computed(() => state.objectMode === "map");
</script>

<template>
  <section class="object-workspace">
    <PageHeader title="对象">
      <div class="workspace-switch" role="tablist" aria-label="对象工作区视图">
        <button type="button" :class="{ active: !isMap }" role="tab" :aria-selected="!isMap" @click="setObjectMode('list')">
          清单 <span>{{ state.objects.length }}</span>
        </button>
        <button type="button" :class="{ active: isMap }" role="tab" :aria-selected="isMap" @click="setObjectMode('map')">
          地图 <span>{{ mappableObjects.length }}</span>
        </button>
      </div>
    </PageHeader>
    <ObjectList v-if="!isMap" />
    <ObjectMap v-else />
  </section>
</template>
