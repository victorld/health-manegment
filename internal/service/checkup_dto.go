package service

import (
	"time"

	"health-manegment/internal/model"
)

// CheckupAttachmentDTO 体检报告附件返回结构
type CheckupAttachmentDTO struct {
	ID          uint      `json:"id"`
	ExamID      uint      `json:"exam_id"`
	MemberID    uint      `json:"member_id"`
	FileName    string    `json:"file_name"`
	FileType    string    `json:"file_type"`
	FileSize    int64     `json:"file_size"`
	PreviewURL  string    `json:"preview_url"`
	DownloadURL string    `json:"download_url"`
	CreatedAt   time.Time `json:"created_at"`
}

// CheckupResultDTO 体检指标结果返回结构
type CheckupResultDTO struct {
	ID               uint     `json:"id"`
	ExamID           uint     `json:"exam_id"`
	MemberID         uint     `json:"member_id"`
	IndicatorID      uint     `json:"indicator_id"`
	IndicatorCode    string   `json:"indicator_code"`
	IndicatorName    string   `json:"indicator_name"`
	Name             string   `json:"name"`
	Category         string   `json:"category"`
	CategoryText     string   `json:"category_text"`
	Value            string   `json:"value"`
	ValueNumeric     *float64 `json:"value_numeric"`
	Unit             string   `json:"unit"`
	ReferenceRange   string   `json:"reference_range"`
	AbnormalFlag     string   `json:"abnormal_flag"`
	AbnormalFlagText string   `json:"abnormal_flag_text"`
	Abnormality      string   `json:"abnormality"`
	Description      string   `json:"description"`
	Notes            string   `json:"notes"`
	SortOrder        int      `json:"sort_order"`
	ExamDate         string   `json:"exam_date,omitempty"`
	ExamTitle        string   `json:"exam_title,omitempty"`
	Institution      string   `json:"institution,omitempty"`
}

// CheckupExamDTO 体检记录返回结构
type CheckupExamDTO struct {
	ID              uint                   `json:"id"`
	MemberID        uint                   `json:"member_id"`
	ExamDate        string                 `json:"exam_date"`
	Title           string                 `json:"title"`
	Institution     string                 `json:"institution"`
	ReportNo        string                 `json:"report_no"`
	Summary         string                 `json:"summary"`
	Advice          string                 `json:"advice"`
	SourceFile      string                 `json:"source_file"`
	Notes           string                 `json:"notes"`
	TotalCount      int                    `json:"total_count"`
	AbnormalCount   int                    `json:"abnormal_count"`
	AttachmentCount int                    `json:"attachment_count"`
	Results         []CheckupResultDTO     `json:"results"`
	Attachments     []CheckupAttachmentDTO `json:"attachments"`
	CreatedAt       time.Time              `json:"created_at"`
	UpdatedAt       time.Time              `json:"updated_at"`
}

// CheckupIndicatorDTO 指标字典返回结构
type CheckupIndicatorDTO struct {
	ID            uint     `json:"id"`
	Code          string   `json:"code"`
	Name          string   `json:"name"`
	Category      string   `json:"category"`
	CategoryText  string   `json:"category_text"`
	Unit          string   `json:"unit"`
	ReferenceMin  *float64 `json:"reference_min"`
	ReferenceMax  *float64 `json:"reference_max"`
	ReferenceText string   `json:"reference_text"`
	Description   string   `json:"description"`
	SortOrder     int      `json:"sort_order"`
}

// MemberCheckupIndicatorDTO 成员指标汇总（含最新结果与统计）
type MemberCheckupIndicatorDTO struct {
	CheckupIndicatorDTO
	LatestValue            string   `json:"latest_value"`
	LatestValueNumeric     *float64 `json:"latest_value_numeric"`
	LatestExamDate         string   `json:"latest_exam_date"`
	LatestAbnormalFlag     string   `json:"latest_abnormal_flag"`
	LatestAbnormalFlagText string   `json:"latest_abnormal_flag_text"`
	ResultCount            int      `json:"result_count"`
	AbnormalCount          int      `json:"abnormal_count"`
	HasNumeric             bool     `json:"has_numeric"`
}

