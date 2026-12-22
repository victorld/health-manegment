package service

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"strings"
	"time"

	"gorm.io/gorm"

	"health-manegment/internal/apperr"
	"health-manegment/internal/model"
	"health-manegment/internal/repository"
)

const (
	// SessionCookieName 登录会话 Cookie 名称
	SessionCookieName = "hm_session"
	// SessionTTL 登录会话有效期
	SessionTTL = 7 * 24 * time.Hour
	sessionExpiredMessage = "未登录或登录已过期"
)

func trimSpace(s string) string {
	return strings.TrimSpace(s)
}

// AuthService 登录、会话校验与登出业务逻辑
type AuthService struct {
	accounts   *repository.AccountRepository
	sessions   *repository.SessionRepository
	accountSvc *AccountService
	guard      *LoginGuard
}

func NewAuthService(accounts *repository.AccountRepository, sessions *repository.SessionRepository, accountSvc *AccountService, guard *LoginGuard) *AuthService {
	return &AuthService{accounts: accounts, sessions: sessions, accountSvc: accountSvc, guard: guard}
}

func generateToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

// Login 校验登录并创建会话；被防爆破锁定或凭证错误时统一返回 401
func (s *AuthService) Login(username, password, clientIP string) (string, time.Time, *AccountDTO, error) {
	username = trimSpace(username)
	if !s.guard.Allowed(clientIP, username) {
		return "", time.Time{}, nil, apperr.Unauthorized(loginFailedMessage)
	}
	acc, err := s.accountSvc.Authenticate(username, password)
	if err != nil {
		var ae *apperr.Error
		if errors.As(err, &ae) && ae.Status == 401 {
			s.guard.RecordFailure(clientIP, username)
		}
		return "", time.Time{}, nil, err
	}

	token, err := generateToken()
	if err != nil {
		return "", time.Time{}, nil, err
	}
	now := time.Now()
	expiresAt := now.Add(SessionTTL)
	sess := &model.Session{
		TokenHash: hashToken(token),
		AccountID: acc.ID,
		ExpiresAt: expiresAt,
	}
	if err := s.sessions.Create(sess); err != nil {
		return "", time.Time{}, nil, err
	}
	_ = s.sessions.DeleteExpired(now)

	acc.LastLoginAt = &now
	if err := s.accounts.Save(acc); err != nil {
		return "", time.Time{}, nil, err
	}
	s.guard.Reset(clientIP, username)
	return token, expiresAt, toAccountDTO(acc), nil
}

// VerifySession 校验会话 token，返回当前账号信息与账号 ID
func (s *AuthService) VerifySession(token string) (*AccountDTO, uint, error) {
	if token == "" {
		return nil, 0, apperr.Unauthorized(sessionExpiredMessage)
	}
	hash := hashToken(token)
	sess, err := s.sessions.FindByTokenHash(hash)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, 0, apperr.Unauthorized(sessionExpiredMessage)
		}
		return nil, 0, err
	}
	if !sess.ExpiresAt.After(time.Now()) {
		_ = s.sessions.DeleteByTokenHash(hash)
		return nil, 0, apperr.Unauthorized(sessionExpiredMessage)
	}
	acc, err := s.accounts.FindByID(sess.AccountID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			_ = s.sessions.DeleteByTokenHash(hash)
			return nil, 0, apperr.Unauthorized(sessionExpiredMessage)
		}
		return nil, 0, err
	}
	if acc.Status != model.AccountActive {
		return nil, 0, apperr.Unauthorized(sessionExpiredMessage)
	}
	return toAccountDTO(acc), acc.ID, nil
}

// Logout 删除会话，不存在也视为成功
func (s *AuthService) Logout(token string) error {
	if token == "" {
		return nil
	}
	return s.sessions.DeleteByTokenHash(hashToken(token))
}
