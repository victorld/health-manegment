package model

import (
	"time"

	"gorm.io/gorm"
)

// 成员与本人关系枚举
const (
	RelationSelf   = "self"
	RelationSpouse = "spouse"
	RelationParent = "parent"
	RelationChild  = "child"
	RelationOther  = "other"
)

// RelationText 关系英文枚举到中文文案的映射
var RelationText = map[string]string{
	RelationSelf:   "本人",
	RelationSpouse: "配偶",
	RelationParent: "父母",
	RelationChild:  "子女",
	RelationOther:  "其他",
}

// 性别枚举
const (
	GenderMale    = "male"
	GenderFemale  = "female"
	GenderUnknown = "unknown"
)

// GenderText 性别中文文案
var GenderText = map[string]string{
	GenderMale:    "男",
	GenderFemale:  "女",
	GenderUnknown: "未知",
}

// 病历类型枚举
const (
	RecordOutpatient   = "outpatient"
	RecordEmergency    = "emergency"
	RecordInpatient    = "inpatient"
	RecordCheckup      = "checkup"
	RecordLab          = "lab"
	RecordPrescription = "prescription"
	RecordSurgery      = "surgery"
	RecordVaccine      = "vaccine"
	RecordOther        = "other"
)

// RecordTypeText 病历类型英文枚举到中文文案的映射
var RecordTypeText = map[string]string{
	RecordOutpatient:   "门诊病历",
	RecordEmergency:    "急诊病历",
	RecordInpatient:    "住院病历",
	RecordCheckup:      "体检报告",
	RecordLab:          "检查检验报告",
	RecordPrescription: "处方用药",
	RecordSurgery:      "手术记录",
	RecordVaccine:      "疫苗接种",
	RecordOther:        "其他",
}

// 就诊类型枚举
const (
	VisitOutpatient = "outpatient"
	VisitEmergency  = "emergency"
	VisitInpatient  = "inpatient"
	VisitOther      = "other"
)

// VisitTypeText 就诊类型英文枚举到中文文案的映射
var VisitTypeText = map[string]string{
	VisitOutpatient: "门诊",
	VisitEmergency:  "急诊",
	VisitInpatient:  "住院",
	VisitOther:      "其他",
}

// 附件分类枚举
const (
	AttachMedicalRecord = "medical_record"
	AttachInvoice       = "invoice"
	AttachFeeList       = "fee_list"
	AttachReport        = "report"
	AttachOther         = "other"
)

// AttachmentCategoryText 附件分类英文枚举到中文文案的映射
var AttachmentCategoryText = map[string]string{
	AttachMedicalRecord: "病历",
	AttachInvoice:       "发票",
	AttachFeeList:       "费用清单",
	AttachReport:        "检查检验报告",
	AttachOther:         "其他",
}

// 血型枚举
var BloodTypes = []string{"A", "B", "AB", "O", "other", "unknown"}

// Member 家庭成员档案
type Member struct {
	ID              uint           `gorm:"primaryKey" json:"id"`
	Name            string         `gorm:"size:50;not null" json:"name"`
	Relation        string         `gorm:"size:20;not null;index" json:"relation"`
	Gender          string         `gorm:"size:10;not null;default:unknown" json:"gender"`
	BirthDate       *time.Time     `gorm:"type:date" json:"birth_date"`
	Phone           string         `gorm:"size:20" json:"phone"`
	HeightCM        *float64       `json:"height_cm"`
	WeightKG        *float64       `json:"weight_kg"`
	BloodType       string         `gorm:"size:10;not null;default:unknown" json:"blood_type"`
	Allergies       string         `gorm:"type:text" json:"allergies"`
	ChronicDiseases string         `gorm:"type:text" json:"chronic_diseases"`
	FamilyHistory   string         `gorm:"type:text" json:"family_history"`
	Medications     string         `gorm:"type:text" json:"medications"`
	Lifestyle       string         `gorm:"type:text" json:"lifestyle"`
	AvatarPath      string         `gorm:"size:255" json:"avatar_path"`
	Notes           string         `gorm:"type:text" json:"notes"`
	CreatedAt       time.Time      `json:"created_at"`
	UpdatedAt       time.Time      `json:"updated_at"`
	DeletedAt       gorm.DeletedAt `gorm:"index" json:"-"`
}

