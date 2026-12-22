package service

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"regexp"
	"time"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"health-manegment/internal/apperr"
	"health-manegment/internal/model"
	"health-manegment/internal/repository"
)

const (
	loginFailedMessage = "账号或密码错误"
	accountNotFound    = "账号不存在"
)

var usernamePattern = regexp.MustCompile(`^[A-Za-z0-9_.-]{3,50}$`)

// 账号不存在时用于比对的假哈希，减小与真实校验的时间差
var dummyPasswordHash = func() []byte {
	h, err := bcrypt.GenerateFromPassword([]byte("dummy-password-for-timing"), bcrypt.DefaultCost)
	if err != nil {
		return nil
	}
	return h
}()

// hashToken 计算会话 token 的 SHA-256 十六进制摘要
func hashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

// AccountCreateInput 创建账号入参
type AccountCreateInput struct {
	Username string `json:"username"`
	Password string `json:"password"`
	Status   string `json:"status"`
}

// AccountUpdateInput 更新账号入参，至少提供一个字段
type AccountUpdateInput struct {
	Password *string `json:"password"`
	Status   *string `json:"status"`
}

// AccountDTO 账号返回结构，不包含密码哈希
type AccountDTO struct {
	ID          uint       `json:"id"`
	Username    string     `json:"username"`
	Status      string     `json:"status"`
	StatusText  string     `json:"status_text"`
	LastLoginAt *time.Time `json:"last_login_at"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

func toAccountDTO(a *model.Account) *AccountDTO {
	status := a.Status
	if status == "" {
		status = model.AccountActive
	}
	statusText := model.AccountStatusText[status]
	if statusText == "" {
		statusText = status
	}
	var lastLogin *time.Time
	if a.LastLoginAt != nil && !a.LastLoginAt.IsZero() {
		t := a.LastLoginAt.In(shanghai)
		lastLogin = &t
	}
	return &AccountDTO{
		ID:          a.ID,
		Username:    a.Username,
		Status:      status,
		StatusText:  statusText,
		LastLoginAt: lastLogin,
		CreatedAt:   a.CreatedAt.In(shanghai),
		UpdatedAt:   a.UpdatedAt.In(shanghai),
	}
}

func validateUsername(username string) error {
	if !usernamePattern.MatchString(username) {
		return apperr.BadRequest("用户名需为 3-50 位字母、数字或 _ . - 字符")
	}
	return nil
}

func validatePassword(password string) error {
	if len(password) < 6 || len(password) > 72 {
		return apperr.BadRequest("密码长度需为 6-72 个字符")
	}
	return nil
}

func validateAccountStatus(status string) error {
	if status != model.AccountActive && status != model.AccountDisabled {
		return apperr.BadRequest("账号状态不合法，可选值：active/disabled")
	}
	return nil
}

// AccountService 账号管理与认证业务逻辑
type AccountService struct {
	accounts *repository.AccountRepository
	sessions *repository.SessionRepository
}

func NewAccountService(accounts *repository.AccountRepository, sessions *repository.SessionRepository) *AccountService {
	return &AccountService{accounts: accounts, sessions: sessions}
}

// Create 创建账号，用户名重复返回 409
func (s *AccountService) Create(in AccountCreateInput) (*AccountDTO, error) {
	username := trimSpace(in.Username)
	if err := validateUsername(username); err != nil {
		return nil, err
	}
	if err := validatePassword(in.Password); err != nil {
		return nil, err
	}
	status := trimSpace(in.Status)
	if status == "" {
		status = model.AccountActive
	}
	if err := validateAccountStatus(status); err != nil {
		return nil, err
	}
	if _, err := s.accounts.FindByUsername(username); err == nil {
		return nil, apperr.Conflict("账号已存在")
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(in.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	acc := &model.Account{
		Username:     username,
		PasswordHash: string(hash),
		Status:       status,
	}
	if err := s.accounts.Create(acc); err != nil {
		return nil, err
	}
	return toAccountDTO(acc), nil
}

// List 返回全部账号，按 id 升序
func (s *AccountService) List() ([]AccountDTO, error) {
	accounts, err := s.accounts.List()
	if err != nil {
		return nil, err
	}
	list := make([]AccountDTO, 0, len(accounts))
	for _, a := range accounts {
		list = append(list, *toAccountDTO(a))
	}
	return list, nil
}

// Update 更新账号密码或状态，并撤销相关会话
func (s *AccountService) Update(id uint, in AccountUpdateInput, currentAccountID uint, currentToken string) (*AccountDTO, error) {
	if in.Password == nil && in.Status == nil {
		return nil, apperr.BadRequest("请至少提供一个更新字段")
	}
	acc, err := s.accounts.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperr.NotFound(accountNotFound)
		}
		return nil, err
	}

	var newHash string
	if in.Password != nil {
		if err := validatePassword(*in.Password); err != nil {
			return nil, err
		}
		hash, err := bcrypt.GenerateFromPassword([]byte(*in.Password), bcrypt.DefaultCost)
		if err != nil {
			return nil, err
		}
		newHash = string(hash)
	}

	var newStatus string
	if in.Status != nil {
		newStatus = trimSpace(*in.Status)
		if err := validateAccountStatus(newStatus); err != nil {
			return nil, err
		}
		if id == currentAccountID && newStatus == model.AccountDisabled {
			return nil, apperr.BadRequest("不能禁用当前登录账号")
		}
	}

	if newHash != "" {
		acc.PasswordHash = newHash
	}
	if newStatus != "" {
		acc.Status = newStatus
	}
	if err := s.accounts.Save(acc); err != nil {
		return nil, err
	}

	if newStatus == model.AccountDisabled {
		if err := s.sessions.DeleteByAccountID(acc.ID); err != nil {
			return nil, err
		}
	} else if newHash != "" {
		if id == currentAccountID && currentToken != "" {
			if err := s.sessions.DeleteByAccountIDExcept(acc.ID, hashToken(currentToken)); err != nil {
				return nil, err
			}
		} else if err := s.sessions.DeleteByAccountID(acc.ID); err != nil {
			return nil, err
		}
	}
	return toAccountDTO(acc), nil
}

// Delete 删除账号及其全部会话，禁止删除当前登录账号
func (s *AccountService) Delete(id uint, currentAccountID uint) error {
	if id == currentAccountID {
		return apperr.BadRequest("不能删除当前登录账号")
	}
	acc, err := s.accounts.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return apperr.NotFound(accountNotFound)
		}
		return err
	}
	if err := s.sessions.DeleteByAccountID(acc.ID); err != nil {
		return err
	}
	return s.accounts.Delete(acc)
}

// Authenticate 校验用户名与密码，任何失败均返回统一的 401 错误
func (s *AccountService) Authenticate(username, password string) (*model.Account, error) {
	acc, err := s.accounts.FindByUsername(username)
	if err != nil {
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, err
		}
		if dummyPasswordHash != nil {
			_ = bcrypt.CompareHashAndPassword(dummyPasswordHash, []byte(password))
		}
		return nil, apperr.Unauthorized(loginFailedMessage)
	}
	if bcrypt.CompareHashAndPassword([]byte(acc.PasswordHash), []byte(password)) != nil {
		return nil, apperr.Unauthorized(loginFailedMessage)
	}
	if acc.Status != model.AccountActive {
		return nil, apperr.Unauthorized(loginFailedMessage)
	}
	return acc, nil
}
