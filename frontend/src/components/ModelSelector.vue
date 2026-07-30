<template>
  <el-select
    :model-value="currentModel"
    @update:model-value="handleChange"
    placeholder="选择模型"
    size="default"
    style="width: 200px"
  >
    <el-option
      v-for="model in models"
      :key="model.id"
      :label="model.name"
      :value="model.id"
    >
      <div class="model-option">
        <span class="model-name">{{ model.name }}</span>
        <span class="model-desc" v-if="model.description">{{ model.description }}</span>
      </div>
    </el-option>
  </el-select>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useChatStore } from '../stores/chat'

const chatStore = useChatStore()

const models = computed(() => chatStore.models)
const currentModel = computed(() => chatStore.currentModel)

function handleChange(modelId: string) {
  chatStore.changeModel(modelId)
}
</script>

<style scoped>
.model-option {
  display: flex;
  flex-direction: column;
  gap: 2px;
}

.model-name {
  font-weight: 500;
}

.model-desc {
  font-size: 12px;
  color: #999;
  line-height: 1.2;
}

:deep(.el-select-dropdown__item) {
  height: auto;
  padding: 8px 12px;
}
</style>
