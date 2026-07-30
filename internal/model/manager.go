package model

import (
	"sync"
)

// Model AI 模型信息
type Model struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

var (
	instance *ModelManager
	once     sync.Once
)

// ModelManager 模型管理器
type ModelManager struct {
	models       []*Model
	currentModel string
	mu           sync.RWMutex
}

// GetModelManager 获取模型管理器单例
func GetModelManager() *ModelManager {
	once.Do(func() {
		instance = &ModelManager{}
		instance.init()
	})
	return instance
}

func (mm *ModelManager) init() {
	// 默认模型列表（模拟，后续从CC API获取）
	mm.models = []*Model{
		{ID: "gpt-4", Name: "GPT-4", Description: "最强大的模型，适合复杂任务"},
		{ID: "gpt-3.5-turbo", Name: "GPT-3.5 Turbo", Description: "快速且经济，适合日常对话"},
		{ID: "claude-3-opus", Name: "Claude 3 Opus", Description: "Anthropic 顶级模型"},
		{ID: "claude-3-sonnet", Name: "Claude 3 Sonnet", Description: "平衡性能与速度"},
		{ID: "qwen-max", Name: "通义千问 Max", Description: "阿里通义千问大模型"},
		{ID: "glm-4", Name: "智谱 GLM-4", Description: "智谱AI大模型"},
	}
	mm.currentModel = "gpt-4"
}

// GetModels 获取可用模型列表
func (mm *ModelManager) GetModels() []*Model {
	mm.mu.RLock()
	defer mm.mu.RUnlock()
	return mm.models
}

// GetCurrentModel 获取当前模型
func (mm *ModelManager) GetCurrentModel() string {
	mm.mu.RLock()
	defer mm.mu.RUnlock()
	return mm.currentModel
}

// SetCurrentModel 设置当前模型
func (mm *ModelManager) SetCurrentModel(modelID string) {
	mm.mu.Lock()
	defer mm.mu.Unlock()
	mm.currentModel = modelID
}

// SetModels 设置模型列表（从API更新）
func (mm *ModelManager) SetModels(models []*Model) {
	mm.mu.Lock()
	defer mm.mu.Unlock()
	mm.models = models
}
