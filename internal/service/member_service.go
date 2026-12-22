package service

import (
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	"gorm.io/gorm"

	"health-manegment/internal/apperr"
	"health-manegment/internal/model"
	"health-manegment/internal/repository"
)

// MemberCreateInput 创建成员请求参数
type MemberCreateInput struct {
	Name            string   `json:"name" binding:"required,max=50"`
	Relation        string   `json:"relation" binding:"required"`
	Gender          string   `json:"gender"`
	BirthDate       string   `json:"birth_date"`
	Phone           string   `json:"phone" binding:"max=20"`
	HeightCM        *float64 `json:"height_cm"`
	WeightKG        *float64 `json:"weight_kg"`
	BloodType       string   `json:"blood_type"`
	Allergies       string   `json:"allergies"`
	ChronicDiseases string   `json:"chronic_diseases"`
	FamilyHistory   string   `json:"family_history"`
	Medications     string   `json:"medications"`
	Lifestyle       string   `json:"lifestyle"`
	AvatarPath      string   `json:"avatar_path" binding:"max=255"`
	Notes           string   `json:"notes"`
}

// MemberUpdateInput 更新成员基本信息请求参数，仅更新传入字段
type MemberUpdateInput struct {
	Name            *string  `json:"name" binding:"omitempty,max=50"`
	Relation        *string  `json:"relation"`
	Gender          *string  `json:"gender"`
	BirthDate       *string  `json:"birth_date"`
	Phone           *string  `json:"phone" binding:"omitempty,max=20"`
	HeightCM        *float64 `json:"height_cm"`
	WeightKG        *float64 `json:"weight_kg"`
	BloodType       *string  `json:"blood_type"`
	Allergies       *string  `json:"allergies"`
	ChronicDiseases *string  `json:"chronic_diseases"`
	FamilyHistory   *string  `json:"family_history"`
	Medications     *string  `json:"medications"`
	Lifestyle       *string  `json:"lifestyle"`
	AvatarPath      *string  `json:"avatar_path" binding:"omitempty,max=255"`
	Notes           *string  `json:"notes"`
}

// MemberService 成员档案业务逻辑
type MemberService struct {
	members *repository.MemberRepository
	records *repository.RecordRepository
}

func NewMemberService(members *repository.MemberRepository, records *repository.RecordRepository) *MemberService {
	return &MemberService{members: members, records: records}
}

func validateRelation(v string) error {
	if _, ok := model.RelationText[v]; !ok {
		return apperr.BadRequest("成员关系不合法，可选值：self/spouse/parent/child/other")
	}
	return nil
}

func validateGender(v string) error {
	if _, ok := model.GenderText[v]; !ok {
		return apperr.BadRequest("性别不合法，可选值：male/female/unknown")
	}
	return nil
}

func validateBloodType(v string) error {
	for _, bt := range model.BloodTypes {
		if v == bt {
			return nil
		}
	}
	return apperr.BadRequest("血型不合法，可选值：A/B/AB/O/other/unknown")
}

func validateBirthDate(s string) (*time.Time, error) {
	if s == "" {
		return nil, nil
	}
	t, err := parseDate(s)
	if err != nil {
		return nil, apperr.BadRequest("出生日期格式应为 YYYY-MM-DD")
	}
	if t.After(time.Now()) {
		return nil, apperr.BadRequest("出生日期不能晚于今天")
	}
	return &t, nil
}

func validateHeightWeight(heightCM, weightKG *float64) error {
	if heightCM != nil && (*heightCM < 30 || *heightCM > 250) {
		return apperr.BadRequest("身高需在 30~250 cm 之间")
	}
	if weightKG != nil && (*weightKG < 1 || *weightKG > 500) {
		return apperr.BadRequest("体重需在 1~500 kg 之间")
	}
	return nil
}

func checkRuneLen(field, value string, max int) error {
	if utf8.RuneCountInString(value) > max {
		return apperr.BadRequest(field + "长度不能超过限制")
	}
	return nil
}

// Create 创建成员档案
func (s *MemberService) Create(in MemberCreateInput) (*MemberDTO, error) {
	name := strings.TrimSpace(in.Name)
	if name == "" {
		return nil, apperr.BadRequest("成员姓名不能为空")
	}
	if err := validateRelation(in.Relation); err != nil {
		return nil, err
	}
	gender := in.Gender
	if gender == "" {
		gender = model.GenderUnknown
	}
	if err := validateGender(gender); err != nil {
		return nil, err
	}
	bloodType := in.BloodType
	if bloodType == "" {
		bloodType = "unknown"
	}
	if err := validateBloodType(bloodType); err != nil {
		return nil, err
	}
	birth, err := validateBirthDate(in.BirthDate)
	if err != nil {
		return nil, err
	}
	if err := validateHeightWeight(in.HeightCM, in.WeightKG); err != nil {
		return nil, err
	}
	if err := checkRuneLen("手机号", in.Phone, 20); err != nil {
		return nil, err
	}
	if err := checkRuneLen("头像地址", in.AvatarPath, 255); err != nil {
		return nil, err
	}

	m := &model.Member{
		Name:            name,
		Relation:        in.Relation,
		Gender:          gender,
		BirthDate:       birth,
		Phone:           strings.TrimSpace(in.Phone),
		HeightCM:        in.HeightCM,
		WeightKG:        in.WeightKG,
		BloodType:       bloodType,
		Allergies:       strings.TrimSpace(in.Allergies),
		ChronicDiseases: strings.TrimSpace(in.ChronicDiseases),
		FamilyHistory:   strings.TrimSpace(in.FamilyHistory),
		Medications:     strings.TrimSpace(in.Medications),
		Lifestyle:       strings.TrimSpace(in.Lifestyle),
		AvatarPath:      strings.TrimSpace(in.AvatarPath),
		Notes:           strings.TrimSpace(in.Notes),
	}
	if err := s.members.Create(m); err != nil {
		return nil, err
	}
	return toMemberDTO(m), nil
}

