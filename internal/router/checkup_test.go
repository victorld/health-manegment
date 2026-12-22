package router_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"health-manegment/internal/model"
)

type checkupResultData struct {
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
	ExamDate         string   `json:"exam_date"`
	ExamTitle        string   `json:"exam_title"`
	Institution      string   `json:"institution"`
}

type checkupAttachmentData struct {
	ID          uint   `json:"id"`
	ExamID      uint   `json:"exam_id"`
	FileName    string `json:"file_name"`
	FileType    string `json:"file_type"`
	FileSize    int64  `json:"file_size"`
	PreviewURL  string `json:"preview_url"`
	DownloadURL string `json:"download_url"`
}

type checkupExamData struct {
	ID              uint                    `json:"id"`
	MemberID        uint                    `json:"member_id"`
	ExamDate        string                  `json:"exam_date"`
	Title           string                  `json:"title"`
	Institution     string                  `json:"institution"`
	ReportNo        string                  `json:"report_no"`
	Summary         string                  `json:"summary"`
	Advice          string                  `json:"advice"`
	SourceFile      string                  `json:"source_file"`
	Notes           string                  `json:"notes"`
	TotalCount      int                     `json:"total_count"`
	AbnormalCount   int                     `json:"abnormal_count"`
	AttachmentCount int                     `json:"attachment_count"`
	Results         []checkupResultData     `json:"results"`
	Attachments     []checkupAttachmentData `json:"attachments"`
}

type checkupIndicatorData struct {
	ID                     uint     `json:"id"`
	Code                   string   `json:"code"`
	Name                   string   `json:"name"`
	Category               string   `json:"category"`
	CategoryText           string   `json:"category_text"`
	Unit                   string   `json:"unit"`
	ReferenceText          string   `json:"reference_text"`
	Description            string   `json:"description"`
	LatestValue            string   `json:"latest_value"`
	LatestValueNumeric     *float64 `json:"latest_value_numeric"`
	LatestExamDate         string   `json:"latest_exam_date"`
	LatestAbnormalFlag     string   `json:"latest_abnormal_flag"`
	LatestAbnormalFlagText string   `json:"latest_abnormal_flag_text"`
	ResultCount            int      `json:"result_count"`
	AbnormalCount          int      `json:"abnormal_count"`
	HasNumeric             bool     `json:"has_numeric"`
}

type checkupTrendPoint struct {
	ExamID           uint     `json:"exam_id"`
	ExamDate         string   `json:"exam_date"`
	ExamTitle        string   `json:"exam_title"`
	Value            string   `json:"value"`
	ValueNumeric     *float64 `json:"value_numeric"`
	AbnormalFlag     string   `json:"abnormal_flag"`
	AbnormalFlagText string   `json:"abnormal_flag_text"`
	Description      string   `json:"description"`
	Change           string   `json:"change"`
	Delta            *float64 `json:"delta"`
}

type checkupTrendData struct {
	Indicator checkupIndicatorData `json:"indicator"`
	Points    []checkupTrendPoint  `json:"points"`
}

func (e *testEnv) createCheckup(memberID uint, payload map[string]any) checkupExamData {
	e.t.Helper()
	raw := e.mustOK("POST", fmt.Sprintf("/api/v1/members/%d/checkups", memberID), payload)
	return decodeData[checkupExamData](e.t, raw)
}

func (e *testEnv) uploadCheckupAttachment(examID uint, files ...uploadFile) (*httptest.ResponseRecorder, apiResponse) {
	e.t.Helper()
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	for _, f := range files {
		fw, err := w.CreateFormFile("files", f.name)
		if err != nil {
			e.t.Fatalf("构造表单文件失败: %v", err)
		}
		if _, err := fw.Write(f.content); err != nil {
			e.t.Fatalf("写入表单文件失败: %v", err)
		}
	}
	if err := w.Close(); err != nil {
		e.t.Fatalf("关闭 multipart 失败: %v", err)
	}
	req := httptest.NewRequest("POST", fmt.Sprintf("/api/v1/checkups/%d/attachments", examID), &buf)
	req.Header.Set("Content-Type", w.FormDataContentType())
	if e.cookie != nil {
		req.AddCookie(e.cookie)
	}
	rec := httptest.NewRecorder()
	e.engine.ServeHTTP(rec, req)
	var ar apiResponse
	_ = json.Unmarshal(rec.Body.Bytes(), &ar)
	return rec, ar
}