// MedicalRecord 病历记录，属于某个成员
type MedicalRecord struct {
	ID                     uint           `gorm:"primaryKey" json:"id"`
	MemberID               uint           `gorm:"not null;index;index:idx_member_visit,priority:1" json:"member_id"`
	RecordType             string         `gorm:"size:30;not null;index" json:"record_type"`
	VisitType              string         `gorm:"size:20;not null;default:outpatient" json:"visit_type"`
	Title                  string         `gorm:"size:120;not null" json:"title"`
	VisitDate              time.Time      `gorm:"not null;index:idx_member_visit,priority:2" json:"visit_date"`
	Hospital               string         `gorm:"size:120" json:"hospital"`
	Department             string         `gorm:"size:60" json:"department"`
	Doctor                 string         `gorm:"size:60" json:"doctor"`
	MedicalRecordNo        string         `gorm:"size:60" json:"medical_record_no"`
	ChiefComplaint         string         `gorm:"type:text" json:"chief_complaint"`
	PresentIllness         string         `gorm:"type:text" json:"present_illness"`
	PastHistory            string         `gorm:"type:text" json:"past_history"`
	AllergyHistory         string         `gorm:"type:text" json:"allergy_history"`
	PhysicalExam           string         `gorm:"type:text" json:"physical_exam"`
	AuxiliaryExam          string         `gorm:"type:text" json:"auxiliary_exam"`
	Diagnosis              string         `gorm:"type:text" json:"diagnosis"`
	Treatment              string         `gorm:"type:text" json:"treatment"`
	Advice                 string         `gorm:"type:text" json:"advice"`
	TreatmentResult        string         `gorm:"type:text" json:"treatment_result"`
	TotalAmount            *float64       `json:"total_amount"`
	InsurancePayment       *float64       `json:"insurance_payment"`
	PersonalAccountPayment *float64       `json:"personal_account_payment"`
	CashPayment            *float64       `json:"cash_payment"`
	SelfExpense            *float64       `json:"self_expense"`
	SelfPay                *float64       `json:"self_pay"`
	Notes                  string         `gorm:"type:text" json:"notes"`
	CreatedAt              time.Time      `json:"created_at"`
	UpdatedAt              time.Time      `json:"updated_at"`
	DeletedAt              gorm.DeletedAt `gorm:"index" json:"-"`
	Attachments            []Attachment   `gorm:"foreignKey:RecordID" json:"attachments"`
}

// Attachment 病历附件，文件保存在本地磁盘
type Attachment struct {
	ID            uint      `gorm:"primaryKey" json:"id"`
	RecordID      uint      `gorm:"not null;index" json:"record_id"`
	MemberID      uint      `gorm:"not null;index" json:"member_id"`
	Category      string    `gorm:"size:30;not null;default:other;index" json:"category"`
	InvoiceAmount *float64  `json:"invoice_amount"`
	FileName      string    `gorm:"size:255;not null" json:"file_name"`
	FilePath      string    `gorm:"size:255;not null" json:"file_path"`
	FileType      string    `gorm:"size:100;not null" json:"file_type"`
	FileSize      int64     `gorm:"not null" json:"file_size"`
	CreatedAt     time.Time `json:"created_at"`
}

// 账号状态枚举
const (
	AccountActive   = "active"
	AccountDisabled = "disabled"
)

// AccountStatusText 账号状态中文文案
var AccountStatusText = map[string]string{
	AccountActive:   "启用",
	AccountDisabled: "禁用",
}

