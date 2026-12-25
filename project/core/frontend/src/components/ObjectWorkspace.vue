<script setup lang="ts">
import { computed } from "vue";
import { mappableObjects, setObjectMode, state } from "../lib/store";
import ObjectList from "./ObjectList.vue";
import ObjectMap from "./ObjectMap.vue";

const isMap = computed(() => state.objectMode === "map");
</script>

<template>
  <section class="object-workspace">
    <header class="list-head object-head">
      <div>
        <p class="eyebrow">对象工作区</p>
        <h2>{{ isMap ? "对象地图" : "对象清单" }}</h2>
        <p class="ui-hint">
          {{
            isMap
              ? "只展示资源与组织位置对象及其真实关系；凭据、目标种子和基线留在清单。"
              : "当前项目全部对象实例，按声明对象类型分组；对象分类来自模块 manifest。"
          }}
        </p>
      </div>
      <div class="workspace-switch" role="tablist" aria-label="对象工作区视图">
        <button :class="{ active: !isMap }" role="tab" :aria-selected="!isMap" @click="setObjectMode('list')">
          清单 <span>{{ state.objects.length }}</span>
        </button>
        <button :class="{ active: isMap }" role="tab" :aria-selected="isMap" @click="setObjectMode('map')">
          地图 <span>{{ mappableObjects.length }}</span>
        </button>
      </div>
    </header>
    <ObjectList v-if="!isMap" />
    <ObjectMap v-else />
  </section>
</template>
