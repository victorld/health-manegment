package service

import (
	"testing"

	"health-manegment/internal/model"
)

func floatPtr(v float64) *float64 { return &v }

func TestParseNumericValue(t *testing.T) {
	cases := []struct {
		in       string
		wantNum  *float64
		wantHint string
	}{
		{"53", floatPtr(53), ""},
		{"406.50↑", floatPtr(406.5), model.IndicatorHigh},
		{"0.70↓", floatPtr(0.7), model.IndicatorLow},
		{"1,234.5", floatPtr(1234.5), ""},
		{" 27.9 ", floatPtr(27.9), ""},
		{"阴性", nil, ""},
		{"未见明显异常", nil, ""},
		{"", nil, ""},
		{"text↑", nil, model.IndicatorHigh},
	}
	for _, c := range cases {
		got, hint := parseNumericValue(c.in)
		if hint != c.wantHint {
			t.Errorf("parseNumericValue(%q) hint=%q want %q", c.in, hint, c.wantHint)
		}
		if (got == nil) != (c.wantNum == nil) || (got != nil && *got != *c.wantNum) {
			t.Errorf("parseNumericValue(%q)=%v want %v", c.in, got, c.wantNum)
		}
	}
}

func TestParseReferenceRange(t *testing.T) {
	cases := []struct {
		in       string
		wantMin  *float64
		wantMax  *float64
	}{
		{"0—50", floatPtr(0), floatPtr(50)},
		{"18.5—23.99", floatPtr(18.5), floatPtr(23.99)},
		{"210-420", floatPtr(210), floatPtr(420)},
		{"1.04 ~ 1.55", floatPtr(1.04), floatPtr(1.55)},
		{"< 5.2", nil, floatPtr(5.2)},
		{"≤3.37", nil, floatPtr(3.37)},
		{"—3.37", nil, floatPtr(3.37)},
		{"3.10——5.72", floatPtr(3.10), floatPtr(5.72)},
		{"0.00——0.06", floatPtr(0), floatPtr(0.06)},
		{"0—5 /HP", floatPtr(0), floatPtr(5)},
		{"0", floatPtr(0), floatPtr(0)},
		{"> 1.04", floatPtr(1.04), nil},
		{"≥60", floatPtr(60), nil},
		{"阴性", nil, nil},
		{"", nil, nil},
	}
	for _, c := range cases {
		min, max := parseReferenceRange(c.in)
		if (min == nil) != (c.wantMin == nil) || (min != nil && *min != *c.wantMin) {
			t.Errorf("parseReferenceRange(%q) min=%v want %v", c.in, min, c.wantMin)
		}
		if (max == nil) != (c.wantMax == nil) || (max != nil && *max != *c.wantMax) {
			t.Errorf("parseReferenceRange(%q) max=%v want %v", c.in, max, c.wantMax)
		}
	}
}

func TestInferAbnormalFlag(t *testing.T) {
	cases := []struct {
		name      string
		itemName  string
		value     string
		numeric   *float64
		ref       string
		abn       string
		explicit  string
		want      string
	}{
		{"numeric high", "", "53", floatPtr(53), "0—50", "", "", model.IndicatorHigh},
		{"numeric low", "", "0.7", floatPtr(0.7), "1.04—1.55", "", "", model.IndicatorLow},
		{"numeric normal boundary", "", "50", floatPtr(50), "0—50", "", "", model.IndicatorNormal},
		{"double dash high", "总胆固醇（TC）", "5.88", floatPtr(5.88), "3.10——5.72", "", "", model.IndicatorHigh},
		{"upper limit high", "", "6.0", floatPtr(6.0), "< 5.2", "", "", model.IndicatorHigh},
		{"prefix dash upper limit", "", "3.88", floatPtr(3.88), "—3.37", "", "", model.IndicatorHigh},
		{"lower limit low", "", "0.9", floatPtr(0.9), "> 1.04", "", "", model.IndicatorLow},
		{"arrow hint high", "", "53", nil, "", "↑", "", model.IndicatorHigh},
		{"arrow hint low", "", "0.7", nil, "", "↓", "", model.IndicatorLow},
		{"abnormal text positive", "", "阳性", nil, "", "阳性", "", model.IndicatorAbnormal},
		{"normal text", "", "阴性", nil, "", "", "", model.IndicatorNormal},
		{"normal text no obvious", "", "未见明显异常", nil, "", "", "", model.IndicatorNormal},
		{"imaging abnormal", "", "1.轻度脂肪肝", nil, "", "", "", model.IndicatorAbnormal},
		{"imaging nodule", "", "右侧甲状腺囊性结节", nil, "", "", "", model.IndicatorAbnormal},
		{"thyroid uneven echo", "", "双侧甲状腺腺体回声欠均匀", nil, "", "", "", model.IndicatorAbnormal},
		{"thyroid diffuse lesion", "", "甲状腺弥漫性病变声像(建议甲功检查)", nil, "", "", "", model.IndicatorAbnormal},
		{"breast hyperplasia", "", "乳腺增生", nil, "", "", "", model.IndicatorAbnormal},
		{"ecg abnormal", "", "心电轴轻度右偏；II III aVF T波低平倒置", nil, "", "", "", model.IndicatorAbnormal},
		{"chest xray abnormal", "", "胸椎侧弯；颈椎骨质增生", nil, "", "", "", model.IndicatorAbnormal},
		{"pelvis normal phrases", "", "子宫形态大小正常,肌层回声均匀,厚度正常范围", nil, "", "", "", model.IndicatorNormal},
		{"hbsab positive normal", "乙型肝炎病毒表面抗体", "阳性", nil, "阴性", "", "", model.IndicatorNormal},
		{"tct mild inflammation", "", "宫颈TCT:轻度炎症反应性细胞改变", nil, "", "", "", model.IndicatorAbnormal},
		{"tct asc-us", "", "宫颈TCT:非典型鳞状细胞,不能明确意义(ASC-US)", nil, "", "", "", model.IndicatorAbnormal},
		{"cervical ectropion", "", "宫颈柱状上皮异位；宫颈接触性出血", nil, "", "", "", model.IndicatorAbnormal},
		{"kidney crystal", "", "左肾结晶", nil, "", "", "", model.IndicatorAbnormal},
		{"subhealth normal", "亚健康检测", "尚可", nil, "", "", "", model.IndicatorNormal},
		{"subhealth fatigue", "亚健康检测", "轻度疲劳反应", nil, "", "", "", model.IndicatorAbnormal},
		{"urine range high", "", "4-6", nil, "0—5 /HP", "", "", model.IndicatorHigh},
		{"urine range normal", "", "0-2", nil, "0—3 /HP", "", "", model.IndicatorNormal},
		{"urine range low", "", "0-2", nil, "3—5 /HP", "", "", model.IndicatorLow},
		{"urine leu positive", "白细胞（LEU）", "2+", nil, "阴性", "", "", model.IndicatorAbnormal},
		{"urine negative zero", "尿沉渣无机盐类", "0", nil, "阴性", "", "", model.IndicatorNormal},
		{"unknown text", "", "待复查", nil, "", "", "", model.IndicatorUnknown},
		{"explicit override", "", "53", floatPtr(53), "0—50", "", model.IndicatorNormal, model.IndicatorNormal},
		{"explicit abnormal", "", "阴性", nil, "", "", model.IndicatorAbnormal, model.IndicatorAbnormal},
	}
	for _, c := range cases {
		got := inferAbnormalFlag(c.itemName, c.value, c.numeric, c.ref, c.abn, c.explicit)
		if got != c.want {
			t.Errorf("%s: got %s want %s", c.name, got, c.want)
		}
	}
}

