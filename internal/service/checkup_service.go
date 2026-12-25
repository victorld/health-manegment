package service

import (
	"errors"
	"fmt"
	"mime/multipart"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"gorm.io/gorm"

	"health-manegment/internal/apperr"
	"health-manegment/internal/model"
	"health-manegment/internal/repository"
)

// CheckupResultInput 体检指标结果录入参数
type CheckupResultInput struct {
	IndicatorCode  string `json:"indicator_code"`
	Name           string `json:"name"`
	Category       string `json:"category"`
	Value          string `json:"value"`
	Unit           string `json:"unit"`
	ReferenceRange string `json:"reference_range"`
	AbnormalFlag   string `json:"abnormal_flag"`
	Abnormality    string `json:"abnormality"`
	Description    string `json:"description"`
	Notes          string `json:"notes"`
	SortOrder      *int   `json:"sort_order"`
}

// CheckupCreateInput 新增体检记录请求参数
type CheckupCreateInput struct {
	ExamDate    string               `json:"exam_date"`
	Title       string               `json:"title"`
	Institution string               `json:"institution"`
	ReportNo    string               `json:"report_no"`
	Summary     string               `json:"summary"`
	Advice      string               `json:"advice"`
	SourceFile  string               `json:"source_file"`
	Notes       string               `json:"notes"`
	Results     []CheckupResultInput `json:"results"`
}

// CheckupUpdateInput 更新体检记录请求参数
type CheckupUpdateInput struct {
	ExamDate    *string `json:"exam_date"`
	Title       *string `json:"title"`
	Institution *string `json:"institution"`
	ReportNo    *string `json:"report_no"`
	Summary     *string `json:"summary"`
	Advice      *string `json:"advice"`
	SourceFile  *string `json:"source_file"`
	Notes       *string `json:"notes"`
}

// CheckupResultUpdateInput 更新指标结果请求参数
type CheckupResultUpdateInput struct {
	IndicatorCode  *string `json:"indicator_code"`
	Name           *string `json:"name"`
	Category       *string `json:"category"`
	Value          *string `json:"value"`
	Unit           *string `json:"unit"`
	ReferenceRange *string `json:"reference_range"`
	AbnormalFlag   *string `json:"abnormal_flag"`
	Abnormality    *string `json:"abnormality"`
	Description    *string `json:"description"`
	Notes          *string `json:"notes"`
}

// CheckupIndicatorUpdateInput 更新指标字典请求参数
type CheckupIndicatorUpdateInput struct {
	Name          *string `json:"name"`
	Category      *string `json:"category"`
	Unit          *string `json:"unit"`
	ReferenceText *string `json:"reference_text"`
	Description   *string `json:"description"`
}

// CheckupResultFilter 体检结果筛选条件
type CheckupResultFilter struct {
	OnlyAbnormal bool
	Category     string
	Keyword      string
	IndicatorID  uint
	ExamID       uint
}

// CheckupMemberResultQuery 跨体检结果查询与分页
type CheckupMemberResultQuery struct {
	CheckupResultFilter
	Page     int
	PageSize int
}

// CheckupService 体检记录业务逻辑
type CheckupService struct {
	checkups   *repository.CheckupRepository
	members    *repository.MemberRepository
	uploadDir  string
	maxBytes   int64
}

func NewCheckupService(checkups *repository.CheckupRepository, members *repository.MemberRepository, uploadDir string, maxUploadMB int64) *CheckupService {
	return &CheckupService{
		checkups:  checkups,
		members:   members,
		uploadDir: uploadDir,
		maxBytes:  maxUploadMB * 1024 * 1024,
	}
}

// MaxBytes 单个附件最大字节数
func (s *CheckupService) MaxBytes() int64 {
	return s.maxBytes
}

func (s *CheckupService) ensureMember(memberID uint) (*model.Member, error) {
	m, err := s.members.FindByID(memberID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperr.NotFound("成员不存在")
		}
		return nil, err
	}
	return m, nil
}

func validateMaxRunes(value string, max int, msg string) error {
	if utf8.RuneCountInString(value) > max {
		return apperr.BadRequest(msg)
	}
	return nil
}

func parseAndValidateExamDate(raw string) (time.Time, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return time.Time{}, apperr.BadRequest("体检日期不能为空")
	}
	t, err := parseDate(raw)
	if err != nil {
		return time.Time{}, apperr.BadRequest("体检日期格式不正确，应为 YYYY-MM-DD")
	}
	now := time.Now().In(shanghai)
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, shanghai)
	if t.After(today) {
		return time.Time{}, apperr.BadRequest("体检日期不能晚于今天")
	}
	return t, nil
}

