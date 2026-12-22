package repository

import (
	"sort"
	"time"

	"gorm.io/gorm"

	"health-manegment/internal/model"
)

// CheckupResultFilter 体检结果查询筛选条件
type CheckupResultFilter struct {
	OnlyAbnormal bool
	Category     string
	Keyword      string
	IndicatorID  uint
	ExamID       uint
}

// MemberResultRow 跨体检结果行，携带所属体检简要信息
type MemberResultRow struct {
	model.CheckupResult
	ExamDate    time.Time
	ExamTitle   string
	Institution string
}

// CheckupRepository 体检记录、指标与结果数据访问
type CheckupRepository struct {
	db *gorm.DB
}

func NewCheckupRepository(db *gorm.DB) *CheckupRepository {
	return &CheckupRepository{db: db}
}

// ---------------- 体检记录 ----------------

func (r *CheckupRepository) CreateExam(exam *model.CheckupExam) error {
	return r.db.Create(exam).Error
}

func (r *CheckupRepository) CreateExamWithResults(exam *model.CheckupExam, results []model.CheckupResult) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(exam).Error; err != nil {
			return err
		}
		if len(results) == 0 {
			return nil
		}
		for i := range results {
			results[i].ExamID = exam.ID
		}
		return tx.Create(&results).Error
	})
}

func (r *CheckupRepository) FindExamByID(id uint) (*model.CheckupExam, error) {
	var exam model.CheckupExam
	err := r.db.
		Preload("Results", func(db *gorm.DB) *gorm.DB {
			return db.Order("sort_order ASC, id ASC")
		}).
		Preload("Attachments", func(db *gorm.DB) *gorm.DB {
			return db.Order("created_at ASC, id ASC")
		}).
		First(&exam, id).Error
	if err != nil {
		return nil, err
	}
	return &exam, nil
}

func (r *CheckupRepository) SaveExam(exam *model.CheckupExam) error {
	return r.db.Omit("Results", "Attachments").Save(exam).Error
}

func (r *CheckupRepository) DeleteExam(id uint) ([]model.CheckupAttachment, error) {
	var attachments []model.CheckupAttachment
	err := r.db.Transaction(func(tx *gorm.DB) error {
		var exam model.CheckupExam
		if err := tx.First(&exam, id).Error; err != nil {
			return err
		}
		if err := tx.Where("exam_id = ?", id).Delete(&model.CheckupResult{}).Error; err != nil {
			return err
		}
		if err := tx.Where("exam_id = ?", id).Find(&attachments).Error; err != nil {
			return err
		}
		if err := tx.Where("exam_id = ?", id).Delete(&model.CheckupAttachment{}).Error; err != nil {
			return err
		}
		return tx.Delete(&model.CheckupExam{}, id).Error
	})
	return attachments, err
}

func (r *CheckupRepository) ListExamsByMember(memberID uint) ([]model.CheckupExam, error) {
	var list []model.CheckupExam
	err := r.db.Where("member_id = ?", memberID).Order("exam_date DESC, id DESC").Find(&list).Error
	return list, err
}

func (r *CheckupRepository) ResultStatsByExamIDs(ids []uint) (map[uint][2]int, error) {
	stats := make(map[uint][2]int)
	if len(ids) == 0 {
		return stats, nil
	}
	type row struct {
		ExamID          uint
		TotalCount      int
		AbnormalCount   int
	}
	var rows []row
	err := r.db.Model(&model.CheckupResult{}).
		Select("exam_id, COUNT(*) AS total_count, SUM(CASE WHEN abnormal_flag IN ('high','low','abnormal') THEN 1 ELSE 0 END) AS abnormal_count").
		Where("exam_id IN ?", ids).
		Group("exam_id").
		Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	for _, it := range rows {
		stats[it.ExamID] = [2]int{it.TotalCount, it.AbnormalCount}
	}
	return stats, nil
}

