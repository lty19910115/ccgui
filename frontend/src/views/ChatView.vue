<template>
  <div class="chat-view">
    <!-- 连接中遮罩 -->
    <div v-if="connecting" class="loading-overlay">
      <el-icon class="loading-icon" :size="40"><Loading /></el-icon>
      <p>正在连接 CC...</p>
    </div>

    <!-- 连接失败 -->
    <div v-else-if="!connected" class="error-view">
      <el-result
        icon="error"
        title="连接失败"
        sub-title="无法连接到 CC 服务，请检查配置"
      >
        <template #extra>
          <el-button type="primary" @click="showSettings = true">配置连接</el-button>
        </template>
      </el-result>
    </div>

    <!-- 主界面 -->
    <template v-else>
      <!-- 侧边栏 -->
      <div class="sidebar">
        <SessionList />
      </div>

      <!-- 主聊天区 -->
      <div class="main-chat">
        <!-- 顶部栏 -->
        <div class="chat-header">
          <div class="header-left">
            <ModelSelector />
          </div>
          <div class="header-right">
            <el-button size="small" text @click="showSettings = true">
              <el-icon><Setting /></el-icon>
            </el-button>
            <el-tag :type="connected ? 'success' : 'danger'" effect="light" round>
              <el-icon><Connection /></el-icon>
              <span>{{ connected ? '已连接' : '未连接' }}</span>
            </el-tag>
          </div>
        </div>

        <!-- 消息区域 -->
        <div class="messages-area" ref="messagesContainer">
          <div v-if="!currentSession || currentSession.messages.length === 0" class="welcome-screen">
            <div class="welcome-icon">
              <el-icon :size="64" color="#409eff"><ChatDotRound /></el-icon>
            </div>
            <h2>CC GUI</h2>
            <p>你好！我是你的 AI 助手，有什么可以帮你的吗？</p>
            <div class="quick-actions">
              <div class="quick-action" @click="sendQuickMessage('你好，请介绍一下你自己')">
                👋 打个招呼
              </div>
              <div class="quick-action" @click="sendQuickMessage('帮我写一段 Go 代码')">
                💻 写代码
              </div>
              <div class="quick-action" @click="sendQuickMessage('介绍一下你支持的模型')">
                🤖 模型介绍
              </div>
            </div>
          </div>
          <template v-else>
            <MessageBubble
              v-for="msg in currentSession.messages"
              :key="msg.id"
              :message="msg"
              :isStreaming="msg.id === streamingMessageId && isGenerating"
            />
          </template>
        </div>

        <!-- 输入区域 -->
        <ChatInput />
      </div>
    </template>

    <!-- 设置对话框 -->
    <el-dialog v-model="showSettings" title="连接设置" width="500px">
      <el-form :model="settingsForm" label-width="100px">
        <el-form-item label="CC 地址">
          <el-input v-model="settingsForm.cc.baseUrl" placeholder="http://localhost:8080" />
        </el-form-item>
        <el-form-item label="API Key">
          <el-input v-model="settingsForm.cc.apiKey" placeholder="如需要请输入" type="password" show-password />
        </el-form-item>
        <el-form-item label="温度">
          <el-slider v-model="settingsForm.cc.temperature" :min="0" :max="2" :step="0.1" show-input />
        </el-form-item>
        <el-form-item label="最大Token">
          <el-input-number v-model="settingsForm.cc.maxTokens" :min="256" :max="32768" :step="256" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="showSettings = false">取消</el-button>
        <el-button type="primary" @click="saveSettings">保存并连接</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, watch, nextTick, onMounted, onUnmounted } from 'vue'
import { ElMessage } from 'element-plus'
import { Loading, Connection, ChatDotRound, Setting } from '@element-plus/icons-vue'
import { useChatStore } from '../stores/chat'
import SessionList from '../components/SessionList.vue'
import ModelSelector from '../components/ModelSelector.vue'
import MessageBubble from '../components/MessageBubble.vue'
import ChatInput from '../components/ChatInput.vue'
import type { AppConfig } from '../types/chat'