// resolveIndicator 按编码/名称查找或创建指标字典条目，已存在时不覆盖已有说明等字段
func (s *CheckupService) resolveIndicator(code, name, category, unit, ref, description string) (*model.CheckupIndicator, error) {
	code = strings.TrimSpace(code)
	name = strings.TrimSpace(name)
	category = strings.TrimSpace(category)
	if category != "" && !isValidCheckupCategory(category) {
		return nil, apperr.BadRequest("体检指标分类不合法，可选值：general/blood_routine/biochemistry/urinalysis/tumor_marker/imaging/cardio/clinical/other")
	}

	var ind *model.CheckupIndicator
	if code != "" {
		found, err := s.checkups.FindIndicatorByCode(code)
		if err == nil {
			ind = found
		} else if !errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, err
		}
	}
	if ind == nil && name != "" {
		found, err := s.checkups.FindIndicatorByName(name)
		if err == nil {
			ind = found
		} else if !errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, err
		}
	}
	if ind == nil {
		finalCode := code
		if finalCode == "" {
			finalCode = customIndicatorCode(name)
		}
		finalCat, err := normalizeCheckupCategory(category, model.CheckupCatOther)
		if err != nil {
			return nil, err
		}
		min, max := parseReferenceRange(ref)
		newInd := &model.CheckupIndicator{
			Code:          finalCode,
			Name:          name,
			Category:      finalCat,
			Unit:          unit,
			ReferenceMin:  min,
			ReferenceMax:  max,
			ReferenceText: ref,
			Description:   description,
			SortOrder:     100,
		}
		if err := s.checkups.CreateIndicator(newInd); err != nil {
			if again, err2 := s.checkups.FindIndicatorByCode(finalCode); err2 == nil {
				return again, nil
			}
			return nil, err
		}
		return newInd, nil
	}

	changed := false
	if ind.Description == "" && description != "" {
		ind.Description = description
		changed = true
	}
	if ind.Unit == "" && unit != "" {
		ind.Unit = unit
		changed = true
	}
	if ind.ReferenceText == "" && ref != "" {
		ind.ReferenceText = ref
		if ind.ReferenceMin == nil && ind.ReferenceMax == nil {
			ind.ReferenceMin, ind.ReferenceMax = parseReferenceRange(ref)
		}
		changed = true
	}
	if (ind.Category == "" || ind.Category == model.CheckupCatOther) && category != "" && category != model.CheckupCatOther {
		ind.Category = category
		changed = true
	}
	if changed {
		if err := s.checkups.SaveIndicator(ind); err != nil {
			return nil, err
		}
	}
	return ind, nil
}

func (s *CheckupService) buildNewResult(memberID uint, in CheckupResultInput, sortOrder int) (model.CheckupResult, *model.CheckupIndicator, error) {
	code := strings.TrimSpace(in.IndicatorCode)
	name := strings.TrimSpace(in.Name)
	if name == "" && code != "" {
		if ind, err := s.checkups.FindIndicatorByCode(code); err == nil {
			name = ind.Name
		}
	}
	if name == "" {
		return model.CheckupResult{}, nil, apperr.BadRequest("指标名称不能为空")
	}
	if err := validateMaxRunes(name, 100, "指标名称不能超过100个字符"); err != nil {
		return model.CheckupResult{}, nil, err
	}
	value := strings.TrimSpace(in.Value)
	if value == "" {
		return model.CheckupResult{}, nil, apperr.BadRequest("指标结果不能为空")
	}
	if err := validateMaxRunes(value, 120, "指标结果不能超过120个字符"); err != nil {
		return model.CheckupResult{}, nil, err
	}
	unit := strings.TrimSpace(in.Unit)
	if err := validateMaxRunes(unit, 30, "单位不能超过30个字符"); err != nil {
		return model.CheckupResult{}, nil, err
	}
	ref := strings.TrimSpace(in.ReferenceRange)
	if err := validateMaxRunes(ref, 100, "参考区间不能超过100个字符"); err != nil {
		return model.CheckupResult{}, nil, err
	}
	abn := strings.TrimSpace(in.Abnormality)
	if err := validateMaxRunes(abn, 120, "异常描述不能超过120个字符"); err != nil {
		return model.CheckupResult{}, nil, err
	}
	categoryIn := strings.TrimSpace(in.Category)
	if categoryIn != "" && !isValidCheckupCategory(categoryIn) {
		return model.CheckupResult{}, nil, apperr.BadRequest("体检指标分类不合法，可选值：general/blood_routine/biochemistry/urinalysis/tumor_marker/imaging/cardio/clinical/other")
	}
	explicitFlag := strings.TrimSpace(in.AbnormalFlag)
	if err := validateAbnormalFlagInput(explicitFlag); err != nil {
		return model.CheckupResult{}, nil, err
	}
	description := strings.TrimSpace(in.Description)
	ind, err := s.resolveIndicator(code, name, categoryIn, unit, ref, description)
	if err != nil {
		return model.CheckupResult{}, nil, err
	}
	if unit == "" {
		unit = ind.Unit
	}
	if ref == "" {
		ref = ind.ReferenceText
	}
	numeric, hint := parseNumericValue(value)
	valText := normalizeValueText(value)
	if valText == "" {
		valText = value
	}
	if abn == "" && hint != "" {
		abn = formatIndicatorFlag(hint)
	}
	flag := inferAbnormalFlag(name, value, numeric, ref, abn, explicitFlag)
	cat, err := normalizeCheckupCategory(categoryIn, ind.Category)
	if err != nil {
		return model.CheckupResult{}, nil, err
	}
	res := model.CheckupResult{
		MemberID:       memberID,
		IndicatorID:    ind.ID,
		ItemName:       name,
		Category:       cat,
		ValueText:      valText,
		ValueNumeric:   numeric,
		Unit:           unit,
		ReferenceRange: ref,
		AbnormalFlag:   flag,
		Abnormality:    abn,
		Notes:          strings.TrimSpace(in.Notes),
		SortOrder:      sortOrder,
	}
	if description != "" && ind.Description != description {
		res.Description = description
	}
	return res, ind, nil
}