// Account 登录账号，密码仅保存 bcrypt 哈希
type Account struct {
	ID           uint       `gorm:"primaryKey" json:"id"`
	Username     string     `gorm:"size:50;not null;uniqueIndex" json:"username"`
	PasswordHash string     `gorm:"size:255;not null" json:"-"`
	Status       string     `gorm:"size:20;not null;default:active" json:"status"`
	LastLoginAt  *time.Time `json:"last_login_at"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
}

// Session 登录会话，仅保存 Cookie 原始 token 的 SHA-256
type Session struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	TokenHash string    `gorm:"size:64;not null;uniqueIndex" json:"-"`
	AccountID uint      `gorm:"not null;index" json:"account_id"`
	ExpiresAt time.Time `gorm:"not null;index" json:"expires_at"`
	CreatedAt time.Time `json:"created_at"`
}

// 体检指标分类枚举
const (
	CheckupCatGeneral  = "general"
	CheckupCatBlood    = "blood_routine"
	CheckupCatBiochem  = "biochemistry"
	CheckupCatUrine    = "urinalysis"
	CheckupCatTumor    = "tumor_marker"
	CheckupCatImaging  = "imaging"
	CheckupCatCardio   = "cardio"
	CheckupCatClinical = "clinical"
	CheckupCatOther    = "other"
)

// CheckupCategoryOrder 体检分类展示顺序
var CheckupCategoryOrder = []string{
	CheckupCatGeneral, CheckupCatBlood, CheckupCatBiochem, CheckupCatUrine,
	CheckupCatTumor, CheckupCatImaging, CheckupCatCardio, CheckupCatClinical, CheckupCatOther,
}

// CheckupCategoryText 体检分类中文文案
var CheckupCategoryText = map[string]string{
	CheckupCatGeneral:  "一般检查",
	CheckupCatBlood:    "血常规",
	CheckupCatBiochem:  "生化检验",
	CheckupCatUrine:    "尿常规",
	CheckupCatTumor:    "肿瘤标志物",
	CheckupCatImaging:  "影像检查",
	CheckupCatCardio:   "心电图",
	CheckupCatClinical: "临床检查",
	CheckupCatOther:    "其他",
}

// 体检指标异常标记枚举
const (
	IndicatorNormal   = "normal"
	IndicatorHigh     = "high"
	IndicatorLow      = "low"
	IndicatorAbnormal = "abnormal"
	IndicatorUnknown  = "unknown"
)

// IndicatorFlagText 异常标记中文文案
var IndicatorFlagText = map[string]string{
	IndicatorNormal:   "正常",
	IndicatorHigh:     "偏高",
	IndicatorLow:      "偏低",
	IndicatorAbnormal: "异常",
	IndicatorUnknown:  "未判定",
}

// CheckupExam 体检记录，属于某个成员
type CheckupExam struct {
	ID          uint                `gorm:"primaryKey" json:"id"`
	MemberID    uint                `gorm:"not null;index" json:"member_id"`
	ExamDate    time.Time           `gorm:"not null;index" json:"exam_date"`
	Title       string              `gorm:"size:120;not null" json:"title"`
	Institution string              `gorm:"size:120" json:"institution"`
	ReportNo    string              `gorm:"size:80" json:"report_no"`
	Summary     string              `gorm:"type:text" json:"summary"`
	Advice      string              `gorm:"type:text" json:"advice"`
	SourceFile  string              `gorm:"size:255" json:"source_file"`
	Notes       string              `gorm:"type:text" json:"notes"`
	CreatedAt   time.Time           `json:"created_at"`
	UpdatedAt   time.Time           `json:"updated_at"`
	DeletedAt   gorm.DeletedAt      `gorm:"index" json:"-"`
	Results     []CheckupResult     `gorm:"foreignKey:ExamID" json:"results,omitempty"`
	Attachments []CheckupAttachment `gorm:"foreignKey:ExamID" json:"attachments,omitempty"`
}

// CheckupIndicator 体检指标字典
type CheckupIndicator struct {
	ID            uint      `gorm:"primaryKey" json:"id"`
	Code          string    `gorm:"size:80;not null;uniqueIndex" json:"code"`
	Name          string    `gorm:"size:100;not null;index" json:"name"`
	Category      string    `gorm:"size:50;not null;default:other;index" json:"category"`
	Unit          string    `gorm:"size:30" json:"unit"`
	ReferenceMin  *float64  `json:"reference_min"`
	ReferenceMax  *float64  `json:"reference_max"`
	ReferenceText string    `gorm:"size:100" json:"reference_text"`
	Description   string    `gorm:"type:text" json:"description"`
	SortOrder     int       `gorm:"default:100" json:"sort_order"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

// CheckupResult 体检指标检测结果
type CheckupResult struct {
	ID             uint      `gorm:"primaryKey" json:"id"`
	ExamID         uint      `gorm:"not null;index" json:"exam_id"`
	MemberID       uint      `gorm:"not null;index" json:"member_id"`
	IndicatorID    uint      `gorm:"not null;index" json:"indicator_id"`
	ItemName       string    `gorm:"size:100;not null" json:"name"`
	Category       string    `gorm:"size:50;not null;default:other;index" json:"category"`
	ValueText      string    `gorm:"size:120;not null" json:"value"`
	ValueNumeric   *float64  `json:"value_numeric"`
	Unit           string    `gorm:"size:30" json:"unit"`
	ReferenceRange string    `gorm:"size:100" json:"reference_range"`
	AbnormalFlag   string    `gorm:"size:20;not null;default:normal;index" json:"abnormal_flag"`
	Abnormality    string    `gorm:"size:120" json:"abnormality"`
	Description    string    `gorm:"type:text" json:"description"`
	Notes          string    `gorm:"type:text" json:"notes"`
	SortOrder      int       `gorm:"default:0" json:"sort_order"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

// CheckupAttachment 体检报告附件（PDF）
type CheckupAttachment struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	ExamID    uint      `gorm:"not null;index" json:"exam_id"`
	MemberID  uint      `gorm:"not null;index" json:"member_id"`
	FileName  string    `gorm:"size:255;not null" json:"file_name"`
	FilePath  string    `gorm:"size:255;not null" json:"file_path"`
	FileType  string    `gorm:"size:100;not null" json:"file_type"`
	FileSize  int64     `gorm:"not null" json:"file_size"`
	CreatedAt time.Time `json:"created_at"`
}

// HealthMetric 健康指标（预留表结构，本期不提供接口）
type HealthMetric struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	MemberID   uint      `gorm:"not null;index" json:"member_id"`
	MetricType string    `gorm:"size:30;not null" json:"metric_type"`
	Value      string    `gorm:"size:50;not null" json:"value"`
	Unit       string    `gorm:"size:20" json:"unit"`
	MeasuredAt time.Time `gorm:"not null" json:"measured_at"`
	Notes      string    `gorm:"type:text" json:"notes"`
	CreatedAt  time.Time `json:"created_at"`
}
