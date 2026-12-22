package service

import (
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"

	"health-manegment/internal/apperr"
	"health-manegment/internal/model"
)

var (
	rangeSepRe     = regexp.MustCompile(`^\s*(-?\d+(?:\.\d+)?)\s*(?:—|–|−|~|～|至|到|-)\s*(-?\d+(?:\.\d+)?)\s*$`)
	rangeUpperRe   = regexp.MustCompile(`^\s*(?:<|≤|<=)\s*(-?\d+(?:\.\d+)?)\s*$`)
	rangeLowerRe   = regexp.MustCompile(`^\s*(?:>|≥|>=)\s*(-?\d+(?:\.\d+)?)\s*$`)
	normalTextKeys = []string{"阴性", "neg", "正常", "未见异常", "未见明显异常", "无特殊", "无异常", "正常心电图", "齐"}
	abnormalTextKeywords = []string{
		"异常", "阳性", "增高", "偏高", "升高", "降低", "偏低", "脂肪肝", "结节", "斑块", "增厚", "增宽",
		"囊肿", "息肉", "结石", "钙化", "转位", "屈光不正", "回声不均", "回声欠匀", "欠光滑", "肿大", "肥大",
		"密度不均", "低密度影", "血管瘤", "肺结节", "磨玻璃", "钙化灶", "积液", "反流", "膨出", "突出",
	}
)

// parseNumericValue 解析结果数值并提取升降箭头提示；非数值返回 nil
func parseNumericValue(value string) (*float64, string) {
	s := strings.TrimSpace(value)
	hint := ""
	if strings.ContainsAny(s, "↑⬆") || strings.Contains(s, "增高") || strings.Contains(s, "偏高") {
		hint = model.IndicatorHigh
	} else if strings.ContainsAny(s, "↓⬇") || strings.Contains(s, "降低") || strings.Contains(s, "偏低") {
		hint = model.IndicatorLow
	}
	cleaned := strings.NewReplacer(",", "", "，", "", "↑", "", "↓", "", "⬆", "", "⬇", "", " ", "", "\u3000", "").Replace(s)
	if cleaned == "" {
		return nil, hint
	}
	f, err := strconv.ParseFloat(cleaned, 64)
	if err != nil || math.IsNaN(f) || math.IsInf(f, 0) {
		return nil, hint
	}
	return &f, hint
}

// normalizeValueText 清理结果文本首尾空白与升降箭头
func normalizeValueText(value string) string {
	s := strings.TrimSpace(value)
	s = strings.TrimRight(s, "↑↓⬆⬇ ")
	return strings.TrimSpace(s)
}

// parseReferenceRange 解析参考区间，支持区间、上限（< / ≤）、下限（> / ≥）
func parseReferenceRange(ref string) (min, max *float64) {
	s := strings.TrimSpace(ref)
	if s == "" {
		return nil, nil
	}
	if m := rangeSepRe.FindStringSubmatch(s); m != nil {
		lo, err1 := strconv.ParseFloat(m[1], 64)
		hi, err2 := strconv.ParseFloat(m[2], 64)
		if err1 == nil && err2 == nil {
			if lo > hi {
				lo, hi = hi, lo
			}
			return &lo, &hi
		}
	}
	if m := rangeUpperRe.FindStringSubmatch(s); m != nil {
		hi, err := strconv.ParseFloat(m[1], 64)
		if err == nil {
			return nil, &hi
		}
	}
	if m := rangeLowerRe.FindStringSubmatch(s); m != nil {
		lo, err := strconv.ParseFloat(m[1], 64)
		if err == nil {
			return &lo, nil
		}
	}
	return nil, nil
}

func containsAny(s string, keys []string) bool {
	for _, k := range keys {
		if strings.Contains(s, k) {
			return true
		}
	}
	return false
}

// isValidAbnormalFlag 校验异常标记枚举
func isValidAbnormalFlag(flag string) bool {
	_, ok := model.IndicatorFlagText[flag]
	return ok
}

// isValidCheckupCategory 校验体检指标分类枚举
func isValidCheckupCategory(category string) bool {
	_, ok := model.CheckupCategoryText[category]
	return ok
}

func normalizeCheckupCategory(category, fallback string) (string, error) {
	category = strings.TrimSpace(category)
	if category == "" {
		category = strings.TrimSpace(fallback)
	}
	if category == "" {
		category = model.CheckupCatOther
	}
	if !isValidCheckupCategory(category) {
		return "", apperr.BadRequest("体检指标分类不合法，可选值：general/blood_routine/biochemistry/urinalysis/tumor_marker/imaging/cardio/clinical/other")
	}
	return category, nil
}