// Create 新增体检记录，可同时携带指标结果
func (s *CheckupService) Create(memberID uint, in CheckupCreateInput) (*CheckupExamDTO, error) {
	if _, err := s.ensureMember(memberID); err != nil {
		return nil, err
	}
	examDate, err := parseAndValidateExamDate(in.ExamDate)
	if err != nil {
		return nil, err
	}
	title := strings.TrimSpace(in.Title)
	if title == "" {
		title = fmt.Sprintf("%d年健康体检", examDate.Year())
	}
	if err := validateMaxRunes(title, 120, "体检标题不能超过120个字符"); err != nil {
		return nil, err
	}
	institution := strings.TrimSpace(in.Institution)
	if err := validateMaxRunes(institution, 120, "体检机构不能超过120个字符"); err != nil {
		return nil, err
	}
	reportNo := strings.TrimSpace(in.ReportNo)
	if err := validateMaxRunes(reportNo, 80, "报告编号不能超过80个字符"); err != nil {
		return nil, err
	}
	sourceFile := strings.TrimSpace(in.SourceFile)
	if err := validateMaxRunes(sourceFile, 255, "来源文件名不能超过255个字符"); err != nil {
		return nil, err
	}

	results := make([]model.CheckupResult, 0, len(in.Results))
	nextSort := 1
	for _, item := range in.Results {
		sortOrder := nextSort
		if item.SortOrder != nil {
			sortOrder = *item.SortOrder
			if sortOrder >= nextSort {
				nextSort = sortOrder + 1
			}
		} else {
			nextSort++
		}
		res, _, err := s.buildNewResult(memberID, item, sortOrder)
		if err != nil {
			return nil, err
		}
		results = append(results, res)
	}

	exam := &model.CheckupExam{
		MemberID:    memberID,
		ExamDate:    examDate,
		Title:       title,
		Institution: institution,
		ReportNo:    reportNo,
		Summary:     in.Summary,
		Advice:      in.Advice,
		SourceFile:  sourceFile,
		Notes:       in.Notes,
	}
	if err := s.checkups.CreateExamWithResults(exam, results); err != nil {
		return nil, err
	}
	return s.GetExam(exam.ID, CheckupResultFilter{})
}

// ListExams 成员体检记录列表（含总数、异常数、附件数）
func (s *CheckupService) ListExams(memberID uint) ([]CheckupExamDTO, error) {
	if _, err := s.ensureMember(memberID); err != nil {
		return nil, err
	}
	exams, err := s.checkups.ListExamsByMember(memberID)
	if err != nil {
		return nil, err
	}
	ids := make([]uint, 0, len(exams))
	for _, e := range exams {
		ids = append(ids, e.ID)
	}
	stats, err := s.checkups.ResultStatsByExamIDs(ids)
	if err != nil {
		return nil, err
	}
	attCounts, err := s.checkups.AttachmentCountByExamIDs(ids)
	if err != nil {
		return nil, err
	}
	list := make([]CheckupExamDTO, 0, len(exams))
	for _, e := range exams {
		st := stats[e.ID]
		list = append(list, checkupExamDTOBase(&e, st[0], st[1], attCounts[e.ID]))
	}
	return list, nil
}

func checkupExamDTOBase(e *model.CheckupExam, total, abnormal, attachmentCount int) CheckupExamDTO {
	return CheckupExamDTO{
		ID:              e.ID,
		MemberID:        e.MemberID,
		ExamDate:        formatDate(e.ExamDate),
		Title:           e.Title,
		Institution:     e.Institution,
		ReportNo:        e.ReportNo,
		Summary:         e.Summary,
		Advice:          e.Advice,
		SourceFile:      e.SourceFile,
		Notes:           e.Notes,
		TotalCount:      total,
		AbnormalCount:   abnormal,
		AttachmentCount: attachmentCount,
		Results:         []CheckupResultDTO{},
		Attachments:     []CheckupAttachmentDTO{},
		CreatedAt:       e.CreatedAt,
		UpdatedAt:       e.UpdatedAt,
	}
}

