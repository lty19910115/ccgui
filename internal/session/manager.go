package session

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/google/uuid"
)

// Message 单条消息
type Message struct {
	ID        string    `json:"id"`
	Role      string    `json:"role"` // "user" | "assistant" | "system"
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"createdAt"`
}

// Session 对话会话
type Session struct {
	ID        string    `json:"id"`
	Title     string    `json:"title"`
	Model     string    `json:"model"`
	Messages  []Message `json:"messages"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

var (
	instance *SessionManager
	once     sync.Once
)

// SessionManager 会话管理器
type SessionManager struct {
	sessions    map[string]*Session
	storagePath string
	mu          sync.RWMutex
}

// GetSessionManager 获取会话管理器单例
func GetSessionManager() *SessionManager {
	once.Do(func() {
		instance = &SessionManager{}
		instance.init()
	})
	return instance
}

func (sm *SessionManager) init() {
	configDir, _ := os.UserConfigDir()
	sm.storagePath = filepath.Join(configDir, "ccgui", "sessions")
	os.MkdirAll(sm.storagePath, 0755)
	sm.sessions = make(map[string]*Session)
	sm.loadAll()
}

func (sm *SessionManager) loadAll() {
	files, _ := filepath.Glob(filepath.Join(sm.storagePath, "*.json"))
	for _, f := range files {
		data, err := os.ReadFile(f)
		if err != nil {
			continue
		}
		var s Session
		if err := json.Unmarshal(data, &s); err != nil {
			continue
		}
		sm.sessions[s.ID] = &s
	}
}

func (sm *SessionManager) save(s *Session) error {
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	path := filepath.Join(sm.storagePath, s.ID+".json")
	return os.WriteFile(path, data, 0644)
}

func (sm *SessionManager) deleteFile(id string) {
	os.Remove(filepath.Join(sm.storagePath, id+".json"))
}

// CreateSession 创建新会话
func (sm *SessionManager) CreateSession(model string) *Session {
	sm.mu.Lock()
	defer sm.mu.Unlock()

	now := time.Now()
	s := &Session{
		ID:        uuid.New().String(),
		Title:     "新对话",
		Model:     model,
		Messages:  []Message{},
		CreatedAt: now,
		UpdatedAt: now,
	}
	sm.sessions[s.ID] = s
	sm.save(s)
	return s
}

// GetSessions 获取所有会话（按更新时间倒序）
func (sm *SessionManager) GetSessions() []*Session {
	sm.mu.RLock()
	defer sm.mu.RUnlock()

	result := make([]*Session, 0, len(sm.sessions))
	for _, s := range sm.sessions {
		result = append(result, s)
	}
	// 按更新时间倒序
	for i := 0; i < len(result)-1; i++ {
		for j := i + 1; j < len(result); j++ {
			if result[i].UpdatedAt.Before(result[j].UpdatedAt) {
				result[i], result[j] = result[j], result[i]
			}
		}
	}
	return result
}

// GetSession 获取单个会话
func (sm *SessionManager) GetSession(id string) *Session {
	sm.mu.RLock()
	defer sm.mu.RUnlock()
	return sm.sessions[id]
}

// UpdateSession 更新会话信息（重命名等）
func (sm *SessionManager) UpdateSession(id string, title string) error {
	sm.mu.Lock()
	defer sm.mu.Unlock()

	s, ok := sm.sessions[id]
	if !ok {
		return nil
	}
	s.Title = title
	s.UpdatedAt = time.Now()
	return sm.save(s)
}

// DeleteSession 删除会话
func (sm *SessionManager) DeleteSession(id string) error {
	sm.mu.Lock()
	defer sm.mu.Unlock()

	delete(sm.sessions, id)
	sm.deleteFile(id)
	return nil
}

// AddMessage 向会话添加消息
func (sm *SessionManager) AddMessage(sessionID string, msg Message) error {
	sm.mu.Lock()
	defer sm.mu.Unlock()

	s, ok := sm.sessions[sessionID]
	if !ok {
		return nil
	}
	s.Messages = append(s.Messages, msg)
	s.UpdatedAt = time.Now()
	return sm.save(s)
}

// MessageCount 获取会话消息数
func (sm *SessionManager) MessageCount(sessionID string) int {
	sm.mu.RLock()
	defer sm.mu.RUnlock()

	s, ok := sm.sessions[sessionID]
	if !ok {
		return 0
	}
	return len(s.Messages)
}

// UpdateMessage 更新消息内容
func (sm *SessionManager) UpdateMessage(sessionID string, messageID string, content string) error {
	sm.mu.Lock()
	defer sm.mu.Unlock()

	s, ok := sm.sessions[sessionID]
	if !ok {
		return nil
	}
	for i := range s.Messages {
		if s.Messages[i].ID == messageID {
			s.Messages[i].Content = content
			s.UpdatedAt = time.Now()
			break
		}
	}
	return sm.save(s)
}

// SetSessionModel 设置会话使用的模型
func (sm *SessionManager) SetSessionModel(sessionID string, model string) error {
	sm.mu.Lock()
	defer sm.mu.Unlock()

	s, ok := sm.sessions[sessionID]
	if !ok {
		return nil
	}
	s.Model = model
	s.UpdatedAt = time.Now()
	return sm.save(s)
}
