package main

import (
	"context"
	"strings"
	"time"

	"ccgui/internal/cc"
	"ccgui/internal/config"
	"ccgui/internal/model"
	"ccgui/internal/session"

	"github.com/google/uuid"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// App 应用结构体
type App struct {
	ctx             context.Context
	configManager   *config.ConfigManager
	sessionManager  *session.SessionManager
	modelManager    *model.ModelManager
	ccClient        *cc.Client
	isConnected     bool
	currentSessionID string
}

// NewApp 创建新的 App 实例
func NewApp() *App {
	return &App{
		configManager:  config.GetConfigManager(),
		sessionManager: session.GetSessionManager(),
		modelManager:   model.GetModelManager(),
		ccClient:       cc.GetClient(),
	}
}

// InitialState 初始状态，前端挂载后主动拉取
type InitialState struct {
	Connected      bool              `json:"connected"`
	Models         []*model.Model    `json:"models"`
	Sessions       []*session.Session `json:"sessions"`
	CurrentSession *session.Session  `json:"currentSession"`
	CurrentModel   string            `json:"currentModel"`
	Config         *config.AppConfig  `json:"config"`
}

// startup 应用启动时调用
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx

	// 1. 加载配置
	cfg := a.configManager.Get()

	// 2. 初始化 CC 客户端
	a.ccClient.Init(&cfg.CC)

	// 3. 模拟版本：直接连接成功（真实版本改为实际 Ping）
	a.isConnected = true
	_ = a.ccClient.Ping() // 模拟 Ping 总是成功

	// 4. 准备会话
	sessions := a.sessionManager.GetSessions()
	if len(sessions) == 0 {
		newSession := a.sessionManager.CreateSession(cfg.CC.DefaultModel)
		a.currentSessionID = newSession.ID
	} else {
		a.currentSessionID = sessions[0].ID
	}
}

// GetInitialState 获取初始状态（前端挂载后主动调用，避免事件时序问题）
func (a *App) GetInitialState() InitialState {
	sessions := a.sessionManager.GetSessions()
	var currentSession *session.Session
	if a.currentSessionID != "" {
		currentSession = a.sessionManager.GetSession(a.currentSessionID)
	}

	return InitialState{
		Connected:      a.isConnected,
		Models:         a.modelManager.GetModels(),
		Sessions:       sessions,
		CurrentSession: currentSession,
		CurrentModel:   a.modelManager.GetCurrentModel(),
		Config:         a.configManager.Get(),
	}
}

// GetConfig 获取当前配置
func (a *App) GetConfig() config.AppConfig {
	return *a.configManager.Get()
}

// SaveConfig 保存配置
func (a *App) SaveConfig(cfg config.AppConfig) error {
	err := a.configManager.Save(&cfg)
	if err != nil {
		return err
	}
	// 重新初始化客户端
	a.ccClient.Init(&cfg.CC)
	return a.ccClient.Ping()
}

// GetModels 获取可用模型列表
func (a *App) GetModels() []*model.Model {
	return a.modelManager.GetModels()
}

// GetCurrentModel 获取当前模型
func (a *App) GetCurrentModel() string {
	s := a.sessionManager.GetSession(a.currentSessionID)
	if s != nil {
		return s.Model
	}
	return a.modelManager.GetCurrentModel()
}

// SetCurrentModel 切换当前会话的模型
func (a *App) SetCurrentModel(modelID string) error {
	if a.currentSessionID != "" {
		a.sessionManager.SetSessionModel(a.currentSessionID, modelID)
	}
	a.modelManager.SetCurrentModel(modelID)
	runtime.EventsEmit(a.ctx, "model:changed", modelID)
	return nil
}

// GetSessions 获取所有会话
func (a *App) GetSessions() []*session.Session {
	return a.sessionManager.GetSessions()
}

// GetCurrentSession 获取当前会话
func (a *App) GetCurrentSession() *session.Session {
	if a.currentSessionID == "" {
		return nil
	}
	return a.sessionManager.GetSession(a.currentSessionID)
}

// CreateSession 创建新会话
func (a *App) CreateSession() *session.Session {
	currentModel := a.GetCurrentModel()
	s := a.sessionManager.CreateSession(currentModel)
	a.currentSessionID = s.ID
	runtime.EventsEmit(a.ctx, "session:created", s)
	runtime.EventsEmit(a.ctx, "session:switched", s)
	return s
}

// SwitchSession 切换到指定会话
func (a *App) SwitchSession(sessionID string) *session.Session {
	s := a.sessionManager.GetSession(sessionID)
	if s != nil {
		a.currentSessionID = sessionID
		a.modelManager.SetCurrentModel(s.Model)
		runtime.EventsEmit(a.ctx, "session:switched", s)
		runtime.EventsEmit(a.ctx, "model:changed", s.Model)
	}
	return s
}

