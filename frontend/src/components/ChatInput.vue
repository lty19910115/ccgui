<template>
  <div class="chat-input-container">
    <div class="input-wrapper">
      <el-input
        v-model="input"
        type="textarea"
        :rows="1"
        :autosize="{ minRows: 1, maxRows: 6 }"
        placeholder="输入消息，Enter 发送，Shift+Enter 换行..."
        @keydown="handleKeyDown"
        :disabled="generating"
        resize="none"
      />
      <div class="input-actions">
        <el-button
          v-if="generating"
          type="danger"
          circle
          @click="stopGenerate"
          :icon="VideoPause"
        />
        <el-button
          v-else
          type="primary"
          circle
          @click="send"
          :disabled="!input.trim()"
          :icon="Promotion"
        />
      </div>
    </div>
    <div class="input-tips">
      <span>AI 生成内容仅供参考</span>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue'
import { Promotion, VideoPause } from '@element-plus/icons-vue'
import { useChatStore } from '../stores/chat'

const chatStore = useChatStore()
const input = ref('')

const generating = computed(() => chatStore.isGenerating)

function handleKeyDown(e: KeyboardEvent) {
  if (e.key === 'Enter' && !e.shiftKey && !e.isComposing) {
    e.preventDefault()
    send()
  }
}

function send() {
  const text = input.value.trim()
  if (!text || chatStore.isGenerating) return
  input.value = ''
  chatStore.sendMessage(text)
}

function stopGenerate() {
  chatStore.stopGenerating()
}
</script>

<style scoped>
.chat-input-container {
  padding: 16px 24px 20px;
  background: #f5f7fa;
  border-top: 1px solid #e4e7ed;
}

.input-wrapper {
  display: flex;
  gap: 12px;
  align-items: flex-end;
  background: white;
  border-radius: 12px;
  padding: 8px 8px 8px 16px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.06);
}

.input-wrapper :deep(.el-textarea__inner) {
  border: none;
  box-shadow: none;
  padding: 6px 0;
  font-size: 14px;
  line-height: 1.6;
  resize: none;
}

.input-wrapper :deep(.el-textarea__inner:focus) {
  box-shadow: none;
}

.input-actions {
  display: flex;
  align-items: center;
  padding-bottom: 4px;
}

.input-tips {
  text-align: center;
  margin-top: 8px;
  font-size: 12px;
  color: #999;
}
</style>