// List 成员列表
func (s *MemberService) List() ([]*MemberDTO, error) {
	list, err := s.members.FindAll()
	if err != nil {
		return nil, err
	}
	dtos := make([]*MemberDTO, 0, len(list))
	for i := range list {
		dtos = append(dtos, toMemberDTO(&list[i]))
	}
	return dtos, nil
}

func (s *MemberService) findMember(id uint) (*model.Member, error) {
	m, err := s.members.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperr.NotFound("成员不存在")
		}
		return nil, err
	}
	return m, nil
}

// Get 成员详情
func (s *MemberService) Get(id uint) (*MemberDTO, error) {
	m, err := s.findMember(id)
	if err != nil {
		return nil, err
	}
	return toMemberDTO(m), nil
}

// Update 更新成员基本信息，仅更新传入字段
func (s *MemberService) Update(id uint, in MemberUpdateInput) (*MemberDTO, error) {
	m, err := s.findMember(id)
	if err != nil {
		return nil, err
	}

	if in.Name != nil {
		name := strings.TrimSpace(*in.Name)
		if name == "" {
			return nil, apperr.BadRequest("成员姓名不能为空")
		}
		if err := checkRuneLen("成员姓名", name, 50); err != nil {
			return nil, err
		}
		m.Name = name
	}
	if in.Relation != nil {
		if err := validateRelation(*in.Relation); err != nil {
			return nil, err
		}
		m.Relation = *in.Relation
	}
	if in.Gender != nil {
		if err := validateGender(*in.Gender); err != nil {
			return nil, err
		}
		m.Gender = *in.Gender
	}
	if in.BirthDate != nil {
		birth, err := validateBirthDate(*in.BirthDate)
		if err != nil {
			return nil, err
		}
		m.BirthDate = birth
	}
	if in.Phone != nil {
		if err := checkRuneLen("手机号", *in.Phone, 20); err != nil {
			return nil, err
		}
		m.Phone = strings.TrimSpace(*in.Phone)
	}
	if in.HeightCM != nil {
		if err := validateHeightWeight(in.HeightCM, nil); err != nil {
			return nil, err
		}
		m.HeightCM = in.HeightCM
	}
	if in.WeightKG != nil {
		if err := validateHeightWeight(nil, in.WeightKG); err != nil {
			return nil, err
		}
		m.WeightKG = in.WeightKG
	}
	if in.BloodType != nil {
		if err := validateBloodType(*in.BloodType); err != nil {
			return nil, err
		}
		m.BloodType = *in.BloodType
	}
	if in.Allergies != nil {
		m.Allergies = strings.TrimSpace(*in.Allergies)
	}
	if in.ChronicDiseases != nil {
		m.ChronicDiseases = strings.TrimSpace(*in.ChronicDiseases)
	}
	if in.FamilyHistory != nil {
		m.FamilyHistory = strings.TrimSpace(*in.FamilyHistory)
	}
	if in.Medications != nil {
		m.Medications = strings.TrimSpace(*in.Medications)
	}
	if in.Lifestyle != nil {
		m.Lifestyle = strings.TrimSpace(*in.Lifestyle)
	}
	if in.AvatarPath != nil {
		if err := checkRuneLen("头像地址", *in.AvatarPath, 255); err != nil {
			return nil, err
		}
		m.AvatarPath = strings.TrimSpace(*in.AvatarPath)
	}
	if in.Notes != nil {
		m.Notes = strings.TrimSpace(*in.Notes)
	}

	if err := s.members.Save(m); err != nil {
		return nil, err
	}
	return toMemberDTO(m), nil
}

// Delete 软删除成员并级联处理其病历与附件记录
func (s *MemberService) Delete(id uint) error {
	if _, err := s.findMember(id); err != nil {
		return err
	}
	if err := s.members.DeleteCascade(id); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return apperr.NotFound("成员不存在")
		}
		return err
	}
	return nil
}

// Summary 档案概览：基本信息 + 年龄/BMI + 病历数量 + 最近一次就诊
func (s *MemberService) Summary(id uint) (*MemberSummaryDTO, error) {
	m, err := s.findMember(id)
	if err != nil {
		return nil, err
	}
	count, err := s.records.CountByMember(id)
	if err != nil {
		return nil, err
	}
	summary := &MemberSummaryDTO{
		MemberDTO:   *toMemberDTO(m),
		RecordCount: count,
	}
	latest, err := s.records.LatestByMember(id)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	if latest != nil {
		summary.LatestRecord = toRecordBrief(latest)
	}
	return summary, nil
}