func (r *CheckupRepository) AttachmentCountByExamIDs(ids []uint) (map[uint]int, error) {
	counts := make(map[uint]int)
	if len(ids) == 0 {
		return counts, nil
	}
	type row struct {
		ExamID uint
		Cnt    int
	}
	var rows []row
	err := r.db.Model(&model.CheckupAttachment{}).
		Select("exam_id, COUNT(*) AS cnt").
		Where("exam_id IN ?", ids).
		Group("exam_id").
		Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	for _, it := range rows {
		counts[it.ExamID] = it.Cnt
	}
	return counts, nil
}

// ---------------- 指标检测结果 ----------------

func (r *CheckupRepository) CreateResults(results []model.CheckupResult) error {
	if len(results) == 0 {
		return nil
	}
	return r.db.Create(&results).Error
}

func (r *CheckupRepository) CreateResult(result *model.CheckupResult) error {
	return r.db.Create(result).Error
}

func (r *CheckupRepository) FindResultByID(id uint) (*model.CheckupResult, error) {
	var res model.CheckupResult
	if err := r.db.First(&res, id).Error; err != nil {
		return nil, err
	}
	return &res, nil
}

func (r *CheckupRepository) SaveResult(result *model.CheckupResult) error {
	return r.db.Save(result).Error
}

func (r *CheckupRepository) DeleteResult(id uint) error {
	return r.db.Delete(&model.CheckupResult{}, id).Error
}

func (r *CheckupRepository) MaxSortOrder(examID uint) (int, error) {
	var max int
	err := r.db.Model(&model.CheckupResult{}).
		Where("exam_id = ?", examID).
		Select("COALESCE(MAX(sort_order), 0)").
		Scan(&max).Error
	return max, err
}

func applyResultFilter(q *gorm.DB, f CheckupResultFilter) *gorm.DB {
	if f.OnlyAbnormal {
		q = q.Where("abnormal_flag IN ?", []string{model.IndicatorHigh, model.IndicatorLow, model.IndicatorAbnormal})
	}
	if f.Category != "" {
		q = q.Where("category = ?", f.Category)
	}
	if f.IndicatorID != 0 {
		q = q.Where("indicator_id = ?", f.IndicatorID)
	}
	if f.ExamID != 0 {
		q = q.Where("exam_id = ?", f.ExamID)
	}
	if f.Keyword != "" {
		kw := "%" + f.Keyword + "%"
		q = q.Where("(item_name LIKE ? OR value_text LIKE ? OR abnormality LIKE ? OR description LIKE ? OR reference_range LIKE ?)", kw, kw, kw, kw, kw)
	}
	return q
}

func (r *CheckupRepository) ListResultsByExam(examID uint, f CheckupResultFilter) ([]model.CheckupResult, error) {
	var list []model.CheckupResult
	q := r.db.Model(&model.CheckupResult{}).Where("exam_id = ?", examID)
	q = applyResultFilter(q, f)
	err := q.Order("sort_order ASC, id ASC").Find(&list).Error
	return list, err
}

