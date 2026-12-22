package repository

import (
	"gorm.io/gorm"

	"health-manegment/internal/model"
)

// AttachmentRepository 附件数据访问
type AttachmentRepository struct {
	db *gorm.DB
}

func NewAttachmentRepository(db *gorm.DB) *AttachmentRepository {
	return &AttachmentRepository{db: db}
}

func (r *AttachmentRepository) Create(att *model.Attachment) error {
	return r.db.Create(att).Error
}

func (r *AttachmentRepository) FindByID(id uint) (*model.Attachment, error) {
	var att model.Attachment
	if err := r.db.First(&att, id).Error; err != nil {
		return nil, err
	}
	return &att, nil
}

func (r *AttachmentRepository) Delete(att *model.Attachment) error {
	return r.db.Delete(att).Error
}
