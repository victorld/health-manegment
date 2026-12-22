package repository

import (
	"gorm.io/gorm"

	"health-manegment/internal/model"
)

// MemberRepository 成员档案数据访问
type MemberRepository struct {
	db *gorm.DB
}

func NewMemberRepository(db *gorm.DB) *MemberRepository {
	return &MemberRepository{db: db}
}

func (r *MemberRepository) Create(m *model.Member) error {
	return r.db.Create(m).Error
}

func (r *MemberRepository) FindAll() ([]model.Member, error) {
	var list []model.Member
	err := r.db.Order("created_at DESC, id DESC").Find(&list).Error
	return list, err
}

func (r *MemberRepository) FindByID(id uint) (*model.Member, error) {
	var m model.Member
	if err := r.db.First(&m, id).Error; err != nil {
		return nil, err
	}
	return &m, nil
}

func (r *MemberRepository) Save(m *model.Member) error {
	return r.db.Save(m).Error
}

// DeleteCascade 软删除成员，并级联软删除其病历/体检记录、硬删除附件与体检结果（磁盘文件保留）
func (r *MemberRepository) DeleteCascade(id uint) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("member_id = ?", id).Delete(&model.MedicalRecord{}).Error; err != nil {
			return err
		}
		if err := tx.Where("member_id = ?", id).Delete(&model.Attachment{}).Error; err != nil {
			return err
		}
		if err := tx.Where("member_id = ?", id).Delete(&model.CheckupResult{}).Error; err != nil {
			return err
		}
		if err := tx.Where("member_id = ?", id).Delete(&model.CheckupAttachment{}).Error; err != nil {
			return err
		}
		if err := tx.Where("member_id = ?", id).Delete(&model.CheckupExam{}).Error; err != nil {
			return err
		}
		res := tx.Delete(&model.Member{}, id)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return gorm.ErrRecordNotFound
		}
		return nil
	})
}
