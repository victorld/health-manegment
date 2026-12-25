package service

import (
	"errors"
	"fmt"
	"io"
	"math"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"health-manegment/internal/apperr"
	"health-manegment/internal/model"
	"health-manegment/internal/repository"
)

const maxFilesPerUpload = 10

// 允许上传的扩展名与其对应的真实 MIME 类型
var allowedExtMime = map[string]string{
	".jpg":  "image/jpeg",
	".jpeg": "image/jpeg",
	".png":  "image/png",
	".webp": "image/webp",
	".pdf":  "application/pdf",
}

// AttachmentService 病历附件业务逻辑
type AttachmentService struct {
	attachments *repository.AttachmentRepository
	records     *repository.RecordRepository
	uploadDir   string
	maxBytes    int64
}

func NewAttachmentService(attachments *repository.AttachmentRepository, records *repository.RecordRepository, uploadDir string, maxUploadMB int64) *AttachmentService {
	return &AttachmentService{
		attachments: attachments,
		records:     records,
		uploadDir:   uploadDir,
		maxBytes:    maxUploadMB * 1024 * 1024,
	}
}

// MaxBytes 单个文件最大字节数
func (s *AttachmentService) MaxBytes() int64 {
	return s.maxBytes
}

// Upload 为病历上传一个或多个附件，category 为空时默认 other
func (s *AttachmentService) Upload(recordID uint, files []*multipart.FileHeader, category string) ([]AttachmentDTO, error) {
	rec, err := s.records.FindByID(recordID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperr.NotFound("病历不存在")
		}
		return nil, err
	}
	category = strings.TrimSpace(category)
	if category == "" {
		category = model.AttachOther
	}
	if _, ok := model.AttachmentCategoryText[category]; !ok {
		return nil, apperr.BadRequest("附件分类不合法，可选值：medical_record/invoice/fee_list/report/other")
	}
	if len(files) == 0 {
		return nil, apperr.BadRequest("请上传至少一个文件")
	}
	if len(files) > maxFilesPerUpload {
		return nil, apperr.BadRequest(fmt.Sprintf("单次最多上传 %d 个文件", maxFilesPerUpload))
	}

	created := make([]*model.Attachment, 0, len(files))
	for _, fh := range files {
		att, err := s.saveFile(rec, fh, category)
		if err != nil {
			// 任一文件失败则回滚本次已保存的文件与记录，避免产生脏数据
			for _, done := range created {
				_ = s.attachments.Delete(done)
				_ = os.Remove(filepath.Join(s.uploadDir, filepath.Base(done.FilePath)))
			}
			return nil, err
		}
		created = append(created, att)
	}
	dtos := make([]AttachmentDTO, 0, len(created))
	for _, att := range created {
		dtos = append(dtos, toAttachmentDTO(att))
	}
	return dtos, nil
}

