package service

import (
	"fmt"
	"math"
	"time"

	"health-manegment/internal/model"
)

// 统一使用东八区时间
var shanghai = time.FixedZone("Asia/Shanghai", 8*3600)

const dateLayout = "2006-01-02"

func formatDatePtr(t *time.Time) string {
	if t == nil || t.IsZero() {
		return ""
	}
	return t.In(shanghai).Format(dateLayout)
}

func formatDate(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.In(shanghai).Format(dateLayout)
}

func parseDate(s string) (time.Time, error) {
	return time.ParseInLocation(dateLayout, s, shanghai)
}

// calcAge 根据出生日期计算周岁年龄
func calcAge(birth *time.Time) *int {
	if birth == nil || birth.IsZero() {
		return nil
	}
	now := time.Now().In(shanghai)
	b := birth.In(shanghai)
	age := now.Year() - b.Year()
	if now.Month() < b.Month() || (now.Month() == b.Month() && now.Day() < b.Day()) {
		age--
	}
	if age < 0 {
		return nil
	}
	return &age
}

// calcBMI 根据身高(cm)与体重(kg)计算 BMI，保留 1 位小数
func calcBMI(heightCM, weightKG *float64) *float64 {
	if heightCM == nil || weightKG == nil || *heightCM <= 0 || *weightKG <= 0 {
		return nil
	}
	h := *heightCM / 100
	bmi := *weightKG / (h * h)
	bmi = math.Round(bmi*10) / 10
	return &bmi
}

// AttachmentDTO 附件返回结构
type AttachmentDTO struct {
	ID            uint      `json:"id"`
	RecordID      uint      `json:"record_id"`
	MemberID      uint      `json:"member_id"`
	Category      string    `json:"category"`
	CategoryText  string    `json:"category_text"`
	InvoiceAmount *float64  `json:"invoice_amount"`
	FileName      string    `json:"file_name"`
	FileType      string    `json:"file_type"`
	FileSize      int64     `json:"file_size"`
	DownloadURL   string    `json:"download_url"`
	PreviewURL    string    `json:"preview_url"`
	CreatedAt     time.Time `json:"created_at"`
}

// RecordDTO 病历返回结构
type RecordDTO struct {
	ID                     uint            `json:"id"`
	MemberID               uint            `json:"member_id"`
	RecordType             string          `json:"record_type"`
	RecordTypeText         string          `json:"record_type_text"`
	VisitType              string          `json:"visit_type"`
	VisitTypeText          string          `json:"visit_type_text"`
	Title                  string          `json:"title"`
	VisitDate              string          `json:"visit_date"`
	Hospital               string          `json:"hospital"`
	Department             string          `json:"department"`
	Doctor                 string          `json:"doctor"`
	MedicalRecordNo        string          `json:"medical_record_no"`
	ChiefComplaint         string          `json:"chief_complaint"`
	PresentIllness         string          `json:"present_illness"`
	PastHistory            string          `json:"past_history"`
	AllergyHistory         string          `json:"allergy_history"`
	PhysicalExam           string          `json:"physical_exam"`
	AuxiliaryExam          string          `json:"auxiliary_exam"`
	Diagnosis              string          `json:"diagnosis"`
	Treatment              string          `json:"treatment"`
	Advice                 string          `json:"advice"`
	TreatmentResult        string          `json:"treatment_result"`
	TotalAmount            *float64        `json:"total_amount"`
	InsurancePayment       *float64        `json:"insurance_payment"`
	PersonalAccountPayment *float64        `json:"personal_account_payment"`
	CashPayment            *float64        `json:"cash_payment"`
	SelfExpense            *float64        `json:"self_expense"`
	SelfPay                *float64        `json:"self_pay"`
	Notes                  string          `json:"notes"`
	Attachments            []AttachmentDTO `json:"attachments"`
	CreatedAt              time.Time       `json:"created_at"`
	UpdatedAt              time.Time       `json:"updated_at"`
}

// RecordBrief 病历摘要，用于成员档案概览中的最近就诊
type RecordBrief struct {
	ID             uint   `json:"id"`
	Title          string `json:"title"`
	RecordType     string `json:"record_type"`
	RecordTypeText string `json:"record_type_text"`
	VisitType      string `json:"visit_type"`
	VisitTypeText  string `json:"visit_type_text"`
	VisitDate      string `json:"visit_date"`
	Hospital       string `json:"hospital"`
}

