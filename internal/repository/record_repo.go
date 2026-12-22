package repository

import (
	"time"

	"gorm.io/gorm"

	"health-manegment/internal/model"
)

// RecordFilter 病历列表筛选条件
type RecordFilter struct {
	RecordType string
	StartDate  *time.Time
	EndDate    *time.Time
	Keyword    string
}

// RecordRepository 病历数据访问
type RecordRepository struct {
	db *gorm.DB
}

func NewRecordRepository(db *gorm.DB) *RecordRepository {
	return &RecordRepository{db: db}
}

func (r *RecordRepository) Create(rec *model.MedicalRecord) error {
	return r.db.Create(rec).Error
}

func (r *RecordRepository) FindByID(id uint) (*model.MedicalRecord, error) {
	var rec model.MedicalRecord
	err := r.db.Preload("Attachments", func(db *gorm.DB) *gorm.DB {
		return db.Order("id ASC")
	}).First(&rec, id).Error
	if err != nil {
		return nil, err
	}
	return &rec, nil
}

func (r *RecordRepository) Save(rec *model.MedicalRecord) error {
	return r.db.Omit("Attachments").Save(rec).Error
}

func (r *RecordRepository) filteredQuery(memberID uint, f RecordFilter) *gorm.DB {
	q := r.db.Model(&model.MedicalRecord{}).Where("member_id = ?", memberID)
	if f.RecordType != "" {
		q = q.Where("record_type = ?", f.RecordType)
	}
	if f.StartDate != nil {
		q = q.Where("visit_date >= ?", *f.StartDate)
	}
	if f.EndDate != nil {
		q = q.Where("visit_date < ?", f.EndDate.AddDate(0, 0, 1))
	}
	if f.Keyword != "" {
		kw := "%" + f.Keyword + "%"
		q = q.Where("(title LIKE ? OR hospital LIKE ? OR diagnosis LIKE ? OR chief_complaint LIKE ?)", kw, kw, kw, kw)
	}
	return q
}

// List 按就诊日期倒序分页查询某成员病历
func (r *RecordRepository) List(memberID uint, f RecordFilter, page, pageSize int) ([]model.MedicalRecord, int64, error) {
	var total int64
	if err := r.filteredQuery(memberID, f).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var list []model.MedicalRecord
	err := r.filteredQuery(memberID, f).
		Preload("Attachments", func(db *gorm.DB) *gorm.DB {
			return db.Order("id ASC")
		}).
		Order("visit_date DESC, id DESC").
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		Find(&list).Error
	if err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

// Delete 软删除病历并硬删除其附件记录，返回被删除的附件用于清理磁盘文件
func (r *RecordRepository) Delete(id uint) ([]model.Attachment, error) {
	var atts []model.Attachment
	err := r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("record_id = ?", id).Find(&atts).Error; err != nil {
			return err
		}
		res := tx.Delete(&model.MedicalRecord{}, id)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return gorm.ErrRecordNotFound
		}
		return tx.Where("record_id = ?", id).Delete(&model.Attachment{}).Error
	})
	return atts, err
}

func (r *RecordRepository) CountByMember(memberID uint) (int64, error) {
	var count int64
	err := r.db.Model(&model.MedicalRecord{}).Where("member_id = ?", memberID).Count(&count).Error
	return count, err
}

func (r *RecordRepository) LatestByMember(memberID uint) (*model.MedicalRecord, error) {
	var rec model.MedicalRecord
	err := r.db.Where("member_id = ?", memberID).Order("visit_date DESC, id DESC").First(&rec).Error
	if err != nil {
		return nil, err
	}
	return &rec, nil
}