func (s *CheckupService) loadIndicatorMap() (map[uint]*model.CheckupIndicator, error) {
	list, err := s.checkups.ListIndicators("", "")
	if err != nil {
		return nil, err
	}
	m := make(map[uint]*model.CheckupIndicator, len(list))
	for i := range list {
		m[list[i].ID] = &list[i]
	}
	return m, nil
}

func matchResultFilter(dto CheckupResultDTO, f CheckupResultFilter) bool {
	if f.OnlyAbnormal && !isAbnormalFlag(dto.AbnormalFlag) {
		return false
	}
	if f.Category != "" && dto.Category != f.Category {
		return false
	}
	if f.IndicatorID != 0 && dto.IndicatorID != f.IndicatorID {
		return false
	}
	kw := strings.ToLower(strings.TrimSpace(f.Keyword))
	if kw != "" {
		haystack := strings.ToLower(strings.Join([]string{
			dto.Name, dto.IndicatorName, dto.IndicatorCode, dto.Value, dto.Abnormality,
			dto.Description, dto.ReferenceRange, dto.Unit,
		}, " "))
		if !strings.Contains(haystack, kw) {
			return false
		}
	}
	return true
}

// GetExam 体检详情，支持结果筛选
func (s *CheckupService) GetExam(id uint, filter CheckupResultFilter) (*CheckupExamDTO, error) {
	exam, err := s.checkups.FindExamByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperr.NotFound("体检记录不存在")
		}
		return nil, err
	}
	if filter.Category != "" && !isValidCheckupCategory(filter.Category) {
		return nil, apperr.BadRequest("体检指标分类不合法，可选值：general/blood_routine/biochemistry/urinalysis/tumor_marker/imaging/cardio/clinical/other")
	}
	indMap, err := s.loadIndicatorMap()
	if err != nil {
		return nil, err
	}
	total := len(exam.Results)
	abnormal := 0
	results := make([]CheckupResultDTO, 0, total)
	for i := range exam.Results {
		res := &exam.Results[i]
		if isAbnormalFlag(res.AbnormalFlag) {
			abnormal++
		}
		dto := toCheckupResultDTO(res, indMap[res.IndicatorID])
		if matchResultFilter(dto, filter) {
			results = append(results, dto)
		}
	}
	attachments := make([]CheckupAttachmentDTO, 0, len(exam.Attachments))
	for i := range exam.Attachments {
		attachments = append(attachments, toCheckupAttachmentDTO(&exam.Attachments[i]))
	}
	dto := checkupExamDTOBase(exam, total, abnormal, len(attachments))
	dto.Results = results
	dto.Attachments = attachments
	return &dto, nil
}

// UpdateExam 更新体检记录基本信息
func (s *CheckupService) UpdateExam(id uint, in CheckupUpdateInput) (*CheckupExamDTO, error) {
	exam, err := s.checkups.FindExamByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperr.NotFound("体检记录不存在")
		}
		return nil, err
	}
	if in.ExamDate == nil && in.Title == nil && in.Institution == nil && in.ReportNo == nil &&
		in.Summary == nil && in.Advice == nil && in.SourceFile == nil && in.Notes == nil {
		return nil, apperr.BadRequest("请至少提供一个需要更新的字段")
	}
	if in.ExamDate != nil {
		d, err := parseAndValidateExamDate(*in.ExamDate)
		if err != nil {
			return nil, err
		}
		exam.ExamDate = d
	}
	if in.Title != nil {
		title := strings.TrimSpace(*in.Title)
		if title == "" {
			return nil, apperr.BadRequest("体检标题不能为空")
		}
		if err := validateMaxRunes(title, 120, "体检标题不能超过120个字符"); err != nil {
			return nil, err
		}
		exam.Title = title
	}
	if in.Institution != nil {
		v := strings.TrimSpace(*in.Institution)
		if err := validateMaxRunes(v, 120, "体检机构不能超过120个字符"); err != nil {
			return nil, err
		}
		exam.Institution = v
	}
	if in.ReportNo != nil {
		v := strings.TrimSpace(*in.ReportNo)
		if err := validateMaxRunes(v, 80, "报告编号不能超过80个字符"); err != nil {
			return nil, err
		}
		exam.ReportNo = v
	}
	if in.SourceFile != nil {
		v := strings.TrimSpace(*in.SourceFile)
		if err := validateMaxRunes(v, 255, "来源文件名不能超过255个字符"); err != nil {
			return nil, err
		}
		exam.SourceFile = v
	}
	if in.Summary != nil {
		exam.Summary = *in.Summary
	}
	if in.Advice != nil {
		exam.Advice = *in.Advice
	}
	if in.Notes != nil {
		exam.Notes = *in.Notes
	}
	if err := s.checkups.SaveExam(exam); err != nil {
		return nil, err
	}
	return s.GetExam(id, CheckupResultFilter{})
}

// DeleteExam 删除体检记录并级联清理结果与附件
func (s *CheckupService) DeleteExam(id uint) error {
	attachments, err := s.checkups.DeleteExam(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return apperr.NotFound("体检记录不存在")
		}
		return err
	}
	return s.removeAttachmentFiles(attachments)
}