const chatStore = useChatStore()
const messagesContainer = ref<HTMLElement | null>(null)
const showSettings = ref(false)
const settingsForm = ref<AppConfig>({
  cc: {
    baseUrl: 'http://localhost:8080',
    apiKey: '',
    temperature: 0.7,
    maxTokens: 4096,
    defaultModel: 'gpt-4',
  },
  autoConnect: true,
})

const connecting = computed(() => chatStore.connecting)
const connected = computed(() => chatStore.connected)
const currentSession = computed(() => chatStore.currentSession)
const isGenerating = computed(() => chatStore.isGenerating)
const streamingMessageId = computed(() => chatStore.streamingMessageId)

onMounted(async () => {
  // 1. 先注册事件监听
  chatStore.setupEventListeners()
  
  // 2. 主动拉取初始状态（关键！避免后端先发事件前端没收到导致一直转圈）
  const state = await chatStore.loadInitialState()
  if (state && state.config) {
    settingsForm.value = state.config
  } else {
    // 兜底加载配置
    try {
      const cfg = await chatStore.getConfig()
      if (cfg) {
        settingsForm.value = cfg
      }
    } catch (e) {
      console.error('Failed to load config:', e)
    }
  }
})

onUnmounted(() => {
  chatStore.cleanupEventListeners()
})

// 滚动到底部
function scrollToBottom() {
  nextTick(() => {
    if (messagesContainer.value) {
      messagesContainer.value.scrollTop = messagesContainer.value.scrollHeight
    }
  })
}

watch(
  () => currentSession.value?.messages.length,
  () => scrollToBottom()
)

watch(
  () => chatStore.streamingContent,
  () => scrollToBottom()
)

function sendQuickMessage(text: string) {
  chatStore.sendMessage(text)
}

async function saveSettings() {
  try {
    await chatStore.saveConfig(settingsForm.value)
    showSettings.value = false
    ElMessage.success('配置已保存')
    // 重新加载页面状态
    setTimeout(() => window.location.reload(), 500)
  } catch (e) {
    ElMessage.error('保存失败: ' + e)
  }
}
</script>

<style scoped>
.chat-view {
  display: flex;
  height: 100vh;
  width: 100vw;
  background: #f5f7fa;
}

.sidebar {
  width: 260px;
  flex-shrink: 0;
  border-right: 1px solid #e4e7ed;
}

.main-chat {
  flex: 1;
  display: flex;
  flex-direction: column;
  min-width: 0;
}

.chat-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 12px 24px;
  background: white;
  border-bottom: 1px solid #e4e7ed;
  flex-shrink: 0;
}

.header-left {
  display: flex;
  align-items: center;
  gap: 12px;
}

.header-right {
  display: flex;
  align-items: center;
  gap: 8px;
}

.header-right .el-tag {
  display: flex;
  align-items: center;
  gap: 4px;
}

.messages-area {
  flex: 1;
  overflow-y: auto;
  overflow-x: hidden;
  background: #f5f7fa;
}

.welcome-screen {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  height: 100%;
  padding: 40px;
  text-align: center;
}

.welcome-icon {
  margin-bottom: 20px;
  padding: 20px;
  background: rgba(64, 158, 255, 0.1);
  border-radius: 50%;
}

.welcome-screen h2 {
  font-size: 28px;
  color: #333;
  margin-bottom: 12px;
}

.welcome-screen p {
  color: #666;
  font-size: 16px;
  margin-bottom: 32px;
}

.quick-actions {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(180px, 1fr));
  gap: 12px;
  max-width: 600px;
  width: 100%;
}

.quick-action {
  padding: 16px;
  background: white;
  border: 1px solid #e4e7ed;
  border-radius: 12px;
  cursor: pointer;
  font-size: 14px;
  color: #333;
  transition: all 0.2s;
  text-align: left;
}

.quick-action:hover {
  border-color: #409eff;
  box-shadow: 0 2px 12px rgba(64, 158, 255, 0.15);
  transform: translateY(-2px);
}

.loading-overlay,
.error-view {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  height: 100vh;
  width: 100vw;
  background: #f5f7fa;
}

.loading-icon {
  color: #409eff;
  animation: spin 1s linear infinite;
  margin-bottom: 16px;
}

.loading-overlay p {
  color: #666;
  font-size: 16px;
}

@keyframes spin {
  from { transform: rotate(0deg); }
  to { transform: rotate(360deg); }
}
</style>
