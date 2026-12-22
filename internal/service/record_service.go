package service

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"

	"gorm.io/gorm"

	"health-manegment/internal/apperr"
	"health-manegment/internal/model"
	"health-manegment/internal/repository"
)

// RecordCreateInput 创建病历请求参数
type RecordCreateInput struct {
	RecordType             string   `json:"record_type" binding:"required"`
	VisitType              string   `json:"visit_type"`
	Title                  string   `json:"title" binding:"required,max=120"`
	VisitDate              string   `json:"visit_date" binding:"required"`
	Hospital               string   `json:"hospital" binding:"max=120"`
	Department             string   `json:"department" binding:"max=60"`
	Doctor                 string   `json:"doctor" binding:"max=60"`
	MedicalRecordNo        string   `json:"medical_record_no"`
	ChiefComplaint         string   `json:"chief_complaint"`
	PresentIllness         string   `json:"present_illness"`
	PastHistory            string   `json:"past_history"`
	AllergyHistory         string   `json:"allergy_history"`
	PhysicalExam           string   `json:"physical_exam"`
	AuxiliaryExam          string   `json:"auxiliary_exam"`
	Diagnosis              string   `json:"diagnosis"`
	Treatment              string   `json:"treatment"`
	Advice                 string   `json:"advice"`
	TreatmentResult        string   `json:"treatment_result"`
	TotalAmount            *float64 `json:"total_amount"`
	InsurancePayment       *float64 `json:"insurance_payment"`
	PersonalAccountPayment *float64 `json:"personal_account_payment"`
	CashPayment            *float64 `json:"cash_payment"`
	SelfExpense            *float64 `json:"self_expense"`
	SelfPay                *float64 `json:"self_pay"`
	Notes                  string   `json:"notes"`
}

// RecordUpdateInput 更新病历请求参数，仅更新传入字段
type RecordUpdateInput struct {
	RecordType             *string  `json:"record_type"`
	VisitType              *string  `json:"visit_type"`
	Title                  *string  `json:"title" binding:"omitempty,max=120"`
	VisitDate              *string  `json:"visit_date"`
	Hospital               *string  `json:"hospital" binding:"omitempty,max=120"`
	Department             *string  `json:"department" binding:"omitempty,max=60"`
	Doctor                 *string  `json:"doctor" binding:"omitempty,max=60"`
	MedicalRecordNo        *string  `json:"medical_record_no"`
	ChiefComplaint         *string  `json:"chief_complaint"`
	PresentIllness         *string  `json:"present_illness"`
	PastHistory            *string  `json:"past_history"`
	AllergyHistory         *string  `json:"allergy_history"`
	PhysicalExam           *string  `json:"physical_exam"`
	AuxiliaryExam          *string  `json:"auxiliary_exam"`
	Diagnosis              *string  `json:"diagnosis"`
	Treatment              *string  `json:"treatment"`
	Advice                 *string  `json:"advice"`
	TreatmentResult        *string  `json:"treatment_result"`
	TotalAmount            *float64 `json:"total_amount"`
	InsurancePayment       *float64 `json:"insurance_payment"`
	PersonalAccountPayment *float64 `json:"personal_account_payment"`
	CashPayment            *float64 `json:"cash_payment"`
	SelfExpense            *float64 `json:"self_expense"`
	SelfPay                *float64 `json:"self_pay"`
	Notes                  *string  `json:"notes"`
}

// RecordListQuery 病历列表筛选与分页参数
type RecordListQuery struct {
	RecordType string
	StartDate  string
	EndDate    string
	Keyword    string
	Page       int
	PageSize   int
}

// RecordService 病历业务逻辑
type RecordService struct {
	records   *repository.RecordRepository
	members   *repository.MemberRepository
	uploadDir string
}

func NewRecordService(records *repository.RecordRepository, members *repository.MemberRepository, uploadDir string) *RecordService {
	return &RecordService{records: records, members: members, uploadDir: uploadDir}
}

func validateRecordType(v string) error {
	if _, ok := model.RecordTypeText[v]; !ok {
		return apperr.BadRequest("病历类型不合法，可选值：outpatient/emergency/inpatient/checkup/lab/prescription/surgery/vaccine/other")
	}
	return nil
}