func (s *CheckupService) removeAttachmentFiles(atts []model.CheckupAttachment) error {
	for _, att := range atts {
		path := filepath.Join(s.uploadDir, filepath.Base(att.FilePath))
		if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
	}
	return nil
}

// AddResult 为体检记录新增指标结果
func (s *CheckupService) AddResult(examID uint, in CheckupResultInput) (*CheckupResultDTO, error) {
	exam, err := s.checkups.FindExamByID(examID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperr.NotFound("体检记录不存在")
		}
		return nil, err
	}
	sortOrder := 0
	if in.SortOrder != nil {
		sortOrder = *in.SortOrder
	} else {
		maxSort, err := s.checkups.MaxSortOrder(examID)
		if err != nil {
			return nil, err
		}
		sortOrder = maxSort + 1
	}
	res, ind, err := s.buildNewResult(exam.MemberID, in, sortOrder)
	if err != nil {
		return nil, err
	}
	res.ExamID = exam.ID
	if err := s.checkups.CreateResult(&res); err != nil {
		return nil, err
	}
	dto := toCheckupResultDTO(&res, ind)
	return &dto, nil
}

// UpdateResult 更新指标结果
func (s *CheckupService) UpdateResult(id uint, in CheckupResultUpdateInput) (*CheckupResultDTO, error) {
	res, err := s.checkups.FindResultByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperr.NotFound("指标结果不存在")
		}
		return nil, err
	}
	if in.IndicatorCode == nil && in.Name == nil && in.Category == nil && in.Value == nil &&
		in.Unit == nil && in.ReferenceRange == nil && in.AbnormalFlag == nil && in.Abnormality == nil &&
		in.Description == nil && in.Notes == nil {
		return nil, apperr.BadRequest("请至少提供一个需要更新的字段")
	}
	oldInd, _ := s.checkups.FindIndicatorByID(res.IndicatorID)

	newCode := ""
	newName := res.ItemName
	if oldInd != nil {
		newCode = oldInd.Code
	}
	if in.IndicatorCode != nil {
		newCode = strings.TrimSpace(*in.IndicatorCode)
	}
	if in.Name != nil {
		newName = strings.TrimSpace(*in.Name)
		if newName == "" {
			return nil, apperr.BadRequest("指标名称不能为空")
		}
	}
	if err := validateMaxRunes(newName, 100, "指标名称不能超过100个字符"); err != nil {
		return nil, err
	}
	value := res.ValueText
	if in.Value != nil {
		value = strings.TrimSpace(*in.Value)
		if value == "" {
			return nil, apperr.BadRequest("指标结果不能为空")
		}
	}
	if err := validateMaxRunes(value, 120, "指标结果不能超过120个字符"); err != nil {
		return nil, err
	}
	unit := res.Unit
	if in.Unit != nil {
		unit = strings.TrimSpace(*in.Unit)
	}
	if err := validateMaxRunes(unit, 30, "单位不能超过30个字符"); err != nil {
		return nil, err
	}
	ref := res.ReferenceRange
	if in.ReferenceRange != nil {
		ref = strings.TrimSpace(*in.ReferenceRange)
	}
	if err := validateMaxRunes(ref, 100, "参考区间不能超过100个字符"); err != nil {
		return nil, err
	}
	abn := res.Abnormality
	if in.Abnormality != nil {
		abn = strings.TrimSpace(*in.Abnormality)
	}
	if err := validateMaxRunes(abn, 120, "异常描述不能超过120个字符"); err != nil {
		return nil, err
	}
	categoryIn := res.Category
	if oldInd != nil && res.Category == "" {
		categoryIn = oldInd.Category
	}
	if in.Category != nil {
		categoryIn = strings.TrimSpace(*in.Category)
		if categoryIn != "" && !isValidCheckupCategory(categoryIn) {
			return nil, apperr.BadRequest("体检指标分类不合法，可选值：general/blood_routine/biochemistry/urinalysis/tumor_marker/imaging/cardio/clinical/other")
		}
	}
	description := strings.TrimSpace(res.Description)
	if in.Description != nil {
		description = strings.TrimSpace(*in.Description)
	}
	notes := res.Notes
	if in.Notes != nil {
		notes = strings.TrimSpace(*in.Notes)
	}

	// 指标编码或名称变化时重新解析指标
	needResolve := false
	if oldInd == nil {
		needResolve = true
	} else {
		if in.IndicatorCode != nil && newCode != oldInd.Code {
			needResolve = true
		}
		if in.Name != nil && newName != res.ItemName {
			needResolve = true
		}
	}
	if needResolve {
		if newName == "" && newCode != "" {
			if found, err := s.checkups.FindIndicatorByCode(newCode); err == nil {
				newName = found.Name
			}
		}
		if newName == "" {
			return nil, apperr.BadRequest("指标名称不能为空")
		}
		ind, err := s.resolveIndicator(newCode, newName, categoryIn, unit, ref, description)
		if err != nil {
			return nil, err
		}
		res.IndicatorID = ind.ID
		oldInd = ind
	} else if oldInd != nil {
		if description != "" && oldInd.Description == "" {
			oldInd.Description = description
			if err := s.checkups.SaveIndicator(oldInd); err != nil {
				return nil, err
			}
		}
	}
	if newName != res.ItemName && newName != "" {
		res.ItemName = newName
	} else if res.ItemName == "" && oldInd != nil {
		res.ItemName = oldInd.Name
	}
	cat, err := normalizeCheckupCategory(categoryIn, model.CheckupCatOther)
	if err != nil {
		return nil, err
	}
	if oldInd != nil && categoryIn == "" {
		cat = oldInd.Category
	}
	res.Category = cat
	res.Unit = unit
	res.ReferenceRange = ref

	recomputeFlag := in.Value != nil || in.ReferenceRange != nil || in.Abnormality != nil || in.Category != nil
	if in.Value != nil {
		numeric, hint := parseNumericValue(value)
		valText := normalizeValueText(value)
		if valText == "" {
			valText = value
		}
		res.ValueText = valText
		res.ValueNumeric = numeric
		if abn == "" && hint != "" {
			abn = formatIndicatorFlag(hint)
		}
	}
	res.Abnormality = abn
	if in.Description != nil {
		res.Description = ""
		if description != "" && (oldInd == nil || oldInd.Description != description) {
			res.Description = description
		}
	}
	// 指标切换后若描述与新指标不一致则作为结果级覆盖
	if needResolve && description != "" && (oldInd == nil || oldInd.Description != description) {
		res.Description = description
	}
	res.Notes = notes

	if in.AbnormalFlag != nil {
		flag := strings.TrimSpace(*in.AbnormalFlag)
		if err := validateAbnormalFlagInput(flag); err != nil {
			return nil, err
		}
		if flag != "" {
			res.AbnormalFlag = flag
		} else {
			res.AbnormalFlag = inferAbnormalFlag(res.ItemName, res.ValueText, res.ValueNumeric, res.ReferenceRange, res.Abnormality, "")
		}
	} else if recomputeFlag {
		res.AbnormalFlag = inferAbnormalFlag(res.ItemName, res.ValueText, res.ValueNumeric, res.ReferenceRange, res.Abnormality, "")
	}
	if res.AbnormalFlag == "" {
		res.AbnormalFlag = model.IndicatorUnknown
	}
	if err := s.checkups.SaveResult(res); err != nil {
		return nil, err
	}
	dto := toCheckupResultDTO(res, oldInd)
	return &dto, nil
}