func findResultByCode(results []checkupResultData, code string) *checkupResultData {
	for i := range results {
		if results[i].IndicatorCode == code {
			return &results[i]
		}
	}
	return nil
}

func findMemberIndicator(list []checkupIndicatorData, code string) *checkupIndicatorData {
	for i := range list {
		if list[i].Code == code {
			return &list[i]
		}
	}
	return nil
}

func TestCheckupLifecycleAndAnalysis(t *testing.T) {
	env := newTestEnv(t)
	member := env.createMember("体检测试员")

	// 未登录访问受保护接口返回 401
	for _, path := range []string{
		fmt.Sprintf("/api/v1/members/%d/checkups", member.ID),
		"/api/v1/checkup-indicators",
		"/api/v1/members/1/checkup-results?abnormal=1",
	} {
		rec, ar := env.doWithoutAuth("GET", path, nil)
		if rec.Code != http.StatusUnauthorized || ar.Code != http.StatusUnauthorized {
			t.Fatalf("未登录 GET %s 期望 401，实际 %d/%d", path, rec.Code, ar.Code)
		}
	}

	// 创建 2025 年体检（含正常、偏高、异常影像与未判定自定义指标）
	exam1 := env.createCheckup(member.ID, map[string]any{
		"exam_date":   "2025-03-08",
		"title":       "2025年健康体检",
		"institution": "示例体检中心",
		"report_no":   "R2025",
		"summary":     "1. 低密度脂蛋白升高 2. 甲状腺结节",
		"advice":      "低脂饮食，定期复查",
		"source_file": "2025.pdf",
		"results": []map[string]any{
			{"indicator_code": "ldl_c", "name": "低密度脂蛋白胆固醇（LDL-C）", "category": "biochemistry", "value": "3.73", "unit": "mmol/L", "reference_range": "0—3.37"},
			{"indicator_code": "hdl_c", "name": "高密度脂蛋白胆固醇（HDL-C）", "category": "biochemistry", "value": "1.14", "unit": "mmol/L", "reference_range": "1.04—1.55"},
			{"indicator_code": "bmi", "name": "体重指数（BMI）", "category": "general", "value": "27.9", "unit": "kg/m²", "reference_range": "18.5—23.99"},
			{"indicator_code": "us_thyroid", "name": "甲状腺彩超", "category": "imaging", "value": "1.双侧甲状腺腺体回声欠均匀 2.右侧甲状腺囊性结节", "reference_range": "未见明显异常"},
			{"indicator_code": "us_liver", "name": "腹部彩超（肝胆胰脾）", "category": "imaging", "value": "未见明显异常", "reference_range": "未见明显异常"},
			{"name": "自定义指标X", "category": "other", "value": "待复查"},
		},
	})
	if exam1.ID == 0 || exam1.TotalCount != 6 || exam1.AbnormalCount != 3 || len(exam1.Results) != 6 {
		t.Fatalf("体检创建统计异常: %+v", exam1)
	}
	ldl := findResultByCode(exam1.Results, "ldl_c")
	if ldl == nil || ldl.AbnormalFlag != model.IndicatorHigh || ldl.AbnormalFlagText != "偏高" || ldl.ValueNumeric == nil || *ldl.ValueNumeric != 3.73 {
		t.Fatalf("LDL 结果异常: %+v", ldl)
	}
	if ldl.Description == "" {
		t.Fatal("LDL 应回退指标字典说明")
	}
	hdl := findResultByCode(exam1.Results, "hdl_c")
	if hdl == nil || hdl.AbnormalFlag != model.IndicatorNormal {
		t.Fatalf("HDL 结果异常: %+v", hdl)
	}
	thyroid := findResultByCode(exam1.Results, "us_thyroid")
	if thyroid == nil || thyroid.AbnormalFlag != model.IndicatorAbnormal || thyroid.Description == "" || thyroid.ValueNumeric != nil {
		t.Fatalf("甲状腺彩超结果异常: %+v", thyroid)
	}
	liver := findResultByCode(exam1.Results, "us_liver")
	if liver == nil || liver.AbnormalFlag != model.IndicatorNormal {
		t.Fatalf("腹部彩超正常文本应判定正常: %+v", liver)
	}
	custom := findResultByCode(exam1.Results, "custom_")
	if custom != nil {
		t.Fatalf("自定义指标编码不应为 custom_ 前缀匹配: %+v", custom)
	}
	// 自定义指标应自动创建并生成 custom_ 编码
	var customRes *checkupResultData
	for i := range exam1.Results {
		if exam1.Results[i].Name == "自定义指标X" {
			customRes = &exam1.Results[i]
		}
	}
	if customRes == nil || !strings.HasPrefix(customRes.IndicatorCode, "custom_") || customRes.AbnormalFlag != model.IndicatorUnknown {
		t.Fatalf("自定义指标结果异常: %+v", customRes)
	}

	// 列表统计
	listRaw := env.mustOK("GET", fmt.Sprintf("/api/v1/members/%d/checkups", member.ID), nil)
	list := decodeData[[]checkupExamData](t, listRaw)
	if len(list) != 1 || list[0].ID != exam1.ID || list[0].TotalCount != 6 || list[0].AbnormalCount != 3 || list[0].AttachmentCount != 0 {
		t.Fatalf("体检列表统计异常: %+v", list)
	}

	// 详情筛选
	filtered := decodeData[checkupExamData](t, env.mustOK("GET", fmt.Sprintf("/api/v1/checkups/%d?abnormal=1", exam1.ID), nil))
	if len(filtered.Results) != 3 || filtered.TotalCount != 6 || filtered.AbnormalCount != 3 {
		t.Fatalf("仅看异常筛选异常: total=%d abnormal=%d results=%d", filtered.TotalCount, filtered.AbnormalCount, len(filtered.Results))
	}
	filteredImg := decodeData[checkupExamData](t, env.mustOK("GET", fmt.Sprintf("/api/v1/checkups/%d?abnormal=1&category=imaging", exam1.ID), nil))
	if len(filteredImg.Results) != 1 || filteredImg.Results[0].Name != "甲状腺彩超" || filteredImg.Results[0].Description == "" {
		t.Fatalf("异常+分类筛选异常: %+v", filteredImg.Results)
	}
	filteredKw := decodeData[checkupExamData](t, env.mustOK("GET", fmt.Sprintf("/api/v1/checkups/%d?keyword=甲状腺", exam1.ID), nil))
	if len(filteredKw.Results) != 1 {
		t.Fatalf("关键词筛选异常: %+v", filteredKw.Results)
	}

	// 2026 年体检
	exam2 := env.createCheckup(member.ID, map[string]any{
		"exam_date":   "2026-06-02",
		"title":       "2026年健康体检",
		"institution": "示例体检中心",
		"results": []map[string]any{
			{"indicator_code": "ldl_c", "name": "低密度脂蛋白胆固醇（LDL-C）", "category": "biochemistry", "value": "3.48", "unit": "mmol/L", "reference_range": "0—3.37"},
			{"indicator_code": "alt", "name": "丙氨酸氨基转移酶（ALT）", "category": "biochemistry", "value": "53", "unit": "U/L", "reference_range": "9—50"},
			{"indicator_code": "hdl_c", "name": "高密度脂蛋白胆固醇（HDL-C）", "category": "biochemistry", "value": "1.14", "unit": "mmol/L", "reference_range": "1.04—1.55"},
			{"indicator_code": "us_thyroid", "name": "甲状腺彩超", "category": "imaging", "value": "未见明显异常", "reference_range": "未见明显异常"},
		},
	})
	if exam2.TotalCount != 4 || exam2.AbnormalCount != 2 {
		t.Fatalf("2026 体检统计异常: %+v", exam2)
	}

	// 新增结果：尿酸 自动判定偏高
	uaRaw := env.mustOK("POST", fmt.Sprintf("/api/v1/checkups/%d/results", exam2.ID), map[string]any{
		"indicator_code": "ua", "name": "尿酸（UA）", "category": "biochemistry",
		"value": "445", "unit": "μmol/L", "reference_range": "208—428",
	})
	ua := decodeData[checkupResultData](t, uaRaw)
	if ua.AbnormalFlag != model.IndicatorHigh || ua.Description == "" || ua.ValueNumeric == nil || *ua.ValueNumeric != 445 {
		t.Fatalf("新增尿酸结果异常: %+v", ua)
	}

	// 更新结果：修改为正常值后自动重判；再显式标记偏高
	updated := decodeData[checkupResultData](t, env.mustOK("PUT", fmt.Sprintf("/api/v1/checkup-results/%d", ua.ID), map[string]any{"value": "400"}))
	if updated.AbnormalFlag != model.IndicatorNormal || updated.ValueNumeric == nil || *updated.ValueNumeric != 400 {
		t.Fatalf("更新尿酸为正常值异常: %+v", updated)
	}
	updatedHigh := decodeData[checkupResultData](t, env.mustOK("PUT", fmt.Sprintf("/api/v1/checkup-results/%d", ua.ID), map[string]any{
		"value": "445", "abnormal_flag": "high", "abnormality": "增高",
	}))
	if updatedHigh.AbnormalFlag != model.IndicatorHigh || updatedHigh.Abnormality != "增高" {
		t.Fatalf("显式标记偏高异常: %+v", updatedHigh)
	}

	// 新增自定义指标说明并编辑指标说明
	newIndRes := decodeData[checkupResultData](t, env.mustOK("POST", fmt.Sprintf("/api/v1/checkups/%d/results", exam2.ID), map[string]any{
		"name": "新指标A", "category": "other", "value": "5", "reference_range": "0—10", "description": "新指标说明",
	}))
	if newIndRes.IndicatorID == 0 || newIndRes.AbnormalFlag != model.IndicatorNormal || newIndRes.Description != "新指标说明" {
		t.Fatalf("新增自定义指标结果异常: %+v", newIndRes)
	}
	putInd := decodeData[checkupIndicatorData](t, env.mustOK("PUT", fmt.Sprintf("/api/v1/checkup-indicators/%d", newIndRes.IndicatorID), map[string]any{
		"description": "已编辑说明",
	}))
	if putInd.Description != "已编辑说明" {
		t.Fatalf("指标说明更新失败: %+v", putInd)
	}
	kwDetail := decodeData[checkupExamData](t, env.mustOK("GET", fmt.Sprintf("/api/v1/checkups/%d?keyword=新指标A", exam2.ID), nil))
	if len(kwDetail.Results) != 1 || kwDetail.Results[0].Description != "已编辑说明" {
		t.Fatalf("结果应使用更新后的指标说明: %+v", kwDetail.Results)
	}

	// 删除自定义结果
	env.mustOK("DELETE", fmt.Sprintf("/api/v1/checkup-results/%d", newIndRes.ID), nil)
	exam2After := decodeData[checkupExamData](t, env.mustOK("GET", fmt.Sprintf("/api/v1/checkups/%d", exam2.ID), nil))
	if exam2After.TotalCount != 5 || exam2After.AbnormalCount != 3 {
		t.Fatalf("删除结果后统计异常: total=%d abnormal=%d", exam2After.TotalCount, exam2After.AbnormalCount)
	}

	// 成员指标汇总
	indRaw := env.mustOK("GET", fmt.Sprintf("/api/v1/members/%d/checkup-indicators", member.ID), nil)
	indList := decodeData[[]checkupIndicatorData](t, indRaw)
	ldlInd := findMemberIndicator(indList, "ldl_c")
	if ldlInd == nil || ldlInd.ResultCount != 2 || ldlInd.AbnormalCount != 2 || ldlInd.LatestValue != "3.48" ||
		ldlInd.LatestExamDate != "2026-06-02" || !ldlInd.HasNumeric || ldlInd.Description == "" {
		t.Fatalf("LDL 成员指标汇总异常: %+v", ldlInd)
	}
	thyroidInd := findMemberIndicator(indList, "us_thyroid")
	if thyroidInd == nil || thyroidInd.ResultCount != 2 || thyroidInd.AbnormalCount != 1 || thyroidInd.HasNumeric || thyroidInd.Description == "" {
		t.Fatalf("甲状腺彩超指标汇总异常: %+v", thyroidInd)
	}

	// 历史对比：LDL 两年下降
	trendRaw := env.mustOK("GET", fmt.Sprintf("/api/v1/members/%d/checkup-indicators/%d/history", member.ID, ldlInd.ID), nil)
	trend := decodeData[checkupTrendData](t, trendRaw)
	if len(trend.Points) != 2 || trend.Points[0].ExamDate != "2025-03-08" || trend.Points[1].ExamDate != "2026-06-02" {
		t.Fatalf("LDL 历史点顺序异常: %+v", trend.Points)
	}
	if trend.Points[0].Change != "first" || trend.Points[1].Change != "down" || trend.Points[1].Delta == nil ||
		math.Abs(*trend.Points[1].Delta-(-0.25)) > 1e-6 || trend.Points[1].Description == "" {
		t.Fatalf("LDL 历史变化计算异常: %+v", trend.Points[1])
	}
	// 文本指标历史对比
	thyTrend := decodeData[checkupTrendData](t, env.mustOK("GET", fmt.Sprintf("/api/v1/members/%d/checkup-indicators/%d/history", member.ID, thyroidInd.ID), nil))
	if len(thyTrend.Points) != 2 || thyTrend.Points[1].Change != "changed" || thyTrend.Points[1].Delta != nil {
		t.Fatalf("甲状腺彩超历史对比异常: %+v", thyTrend.Points)
	}

	// 跨体检异常汇总与筛选分页
	abnRaw := env.mustOK("GET", fmt.Sprintf("/api/v1/members/%d/checkup-results?abnormal=1&page=1&page_size=2", member.ID), nil)
	abnPage := decodeData[pageData[checkupResultData]](t, abnRaw)
	if abnPage.Total != 6 || len(abnPage.List) != 2 {
		t.Fatalf("异常汇总分页异常: total=%d len=%d", abnPage.Total, len(abnPage.List))
	}
	if abnPage.List[0].ExamDate == "" || abnPage.List[0].ExamTitle == "" || abnPage.List[0].Description == "" {
		t.Fatalf("异常汇总缺少体检信息或说明: %+v", abnPage.List[0])
	}
	byInd := decodeData[pageData[checkupResultData]](t, env.mustOK("GET", fmt.Sprintf("/api/v1/members/%d/checkup-results?abnormal=1&indicator_id=%d", member.ID, ldlInd.ID), nil))
	if byInd.Total != 2 {
		t.Fatalf("按指标筛选异常汇总应为 2，实际 %d", byInd.Total)
	}
	byExam := decodeData[pageData[checkupResultData]](t, env.mustOK("GET", fmt.Sprintf("/api/v1/members/%d/checkup-results?abnormal=1&exam_id=%d", member.ID, exam1.ID), nil))
	if byExam.Total != 3 {
		t.Fatalf("按体检筛选异常汇总应为 3，实际 %d", byExam.Total)
	}

	// PDF 附件上传、预览、下载、删除
	pdfContent := []byte("%PDF-1.4\n1 0 obj\n<< /Type /Catalog >>\nendobj\ntrailer\n<< /Root 1 0 R >>\n%%EOF\n")
	rec, ar := env.uploadCheckupAttachment(exam1.ID, uploadFile{name: "2025体检报告.pdf", content: pdfContent})
	if rec.Code != http.StatusOK || ar.Code != 0 {
		t.Fatalf("上传体检 PDF 失败: status=%d body=%s", rec.Code, rec.Body.String())
	}
	atts := decodeData[[]checkupAttachmentData](t, ar.Data)
	if len(atts) != 1 || atts[0].FileType != "application/pdf" || atts[0].FileName != "2025体检报告.pdf" || atts[0].PreviewURL == "" {
		t.Fatalf("上传体检 PDF 返回异常: %+v", atts)
	}
	// 非法类型拒绝
	badRec, _ := env.uploadCheckupAttachment(exam1.ID, uploadFile{name: "note.txt", content: []byte("not allowed")})
	if badRec.Code != http.StatusBadRequest {
		t.Fatalf("非 PDF 文件应返回 400，实际 %d", badRec.Code)
	}
	fakeRec, _ := env.uploadCheckupAttachment(exam1.ID, uploadFile{name: "fake.pdf", content: []byte("not pdf content")})
	if fakeRec.Code != http.StatusBadRequest {
		t.Fatalf("伪造 PDF 应返回 400，实际 %d", fakeRec.Code)
	}
	// 未登录预览 401
	unauthRec, _ := env.doWithoutAuth("GET", fmt.Sprintf("/api/v1/checkup-attachments/%d/preview", atts[0].ID), nil)
	if unauthRec.Code != http.StatusUnauthorized {
		t.Fatalf("未登录预览体检附件应 401，实际 %d", unauthRec.Code)
	}
	// 预览 inline
	req := httptest.NewRequest("GET", fmt.Sprintf("/api/v1/checkup-attachments/%d/preview", atts[0].ID), nil)
	req.AddCookie(env.cookie)
	prevRec := httptest.NewRecorder()
	env.engine.ServeHTTP(prevRec, req)
	if prevRec.Code != http.StatusOK || prevRec.Body.String() != string(pdfContent) {
		t.Fatalf("体检附件预览失败: code=%d body=%q", prevRec.Code, prevRec.Body.String())
	}
	if !strings.Contains(strings.ToLower(prevRec.Header().Get("Content-Type")), "application/pdf") ||
		!strings.HasPrefix(strings.ToLower(prevRec.Header().Get("Content-Disposition")), "inline;") {
		t.Fatalf("体检附件预览响应头异常: %v", prevRec.Header())
	}
	// 下载 attachment
	dlReq := httptest.NewRequest("GET", fmt.Sprintf("/api/v1/checkup-attachments/%d/download", atts[0].ID), nil)
	dlReq.AddCookie(env.cookie)
	dlRec := httptest.NewRecorder()
	env.engine.ServeHTTP(dlRec, dlReq)
	if dlRec.Code != http.StatusOK || !strings.HasPrefix(strings.ToLower(dlRec.Header().Get("Content-Disposition")), "attachment;") {
		t.Fatalf("体检附件下载异常: code=%d headers=%v", dlRec.Code, dlRec.Header())
	}
	// 删除附件清理磁盘
	env.mustOK("DELETE", fmt.Sprintf("/api/v1/checkup-attachments/%d", atts[0].ID), nil)
	env.mustStatus("GET", fmt.Sprintf("/api/v1/checkup-attachments/%d/preview", atts[0].ID), nil, http.StatusNotFound)
	entries, err := os.ReadDir(env.cfg.UploadDir)
	if err != nil || len(entries) != 0 {
		t.Fatalf("删除体检附件后磁盘应清空: err=%v entries=%d", err, len(entries))
	}

	// 再上传一个附件到 exam2 用于删除体检级联验证
	rec2, ar2 := env.uploadCheckupAttachment(exam2.ID, uploadFile{name: "2026体检报告.pdf", content: pdfContent})
	if rec2.Code != http.StatusOK || ar2.Code != 0 {
		t.Fatalf("上传第二个体检 PDF 失败: status=%d body=%s", rec2.Code, rec2.Body.String())
	}
	atts2 := decodeData[[]checkupAttachmentData](t, ar2.Data)

	// 更新体检记录
	updExam := decodeData[checkupExamData](t, env.mustOK("PUT", fmt.Sprintf("/api/v1/checkups/%d", exam1.ID), map[string]any{
		"title": "2025年体检（更新）", "institution": "新体检机构", "notes": "已复核",
	}))
	if updExam.Title != "2025年体检（更新）" || updExam.Institution != "新体检机构" || updExam.Notes != "已复核" || updExam.ExamDate != "2025-03-08" {
		t.Fatalf("更新体检记录异常: %+v", updExam)
	}

	// 删除 exam2 级联结果与附件
	env.mustOK("DELETE", fmt.Sprintf("/api/v1/checkups/%d", exam2.ID), nil)
	env.mustStatus("GET", fmt.Sprintf("/api/v1/checkups/%d", exam2.ID), nil, http.StatusNotFound)
	env.mustStatus("GET", fmt.Sprintf("/api/v1/checkup-attachments/%d/preview", atts2[0].ID), nil, http.StatusNotFound)
	entries, _ = os.ReadDir(env.cfg.UploadDir)
	if len(entries) != 0 {
		t.Fatalf("删除体检后附件文件未清理: entries=%d", len(entries))
	}
	// 删除后成员指标与历史只剩 2025 年
	indAfter := decodeData[[]checkupIndicatorData](t, env.mustOK("GET", fmt.Sprintf("/api/v1/members/%d/checkup-indicators", member.ID), nil))
	ldlAfter := findMemberIndicator(indAfter, "ldl_c")
	if ldlAfter == nil || ldlAfter.ResultCount != 1 || ldlAfter.LatestValue != "3.73" {
		t.Fatalf("删除 2026 体检后指标汇总异常: %+v", ldlAfter)
	}
	trendAfter := decodeData[checkupTrendData](t, env.mustOK("GET", fmt.Sprintf("/api/v1/members/%d/checkup-indicators/%d/history", member.ID, ldlAfter.ID), nil))
	if len(trendAfter.Points) != 1 || trendAfter.Points[0].Change != "first" {
		t.Fatalf("删除 2026 体检后历史对比异常: %+v", trendAfter.Points)
	}

	// 参数与资源校验
	env.mustStatus("POST", fmt.Sprintf("/api/v1/members/%d/checkups", member.ID), map[string]any{"title": "缺少日期"}, http.StatusBadRequest)
	env.mustStatus("POST", fmt.Sprintf("/api/v1/members/%d/checkups", member.ID), map[string]any{"exam_date": "2099-01-01"}, http.StatusBadRequest)
	env.mustStatus("POST", fmt.Sprintf("/api/v1/members/%d/checkups", member.ID), map[string]any{"exam_date": "2024/01/01"}, http.StatusBadRequest)
	env.mustStatus("POST", fmt.Sprintf("/api/v1/members/%d/checkups", member.ID), map[string]any{"exam_date": "2024-01-01", "results": []map[string]any{{"name": "缺结果", "value": ""}}}, http.StatusBadRequest)
	env.mustStatus("POST", fmt.Sprintf("/api/v1/members/%d/checkups", member.ID), map[string]any{"exam_date": "2024-01-01", "results": []map[string]any{{"name": "", "value": "1"}}}, http.StatusBadRequest)
	env.mustStatus("POST", fmt.Sprintf("/api/v1/members/%d/checkups", member.ID), map[string]any{"exam_date": "2024-01-01", "results": []map[string]any{{"name": "X", "value": "1", "category": "bad"}}}, http.StatusBadRequest)
	env.mustStatus("POST", fmt.Sprintf("/api/v1/members/%d/checkups", member.ID), map[string]any{"exam_date": "2024-01-01", "results": []map[string]any{{"name": "X", "value": "1", "abnormal_flag": "bad"}}}, http.StatusBadRequest)
	env.mustStatus("POST", "/api/v1/members/99999/checkups", map[string]any{"exam_date": "2024-01-01"}, http.StatusNotFound)
	env.mustStatus("GET", "/api/v1/checkups/99999", nil, http.StatusNotFound)
	env.mustStatus("PUT", "/api/v1/checkups/99999", map[string]any{"title": "x"}, http.StatusNotFound)
	env.mustStatus("PUT", fmt.Sprintf("/api/v1/checkups/%d", exam1.ID), map[string]any{}, http.StatusBadRequest)
	env.mustStatus("PUT", fmt.Sprintf("/api/v1/checkups/%d", exam1.ID), map[string]any{"exam_date": "2099-01-01"}, http.StatusBadRequest)
	env.mustStatus("POST", fmt.Sprintf("/api/v1/checkups/%d/results", exam1.ID), map[string]any{"name": "X", "value": "1", "category": "bad"}, http.StatusBadRequest)
	env.mustStatus("PUT", "/api/v1/checkup-results/99999", map[string]any{"value": "1"}, http.StatusNotFound)
	env.mustStatus("DELETE", "/api/v1/checkup-results/99999", nil, http.StatusNotFound)
	env.mustStatus("DELETE", "/api/v1/checkups/99999", nil, http.StatusNotFound)
	env.mustStatus("PUT", "/api/v1/checkup-indicators/99999", map[string]any{"description": "x"}, http.StatusNotFound)
	env.mustStatus("PUT", fmt.Sprintf("/api/v1/checkup-indicators/%d", newIndRes.IndicatorID), map[string]any{}, http.StatusBadRequest)
	env.mustStatus("GET", "/api/v1/checkup-indicators?category=bad", nil, http.StatusBadRequest)
	env.mustStatus("GET", fmt.Sprintf("/api/v1/checkups/%d?category=bad", exam1.ID), nil, http.StatusBadRequest)
	env.mustStatus("GET", fmt.Sprintf("/api/v1/members/%d/checkup-indicators/99999/history", member.ID), nil, http.StatusNotFound)
	env.mustStatus("GET", fmt.Sprintf("/api/v1/members/%d/checkup-indicators/abc/history", member.ID), nil, http.StatusBadRequest)
	env.mustStatus("GET", "/api/v1/members/99999/checkup-indicators", nil, http.StatusNotFound)
	env.mustStatus("GET", "/api/v1/members/99999/checkup-results?abnormal=1", nil, http.StatusNotFound)

	// 成员删除级联体检/结果
	member2 := env.createMember("待删除体检成员")
	exam3 := env.createCheckup(member2.ID, map[string]any{
		"exam_date": "2024-05-01",
		"results":   []map[string]any{{"name": "空腹血糖", "indicator_code": "fpg", "category": "biochemistry", "value": "6.5", "unit": "mmol/L", "reference_range": "3.9—6.1"}},
	})
	env.mustOK("DELETE", fmt.Sprintf("/api/v1/members/%d", member2.ID), nil)
	env.mustStatus("GET", fmt.Sprintf("/api/v1/checkups/%d", exam3.ID), nil, http.StatusNotFound)
	var cnt int64
	env.db.Model(&model.CheckupResult{}).Where("member_id = ?", member2.ID).Count(&cnt)
	if cnt != 0 {
		t.Fatalf("删除成员后体检结果应清理，剩余 %d", cnt)
	}
}