// RenameSession 重命名会话
func (a *App) RenameSession(sessionID string, title string) error {
	return a.sessionManager.UpdateSession(sessionID, title)
}

// DeleteSession 删除会话
func (a *App) DeleteSession(sessionID string) error {
	err := a.sessionManager.DeleteSession(sessionID)
	if err != nil {
		return err
	}

	// 如果删除的是当前会话，切换到第一个
	if a.currentSessionID == sessionID {
		sessions := a.sessionManager.GetSessions()
		if len(sessions) > 0 {
			a.currentSessionID = sessions[0].ID
			runtime.EventsEmit(a.ctx, "session:switched", sessions[0])
		} else {
			// 没有会话了，创建新的
			s := a.sessionManager.CreateSession(a.modelManager.GetCurrentModel())
			a.currentSessionID = s.ID
			runtime.EventsEmit(a.ctx, "session:created", s)
			runtime.EventsEmit(a.ctx, "session:switched", s)
		}
	}

	runtime.EventsEmit(a.ctx, "session:deleted", sessionID)
	return nil
}

// IsConnected 获取连接状态
func (a *App) IsConnected() bool {
	return a.ccClient.IsConnected()
}

// ChatRequest 聊天请求参数
type ChatRequest struct {
	Message string `json:"message"`
}

// SendMessage 发送消息
func (a *App) SendMessage(req ChatRequest) error {
	if a.currentSessionID == "" {
		s := a.CreateSession()
		a.currentSessionID = s.ID
	}

	s := a.sessionManager.GetSession(a.currentSessionID)
	if s == nil {
		return nil
	}

	msg := strings.TrimSpace(req.Message)
	if msg == "" {
		return nil
	}

	// 1. 添加用户消息
	userMsg := session.Message{
		ID:        uuid.New().String(),
		Role:      "user",
		Content:   msg,
		CreatedAt: time.Now(),
	}
	a.sessionManager.AddMessage(a.currentSessionID, userMsg)
	runtime.EventsEmit(a.ctx, "chat:user_message", userMsg)

	// 2. 准备发送给 CC 的消息列表
	var ccMsgs []cc.ChatMessage
	for _, m := range s.Messages {
		ccMsgs = append(ccMsgs, cc.ChatMessage{
			Role:    m.Role,
			Content: m.Content,
		})
	}
	// 添加当前用户消息（因为上面 AddMessage 已经保存了，但我们需要发送给CC）
	ccMsgs = append(ccMsgs, cc.ChatMessage{
		Role:    "user",
		Content: msg,
	})

	// 3. 创建 AI 消息
	aiMsgID := uuid.New().String()
	aiMsg := session.Message{
		ID:        aiMsgID,
		Role:      "assistant",
		Content:   "",
		CreatedAt: time.Now(),
	}
	runtime.EventsEmit(a.ctx, "chat:assistant_start", aiMsg)

	// 4. 调用 CC 流式 API
	go func() {
		cfg := a.configManager.Get()
		stream, err := a.ccClient.ChatStream(a.ctx, cc.ChatRequest{
			Model:       s.Model,
			Messages:    ccMsgs,
			Temperature: cfg.CC.Temperature,
			MaxTokens:   cfg.CC.MaxTokens,
		})

		if err != nil {
			runtime.EventsEmit(a.ctx, "chat:error", err.Error())
			return
		}

		var fullContent strings.Builder
		for chunk := range stream {
			if chunk.Done {
				break
			}
			if chunk.Content != "" {
				fullContent.WriteString(chunk.Content)
				runtime.EventsEmit(a.ctx, "chat:assistant_chunk", map[string]interface{}{
					"messageId": aiMsgID,
					"content":   chunk.Content,
				})
			}
		}

		// 5. 保存完整消息
		aiMsg.Content = fullContent.String()
		a.sessionManager.AddMessage(a.currentSessionID, aiMsg)

		// 6. 如果是第一条消息，自动生成标题
		if a.sessionManager.MessageCount(a.currentSessionID) == 2 {
			title := a.generateTitle(msg)
			a.sessionManager.UpdateSession(a.currentSessionID, title)
			runtime.EventsEmit(a.ctx, "session:renamed", map[string]interface{}{
				"id":    a.currentSessionID,
				"title": title,
			})
		}

		runtime.EventsEmit(a.ctx, "chat:assistant_done", map[string]interface{}{
			"messageId": aiMsgID,
			"content":   aiMsg.Content,
		})
	}()

	return nil
}

// StopGeneration 停止生成
func (a *App) StopGeneration() {
	a.ccClient.StopGeneration()
}

// generateTitle 根据首条消息生成标题
func (a *App) generateTitle(firstMsg string) string {
	title := strings.TrimSpace(firstMsg)
	// 截断过长的标题
	runes := []rune(title)
	if len(runes) > 20 {
		title = string(runes[:20]) + "..."
	}
	if title == "" {
		title = "新对话"
	}
	return title
}