// MemberDTO 成员档案返回结构
type MemberDTO struct {
	ID              uint      `json:"id"`
	Name            string    `json:"name"`
	Relation        string    `json:"relation"`
	RelationText    string    `json:"relation_text"`
	Gender          string    `json:"gender"`
	GenderText      string    `json:"gender_text"`
	BirthDate       string    `json:"birth_date"`
	Age             *int      `json:"age"`
	Phone           string    `json:"phone"`
	HeightCM        *float64  `json:"height_cm"`
	WeightKG        *float64  `json:"weight_kg"`
	BMI             *float64  `json:"bmi"`
	BloodType       string    `json:"blood_type"`
	Allergies       string    `json:"allergies"`
	ChronicDiseases string    `json:"chronic_diseases"`
	FamilyHistory   string    `json:"family_history"`
	Medications     string    `json:"medications"`
	Lifestyle       string    `json:"lifestyle"`
	AvatarPath      string    `json:"avatar_path"`
	Notes           string    `json:"notes"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

// MemberSummaryDTO 成员档案概览
type MemberSummaryDTO struct {
	MemberDTO
	RecordCount  int64        `json:"record_count"`
	LatestRecord *RecordBrief `json:"latest_record"`
}

// PageDTO 分页返回结构
type PageDTO struct {
	List     any   `json:"list"`
	Total    int64 `json:"total"`
	Page     int   `json:"page"`
	PageSize int   `json:"page_size"`
}

func toAttachmentDTO(a *model.Attachment) AttachmentDTO {
	category := a.Category
	if category == "" {
		category = model.AttachOther
	}
	categoryText := model.AttachmentCategoryText[category]
	if categoryText == "" {
		categoryText = category
	}
	return AttachmentDTO{
		ID:            a.ID,
		RecordID:      a.RecordID,
		MemberID:      a.MemberID,
		Category:      category,
		CategoryText:  categoryText,
		InvoiceAmount: a.InvoiceAmount,
		FileName:      a.FileName,
		FileType:      a.FileType,
		FileSize:      a.FileSize,
		DownloadURL:   fmt.Sprintf("/api/v1/attachments/%d/download", a.ID),
		PreviewURL:    fmt.Sprintf("/api/v1/attachments/%d/preview", a.ID),
		CreatedAt:     a.CreatedAt.In(shanghai),
	}
}

func toRecordDTO(r *model.MedicalRecord) RecordDTO {
	atts := make([]AttachmentDTO, 0, len(r.Attachments))
	for i := range r.Attachments {
		atts = append(atts, toAttachmentDTO(&r.Attachments[i]))
	}
	typeText := model.RecordTypeText[r.RecordType]
	if typeText == "" {
		typeText = r.RecordType
	}
	visitType := r.VisitType
	if visitType == "" {
		visitType = model.VisitOutpatient
	}
	visitTypeText := model.VisitTypeText[visitType]
	if visitTypeText == "" {
		visitTypeText = visitType
	}
	return RecordDTO{
		ID:                     r.ID,
		MemberID:               r.MemberID,
		RecordType:             r.RecordType,
		RecordTypeText:         typeText,
		VisitType:              visitType,
		VisitTypeText:          visitTypeText,
		Title:                  r.Title,
		VisitDate:              formatDate(r.VisitDate),
		Hospital:               r.Hospital,
		Department:             r.Department,
		Doctor:                 r.Doctor,
		MedicalRecordNo:        r.MedicalRecordNo,
		ChiefComplaint:         r.ChiefComplaint,
		PresentIllness:         r.PresentIllness,
		PastHistory:            r.PastHistory,
		AllergyHistory:         r.AllergyHistory,
		PhysicalExam:           r.PhysicalExam,
		AuxiliaryExam:          r.AuxiliaryExam,
		Diagnosis:              r.Diagnosis,
		Treatment:              r.Treatment,
		Advice:                 r.Advice,
		TreatmentResult:        r.TreatmentResult,
		TotalAmount:            r.TotalAmount,
		InsurancePayment:       r.InsurancePayment,
		PersonalAccountPayment: r.PersonalAccountPayment,
		CashPayment:            r.CashPayment,
		SelfExpense:            r.SelfExpense,
		SelfPay:                r.SelfPay,
		Notes:                  r.Notes,
		Attachments:            atts,
		CreatedAt:              r.CreatedAt.In(shanghai),
		UpdatedAt:              r.UpdatedAt.In(shanghai),
	}
}

func toRecordBrief(r *model.MedicalRecord) *RecordBrief {
	typeText := model.RecordTypeText[r.RecordType]
	if typeText == "" {
		typeText = r.RecordType
	}
	visitType := r.VisitType
	if visitType == "" {
		visitType = model.VisitOutpatient
	}
	visitTypeText := model.VisitTypeText[visitType]
	if visitTypeText == "" {
		visitTypeText = visitType
	}
	return &RecordBrief{
		ID:             r.ID,
		Title:          r.Title,
		RecordType:     r.RecordType,
		RecordTypeText: typeText,
		VisitType:      visitType,
		VisitTypeText:  visitTypeText,
		VisitDate:      formatDate(r.VisitDate),
		Hospital:       r.Hospital,
	}
}

func toMemberDTO(m *model.Member) *MemberDTO {
	relationText := model.RelationText[m.Relation]
	if relationText == "" {
		relationText = m.Relation
	}
	genderText := model.GenderText[m.Gender]
	if genderText == "" {
		genderText = m.Gender
	}
	return &MemberDTO{
		ID:              m.ID,
		Name:            m.Name,
		Relation:        m.Relation,
		RelationText:    relationText,
		Gender:          m.Gender,
		GenderText:      genderText,
		BirthDate:       formatDatePtr(m.BirthDate),
		Age:             calcAge(m.BirthDate),
		Phone:           m.Phone,
		HeightCM:        m.HeightCM,
		WeightKG:        m.WeightKG,
		BMI:             calcBMI(m.HeightCM, m.WeightKG),
		BloodType:       m.BloodType,
		Allergies:       m.Allergies,
		ChronicDiseases: m.ChronicDiseases,
		FamilyHistory:   m.FamilyHistory,
		Medications:     m.Medications,
		Lifestyle:       m.Lifestyle,
		AvatarPath:      m.AvatarPath,
		Notes:           m.Notes,
		CreatedAt:       m.CreatedAt.In(shanghai),
		UpdatedAt:       m.UpdatedAt.In(shanghai),
	}
}
