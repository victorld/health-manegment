package repository

import (
	"time"

	"gorm.io/gorm"

	"health-manegment/internal/model"
)

// SessionRepository 登录会话数据访问
type SessionRepository struct {
	db *gorm.DB
}

func NewSessionRepository(db *gorm.DB) *SessionRepository {
	return &SessionRepository{db: db}
}

func (r *SessionRepository) Create(s *model.Session) error {
	return r.db.Create(s).Error
}

func (r *SessionRepository) FindByTokenHash(hash string) (*model.Session, error) {
	var s model.Session
	if err := r.db.Where("token_hash = ?", hash).First(&s).Error; err != nil {
		return nil, err
	}
	return &s, nil
}

func (r *SessionRepository) DeleteByTokenHash(hash string) error {
	return r.db.Where("token_hash = ?", hash).Delete(&model.Session{}).Error
}

func (r *SessionRepository) DeleteByAccountID(accountID uint) error {
	return r.db.Where("account_id = ?", accountID).Delete(&model.Session{}).Error
}

func (r *SessionRepository) DeleteByAccountIDExcept(accountID uint, tokenHash string) error {
	return r.db.Where("account_id = ? AND token_hash <> ?", accountID, tokenHash).Delete(&model.Session{}).Error
}

func (r *SessionRepository) DeleteExpired(now time.Time) error {
	return r.db.Where("expires_at <= ?", now).Delete(&model.Session{}).Error
}