// DeleteResult 删除指标结果
func (s *CheckupService) DeleteResult(id uint) error {
	if _, err := s.checkups.FindResultByID(id); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return apperr.NotFound("指标结果不存在")
		}
		return err
	}
	return s.checkups.DeleteResult(id)
}

// ListIndicators 指标字典列表
func (s *CheckupService) ListIndicators(category, keyword string) ([]CheckupIndicatorDTO, error) {
	if category != "" && !isValidCheckupCategory(category) {
		return nil, apperr.BadRequest("体检指标分类不合法，可选值：general/blood_routine/biochemistry/urinalysis/tumor_marker/imaging/cardio/clinical/other")
	}
	list, err := s.checkups.ListIndicators(strings.TrimSpace(category), strings.TrimSpace(keyword))
	if err != nil {
		return nil, err
	}
	dtos := make([]CheckupIndicatorDTO, 0, len(list))
	for i := range list {
		dtos = append(dtos, toCheckupIndicatorDTO(&list[i]))
	}
	return dtos, nil
}

// UpdateIndicator 更新指标字典信息
func (s *CheckupService) UpdateIndicator(id uint, in CheckupIndicatorUpdateInput) (*CheckupIndicatorDTO, error) {
	ind, err := s.checkups.FindIndicatorByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperr.NotFound("指标不存在")
		}
		return nil, err
	}
	if in.Name == nil && in.Category == nil && in.Unit == nil && in.ReferenceText == nil && in.Description == nil {
		return nil, apperr.BadRequest("请至少提供一个需要更新的字段")
	}
	if in.Name != nil {
		name := strings.TrimSpace(*in.Name)
		if name == "" {
			return nil, apperr.BadRequest("指标名称不能为空")
		}
		if err := validateMaxRunes(name, 100, "指标名称不能超过100个字符"); err != nil {
			return nil, err
		}
		ind.Name = name
	}
	if in.Category != nil {
		cat, err := normalizeCheckupCategory(*in.Category, ind.Category)
		if err != nil {
			return nil, err
		}
		ind.Category = cat
	}
	if in.Unit != nil {
		unit := strings.TrimSpace(*in.Unit)
		if err := validateMaxRunes(unit, 30, "单位不能超过30个字符"); err != nil {
			return nil, err
		}
		ind.Unit = unit
	}
	if in.ReferenceText != nil {
		ref := strings.TrimSpace(*in.ReferenceText)
		if err := validateMaxRunes(ref, 100, "参考区间不能超过100个字符"); err != nil {
			return nil, err
		}
		ind.ReferenceText = ref
		ind.ReferenceMin, ind.ReferenceMax = parseReferenceRange(ref)
	}
	if in.Description != nil {
		ind.Description = strings.TrimSpace(*in.Description)
	}
	if err := s.checkups.SaveIndicator(ind); err != nil {
		return nil, err
	}
	dto := toCheckupIndicatorDTO(ind)
	return &dto, nil
}

