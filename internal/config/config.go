package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
)

// CCConfig CC 连接配置
type CCConfig struct {
	BaseURL     string  `json:"baseUrl"`
	APIKey      string  `json:"apiKey"`
	Temperature float64 `json:"temperature"`
	MaxTokens   int     `json:"maxTokens"`
	DefaultModel string `json:"defaultModel"`
}

// AppConfig 应用配置
type AppConfig struct {
	CC      CCConfig `json:"cc"`
	AutoConnect bool `json:"autoConnect"`
}

var (
	instance *ConfigManager
	once     sync.Once
)

// ConfigManager 配置管理器
type ConfigManager struct {
	config   *AppConfig
	configPath string
	mu       sync.RWMutex
}

// GetConfigManager 获取配置管理器单例
func GetConfigManager() *ConfigManager {
	once.Do(func() {
		instance = &ConfigManager{}
		instance.init()
	})
	return instance
}

func (cm *ConfigManager) init() {
	configDir, _ := os.UserConfigDir()
	cm.configPath = filepath.Join(configDir, "ccgui", "config.json")
	cm.config = cm.defaultConfig()
	cm.Load()
}

func (cm *ConfigManager) defaultConfig() *AppConfig {
	return &AppConfig{
		CC: CCConfig{
			BaseURL:      "http://localhost:8080",
			APIKey:       "",
			Temperature:  0.7,
			MaxTokens:    4096,
			DefaultModel: "gpt-4",
		},
		AutoConnect: true,
	}
}

// Load 加载配置
func (cm *ConfigManager) Load() *AppConfig {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	data, err := os.ReadFile(cm.configPath)
	if err != nil {
		// 文件不存在，保存默认配置
		cm.save()
		return cm.config
	}

	var cfg AppConfig
	if err := json.Unmarshal(data, &cfg); err != nil {
		return cm.config
	}
	cm.config = &cfg
	return cm.config
}

// Save 保存配置
func (cm *ConfigManager) Save(cfg *AppConfig) error {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	cm.config = cfg
	return cm.save()
}

func (cm *ConfigManager) save() error {
	dir := filepath.Dir(cm.configPath)
	os.MkdirAll(dir, 0755)

	data, err := json.MarshalIndent(cm.config, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(cm.configPath, data, 0644)
}

// Get 获取当前配置
func (cm *ConfigManager) Get() *AppConfig {
	cm.mu.RLock()
	defer cm.mu.RUnlock()
	return cm.config
}
