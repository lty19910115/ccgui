package cc

import (
	"context"
	"fmt"
	"math/rand"
	"strings"
	"sync"
	"time"

	"ccgui/internal/config"
)

// ChatChunk 流式响应块
type ChatChunk struct {
	Content string `json:"content"`
	Done    bool   `json:"done"`
}

// ChatRequest 聊天请求
type ChatRequest struct {
	SessionID   string
	Model       string
	Messages    []ChatMessage
	Temperature float64
	MaxTokens   int
}

// ChatMessage 聊天消息
type ChatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

var (
	instance *Client
	once     sync.Once
)

// Client CC API 客户端
type Client struct {
	config    *config.CCConfig
	ctx       context.Context
	cancel    context.CancelFunc
	mu        sync.Mutex
	connected bool
	stopChan  chan struct{}
}

// GetClient 获取客户端单例
func GetClient() *Client {
	once.Do(func() {
		instance = &Client{}
	})
	return instance
}

// Init 初始化客户端
func (c *Client) Init(cfg *config.CCConfig) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.config = cfg
	c.connected = true // 模拟连接成功
}

// Ping 测试连接
func (c *Client) Ping() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	// 模拟：配置了地址就认为连接成功
	if c.config == nil || c.config.BaseURL == "" {
		return fmt.Errorf("未配置CC地址")
	}
	c.connected = true
	return nil
}

// IsConnected 是否已连接
func (c *Client) IsConnected() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.connected
}

// StopGeneration 停止生成
func (c *Client) StopGeneration() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.cancel != nil {
		c.cancel()
	}
	if c.stopChan != nil {
		close(c.stopChan)
		c.stopChan = nil
	}
}

// ChatStream 流式聊天（模拟版本）
// 实际项目中这里替换为真实的 HTTP/SSE 调用
func (c *Client) ChatStream(ctx context.Context, req ChatRequest) (<-chan ChatChunk, error) {
	c.mu.Lock()
	// 取消之前的请求
	if c.cancel != nil {
		c.cancel()
	}
	c.ctx, c.cancel = context.WithCancel(ctx)
	c.stopChan = make(chan struct{})
	stopChan := c.stopChan
	c.mu.Unlock()

	ch := make(chan ChatChunk, 100)

	go func() {
		defer close(ch)

		// 获取用户最后一条消息
		lastMsg := ""
		if len(req.Messages) > 0 {
			lastMsg = req.Messages[len(req.Messages)-1].Content
		}

		// 生成模拟回复
		response := c.generateMockResponse(lastMsg, req.Model)

		// 逐字发送，模拟流式效果
		runes := []rune(response)
		chunkSize := 1
		if len(runes) > 50 {
			chunkSize = 2
		}

		for i := 0; i < len(runes); i += chunkSize {
			select {
			case <-c.ctx.Done():
				return
			case <-stopChan:
				return
			default:
			}

			end := i + chunkSize
			if end > len(runes) {
				end = len(runes)
			}

			ch <- ChatChunk{
				Content: string(runes[i:end]),
				Done:    false,
			}

			// 模拟打字延迟
			delay := time.Duration(20+rand.Intn(80)) * time.Millisecond
			time.Sleep(delay)
		}

		// 发送完成标记
		ch <- ChatChunk{
			Content: "",
			Done:    true,
		}
	}()

	return ch, nil
}

// generateMockResponse 生成模拟回复
func (c *Client) generateMockResponse(userMsg string, model string) string {
	userMsg = strings.TrimSpace(userMsg)

	if userMsg == "" {
		return "你好！有什么我可以帮助你的吗？"
	}

	// 根据关键词生成不同回复
	lowerMsg := strings.ToLower(userMsg)

	switch {
	case strings.Contains(lowerMsg, "你好") || strings.Contains(lowerMsg, "hello") || strings.Contains(lowerMsg, "hi"):
		return fmt.Sprintf("你好！我是基于 %s 模型的 AI 助手，很高兴为你服务！\n\n你可以问我任何问题，我会尽力帮助你。", getModelDisplayName(model))

	case strings.Contains(lowerMsg, "你是谁") || strings.Contains(lowerMsg, "介绍"):
		return fmt.Sprintf(`我是一个桌面端 AI 助手，当前使用 **%s** 模型。

### 功能特点：
- 💬 多轮对话，支持上下文记忆
- 🔄 一键切换不同模型
- 📑 会话管理，支持多个独立对话
- 💾 本地保存对话历史
- ⚡ 流式回复，打字机效果
- 🎨 Markdown 渲染，代码高亮

你可以在左侧切换不同会话，在顶部切换模型。`, getModelDisplayName(model))

	case strings.Contains(lowerMsg, "代码") || strings.Contains(lowerMsg, "code"):
		bt := "`"
		return "好的，这是一个 Go 语言的示例代码：\n\n" +
			"```go\n" +
			"package main\n\n" +
			`import "fmt"` + "\n\n" +
			"func main() {\n" +
			`    fmt.Println("Hello, CC GUI!")` + "\n" +
			"}\n" +
			"```\n\n" +
			"**说明：**\n" +
			"- 这是一个最简单的 Go 程序\n" +
			"- 使用 " + bt + "fmt.Println" + bt + " 输出文本\n" +
			"- 保存为 " + bt + "main.go" + bt + " 后用 " + bt + "go run main.go" + bt + " 运行\n\n" +
			"需要我帮你写其他语言的代码吗？"

	case strings.Contains(lowerMsg, "谢谢") || strings.Contains(lowerMsg, "thanks"):
		return "不客气！如果还有其他问题，随时可以问我 😊"

	case strings.Contains(lowerMsg, "模型"):
		return `当前支持以下模型：
1. **GPT-4** - 最强大的模型，适合复杂任务
2. **GPT-3.5 Turbo** - 快速且经济，适合日常对话
3. **Claude 3 Opus** - Anthropic 顶级模型
4. **Claude 3 Sonnet** - 平衡性能与速度
5. **通义千问 Max** - 阿里通义千问大模型
6. **智谱 GLM-4** - 智谱AI大模型

你可以在顶部的下拉菜单中切换模型。`

	default:
		// 默认回复
		return fmt.Sprintf(`关于「%s」这个问题，我收到了！

这是一个演示版本，目前使用模拟回复。你可以：

1. **测试界面功能**：试试新建对话、切换会话、切换模型
2. **测试 Markdown**：代码块、**粗体**、*斜体*、列表都支持
3. **测试流式效果**：回复会逐字显示，就像真的在打字一样

> 提示：后续接入真实 CC API 后，这里就会返回真实的 AI 回复了。

你还想测试什么功能？`, truncateString(userMsg, 50))
	}
}

func getModelDisplayName(modelID string) string {
	names := map[string]string{
		"gpt-4":          "GPT-4",
		"gpt-3.5-turbo":  "GPT-3.5 Turbo",
		"claude-3-opus":  "Claude 3 Opus",
		"claude-3-sonnet": "Claude 3 Sonnet",
		"qwen-max":       "通义千问 Max",
		"glm-4":          "智谱 GLM-4",
	}
	if name, ok := names[modelID]; ok {
		return name
	}
	return modelID
}

func truncateString(s string, maxLen int) string {
	runes := []rune(s)
	if len(runes) <= maxLen {
		return s
	}
	return string(runes[:maxLen]) + "..."
}
