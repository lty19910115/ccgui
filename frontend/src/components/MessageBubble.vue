<template>
  <div class="message-bubble" :class="message.role">
    <div class="avatar-wrapper">
      <el-avatar v-if="message.role === 'user'" :size="36">
        <el-icon><User /></el-icon>
      </el-avatar>
      <el-avatar v-else :size="36" class="ai-avatar">
        <el-icon><Cpu /></el-icon>
      </el-avatar>
    </div>
    <div class="content-wrapper">
      <div class="message-header">
        <span class="name">{{ message.role === 'user' ? '我' : 'AI Assistant' }}</span>
        <span class="time">{{ formatTime(message.createdAt) }}</span>
      </div>
      <div class="message-content">
        <div
          v-if="message.role === 'assistant' && isStreaming && !message.content"
          class="thinking-indicator"
        >
          <span>思考中</span>
          <span class="dots">...</span>
        </div>
        <div
          v-else
          class="markdown-body"
          v-html="renderMarkdown(message.content)"
        />
        <div v-if="message.role === 'assistant'" class="message-actions">
          <el-button
            v-if="isStreaming"
            type="danger"
            size="small"
            :icon="VideoPause"
            @click="stop"
          >停止</el-button>
          <el-button
            v-else
            size="small"
            text
            :icon="DocumentCopy"
            @click="copyContent"
          >复制</el-button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { ElMessage } from 'element-plus'
import { User, Cpu, DocumentCopy, VideoPause } from '@element-plus/icons-vue'
import MarkdownIt from 'markdown-it'
import hljs from 'highlight.js'
import { useChatStore } from '../stores/chat'
import type { Message } from '../types/chat'

const props = defineProps<{
  message: Message
  isStreaming?: boolean
}>()

const chatStore = useChatStore()
const copied = ref(false)

// 类型声明为 any 避免循环引用类型问题
const md: any = new MarkdownIt({
  html: false,
  linkify: true,
  typographer: true,
  breaks: true,
  highlight: (str: string, lang: string): string => {
    if (lang && hljs.getLanguage(lang)) {
      try {
        return '<pre class="hljs"><code>' +
          hljs.highlight(str, { language: lang, ignoreIllegals: true }).value +
          '</code></pre>'
      } catch (_e) {
        // ignore
      }
    }
    return '<pre class="hljs"><code>' + md.utils.escapeHtml(str) + '</code></pre>'
  }
})

function renderMarkdown(content: string): string {
  if (!content) return ''
  return md.render(content)
}

function formatTime(iso: string): string {
  const d = new Date(iso)
  return d.toLocaleTimeString('zh-CN', { hour: '2-digit', minute: '2-digit' })
}

async function copyContent() {
  try {
    await navigator.clipboard.writeText(props.message.content)
    copied.value = true
    ElMessage.success('已复制')
    setTimeout(() => copied.value = false, 2000)
  } catch (e) {
    ElMessage.error('复制失败')
  }
}

function stop() {
  chatStore.stopGenerating()
}
</script>

<style scoped>
.message-bubble {
  display: flex;
  gap: 12px;
  padding: 20px 32px;
  max-width: 100%;
}

.message-bubble.user {
  flex-direction: row-reverse;
}

.avatar-wrapper {
  flex-shrink: 0;
}

.ai-avatar {
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
}

.content-wrapper {
  flex: 1;
  min-width: 0;
  max-width: calc(100% - 60px);
}

.message-bubble.user .content-wrapper {
  display: flex;
  flex-direction: column;
  align-items: flex-end;
}

.message-header {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-bottom: 6px;
}

.message-bubble.user .message-header {
  flex-direction: row-reverse;
}

.name {
  font-weight: 500;
  font-size: 13px;
  color: #333;
}

.time {
  font-size: 12px;
  color: #999;
}

.message-content {
  display: inline-block;
  max-width: 100%;
}

.message-bubble.user .message-content {
  background: #409eff;
  color: white;
  border-radius: 16px 4px 16px 16px;
  padding: 10px 16px;
}

.message-bubble.assistant .message-content {
  background: white;
  border: 1px solid #e4e7ed;
  border-radius: 4px 16px 16px 16px;
  padding: 12px 16px;
}

.thinking-indicator {
  color: #666;
  font-size: 14px;
  padding: 4px 0;
}

.dots {
  animation: blink 1.4s infinite;
}

@keyframes blink {
  0% { opacity: 0.2; }
  20% { opacity: 1; }
  100% { opacity: 0.2; }
}

.message-actions {
  display: flex;
  gap: 4px;
  margin-top: 8px;
  padding-top: 8px;
  border-top: 1px solid #f0f0f0;
}

/* Markdown 样式 */
.markdown-body {
  font-size: 14px;
  line-height: 1.7;
  word-wrap: break-word;
}

.markdown-body :deep(p) {
  margin: 0 0 12px 0;
}

.markdown-body :deep(p:last-child) {
  margin-bottom: 0;
}

.markdown-body :deep(pre) {
  background: #282c34;
  border-radius: 8px;
  padding: 16px;
  overflow-x: auto;
  margin: 12px 0;
  position: relative;
}

.markdown-body :deep(code) {
  font-family: 'Consolas', 'Monaco', 'Courier New', monospace;
  font-size: 13px;
}

.markdown-body :deep(:not(pre) > code) {
  background: #f5f7fa;
  padding: 2px 6px;
  border-radius: 4px;
  color: #e96900;
}

.message-bubble.user .markdown-body :deep(:not(pre) > code) {
  background: rgba(255,255,255,0.2);
  color: white;
}

.markdown-body :deep(ul),
.markdown-body :deep(ol) {
  margin: 8px 0;
  padding-left: 24px;
}

.markdown-body :deep(li) {
  margin: 4px 0;
}

.markdown-body :deep(h1),
.markdown-body :deep(h2),
.markdown-body :deep(h3),
.markdown-body :deep(h4) {
  margin: 16px 0 8px 0;
  font-weight: 600;
}

.markdown-body :deep(h1) { font-size: 20px; }
.markdown-body :deep(h2) { font-size: 18px; }
.markdown-body :deep(h3) { font-size: 16px; }

.markdown-body :deep(blockquote) {
  border-left: 4px solid #409eff;
  padding-left: 12px;
  margin: 12px 0;
  color: #666;
}

.markdown-body :deep(a) {
  color: #409eff;
  text-decoration: none;
}

.markdown-body :deep(a:hover) {
  text-decoration: underline;
}

.markdown-body :deep(table) {
  border-collapse: collapse;
  width: 100%;
  margin: 12px 0;
}

.markdown-body :deep(th),
.markdown-body :deep(td) {
  border: 1px solid #e4e7ed;
  padding: 8px 12px;
  text-align: left;
}

.markdown-body :deep(th) {
  background: #f5f7fa;
  font-weight: 600;
}

/* highlight.js 主题覆盖 */
.markdown-body :deep(.hljs) {
  background: transparent;
  padding: 0;
  color: #abb2bf;
}
</style>
