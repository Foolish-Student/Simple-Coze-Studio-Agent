package storage

import "simple-coze-studio/models"

// Storage 存储接口
type Storage interface {
	// Session 相关操作
	SaveSession(session *models.Session) error
	GetSession(sessionID string) (*models.Session, error)
	ListSessions() ([]*models.Session, error)
	DeleteSession(sessionID string) error

	// Message 相关操作
	SaveMessage(message *models.Message) error
	GetMessage(messageID string) (*models.Message, error)
	GetMessages(sessionID string, limit, offset int) ([]*models.Message, error)
	DeleteMessage(messageID string) error
	DeleteMessages(sessionID string) error
}