// inferAbnormalFlag 按“显式指定 > 数值参考区间 > 提示/描述 > 文本关键词 > 未判定”推断异常标记
func inferAbnormalFlag(value string, numeric *float64, ref string, abnormality string, explicit string) string {
	explicit = strings.TrimSpace(explicit)
	if explicit != "" && isValidAbnormalFlag(explicit) {
		return explicit
	}
	valText := strings.TrimSpace(value)
	abn := strings.TrimSpace(abnormality)
	lowerVal := strings.ToLower(valText)
	lowerAbn := strings.ToLower(abn)

	if numeric != nil {
		min, max := parseReferenceRange(ref)
		if min != nil || max != nil {
			if max != nil && *numeric > *max {
				return model.IndicatorHigh
			}
			if min != nil && *numeric < *min {
				return model.IndicatorLow
			}
			return model.IndicatorNormal
		}
	}
	if strings.ContainsAny(abn, "↑⬆") || containsAny(abn, []string{"增高", "偏高", "升高"}) ||
		strings.ContainsAny(valText, "↑⬆") || containsAny(valText, []string{"增高", "偏高", "升高"}) {
		return model.IndicatorHigh
	}
	if strings.ContainsAny(abn, "↓⬇") || containsAny(abn, []string{"降低", "偏低"}) ||
		strings.ContainsAny(valText, "↓⬇") || containsAny(valText, []string{"降低", "偏低"}) {
		return model.IndicatorLow
	}
	if abn != "" && containsAny(lowerAbn, []string{"阳性", "异常", "pos"}) {
		return model.IndicatorAbnormal
	}
	for _, k := range normalTextKeys {
		if lowerVal == k {
			return model.IndicatorNormal
		}
	}
	if containsAny(valText, []string{"未见", "无异常"}) && !containsAny(valText, abnormalTextKeywords) {
		return model.IndicatorNormal
	}
	if containsAny(valText, abnormalTextKeywords) || containsAny(abn, abnormalTextKeywords) {
		return model.IndicatorAbnormal
	}
	return model.IndicatorUnknown
}

// customIndicatorCode 为未入库的新指标生成稳定编码
func customIndicatorCode(name string) string {
	normalized := strings.ToLower(strings.Join(strings.Fields(strings.TrimSpace(name)), " "))
	sum := sha1.Sum([]byte(normalized))
	return "custom_" + hex.EncodeToString(sum[:])[:12]
}

// round4 四舍五入保留 4 位小数
func round4(v float64) float64 {
	return math.Round(v*10000) / 10000
}

// computeResultChange 计算当前结果相较上一次的变化方向与数值差值
func computeResultChange(prev, cur *model.CheckupResult) (string, *float64) {
	if prev == nil {
		return "first", nil
	}
	if prev.ValueNumeric != nil && cur.ValueNumeric != nil {
		delta := round4(*cur.ValueNumeric - *prev.ValueNumeric)
		switch {
		case delta > 0:
			return "up", &delta
		case delta < 0:
			return "down", &delta
		default:
			return "same", &delta
		}
	}
	prevText := strings.TrimSpace(prev.ValueText)
	curText := strings.TrimSpace(cur.ValueText)
	if prev.ValueNumeric == nil && cur.ValueNumeric == nil {
		if prevText == curText {
			return "same", nil
		}
		return "changed", nil
	}
	if prevText == curText {
		return "same", nil
	}
	return "unknown", nil
}

func formatIndicatorCategory(category string) string {
	if text, ok := model.CheckupCategoryText[category]; ok {
		return text
	}
	return category
}

func formatIndicatorFlag(flag string) string {
	if text, ok := model.IndicatorFlagText[flag]; ok {
		return text
	}
	return flag
}

func validateAbnormalFlagInput(flag string) error {
	if flag == "" {
		return nil
	}
	if !isValidAbnormalFlag(flag) {
		return apperr.BadRequest("异常状态不合法，可选值：normal/high/low/abnormal/unknown")
	}
	return nil
}

func truncateRunes(s string, max int) string {
	r := []rune(s)
	if len(r) <= max {
		return s
	}
	return string(r[:max])
}

func describeCategoryOptions() string {
	return fmt.Sprintf("%s", strings.Join(model.CheckupCategoryOrder, "/"))
}
