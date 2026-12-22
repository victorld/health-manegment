package repository

import (
	"gorm.io/gorm"

	"health-manegment/internal/model"
)

// AccountRepository 账号数据访问
type AccountRepository struct {
	db *gorm.DB
}

func NewAccountRepository(db *gorm.DB) *AccountRepository {
	return &AccountRepository{db: db}
}

func (r *AccountRepository) Create(acc *model.Account) error {
	return r.db.Create(acc).Error
}

func (r *AccountRepository) FindByID(id uint) (*model.Account, error) {
	var acc model.Account
	if err := r.db.First(&acc, id).Error; err != nil {
		return nil, err
	}
	return &acc, nil
}

func (r *AccountRepository) FindByUsername(username string) (*model.Account, error) {
	var acc model.Account
	if err := r.db.Where("username = ?", username).First(&acc).Error; err != nil {
		return nil, err
	}
	return &acc, nil
}

func (r *AccountRepository) List() ([]*model.Account, error) {
	var list []*model.Account
	if err := r.db.Order("id ASC").Find(&list).Error; err != nil {
		return nil, err
	}
	return list, nil
}

func (r *AccountRepository) Save(acc *model.Account) error {
	return r.db.Save(acc).Error
}

func (r *AccountRepository) Delete(acc *model.Account) error {
	return r.db.Delete(acc).Error
}