func TestNormalizeCategoryAndCode(t *testing.T) {
	cat, err := normalizeCheckupCategory("", "")
	if err != nil || cat != model.CheckupCatOther {
		t.Fatalf("空分类应回退 other，got=%s err=%v", cat, err)
	}
	cat, err = normalizeCheckupCategory("", model.CheckupCatImaging)
	if err != nil || cat != model.CheckupCatImaging {
		t.Fatalf("应使用兜底分类，got=%s err=%v", cat, err)
	}
	if _, err := normalizeCheckupCategory("bad", ""); err == nil {
		t.Fatal("非法分类应返回错误")
	}
	c1 := customIndicatorCode("某新指标")
	c2 := customIndicatorCode(" 某新指标 ")
	if c1 != c2 || len(c1) != len("custom_")+12 {
		t.Fatalf("自定义编码应稳定且长度正确: %s / %s", c1, c2)
	}
}

func TestComputeResultChange(t *testing.T) {
	prev := &model.CheckupResult{ValueText: "2.5", ValueNumeric: floatPtr(2.5)}
	curUp := &model.CheckupResult{ValueText: "3.0", ValueNumeric: floatPtr(3.0)}
	curDown := &model.CheckupResult{ValueText: "2.0", ValueNumeric: floatPtr(2.0)}
	curSame := &model.CheckupResult{ValueText: "2.5", ValueNumeric: floatPtr(2.5)}
	if c, _ := computeResultChange(nil, prev); c != "first" {
		t.Fatalf("首点应为 first，got %s", c)
	}
	if c, d := computeResultChange(prev, curUp); c != "up" || d == nil || *d != 0.5 {
		t.Fatalf("上升计算错误: %s %v", c, d)
	}
	if c, d := computeResultChange(prev, curDown); c != "down" || d == nil || *d != -0.5 {
		t.Fatalf("下降计算错误: %s %v", c, d)
	}
	if c, d := computeResultChange(prev, curSame); c != "same" || d == nil || *d != 0 {
		t.Fatalf("持平计算错误: %s %v", c, d)
	}
	prevText := &model.CheckupResult{ValueText: "未见明显异常"}
	curText := &model.CheckupResult{ValueText: "轻度脂肪肝"}
	if c, d := computeResultChange(prevText, curText); c != "changed" || d != nil {
		t.Fatalf("文本变化计算错误: %s %v", c, d)
	}
	if c, _ := computeResultChange(prevText, prevText); c != "same" {
		t.Fatalf("文本相同应为 same，got %s", c)
	}
	if c, _ := computeResultChange(prev, prevText); c != "unknown" {
		t.Fatalf("数值与文本混合应为 unknown，got %s", c)
	}
}

func TestValueTextAndValidationHelpers(t *testing.T) {
	if got := normalizeValueText(" 406.50↑ "); got != "406.50" {
		t.Fatalf("normalizeValueText got %q", got)
	}
	if err := validateAbnormalFlagInput(""); err != nil {
		t.Fatalf("空异常标记应允许: %v", err)
	}
	if err := validateAbnormalFlagInput("high"); err != nil {
		t.Fatalf("合法异常标记应允许: %v", err)
	}
	if err := validateAbnormalFlagInput("bad"); err == nil {
		t.Fatal("非法异常标记应报错")
	}
}