// saveUploadedFile 校验并保存上传文件到本地磁盘（供病历附件与体检报告附件共用）
func saveUploadedFile(uploadDir string, maxBytes int64, fh *multipart.FileHeader, allowed map[string]string, typeHint string) (origName, newName, fileType string, size int64, err error) {
	// 去掉路径部分，防止路径穿越
	origName = filepath.Base(strings.ReplaceAll(fh.Filename, "\\", "/"))
	ext := strings.ToLower(filepath.Ext(origName))
	expectedMime, ok := allowed[ext]
	if !ok {
		return "", "", "", 0, apperr.BadRequest(fmt.Sprintf("不支持的文件类型：%s（仅支持 %s）", origName, typeHint))
	}
	if fh.Size <= 0 {
		return "", "", "", 0, apperr.BadRequest(fmt.Sprintf("文件内容为空：%s", origName))
	}
	if fh.Size > maxBytes {
		return "", "", "", 0, apperr.BadRequest(fmt.Sprintf("文件 %s 超过大小限制（单个文件最大 %d MB）", origName, maxBytes/(1024*1024)))
	}

	src, err := fh.Open()
	if err != nil {
		return "", "", "", 0, err
	}
	defer src.Close()

	// 读取文件头，校验真实 MIME 类型，防止伪装扩展名
	head := make([]byte, 512)
	n, readErr := io.ReadFull(src, head)
	if readErr != nil && !errors.Is(readErr, io.ErrUnexpectedEOF) && !errors.Is(readErr, io.EOF) {
		return "", "", "", 0, readErr
	}
	detected := http.DetectContentType(head[:n])
	if detected != expectedMime {
		return "", "", "", 0, apperr.BadRequest(fmt.Sprintf("文件 %s 内容与扩展名不匹配", origName))
	}

	newName = uuid.NewString() + ext
	dstPath := filepath.Join(uploadDir, newName)
	dst, err := os.Create(dstPath)
	if err != nil {
		return "", "", "", 0, err
	}
	if _, err := dst.Write(head[:n]); err != nil {
		dst.Close()
		_ = os.Remove(dstPath)
		return "", "", "", 0, err
	}
	if _, err := io.Copy(dst, src); err != nil {
		dst.Close()
		_ = os.Remove(dstPath)
		return "", "", "", 0, err
	}
	if err := dst.Close(); err != nil {
		_ = os.Remove(dstPath)
		return "", "", "", 0, err
	}
	return origName, newName, expectedMime, fh.Size, nil
}

func (s *AttachmentService) saveFile(rec *model.MedicalRecord, fh *multipart.FileHeader, category string) (*model.Attachment, error) {
	origName, newName, fileType, size, err := saveUploadedFile(s.uploadDir, s.maxBytes, fh, allowedExtMime, "jpg/jpeg/png/webp/pdf")
	if err != nil {
		return nil, err
	}
	att := &model.Attachment{
		RecordID: rec.ID,
		MemberID: rec.MemberID,
		Category: category,
		FileName: origName,
		FilePath: newName,
		FileType: fileType,
		FileSize: size,
	}
	if err := s.attachments.Create(att); err != nil {
		_ = os.Remove(filepath.Join(s.uploadDir, newName))
		return nil, err
	}
	return att, nil
}

// GetDownloadInfo 返回附件元数据与磁盘绝对路径
func (s *AttachmentService) GetDownloadInfo(id uint) (*model.Attachment, string, error) {
	att, err := s.attachments.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, "", apperr.NotFound("附件不存在")
		}
		return nil, "", err
	}
	path := filepath.Join(s.uploadDir, filepath.Base(att.FilePath))
	if _, err := os.Stat(path); err != nil {
		return nil, "", apperr.NotFound("附件文件不存在")
	}
	return att, path, nil
}

// Delete 删除附件记录并清理磁盘文件
func (s *AttachmentService) Delete(id uint) error {
	att, err := s.attachments.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return apperr.NotFound("附件不存在")
		}
		return err
	}
	if err := s.attachments.Delete(att); err != nil {
		return err
	}
	path := filepath.Join(s.uploadDir, filepath.Base(att.FilePath))
	if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}

// UpdateInvoiceAmount 记录或清除发票附件金额
func (s *AttachmentService) UpdateInvoiceAmount(id uint, amount *float64) (*AttachmentDTO, error) {
	att, err := s.attachments.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperr.NotFound("附件不存在")
		}
		return nil, err
	}
	if att.Category != model.AttachInvoice {
		return nil, apperr.BadRequest("仅发票附件可记录发票金额")
	}
	var normalized *float64
	if amount != nil {
		v := *amount
		if math.IsNaN(v) || math.IsInf(v, 0) || v < 0 {
			return nil, apperr.BadRequest("发票金额必须为不小于 0 的数字")
		}
		v = math.Round(v*100) / 100
		normalized = &v
	}
	if err := s.attachments.UpdateInvoiceAmount(att.ID, normalized); err != nil {
		return nil, err
	}
	att.InvoiceAmount = normalized
	dto := toAttachmentDTO(att)
	return &dto, nil
}
