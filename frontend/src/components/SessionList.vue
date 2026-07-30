<template>
  <div class="session-list">
    <div class="new-chat-btn" @click="createNewSession">
      <el-icon><Plus /></el-icon>
      <span>新建对话</span>
    </div>
    
    <div class="session-search" v-if="sessions.length > 0">
      <el-input
        v-model="searchText"
        placeholder="搜索对话..."
        :prefix-icon="Search"
        clearable
        size="small"
      />
    </div>

    <div class="session-items">
      <div
        v-for="session in filteredSessions"
        :key="session.id"
        class="session-item"
        :class="{ active: session.id === currentSessionId }"
        @click="switchSession(session.id)"
      >
        <el-icon class="session-icon"><ChatLineRound /></el-icon>
        <span class="session-title" :title="session.title">{{ session.title }}</span>
        <div class="session-actions">
          <el-icon class="action-btn delete-btn" @click.stop="confirmDelete(session)"><Delete /></el-icon>
        </div>
      </div>
    </div>

    <div v-if="filteredSessions.length === 0 && sessions.length === 0" class="empty-hint">
      暂无对话，点击上方新建
    </div>
    <div v-else-if="filteredSessions.length === 0" class="empty-hint">
      没有找到匹配的对话
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue'
import { ElMessageBox, ElMessage } from 'element-plus'
import { Plus, Search, ChatLineRound, Delete } from '@element-plus/icons-vue'
import { useChatStore } from '../stores/chat'
import type { Session } from '../types/chat'

const chatStore = useChatStore()
const searchText = ref('')

const sessions = computed(() => chatStore.sessions)
const currentSessionId = computed(() => chatStore.currentSession?.id)

const filteredSessions = computed(() => {
  if (!searchText.value) return sessions.value
  return sessions.value.filter(s => 
    s.title.toLowerCase().includes(searchText.value.toLowerCase())
  )
})

function createNewSession() {
  chatStore.createNewSession()
}

function switchSession(id: string) {
  if (id === currentSessionId.value) return
  chatStore.switchToSession(id)
}

async function confirmDelete(session: Session) {
  try {
    await ElMessageBox.confirm(
      `确定要删除对话「${session.title}」吗？`,
      '删除对话',
      {
        confirmButtonText: '删除',
        cancelButtonText: '取消',
        type: 'warning',
      }
    )
    await chatStore.removeSession(session.id)
    ElMessage.success('对话已删除')
  } catch {
    // 用户取消
  }
}
</script>

<style scoped>
.session-list {
  height: 100%;
  display: flex;
  flex-direction: column;
  padding: 12px;
  background: #f0f2f5;
}

.new-chat-btn {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 8px;
  padding: 12px;
  background: white;
  border: 1px dashed #d0d7de;
  border-radius: 8px;
  cursor: pointer;
  font-size: 14px;
  color: #333;
  transition: all 0.2s;
  flex-shrink: 0;
}

.new-chat-btn:hover {
  border-color: #409eff;
  color: #409eff;
  background: rgba(64, 158, 255, 0.05);
}

.session-search {
  margin-top: 12px;
  flex-shrink: 0;
}

.session-items {
  margin-top: 8px;
  flex: 1;
  overflow-y: auto;
  overflow-x: hidden;
}

.session-item {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 10px 12px;
  margin-bottom: 4px;
  border-radius: 8px;
  cursor: pointer;
  font-size: 14px;
  color: #333;
  transition: all 0.15s;
}

.session-item:hover {
  background: rgba(64, 158, 255, 0.08);
}

.session-item.active {
  background: white;
  box-shadow: 0 1px 3px rgba(0, 0, 0, 0.08);
  color: #409eff;
  font-weight: 500;
}

.session-icon {
  flex-shrink: 0;
  font-size: 16px;
  opacity: 0.7;
}

.session-item.active .session-icon {
  opacity: 1;
}

.session-title {
  flex: 1;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.session-actions {
  opacity: 0;
  display: flex;
  gap: 4px;
  transition: opacity 0.15s;
}

.session-item:hover .session-actions {
  opacity: 1;
}

.action-btn {
  font-size: 14px;
  padding: 4px;
  border-radius: 4px;
  transition: all 0.15s;
}

.delete-btn:hover {
  color: #f56c6c;
  background: rgba(245, 108, 108, 0.1);
}

.empty-hint {
  text-align: center;
  color: #999;
  font-size: 13px;
  margin-top: 20px;
}
</style>
