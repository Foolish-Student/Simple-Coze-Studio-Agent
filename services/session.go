package services

import (
	"fmt"
	"simple-coze-studio/config"
	"simple-coze-studio/models"
	"simple-coze-studio/storage"
	"sync"
)

// SessionService 会话服务
type SessionService struct {
	storage storage.Storage
	config  *config.Config
	mu      sync.RWMutex
}

// NewSessionService 创建会话服务
func NewSessionService(storage storage.Storage, config *config.Config) *SessionService {
	return &SessionService{
		storage: storage,
		config:  config,
	}
}

// CreateSession 创建新会话
func (s *SessionService) CreateSession(title string) (*models.Session, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	session := models.NewSession(title, s.config.LLM.Model)

	if err := s.storage.SaveSession(session); err != nil {
		return nil, fmt.Errorf("保存会话失败: %w", err)
	}

	return session, nil
}

// GetSession 获取会话
func (s *SessionService) GetSession(sessionID string) (*models.Session, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	session, err := s.storage.GetSession(sessionID)
	if err != nil {
		return nil, fmt.Errorf("获取会话失败: %w", err)
	}

	return session, nil
}

// UpdateSession 更新会话
func (s *SessionService) UpdateSession(session *models.Session) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if err := s.storage.SaveSession(session); err != nil {
		return fmt.Errorf("更新会话失败: %w", err)
	}

	return nil
}

// ListSessions 列出所有会话
func (s *SessionService) ListSessions() ([]*models.Session, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	sessions, err := s.storage.ListSessions()
	if err != nil {
		return nil, fmt.Errorf("获取会话列表失败: %w", err)
	}

	return sessions, nil
}

// DeleteSession 删除会话
func (s *SessionService) DeleteSession(sessionID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	// 删除会话相关的消息
	if err := s.storage.DeleteMessages(sessionID); err != nil {
		return fmt.Errorf("删除会话消息失败: %w", err)
	}

	// 删除会话
	if err := s.storage.DeleteSession(sessionID); err != nil {
		return fmt.Errorf("删除会话失败: %w", err)
	}

	return nil
}

// UpdateSessionConfig 更新会话配置
func (s *SessionService) UpdateSessionConfig(sessionID string, config *models.AgentConfig) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	session, err := s.storage.GetSession(sessionID)
	if err != nil {
		return fmt.Errorf("获取会话失败: %w", err)
	}

	session.AgentConfig = config

	if err := s.storage.SaveSession(session); err != nil {
		return fmt.Errorf("更新会话配置失败: %w", err)
	}

	return nil
}