func categoryRank(category string) int {
	for i, c := range model.CheckupCategoryOrder {
		if c == category {
			return i
		}
	}
	return len(model.CheckupCategoryOrder)
}

// ListMemberIndicators 成员有结果的指标汇总
func (s *CheckupService) ListMemberIndicators(memberID uint) ([]MemberCheckupIndicatorDTO, error) {
	if _, err := s.ensureMember(memberID); err != nil {
		return nil, err
	}
	rows, err := s.checkups.ListMemberResultsWithExam(memberID, repository.CheckupResultFilter{}, true)
	if err != nil {
		return nil, err
	}
	indMap, err := s.loadIndicatorMap()
	if err != nil {
		return nil, err
	}
	groupOrder := make([]uint, 0)
	groups := make(map[uint][]repository.MemberResultRow)
	for _, row := range rows {
		if _, ok := groups[row.IndicatorID]; !ok {
			groupOrder = append(groupOrder, row.IndicatorID)
		}
		groups[row.IndicatorID] = append(groups[row.IndicatorID], row)
	}
	dtos := make([]MemberCheckupIndicatorDTO, 0, len(groupOrder))
	for _, indID := range groupOrder {
		items := groups[indID]
		latest := items[len(items)-1]
		ind := indMap[indID]
		var base CheckupIndicatorDTO
		if ind != nil {
			base = toCheckupIndicatorDTO(ind)
		} else {
			base = CheckupIndicatorDTO{
				ID:           latest.IndicatorID,
				Name:         latest.ItemName,
				Category:     latest.Category,
				CategoryText: formatIndicatorCategory(latest.Category),
				Unit:         latest.Unit,
				Description:  latest.Description,
			}
		}
		abnormalCount := 0
		numericCount := 0
		for i := range items {
			if isAbnormalFlag(items[i].AbnormalFlag) {
				abnormalCount++
			}
			if items[i].ValueNumeric != nil {
				numericCount++
			}
		}
		dto := MemberCheckupIndicatorDTO{
			CheckupIndicatorDTO:    base,
			LatestValue:            latest.ValueText,
			LatestValueNumeric:     latest.ValueNumeric,
			LatestExamDate:         formatDate(latest.ExamDate),
			LatestAbnormalFlag:     latest.AbnormalFlag,
			LatestAbnormalFlagText: formatIndicatorFlag(latest.AbnormalFlag),
			ResultCount:            len(items),
			AbnormalCount:          abnormalCount,
			HasNumeric:             numericCount >= 2,
		}
		dtos = append(dtos, dto)
	}
	sort.SliceStable(dtos, func(i, j int) bool {
		ri, rj := categoryRank(dtos[i].Category), categoryRank(dtos[j].Category)
		if ri != rj {
			return ri < rj
		}
		if dtos[i].SortOrder != dtos[j].SortOrder {
			return dtos[i].SortOrder < dtos[j].SortOrder
		}
		return dtos[i].ID < dtos[j].ID
	})
	return dtos, nil
}

// IndicatorHistory 指定指标的历史对比
func (s *CheckupService) IndicatorHistory(memberID, indicatorID uint) (*CheckupTrendDTO, error) {
	if _, err := s.ensureMember(memberID); err != nil {
		return nil, err
	}
	ind, err := s.checkups.FindIndicatorByID(indicatorID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperr.NotFound("指标不存在")
		}
		return nil, err
	}
	rows, err := s.checkups.ListMemberResultsWithExam(memberID, repository.CheckupResultFilter{IndicatorID: indicatorID}, true)
	if err != nil {
		return nil, err
	}
	points := make([]CheckupTrendPointDTO, 0, len(rows))
	var prev *model.CheckupResult
	for i := range rows {
		row := rows[i]
		res := row.CheckupResult
		change, delta := computeResultChange(prev, &res)
		points = append(points, CheckupTrendPointDTO{
			ExamID:           row.ExamID,
			ExamDate:         formatDate(row.ExamDate),
			ExamTitle:        row.ExamTitle,
			Institution:      row.Institution,
			Value:            row.ValueText,
			ValueNumeric:     row.ValueNumeric,
			Unit:             row.Unit,
			ReferenceRange:   row.ReferenceRange,
			AbnormalFlag:     row.AbnormalFlag,
			AbnormalFlagText: formatIndicatorFlag(row.AbnormalFlag),
			Abnormality:      row.Abnormality,
			Description:      effectiveDescription(row.Description, ind),
			Change:           change,
			Delta:            delta,
		})
		prev = &res
	}
	return &CheckupTrendDTO{
		Indicator: toCheckupIndicatorDTO(ind),
		Points:    points,
	}, nil
}

