package database

import (
	"errors"
	"fmt"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"health-manegment/internal/model"
)

// ensureDefaultAccount 按环境变量配置幂等创建初始账号，已存在时不覆盖密码
func ensureDefaultAccount(db *gorm.DB, username, password string) error {
	if username == "" && password == "" {
		return nil
	}
	if username == "" || password == "" {
		return fmt.Errorf("初始账号配置不完整：INIT_ACCOUNT_USERNAME 与 INIT_ACCOUNT_PASSWORD 需同时配置")
	}
	var acc model.Account
	err := db.Where("username = ?", username).First(&acc).Error
	if err == nil {
		return nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	return db.Create(&model.Account{
		Username:     username,
		PasswordHash: string(hash),
		Status:       model.AccountActive,
	}).Error
}