// ListMemberResultsWithExam 查询成员跨体检结果（JOIN 逻辑由两次查询 + 内存排序实现，排除软删除体检）
func (r *CheckupRepository) ListMemberResultsWithExam(memberID uint, f CheckupResultFilter, asc bool) ([]MemberResultRow, error) {
	exams, err := r.ListExamsByMember(memberID)
	if err != nil {
		return nil, err
	}
	if len(exams) == 0 {
		return []MemberResultRow{}, nil
	}
	examMap := make(map[uint]model.CheckupExam, len(exams))
	examIDs := make([]uint, 0, len(exams))
	for _, e := range exams {
		examMap[e.ID] = e
		examIDs = append(examIDs, e.ID)
	}
	if f.ExamID != 0 {
		if _, ok := examMap[f.ExamID]; !ok {
			return []MemberResultRow{}, nil
		}
		examIDs = []uint{f.ExamID}
	}
	var results []model.CheckupResult
	q := r.db.Model(&model.CheckupResult{}).Where("member_id = ? AND exam_id IN ?", memberID, examIDs)
	q = applyResultFilter(q, f)
	if err := q.Find(&results).Error; err != nil {
		return nil, err
	}
	rows := make([]MemberResultRow, 0, len(results))
	for _, res := range results {
		e := examMap[res.ExamID]
		rows = append(rows, MemberResultRow{
			CheckupResult: res,
			ExamDate:      e.ExamDate,
			ExamTitle:     e.Title,
			Institution:   e.Institution,
		})
	}
	sort.SliceStable(rows, func(i, j int) bool {
		if !rows[i].ExamDate.Equal(rows[j].ExamDate) {
			if asc {
				return rows[i].ExamDate.Before(rows[j].ExamDate)
			}
			return rows[i].ExamDate.After(rows[j].ExamDate)
		}
		if rows[i].ExamID != rows[j].ExamID {
			if asc {
				return rows[i].ExamID < rows[j].ExamID
			}
			return rows[i].ExamID > rows[j].ExamID
		}
		if rows[i].SortOrder != rows[j].SortOrder {
			return rows[i].SortOrder < rows[j].SortOrder
		}
		return rows[i].ID < rows[j].ID
	})
	return rows, nil
}

// ---------------- 指标字典 ----------------

func (r *CheckupRepository) FindIndicatorByCode(code string) (*model.CheckupIndicator, error) {
	var ind model.CheckupIndicator
	if err := r.db.Where("code = ?", code).First(&ind).Error; err != nil {
		return nil, err
	}
	return &ind, nil
}

func (r *CheckupRepository) FindIndicatorByName(name string) (*model.CheckupIndicator, error) {
	var ind model.CheckupIndicator
	if err := r.db.Where("name = ?", name).First(&ind).Error; err != nil {
		return nil, err
	}
	return &ind, nil
}

func (r *CheckupRepository) FindIndicatorByID(id uint) (*model.CheckupIndicator, error) {
	var ind model.CheckupIndicator
	if err := r.db.First(&ind, id).Error; err != nil {
		return nil, err
	}
	return &ind, nil
}

func (r *CheckupRepository) CreateIndicator(ind *model.CheckupIndicator) error {
	return r.db.Create(ind).Error
}

func (r *CheckupRepository) SaveIndicator(ind *model.CheckupIndicator) error {
	return r.db.Save(ind).Error
}

func (r *CheckupRepository) ListIndicators(category, keyword string) ([]model.CheckupIndicator, error) {
	var list []model.CheckupIndicator
	q := r.db.Model(&model.CheckupIndicator{})
	if category != "" {
		q = q.Where("category = ?", category)
	}
	if keyword != "" {
		kw := "%" + keyword + "%"
		q = q.Where("(name LIKE ? OR code LIKE ? OR description LIKE ?)", kw, kw, kw)
	}
	err := q.Order("sort_order ASC, id ASC").Find(&list).Error
	return list, err
}

// ---------------- 体检报告附件 ----------------

func (r *CheckupRepository) CreateCheckupAttachment(att *model.CheckupAttachment) error {
	return r.db.Create(att).Error
}

func (r *CheckupRepository) FindCheckupAttachmentByID(id uint) (*model.CheckupAttachment, error) {
	var att model.CheckupAttachment
	if err := r.db.First(&att, id).Error; err != nil {
		return nil, err
	}
	return &att, nil
}

func (r *CheckupRepository) ListCheckupAttachments(examID uint) ([]model.CheckupAttachment, error) {
	var list []model.CheckupAttachment
	err := r.db.Where("exam_id = ?", examID).Order("created_at ASC, id ASC").Find(&list).Error
	return list, err
}

func (r *CheckupRepository) DeleteCheckupAttachment(id uint) error {
	return r.db.Delete(&model.CheckupAttachment{}, id).Error
}