func validateVisitType(v string) error {
	if _, ok := model.VisitTypeText[v]; !ok {
		return apperr.BadRequest("就诊类型不合法，可选值：outpatient/emergency/inpatient/other")
	}
	return nil
}

func validateAmount(label string, v *float64) error {
	if v != nil && *v < 0 {
		return apperr.BadRequest(label + "不能为负数")
	}
	return nil
}

func validateVisitDate(s string) (time.Time, error) {
	t, err := parseDate(s)
	if err != nil {
		return time.Time{}, apperr.BadRequest("就诊日期格式应为 YYYY-MM-DD")
	}
	if t.After(time.Now()) {
		return time.Time{}, apperr.BadRequest("就诊日期不能晚于今天")
	}
	return t, nil
}

func normalizePagination(page, pageSize int) (int, int) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 20
	}
	if pageSize > 100 {
		pageSize = 100
	}
	return page, pageSize
}

func (s *RecordService) ensureMember(memberID uint) error {
	if _, err := s.members.FindByID(memberID); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return apperr.NotFound("成员不存在")
		}
		return err
	}
	return nil
}

// Create 为指定成员新增病历
func (s *RecordService) Create(memberID uint, in RecordCreateInput) (*RecordDTO, error) {
	if err := s.ensureMember(memberID); err != nil {
		return nil, err
	}
	if err := validateRecordType(in.RecordType); err != nil {
		return nil, err
	}
	title := strings.TrimSpace(in.Title)
	if title == "" {
		return nil, apperr.BadRequest("病历标题不能为空")
	}
	if err := checkRuneLen("病历标题", title, 120); err != nil {
		return nil, err
	}
	visitDate, err := validateVisitDate(in.VisitDate)
	if err != nil {
		return nil, err
	}
	if err := checkRuneLen("就诊医院", in.Hospital, 120); err != nil {
		return nil, err
	}
	if err := checkRuneLen("科室", in.Department, 60); err != nil {
		return nil, err
	}
	if err := checkRuneLen("医生", in.Doctor, 60); err != nil {
		return nil, err
	}
	if err := checkRuneLen("病历号", in.MedicalRecordNo, 60); err != nil {
		return nil, err
	}
	visitType := strings.TrimSpace(in.VisitType)
	if visitType == "" {
		visitType = model.VisitOutpatient
	}
	if err := validateVisitType(visitType); err != nil {
		return nil, err
	}
	if err := validateAmount("医疗总费用", in.TotalAmount); err != nil {
		return nil, err
	}
	if err := validateAmount("医保统筹支出", in.InsurancePayment); err != nil {
		return nil, err
	}
	if err := validateAmount("个人账户支出", in.PersonalAccountPayment); err != nil {
		return nil, err
	}
	if err := validateAmount("个人现金支出", in.CashPayment); err != nil {
		return nil, err
	}
	if err := validateAmount("个人自费", in.SelfExpense); err != nil {
		return nil, err
	}
	if err := validateAmount("个人自付", in.SelfPay); err != nil {
		return nil, err
	}

	rec := &model.MedicalRecord{
		MemberID:               memberID,
		RecordType:             in.RecordType,
		VisitType:              visitType,
		Title:                  title,
		VisitDate:              visitDate,
		Hospital:               strings.TrimSpace(in.Hospital),
		Department:             strings.TrimSpace(in.Department),
		Doctor:                 strings.TrimSpace(in.Doctor),
		MedicalRecordNo:        strings.TrimSpace(in.MedicalRecordNo),
		ChiefComplaint:         strings.TrimSpace(in.ChiefComplaint),
		PresentIllness:         strings.TrimSpace(in.PresentIllness),
		PastHistory:            strings.TrimSpace(in.PastHistory),
		AllergyHistory:         strings.TrimSpace(in.AllergyHistory),
		PhysicalExam:           strings.TrimSpace(in.PhysicalExam),
		AuxiliaryExam:          strings.TrimSpace(in.AuxiliaryExam),
		Diagnosis:              strings.TrimSpace(in.Diagnosis),
		Treatment:              strings.TrimSpace(in.Treatment),
		Advice:                 strings.TrimSpace(in.Advice),
		TreatmentResult:        strings.TrimSpace(in.TreatmentResult),
		TotalAmount:            in.TotalAmount,
		InsurancePayment:       in.InsurancePayment,
		PersonalAccountPayment: in.PersonalAccountPayment,
		CashPayment:            in.CashPayment,
		SelfExpense:            in.SelfExpense,
		SelfPay:                in.SelfPay,
		Notes:                  strings.TrimSpace(in.Notes),
	}
	if err := s.records.Create(rec); err != nil {
		return nil, err
	}
	dto := toRecordDTO(rec)
	return &dto, nil
}