// CheckupTrendPointDTO 指标历史趋势点
type CheckupTrendPointDTO struct {
	ExamID           uint     `json:"exam_id"`
	ExamDate         string   `json:"exam_date"`
	ExamTitle        string   `json:"exam_title"`
	Institution      string   `json:"institution"`
	Value            string   `json:"value"`
	ValueNumeric     *float64 `json:"value_numeric"`
	Unit             string   `json:"unit"`
	ReferenceRange   string   `json:"reference_range"`
	AbnormalFlag     string   `json:"abnormal_flag"`
	AbnormalFlagText string   `json:"abnormal_flag_text"`
	Abnormality      string   `json:"abnormality"`
	Description      string   `json:"description"`
	Change           string   `json:"change"`
	Delta            *float64 `json:"delta"`
}

// CheckupTrendDTO 指标历史对比返回结构
type CheckupTrendDTO struct {
	Indicator CheckupIndicatorDTO    `json:"indicator"`
	Points    []CheckupTrendPointDTO `json:"points"`
}

func isAbnormalFlag(flag string) bool {
	return flag == model.IndicatorHigh || flag == model.IndicatorLow || flag == model.IndicatorAbnormal
}

func effectiveDescription(resultDesc string, ind *model.CheckupIndicator) string {
	if d := resultDesc; d != "" {
		return d
	}
	if ind != nil {
		return ind.Description
	}
	return ""
}

func toCheckupAttachmentDTO(a *model.CheckupAttachment) CheckupAttachmentDTO {
	return CheckupAttachmentDTO{
		ID:          a.ID,
		ExamID:      a.ExamID,
		MemberID:    a.MemberID,
		FileName:    a.FileName,
		FileType:    a.FileType,
		FileSize:    a.FileSize,
		PreviewURL:  "/api/v1/checkup-attachments/" + uintToString(a.ID) + "/preview",
		DownloadURL: "/api/v1/checkup-attachments/" + uintToString(a.ID) + "/download",
		CreatedAt:   a.CreatedAt,
	}
}

func toCheckupResultDTO(r *model.CheckupResult, ind *model.CheckupIndicator) CheckupResultDTO {
	dto := CheckupResultDTO{
		ID:               r.ID,
		ExamID:           r.ExamID,
		MemberID:         r.MemberID,
		IndicatorID:      r.IndicatorID,
		Name:             r.ItemName,
		Category:         r.Category,
		CategoryText:     formatIndicatorCategory(r.Category),
		Value:            r.ValueText,
		ValueNumeric:     r.ValueNumeric,
		Unit:             r.Unit,
		ReferenceRange:   r.ReferenceRange,
		AbnormalFlag:     r.AbnormalFlag,
		AbnormalFlagText: formatIndicatorFlag(r.AbnormalFlag),
		Abnormality:      r.Abnormality,
		Description:      effectiveDescription(r.Description, ind),
		Notes:            r.Notes,
		SortOrder:        r.SortOrder,
	}
	if ind != nil {
		dto.IndicatorCode = ind.Code
		dto.IndicatorName = ind.Name
	}
	return dto
}

func toCheckupIndicatorDTO(ind *model.CheckupIndicator) CheckupIndicatorDTO {
	return CheckupIndicatorDTO{
		ID:            ind.ID,
		Code:          ind.Code,
		Name:          ind.Name,
		Category:      ind.Category,
		CategoryText:  formatIndicatorCategory(ind.Category),
		Unit:          ind.Unit,
		ReferenceMin:  ind.ReferenceMin,
		ReferenceMax:  ind.ReferenceMax,
		ReferenceText: ind.ReferenceText,
		Description:   ind.Description,
		SortOrder:     ind.SortOrder,
	}
}

func uintToString(v uint) string {
	if v == 0 {
		return "0"
	}
	var buf [20]byte
	i := len(buf)
	for v > 0 {
		i--
		buf[i] = byte('0' + v%10)
		v /= 10
	}
	return string(buf[i:])
}