// ListMemberResults 跨体检结果/异常指标筛选与分页
func (s *CheckupService) ListMemberResults(memberID uint, q CheckupMemberResultQuery) (*PageDTO, error) {
	if _, err := s.ensureMember(memberID); err != nil {
		return nil, err
	}
	if q.Category != "" && !isValidCheckupCategory(q.Category) {
		return nil, apperr.BadRequest("体检指标分类不合法，可选值：general/blood_routine/biochemistry/urinalysis/tumor_marker/imaging/cardio/clinical/other")
	}
	rows, err := s.checkups.ListMemberResultsWithExam(memberID, repository.CheckupResultFilter{
		OnlyAbnormal: q.OnlyAbnormal,
		Category:     q.Category,
		Keyword:      q.Keyword,
		IndicatorID:  q.IndicatorID,
		ExamID:       q.ExamID,
	}, false)
	if err != nil {
		return nil, err
	}
	indMap, err := s.loadIndicatorMap()
	if err != nil {
		return nil, err
	}
	total := int64(len(rows))
	page, pageSize := normalizePagination(q.Page, q.PageSize)
	start := (page - 1) * pageSize
	if start >= len(rows) {
		return &PageDTO{List: []CheckupResultDTO{}, Total: total, Page: page, PageSize: pageSize}, nil
	}
	end := start + pageSize
	if end > len(rows) {
		end = len(rows)
	}
	list := make([]CheckupResultDTO, 0, end-start)
	for i := start; i < end; i++ {
		row := rows[i]
		dto := toCheckupResultDTO(&row.CheckupResult, indMap[row.IndicatorID])
		dto.ExamDate = formatDate(row.ExamDate)
		dto.ExamTitle = row.ExamTitle
		dto.Institution = row.Institution
		list = append(list, dto)
	}
	return &PageDTO{List: list, Total: total, Page: page, PageSize: pageSize}, nil
}

// ---------------- 体检报告附件 ----------------

var allowedCheckupAttachmentExtMime = map[string]string{
	".pdf": "application/pdf",
}

// UploadAttachment 上传体检报告 PDF 附件
func (s *CheckupService) UploadAttachment(examID uint, files []*multipart.FileHeader) ([]CheckupAttachmentDTO, error) {
	exam, err := s.checkups.FindExamByID(examID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperr.NotFound("体检记录不存在")
		}
		return nil, err
	}
	if len(files) == 0 {
		return nil, apperr.BadRequest("请上传至少一个文件")
	}
	if len(files) > maxFilesPerUpload {
		return nil, apperr.BadRequest(fmt.Sprintf("单次最多上传 %d 个文件", maxFilesPerUpload))
	}
	dtos := make([]CheckupAttachmentDTO, 0, len(files))
	created := make([]*model.CheckupAttachment, 0, len(files))
	for _, fh := range files {
		origName, newName, fileType, size, err := saveUploadedFile(s.uploadDir, s.maxBytes, fh, allowedCheckupAttachmentExtMime, "pdf")
		if err != nil {
			for _, done := range created {
				_ = s.checkups.DeleteCheckupAttachment(done.ID)
				_ = os.Remove(filepath.Join(s.uploadDir, filepath.Base(done.FilePath)))
			}
			return nil, err
		}
		att := &model.CheckupAttachment{
			ExamID:   exam.ID,
			MemberID: exam.MemberID,
			FileName: origName,
			FilePath: newName,
			FileType: fileType,
			FileSize: size,
		}
		if err := s.checkups.CreateCheckupAttachment(att); err != nil {
			_ = os.Remove(filepath.Join(s.uploadDir, newName))
			for _, done := range created {
				_ = s.checkups.DeleteCheckupAttachment(done.ID)
				_ = os.Remove(filepath.Join(s.uploadDir, filepath.Base(done.FilePath)))
			}
			return nil, err
		}
		created = append(created, att)
		dtos = append(dtos, toCheckupAttachmentDTO(att))
	}
	return dtos, nil
}

// GetAttachmentInfo 返回体检附件元数据与磁盘绝对路径
func (s *CheckupService) GetAttachmentInfo(id uint) (*model.CheckupAttachment, string, error) {
	att, err := s.checkups.FindCheckupAttachmentByID(id)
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

// DeleteAttachment 删除体检报告附件记录并清理磁盘文件
func (s *CheckupService) DeleteAttachment(id uint) error {
	att, err := s.checkups.FindCheckupAttachmentByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return apperr.NotFound("附件不存在")
		}
		return err
	}
	if err := s.checkups.DeleteCheckupAttachment(att.ID); err != nil {
		return err
	}
	path := filepath.Join(s.uploadDir, filepath.Base(att.FilePath))
	if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}