// List 查询某成员病历列表（支持类型、日期范围、关键词筛选与分页）
func (s *RecordService) List(memberID uint, q RecordListQuery) (*PageDTO, error) {
	if err := s.ensureMember(memberID); err != nil {
		return nil, err
	}
	filter := repository.RecordFilter{
		RecordType: q.RecordType,
		Keyword:    strings.TrimSpace(q.Keyword),
	}
	if q.RecordType != "" {
		if err := validateRecordType(q.RecordType); err != nil {
			return nil, err
		}
	}
	if q.StartDate != "" {
		t, err := parseDate(q.StartDate)
		if err != nil {
			return nil, apperr.BadRequest("start_date 格式应为 YYYY-MM-DD")
		}
		filter.StartDate = &t
	}
	if q.EndDate != "" {
		t, err := parseDate(q.EndDate)
		if err != nil {
			return nil, apperr.BadRequest("end_date 格式应为 YYYY-MM-DD")
		}
		filter.EndDate = &t
	}
	if filter.StartDate != nil && filter.EndDate != nil && filter.StartDate.After(*filter.EndDate) {
		return nil, apperr.BadRequest("开始日期不能晚于结束日期")
	}

	page, pageSize := normalizePagination(q.Page, q.PageSize)
	list, total, err := s.records.List(memberID, filter, page, pageSize)
	if err != nil {
		return nil, err
	}
	dtos := make([]RecordDTO, 0, len(list))
	for i := range list {
		dtos = append(dtos, toRecordDTO(&list[i]))
	}
	return &PageDTO{List: dtos, Total: total, Page: page, PageSize: pageSize}, nil
}

// Timeline 按就诊日期倒序返回成员病历时间线
func (s *RecordService) Timeline(memberID uint, page, pageSize int) (*PageDTO, error) {
	return s.List(memberID, RecordListQuery{Page: page, PageSize: pageSize})
}

func (s *RecordService) findRecord(id uint) (*model.MedicalRecord, error) {
	rec, err := s.records.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperr.NotFound("病历不存在")
		}
		return nil, err
	}
	return rec, nil
}

// Get 病历详情
func (s *RecordService) Get(id uint) (*RecordDTO, error) {
	rec, err := s.findRecord(id)
	if err != nil {
		return nil, err
	}
	dto := toRecordDTO(rec)
	return &dto, nil
}

// Update 更新病历，仅更新传入字段
func (s *RecordService) Update(id uint, in RecordUpdateInput) (*RecordDTO, error) {
	rec, err := s.findRecord(id)
	if err != nil {
		return nil, err
	}
	if in.RecordType != nil {
		if err := validateRecordType(*in.RecordType); err != nil {
			return nil, err
		}
		rec.RecordType = *in.RecordType
	}
	if in.VisitType != nil {
		visitType := strings.TrimSpace(*in.VisitType)
		if visitType == "" {
			visitType = model.VisitOutpatient
		}
		if err := validateVisitType(visitType); err != nil {
			return nil, err
		}
		rec.VisitType = visitType
	}
	if in.Title != nil {
		title := strings.TrimSpace(*in.Title)
		if title == "" {
			return nil, apperr.BadRequest("病历标题不能为空")
		}
		if utf8.RuneCountInString(title) > 120 {
			return nil, apperr.BadRequest("病历标题长度不能超过 120 个字符")
		}
		rec.Title = title
	}
	if in.VisitDate != nil {
		t, err := validateVisitDate(*in.VisitDate)
		if err != nil {
			return nil, err
		}
		rec.VisitDate = t
	}
	if in.Hospital != nil {
		if err := checkRuneLen("就诊医院", *in.Hospital, 120); err != nil {
			return nil, err
		}
		rec.Hospital = strings.TrimSpace(*in.Hospital)
	}
	if in.Department != nil {
		if err := checkRuneLen("科室", *in.Department, 60); err != nil {
			return nil, err
		}
		rec.Department = strings.TrimSpace(*in.Department)
	}
	if in.Doctor != nil {
		if err := checkRuneLen("医生", *in.Doctor, 60); err != nil {
			return nil, err
		}
		rec.Doctor = strings.TrimSpace(*in.Doctor)
	}
	if in.MedicalRecordNo != nil {
		if err := checkRuneLen("病历号", *in.MedicalRecordNo, 60); err != nil {
			return nil, err
		}
		rec.MedicalRecordNo = strings.TrimSpace(*in.MedicalRecordNo)
	}
	if in.ChiefComplaint != nil {
		rec.ChiefComplaint = strings.TrimSpace(*in.ChiefComplaint)
	}
	if in.PresentIllness != nil {
		rec.PresentIllness = strings.TrimSpace(*in.PresentIllness)
	}
	if in.PastHistory != nil {
		rec.PastHistory = strings.TrimSpace(*in.PastHistory)
	}
	if in.AllergyHistory != nil {
		rec.AllergyHistory = strings.TrimSpace(*in.AllergyHistory)
	}
	if in.PhysicalExam != nil {
		rec.PhysicalExam = strings.TrimSpace(*in.PhysicalExam)
	}
	if in.AuxiliaryExam != nil {
		rec.AuxiliaryExam = strings.TrimSpace(*in.AuxiliaryExam)
	}
	if in.Diagnosis != nil {
		rec.Diagnosis = strings.TrimSpace(*in.Diagnosis)
	}
	if in.Treatment != nil {
		rec.Treatment = strings.TrimSpace(*in.Treatment)
	}
	if in.Advice != nil {
		rec.Advice = strings.TrimSpace(*in.Advice)
	}
	if in.TreatmentResult != nil {
		rec.TreatmentResult = strings.TrimSpace(*in.TreatmentResult)
	}
	if in.TotalAmount != nil {
		if err := validateAmount("医疗总费用", in.TotalAmount); err != nil {
			return nil, err
		}
		rec.TotalAmount = in.TotalAmount
	}
	if in.InsurancePayment != nil {
		if err := validateAmount("医保统筹支出", in.InsurancePayment); err != nil {
			return nil, err
		}
		rec.InsurancePayment = in.InsurancePayment
	}
	if in.PersonalAccountPayment != nil {
		if err := validateAmount("个人账户支出", in.PersonalAccountPayment); err != nil {
			return nil, err
		}
		rec.PersonalAccountPayment = in.PersonalAccountPayment
	}
	if in.CashPayment != nil {
		if err := validateAmount("个人现金支出", in.CashPayment); err != nil {
			return nil, err
		}
		rec.CashPayment = in.CashPayment
	}
	if in.SelfExpense != nil {
		if err := validateAmount("个人自费", in.SelfExpense); err != nil {
			return nil, err
		}
		rec.SelfExpense = in.SelfExpense
	}
	if in.SelfPay != nil {
		if err := validateAmount("个人自付", in.SelfPay); err != nil {
			return nil, err
		}
		rec.SelfPay = in.SelfPay
	}
	if in.Notes != nil {
		rec.Notes = strings.TrimSpace(*in.Notes)
	}
	if err := s.records.Save(rec); err != nil {
		return nil, err
	}
	dto := toRecordDTO(rec)
	return &dto, nil
}

// Delete 软删除病历，同时硬删除附件记录并清理磁盘文件
func (s *RecordService) Delete(id uint) error {
	if _, err := s.findRecord(id); err != nil {
		return err
	}
	atts, err := s.records.Delete(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return apperr.NotFound("病历不存在")
		}
		return err
	}
	for _, att := range atts {
		path := filepath.Join(s.uploadDir, filepath.Base(att.FilePath))
		if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
			// 文件删除失败不阻塞业务删除，仅忽略
			_ = err
		}
	}
	return nil
}
