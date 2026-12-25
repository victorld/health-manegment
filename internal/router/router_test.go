package router_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"health-manegment/internal/config"
	"health-manegment/internal/database"
	"health-manegment/internal/router"
)

type apiResponse struct {
	Code    int             `json:"code"`
	Message string          `json:"message"`
	Data    json.RawMessage `json:"data"`
}

const (
	testAccountUsername = "test_user"
	testAccountPassword = "test_password"
)

type testEnv struct {
	t         *testing.T
	engine    http.Handler
	cfg       *config.Config
	db        *gorm.DB
	cookie    *http.Cookie
	accountID uint
}

func newTestEnv(t *testing.T) *testEnv {
	t.Helper()
	gin.SetMode(gin.TestMode)
	dir := t.TempDir()
	cfg := &config.Config{
		Port:        "0",
		DBPath:      filepath.Join(dir, "test.db"),
		UploadDir:   filepath.Join(dir, "uploads"),
		MaxUploadMB: 1,
	}
	if err := cfg.EnsureDirs(); err != nil {
		t.Fatalf("创建测试目录失败: %v", err)
	}
	db, err := database.Init(cfg.DBPath, testAccountUsername, testAccountPassword)
	if err != nil {
		t.Fatalf("初始化测试数据库失败: %v", err)
	}
	t.Cleanup(func() {
		if sqlDB, err := db.DB(); err == nil {
			_ = sqlDB.Close()
		}
	})
	env := &testEnv{t: t, engine: router.New(cfg, db), cfg: cfg, db: db}
	rec, ar := env.doWithCookie("POST", "/api/v1/auth/login", map[string]any{
		"username": testAccountUsername,
		"password": testAccountPassword,
	}, nil)
	if rec.Code != http.StatusOK || ar.Code != 0 {
		t.Fatalf("测试账号登录失败: status=%d body=%s", rec.Code, rec.Body.String())
	}
	loginData := decodeData[struct {
		Account accountData `json:"account"`
	}](t, ar.Data)
	env.accountID = loginData.Account.ID
	for _, c := range rec.Result().Cookies() {
		if c.Name == "hm_session" {
			env.cookie = c
		}
	}
	if env.cookie == nil {
		t.Fatalf("登录响应未下发 hm_session Cookie")
	}
	return env
}

func (e *testEnv) doWithCookie(method, path string, body any, cookie *http.Cookie) (*httptest.ResponseRecorder, apiResponse) {
	e.t.Helper()
	var reader io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			e.t.Fatalf("序列化请求体失败: %v", err)
		}
		reader = bytes.NewReader(b)
	}
	req := httptest.NewRequest(method, path, reader)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if cookie != nil {
		req.AddCookie(cookie)
	}
	rec := httptest.NewRecorder()
	e.engine.ServeHTTP(rec, req)
	var ar apiResponse
	_ = json.Unmarshal(rec.Body.Bytes(), &ar)
	return rec, ar
}

func (e *testEnv) do(method, path string, body any) (*httptest.ResponseRecorder, apiResponse) {
	e.t.Helper()
	return e.doWithCookie(method, path, body, e.cookie)
}

func (e *testEnv) doWithoutAuth(method, path string, body any) (*httptest.ResponseRecorder, apiResponse) {
	e.t.Helper()
	return e.doWithCookie(method, path, body, nil)
}

func (e *testEnv) mustOK(method, path string, body any) json.RawMessage {
	e.t.Helper()
	rec, ar := e.do(method, path, body)
	if rec.Code != http.StatusOK || ar.Code != 0 {
		e.t.Fatalf("%s %s 期望成功，实际 status=%d code=%d message=%s body=%s",
			method, path, rec.Code, ar.Code, ar.Message, rec.Body.String())
	}
	return ar.Data
}

func (e *testEnv) mustStatus(method, path string, body any, want int) apiResponse {
	e.t.Helper()
	rec, ar := e.do(method, path, body)
	if rec.Code != want || ar.Code != want {
		e.t.Fatalf("%s %s 期望 status/code=%d，实际 status=%d code=%d message=%s body=%s",
			method, path, want, rec.Code, ar.Code, ar.Message, rec.Body.String())
	}
	return ar
}

func decodeData[T any](t *testing.T, raw json.RawMessage) T {
	t.Helper()
	var v T
	if err := json.Unmarshal(raw, &v); err != nil {
		t.Fatalf("解析响应数据失败: %v, raw=%s", err, string(raw))
	}
	return v
}

type memberData struct {
	ID           uint     `json:"id"`
	Name         string   `json:"name"`
	Relation     string   `json:"relation"`
	RelationText string   `json:"relation_text"`
	GenderText   string   `json:"gender_text"`
	BirthDate    string   `json:"birth_date"`
	Age          *int     `json:"age"`
	HeightCM     *float64 `json:"height_cm"`
	WeightKG     *float64 `json:"weight_kg"`
	BMI          *float64 `json:"bmi"`
	BloodType    string   `json:"blood_type"`
	Allergies    string   `json:"allergies"`
}

type recordBrief struct {
	Title          string `json:"title"`
	VisitDate      string `json:"visit_date"`
	RecordTypeText string `json:"record_type_text"`
}

type summaryData struct {
	ID           uint         `json:"id"`
	Name         string       `json:"name"`
	RecordCount  int64        `json:"record_count"`
	LatestRecord *recordBrief `json:"latest_record"`
}

type attachmentData struct {
	ID            uint     `json:"id"`
	FileName      string   `json:"file_name"`
	FileType      string   `json:"file_type"`
	FileSize      int64    `json:"file_size"`
	Category      string   `json:"category"`
	CategoryText  string   `json:"category_text"`
	InvoiceAmount *float64 `json:"invoice_amount"`
	DownloadURL   string   `json:"download_url"`
	PreviewURL    string   `json:"preview_url"`
}

type accountData struct {
	ID          uint    `json:"id"`
	Username    string  `json:"username"`
	Status      string  `json:"status"`
	StatusText  string  `json:"status_text"`
	LastLoginAt *string `json:"last_login_at"`
}

type recordData struct {
	ID                     uint             `json:"id"`
	MemberID               uint             `json:"member_id"`
	RecordType             string           `json:"record_type"`
	RecordTypeText         string           `json:"record_type_text"`
	VisitType              string           `json:"visit_type"`
	VisitTypeText          string           `json:"visit_type_text"`
	Title                  string           `json:"title"`
	VisitDate              string           `json:"visit_date"`
	Hospital               string           `json:"hospital"`
	Department             string           `json:"department"`
	Doctor                 string           `json:"doctor"`
	MedicalRecordNo        string           `json:"medical_record_no"`
	ChiefComplaint         string           `json:"chief_complaint"`
	PresentIllness         string           `json:"present_illness"`
	PastHistory            string           `json:"past_history"`
	AllergyHistory         string           `json:"allergy_history"`
	PhysicalExam           string           `json:"physical_exam"`
	AuxiliaryExam          string           `json:"auxiliary_exam"`
	Diagnosis              string           `json:"diagnosis"`
	Treatment              string           `json:"treatment"`
	Advice                 string           `json:"advice"`
	TreatmentResult        string           `json:"treatment_result"`
	TotalAmount            *float64         `json:"total_amount"`
	InsurancePayment       *float64         `json:"insurance_payment"`
	PersonalAccountPayment *float64         `json:"personal_account_payment"`
	CashPayment            *float64         `json:"cash_payment"`
	SelfExpense            *float64         `json:"self_expense"`
	SelfPay                *float64         `json:"self_pay"`
	Notes                  string           `json:"notes"`
	Attachments            []attachmentData `json:"attachments"`
}

type pageData[T any] struct {
	List     []T   `json:"list"`
	Total    int64 `json:"total"`
	Page     int   `json:"page"`
	PageSize int   `json:"page_size"`
}

func (e *testEnv) createMember(name string) memberData {
	e.t.Helper()
	raw := e.mustOK("POST", "/api/v1/members", map[string]any{
		"name":             name,
		"relation":         "self",
		"gender":           "female",
		"birth_date":       "1990-06-15",
		"height_cm":        165,
		"weight_kg":        55,
		"blood_type":       "O",
		"allergies":        "花粉过敏",
		"chronic_diseases": "无",
	})
	return decodeData[memberData](e.t, raw)
}

func (e *testEnv) createRecord(memberID uint, payload map[string]any) recordData {
	e.t.Helper()
	raw := e.mustOK("POST", fmt.Sprintf("/api/v1/members/%d/records", memberID), payload)
	return decodeData[recordData](e.t, raw)
}

type uploadFile struct {
	name    string
	content []byte
}

func (e *testEnv) upload(recordID uint, files ...uploadFile) (*httptest.ResponseRecorder, apiResponse) {
	e.t.Helper()
	return e.uploadWithCategory(recordID, "", files...)
}

func (e *testEnv) uploadWithCategory(recordID uint, category string, files ...uploadFile) (*httptest.ResponseRecorder, apiResponse) {
	e.t.Helper()
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	if category != "" {
		if err := w.WriteField("category", category); err != nil {
			e.t.Fatalf("写入表单分类失败: %v", err)
		}
	}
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
	req := httptest.NewRequest("POST", fmt.Sprintf("/api/v1/records/%d/attachments", recordID), &buf)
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

func TestHealthAndIndex(t *testing.T) {
	env := newTestEnv(t)

	rec, ar := env.do("GET", "/healthz", nil)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"status":"ok"`) {
		t.Fatalf("健康检查异常: status=%d body=%s", rec.Code, rec.Body.String())
	}
	if ar.Code != 0 {
		t.Fatalf("非预期健康检查响应: %+v", ar)
	}

	rec2, _ := env.do("GET", "/", nil)
	if rec2.Code != http.StatusOK || !strings.Contains(rec2.Body.String(), "家庭健康档案") {
		t.Fatalf("首页加载异常: status=%d", rec2.Code)
	}
}

func TestMemberCRUDAndValidation(t *testing.T) {
	env := newTestEnv(t)

	// 缺少姓名
	env.mustStatus("POST", "/api/v1/members", map[string]any{"relation": "self"}, http.StatusBadRequest)

	// 创建成功：年龄、BMI 自动计算
	raw := env.mustOK("POST", "/api/v1/members", map[string]any{
		"name":             "张建国",
		"relation":         "parent",
		"gender":           "male",
		"birth_date":       "1962-05-18",
		"phone":            "13800000000",
		"height_cm":        172,
		"weight_kg":        70,
		"blood_type":       "A",
		"allergies":        "青霉素过敏",
		"chronic_diseases": "高血压 10 年",
		"medications":      "氨氯地平 5mg 每日一次",
		"lifestyle":        "不吸烟，偶尔饮酒",
	})
	m := decodeData[memberData](t, raw)
	if m.ID == 0 || m.Name != "张建国" || m.RelationText != "父母" || m.GenderText != "男" {
		t.Fatalf("成员创建返回异常: %+v", m)
	}
	if m.BirthDate != "1962-05-18" || m.Age == nil || *m.Age < 60 {
		t.Fatalf("年龄计算异常: birth=%s age=%v", m.BirthDate, m.Age)
	}
	if m.BMI == nil || *m.BMI != 23.7 {
		t.Fatalf("BMI 计算异常: %v", m.BMI)
	}

	// 参数校验：身高、体重、日期、关系、血型、性别
	invalidCases := []map[string]any{
		{"name": "甲", "relation": "self", "height_cm": 300},
		{"name": "乙", "relation": "self", "weight_kg": 0},
		{"name": "丙", "relation": "self", "birth_date": "2999-01-01"},
		{"name": "丁", "relation": "friend"},
		{"name": "戊", "relation": "self", "blood_type": "C"},
		{"name": "己", "relation": "self", "gender": "unknown2"},
		{"name": "庚", "relation": "self", "birth_date": "1990/01/01"},
	}
	for _, tc := range invalidCases {
		env.mustStatus("POST", "/api/v1/members", tc, http.StatusBadRequest)
	}

	// 成员列表
	rawList := env.mustOK("GET", "/api/v1/members", nil)
	list := decodeData[[]memberData](t, rawList)
	if len(list) != 1 || list[0].ID != m.ID {
		t.Fatalf("成员列表异常: %+v", list)
	}

	// 成员详情
	rawDetail := env.mustOK("GET", fmt.Sprintf("/api/v1/members/%d", m.ID), nil)
	detail := decodeData[memberData](t, rawDetail)
	if detail.Allergies != "青霉素过敏" || detail.BloodType != "A" {
		t.Fatalf("成员详情异常: %+v", detail)
	}

	// 局部更新：只更新传入字段
	rawUpdated := env.mustOK("PUT", fmt.Sprintf("/api/v1/members/%d", m.ID), map[string]any{
		"weight_kg": 80,
		"allergies": "",
	})
	updated := decodeData[memberData](t, rawUpdated)
	if updated.Name != "张建国" {
		t.Fatalf("局部更新不应修改未传字段: %+v", updated)
	}
	if updated.Allergies != "" {
		t.Fatalf("更新过敏史失败: %+v", updated)
	}
	if updated.BMI == nil || *updated.BMI != 27.0 {
		t.Fatalf("更新后 BMI 异常: %v", updated.BMI)
	}
	env.mustStatus("PUT", fmt.Sprintf("/api/v1/members/%d", m.ID), map[string]any{"height_cm": 20}, http.StatusBadRequest)
	env.mustStatus("PUT", fmt.Sprintf("/api/v1/members/%d", m.ID), map[string]any{"relation": "bad"}, http.StatusBadRequest)

	// 不存在的成员与非法 ID
	env.mustStatus("GET", "/api/v1/members/99999", nil, http.StatusNotFound)
	env.mustStatus("GET", "/api/v1/members/abc", nil, http.StatusBadRequest)
	env.mustStatus("PUT", "/api/v1/members/99999", map[string]any{"name": "某人"}, http.StatusNotFound)
	env.mustStatus("DELETE", "/api/v1/members/99999", nil, http.StatusNotFound)

	// 档案概览：暂无病历
	rawSummary := env.mustOK("GET", fmt.Sprintf("/api/v1/members/%d/summary", m.ID), nil)
	summary := decodeData[summaryData](t, rawSummary)
	if summary.RecordCount != 0 || summary.LatestRecord != nil {
		t.Fatalf("初始档案概览异常: %+v", summary)
	}
}

func TestRecordCRUDFilterAndTimeline(t *testing.T) {
	env := newTestEnv(t)
	member := env.createMember("李梅")
	other := env.createMember("张小雨")
	if member.ID == other.ID {
		t.Fatalf("成员 ID 不应相同")
	}

	r1 := env.createRecord(member.ID, map[string]any{
		"record_type": "outpatient", "title": "感冒就诊", "visit_date": "2026-01-10",
		"hospital": "社区卫生服务中心", "department": "全科", "doctor": "王医生",
		"chief_complaint": "咳嗽流涕 3 天", "diagnosis": "上呼吸道感染", "treatment": "对症治疗",
		"advice": "多休息多饮水",
	})
	r2 := env.createRecord(member.ID, map[string]any{
		"record_type": "checkup", "title": "年度体检", "visit_date": "2026-03-05",
		"hospital": "市第一人民医院", "diagnosis": "未见明显异常",
	})
	r3 := env.createRecord(member.ID, map[string]any{
		"record_type": "outpatient", "title": "高血压复诊", "visit_date": "2026-02-01",
		"hospital": "市第一人民医院", "department": "心内科", "diagnosis": "原发性高血压 2 级",
	})
	if r1.RecordTypeText != "门诊病历" || r1.VisitDate != "2026-01-10" || r1.MemberID != member.ID {
		t.Fatalf("病历创建返回异常: %+v", r1)
	}

	// 创建校验
	env.mustStatus("POST", fmt.Sprintf("/api/v1/members/%d/records", member.ID), map[string]any{
		"record_type": "bad", "title": "非法类型", "visit_date": "2026-01-01",
	}, http.StatusBadRequest)
	env.mustStatus("POST", fmt.Sprintf("/api/v1/members/%d/records", member.ID), map[string]any{
		"record_type": "outpatient", "title": "未来日期", "visit_date": "2099-01-01",
	}, http.StatusBadRequest)
	env.mustStatus("POST", fmt.Sprintf("/api/v1/members/%d/records", member.ID), map[string]any{
		"record_type": "outpatient", "visit_date": "2026-01-01",
	}, http.StatusBadRequest)
	env.mustStatus("POST", "/api/v1/members/99999/records", map[string]any{
		"record_type": "outpatient", "title": "不存在成员", "visit_date": "2026-01-01",
	}, http.StatusNotFound)

	// 列表默认按就诊日期倒序
	rawPage := env.mustOK("GET", fmt.Sprintf("/api/v1/members/%d/records", member.ID), nil)
	page := decodeData[pageData[recordData]](t, rawPage)
	if page.Total != 3 || len(page.List) != 3 {
		t.Fatalf("病历列表总数异常: %+v", page)
	}
	if page.List[0].Title != "年度体检" || page.List[1].Title != "高血压复诊" || page.List[2].Title != "感冒就诊" {
		t.Fatalf("病历列表排序异常: %v, %v, %v", page.List[0].Title, page.List[1].Title, page.List[2].Title)
	}

	// 类型筛选
	raw := env.mustOK("GET", fmt.Sprintf("/api/v1/members/%d/records?record_type=outpatient", member.ID), nil)
	pageOut := decodeData[pageData[recordData]](t, raw)
	if pageOut.Total != 2 {
		t.Fatalf("类型筛选异常: total=%d", pageOut.Total)
	}
	for _, r := range pageOut.List {
		if r.RecordType != "outpatient" {
			t.Fatalf("类型筛选返回了其他类型: %+v", r)
		}
	}

	// 关键词筛选（诊断）
	raw = env.mustOK("GET", fmt.Sprintf("/api/v1/members/%d/records?keyword=%s", member.ID, url.QueryEscape("高血压")), nil)
	pageKw := decodeData[pageData[recordData]](t, raw)
	if pageKw.Total != 1 || pageKw.List[0].Title != "高血压复诊" {
		t.Fatalf("关键词筛选异常: %+v", pageKw)
	}
	// 关键词筛选（医院）
	raw = env.mustOK("GET", fmt.Sprintf("/api/v1/members/%d/records?keyword=%s", member.ID, url.QueryEscape("人民医院")), nil)
	pageKw2 := decodeData[pageData[recordData]](t, raw)
	if pageKw2.Total != 2 || pageKw2.List[0].Title != "年度体检" {
		t.Fatalf("医院关键词筛选异常: %+v", pageKw2)
	}

	// 日期范围筛选（闭区间）
	raw = env.mustOK("GET", fmt.Sprintf("/api/v1/members/%d/records?start_date=2026-02-01&end_date=2026-02-28", member.ID), nil)
	pageRange := decodeData[pageData[recordData]](t, raw)
	if pageRange.Total != 1 || pageRange.List[0].Title != "高血压复诊" {
		t.Fatalf("日期范围筛选异常: %+v", pageRange)
	}
	env.mustStatus("GET", fmt.Sprintf("/api/v1/members/%d/records?start_date=2026-03-01&end_date=2026-01-01", member.ID), nil, http.StatusBadRequest)
	env.mustStatus("GET", fmt.Sprintf("/api/v1/members/%d/records?start_date=bad", member.ID), nil, http.StatusBadRequest)

	// 分页
	raw = env.mustOK("GET", fmt.Sprintf("/api/v1/members/%d/records?page=1&page_size=2", member.ID), nil)
	p1 := decodeData[pageData[recordData]](t, raw)
	if p1.Total != 3 || len(p1.List) != 2 || p1.Page != 1 || p1.PageSize != 2 {
		t.Fatalf("分页第 1 页异常: %+v", p1)
	}
	raw = env.mustOK("GET", fmt.Sprintf("/api/v1/members/%d/records?page=2&page_size=2", member.ID), nil)
	p2 := decodeData[pageData[recordData]](t, raw)
	if p2.Total != 3 || len(p2.List) != 1 || p2.List[0].ID != r1.ID {
		t.Fatalf("分页第 2 页异常: %+v", p2)
	}
	raw = env.mustOK("GET", fmt.Sprintf("/api/v1/members/%d/records?page=0&page_size=1000", member.ID), nil)
	pBig := decodeData[pageData[recordData]](t, raw)
	if pBig.Page != 1 || pBig.PageSize != 100 {
		t.Fatalf("分页参数纠正异常: page=%d page_size=%d", pBig.Page, pBig.PageSize)
	}

	// 时间线
	rawTimeline := env.mustOK("GET", fmt.Sprintf("/api/v1/members/%d/timeline", member.ID), nil)
	tl := decodeData[pageData[recordData]](t, rawTimeline)
	if tl.Total != 3 || len(tl.List) != 3 || tl.List[0].Title != "年度体检" {
		t.Fatalf("时间线异常: %+v", tl)
	}

	// 病历详情与更新
	rawDetail := env.mustOK("GET", fmt.Sprintf("/api/v1/records/%d", r1.ID), nil)
	detail := decodeData[recordData](t, rawDetail)
	if detail.Diagnosis != "上呼吸道感染" || detail.RecordTypeText != "门诊病历" {
		t.Fatalf("病历详情异常: %+v", detail)
	}
	rawUpdated := env.mustOK("PUT", fmt.Sprintf("/api/v1/records/%d", r1.ID), map[string]any{
		"title": "感冒复诊", "diagnosis": "急性上呼吸道感染",
	})
	updated := decodeData[recordData](t, rawUpdated)
	if updated.Title != "感冒复诊" || updated.Diagnosis != "急性上呼吸道感染" || updated.VisitDate != "2026-01-10" {
		t.Fatalf("病历更新异常: %+v", updated)
	}
	env.mustStatus("PUT", fmt.Sprintf("/api/v1/records/%d", r1.ID), map[string]any{"title": ""}, http.StatusBadRequest)
	env.mustStatus("PUT", fmt.Sprintf("/api/v1/records/%d", r1.ID), map[string]any{"record_type": "bad"}, http.StatusBadRequest)
	env.mustStatus("PUT", fmt.Sprintf("/api/v1/records/%d", r1.ID), map[string]any{"visit_date": "2099-01-01"}, http.StatusBadRequest)
	env.mustStatus("GET", "/api/v1/records/99999", nil, http.StatusNotFound)

	// 档案概览包含最近就诊
	rawSummary := env.mustOK("GET", fmt.Sprintf("/api/v1/members/%d/summary", member.ID), nil)
	summary := decodeData[summaryData](t, rawSummary)
	if summary.RecordCount != 3 || summary.LatestRecord == nil || summary.LatestRecord.Title != "年度体检" || summary.LatestRecord.VisitDate != "2026-03-05" {
		t.Fatalf("档案概览异常: %+v", summary)
	}
	if summary.LatestRecord.RecordTypeText != "体检报告" {
		t.Fatalf("最近就诊类型文案异常: %+v", summary.LatestRecord)
	}

	// 成员数据隔离
	rawOther := env.mustOK("GET", fmt.Sprintf("/api/v1/members/%d/records", other.ID), nil)
	otherPage := decodeData[pageData[recordData]](t, rawOther)
	if otherPage.Total != 0 {
		t.Fatalf("其他成员不应看到该病历: %+v", otherPage)
	}

	// 删除病历
	env.mustOK("DELETE", fmt.Sprintf("/api/v1/records/%d", r3.ID), nil)
	env.mustStatus("GET", fmt.Sprintf("/api/v1/records/%d", r3.ID), nil, http.StatusNotFound)
	env.mustStatus("DELETE", fmt.Sprintf("/api/v1/records/%d", r3.ID), nil, http.StatusNotFound)
	raw = env.mustOK("GET", fmt.Sprintf("/api/v1/members/%d/records", member.ID), nil)
	afterDelete := decodeData[pageData[recordData]](t, raw)
	if afterDelete.Total != 2 {
		t.Fatalf("删除后病历总数异常: %d", afterDelete.Total)
	}
	if r2.ID == 0 {
		t.Fatalf("测试数据异常")
	}
}

func TestAttachmentLifecycle(t *testing.T) {
	env := newTestEnv(t)
	member := env.createMember("王芳")
	rec := env.createRecord(member.ID, map[string]any{
		"record_type": "lab", "title": "血常规检查", "visit_date": "2026-04-01",
	})

	pngBytes := append([]byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n'}, []byte("fake-png-body-for-test")...)

	// 正常上传
	uploadRec, uploadResp := env.upload(rec.ID, uploadFile{name: "检查报告.png", content: pngBytes})
	if uploadRec.Code != http.StatusOK || uploadResp.Code != 0 {
		t.Fatalf("上传附件失败: status=%d body=%s", uploadRec.Code, uploadRec.Body.String())
	}
	atts := decodeData[[]attachmentData](t, uploadResp.Data)
	if len(atts) != 1 || atts[0].FileName != "检查报告.png" || atts[0].FileType != "image/png" || atts[0].FileSize != int64(len(pngBytes)) {
		t.Fatalf("上传返回异常: %+v", atts)
	}
	if atts[0].Category != "other" || atts[0].CategoryText != "其他" {
		t.Fatalf("未传分类应默认 other/其他，实际: %+v", atts[0])
	}
	att := atts[0]

	// 指定分类上传：invoice -> 发票
	invRec, invResp := env.uploadWithCategory(rec.ID, "invoice", uploadFile{name: "门诊发票.png", content: pngBytes})
	if invRec.Code != http.StatusOK || invResp.Code != 0 {
		t.Fatalf("按分类上传失败: status=%d body=%s", invRec.Code, invRec.Body.String())
	}
	invAtts := decodeData[[]attachmentData](t, invResp.Data)
	if len(invAtts) != 1 || invAtts[0].Category != "invoice" || invAtts[0].CategoryText != "发票" {
		t.Fatalf("附件分类返回异常: %+v", invAtts)
	}
	// 发票附件可记录/清除发票金额
	invAmountPath := fmt.Sprintf("/api/v1/attachments/%d/invoice-amount", invAtts[0].ID)
	savedInv := decodeData[attachmentData](t, env.mustOK("PUT", invAmountPath, map[string]any{"invoice_amount": 123.456}))
	if savedInv.InvoiceAmount == nil || *savedInv.InvoiceAmount != 123.46 {
		t.Fatalf("发票金额保存异常: %+v", savedInv)
	}
	rawInvDetail := env.mustOK("GET", fmt.Sprintf("/api/v1/records/%d", rec.ID), nil)
	invDetail := decodeData[recordData](t, rawInvDetail)
	var invFromDetail *float64
	for _, a := range invDetail.Attachments {
		if a.ID == invAtts[0].ID {
			invFromDetail = a.InvoiceAmount
		}
	}
	if invFromDetail == nil || *invFromDetail != 123.46 {
		t.Fatalf("病历详情应返回发票金额 123.46，实际 %+v", invFromDetail)
	}
	env.mustStatus("PUT", invAmountPath, map[string]any{"invoice_amount": -1}, http.StatusBadRequest)
	env.mustStatus("PUT", fmt.Sprintf("/api/v1/attachments/%d/invoice-amount", att.ID), map[string]any{"invoice_amount": 10}, http.StatusBadRequest)
	noAuthRec, _ := env.doWithoutAuth("PUT", invAmountPath, map[string]any{"invoice_amount": 10})
	if noAuthRec.Code != http.StatusUnauthorized {
		t.Fatalf("未登录记录发票金额应返回 401，实际 %d", noAuthRec.Code)
	}
	clearedInv := decodeData[attachmentData](t, env.mustOK("PUT", invAmountPath, map[string]any{"invoice_amount": nil}))
	if clearedInv.InvoiceAmount != nil {
		t.Fatalf("清除发票金额后应为 null，实际 %+v", clearedInv.InvoiceAmount)
	}
	// 非法分类应返回 400 且不落库
	badCatRec, _ := env.uploadWithCategory(rec.ID, "bad_category", uploadFile{name: "非法分类.png", content: pngBytes})
	if badCatRec.Code != http.StatusBadRequest {
		t.Fatalf("非法附件分类应返回 400，实际 %d: %s", badCatRec.Code, badCatRec.Body.String())
	}
	// 清理分类上传的附件，保持后续断言基于原始状态
	env.mustOK("DELETE", fmt.Sprintf("/api/v1/attachments/%d", invAtts[0].ID), nil)

	// 病历详情带附件
	rawDetail := env.mustOK("GET", fmt.Sprintf("/api/v1/records/%d", rec.ID), nil)
	detail := decodeData[recordData](t, rawDetail)
	if len(detail.Attachments) != 1 || detail.Attachments[0].ID != att.ID {
		t.Fatalf("病历详情附件异常: %+v", detail.Attachments)
	}

	// 下载附件
	dlReq := httptest.NewRequest("GET", att.DownloadURL, nil)
	dlReq.AddCookie(env.cookie)
	dlRec := httptest.NewRecorder()
	env.engine.ServeHTTP(dlRec, dlReq)
	if dlRec.Code != http.StatusOK || !bytes.Equal(dlRec.Body.Bytes(), pngBytes) {
		t.Fatalf("下载附件失败: status=%d bodyLen=%d", dlRec.Code, dlRec.Body.Len())
	}
	if dlRec.Header().Get("Content-Disposition") == "" {
		t.Fatalf("下载响应缺少 Content-Disposition")
	}
	if att.PreviewURL != fmt.Sprintf("/api/v1/attachments/%d/preview", att.ID) {
		t.Fatalf("预览地址异常: %s", att.PreviewURL)
	}

	// 预览附件：内联返回、类型正确、字节一致
	pvReq := httptest.NewRequest("GET", att.PreviewURL, nil)
	pvRec := httptest.NewRecorder()
	env.engine.ServeHTTP(pvRec, pvReq)
	if pvRec.Code != http.StatusUnauthorized {
		t.Fatalf("未登录访问预览应返回 401，实际 %d", pvRec.Code)
	}
	pvReq2 := httptest.NewRequest("GET", att.PreviewURL, nil)
	pvReq2.AddCookie(env.cookie)
	pvRec2 := httptest.NewRecorder()
	env.engine.ServeHTTP(pvRec2, pvReq2)
	if pvRec2.Code != http.StatusOK || !bytes.Equal(pvRec2.Body.Bytes(), pngBytes) {
		t.Fatalf("预览附件失败: status=%d bodyLen=%d", pvRec2.Code, pvRec2.Body.Len())
	}
	if ct := pvRec2.Header().Get("Content-Type"); ct != "image/png" {
		t.Fatalf("预览 Content-Type 异常: %s", ct)
	}
	if cd := pvRec2.Header().Get("Content-Disposition"); !strings.HasPrefix(cd, "inline;") {
		t.Fatalf("预览 Content-Disposition 应为 inline，实际: %s", cd)
	}

	// 多个文件中的第二个非法：整体失败且不产生脏数据
	multiRec, _ := env.upload(rec.ID,
		uploadFile{name: "第二份报告.pdf", content: []byte("%PDF-1.4\nfake pdf body")},
		uploadFile{name: "说明.txt", content: []byte("hello")},
	)
	if multiRec.Code != http.StatusBadRequest {
		t.Fatalf("包含非法类型时应返回 400，实际 %d: %s", multiRec.Code, multiRec.Body.String())
	}
	// 第一条合法文件也应被回滚，磁盘仅保留最初成功上传的那一个文件
	entriesAfterMulti, err := os.ReadDir(env.cfg.UploadDir)
	if err != nil {
		t.Fatalf("读取上传目录失败: %v", err)
	}
	if len(entriesAfterMulti) != 1 {
		t.Fatalf("多文件上传失败后应回滚已保存文件，实际剩余文件数=%d", len(entriesAfterMulti))
	}
	rawDetailAfterMulti := env.mustOK("GET", fmt.Sprintf("/api/v1/records/%d", rec.ID), nil)
	detailAfterMulti := decodeData[recordData](t, rawDetailAfterMulti)
	if len(detailAfterMulti.Attachments) != 1 {
		t.Fatalf("多文件上传失败后附件记录应回滚，实际附件数=%d", len(detailAfterMulti.Attachments))
	}

	// 非法扩展名
	badExtRec, _ := env.upload(rec.ID, uploadFile{name: "说明.txt", content: []byte("hello")})
	if badExtRec.Code != http.StatusBadRequest {
		t.Fatalf("非法扩展名应返回 400，实际 %d", badExtRec.Code)
	}

	// 伪装扩展名（内容与扩展名不匹配）
	fakeRec, _ := env.upload(rec.ID, uploadFile{name: "伪装.png", content: []byte("this is not an image")})
	if fakeRec.Code != http.StatusBadRequest {
		t.Fatalf("伪装扩展名应返回 400，实际 %d: %s", fakeRec.Code, fakeRec.Body.String())
	}
	// PDF 伪装成 png
	fakePDFRec, _ := env.upload(rec.ID, uploadFile{name: "伪装2.png", content: []byte("%PDF-1.4\nfake")})
	if fakePDFRec.Code != http.StatusBadRequest {
		t.Fatalf("PDF 伪装成图片应返回 400，实际 %d", fakePDFRec.Code)
	}

	// 空文件
	emptyRec, _ := env.upload(rec.ID, uploadFile{name: "空文件.png", content: []byte{}})
	if emptyRec.Code != http.StatusBadRequest {
		t.Fatalf("空文件应返回 400，实际 %d: %s", emptyRec.Code, emptyRec.Body.String())
	}

	// 超过单文件大小限制（配置为 1MB）
	oversize := append([]byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n'}, bytes.Repeat([]byte("a"), 1024*1024)...)
	bigRec, _ := env.upload(rec.ID, uploadFile{name: "超大文件.png", content: oversize})
	if bigRec.Code != http.StatusBadRequest {
		t.Fatalf("超大文件应返回 400，实际 %d: %s", bigRec.Code, bigRec.Body.String())
	}

	// 未携带文件
	noneRec, _ := env.upload(rec.ID)
	if noneRec.Code != http.StatusBadRequest {
		t.Fatalf("未上传文件应返回 400，实际 %d", noneRec.Code)
	}

	// 不存在的病历
	notFoundRec, _ := env.upload(99999, uploadFile{name: "检查报告.png", content: pngBytes})
	if notFoundRec.Code != http.StatusNotFound {
		t.Fatalf("不存在的病历上传应返回 404，实际 %d", notFoundRec.Code)
	}

	// 删除单个附件：记录删除 + 磁盘文件删除
	env.mustOK("DELETE", fmt.Sprintf("/api/v1/attachments/%d", att.ID), nil)
	env.mustStatus("GET", att.DownloadURL, nil, http.StatusNotFound)
	entries, err := os.ReadDir(env.cfg.UploadDir)
	if err != nil {
		t.Fatalf("读取上传目录失败: %v", err)
	}
	if len(entries) != 0 {
		t.Fatalf("删除附件后磁盘文件未清理: %v", entries)
	}

	// 再次上传，然后删除病历，磁盘附件一并清理
	upRec, upResp := env.upload(rec.ID, uploadFile{name: "复查报告.pdf", content: []byte("%PDF-1.4\nfake pdf body")})
	if upRec.Code != http.StatusOK || upResp.Code != 0 {
		t.Fatalf("再次上传失败: %s", upRec.Body.String())
	}
	atts2 := decodeData[[]attachmentData](t, upResp.Data)
	if len(atts2) != 1 || atts2[0].FileType != "application/pdf" {
		t.Fatalf("PDF 上传返回异常: %+v", atts2)
	}
	env.mustOK("DELETE", fmt.Sprintf("/api/v1/records/%d", rec.ID), nil)
	env.mustStatus("GET", atts2[0].DownloadURL, nil, http.StatusNotFound)
	entries, err = os.ReadDir(env.cfg.UploadDir)
	if err != nil {
		t.Fatalf("读取上传目录失败: %v", err)
	}
	if len(entries) != 0 {
		t.Fatalf("删除病历后磁盘附件未清理: %v", entries)
	}
}

func TestRecordExtendedFieldsAndValidation(t *testing.T) {
	env := newTestEnv(t)
	member := env.createMember("测试成员")

	total := 500.0
	insurance := 300.0
	account := 150.0
	cash := 0.0
	selfExpense := 0.0
	selfPay := 40.0
	rec := env.createRecord(member.ID, map[string]any{
		"record_type":              "emergency",
		"visit_type":               "emergency",
		"title":                    "急性腹痛急诊",
		"visit_date":               "2026-09-06",
		"hospital":                 "示例医院",
		"department":               "急诊科",
		"doctor":                   "王医生",
		"medical_record_no":        "MZ20260906001",
		"chief_complaint":          "突发右腰部疼痛 2 小时",
		"present_illness":          "患者 2 小时前无明显诱因出现右腰部绞痛",
		"past_history":             "既往体健",
		"allergy_history":          "否认药物过敏史",
		"physical_exam":            "腹软，右肾区叩击痛阳性",
		"auxiliary_exam":           "泌尿系 CT 示右肾结石、左输尿管结石",
		"diagnosis":                "泌尿系结石",
		"treatment":                "解痉止痛、抗感染",
		"advice":                   "多饮水，泌尿外科随诊",
		"treatment_result":         "症状缓解",
		"total_amount":             total,
		"insurance_payment":        insurance,
		"personal_account_payment": account,
		"cash_payment":             cash,
		"self_expense":             selfExpense,
		"self_pay":                 selfPay,
		"notes":                    "门诊随访",
	})
	if rec.RecordTypeText != "急诊病历" || rec.VisitType != "emergency" || rec.VisitTypeText != "急诊" {
		t.Fatalf("急诊病历类型返回异常: %+v", rec)
	}
	if rec.MedicalRecordNo != "MZ20260906001" || rec.PresentIllness == "" || rec.PastHistory == "" ||
		rec.AllergyHistory == "" || rec.PhysicalExam == "" || rec.AuxiliaryExam == "" || rec.TreatmentResult != "症状缓解" {
		t.Fatalf("扩展医疗字段返回异常: %+v", rec)
	}
	if rec.TotalAmount == nil || *rec.TotalAmount != total || rec.InsurancePayment == nil || *rec.InsurancePayment != insurance ||
		rec.PersonalAccountPayment == nil || *rec.PersonalAccountPayment != account || rec.CashPayment == nil || *rec.CashPayment != 0 ||
		rec.SelfExpense == nil || *rec.SelfExpense != 0 || rec.SelfPay == nil || *rec.SelfPay != selfPay {
		t.Fatalf("费用字段返回异常: %+v", rec)
	}

	// 详情与列表返回一致
	rawDetail := env.mustOK("GET", fmt.Sprintf("/api/v1/records/%d", rec.ID), nil)
	detail := decodeData[recordData](t, rawDetail)
	if detail.VisitTypeText != "急诊" || detail.InsurancePayment == nil || *detail.InsurancePayment != insurance || detail.TreatmentResult != "症状缓解" {
		t.Fatalf("病历详情扩展字段异常: %+v", detail)
	}
	rawList := env.mustOK("GET", fmt.Sprintf("/api/v1/members/%d/records", member.ID), nil)
	page := decodeData[pageData[recordData]](t, rawList)
	if page.Total != 1 || page.List[0].VisitTypeText != "急诊" || page.List[0].MedicalRecordNo != "MZ20260906001" {
		t.Fatalf("病历列表扩展字段异常: %+v", page)
	}

	// 默认就诊类型为门诊
	defaultRec := env.createRecord(member.ID, map[string]any{
		"record_type": "outpatient", "title": "普通门诊", "visit_date": "2026-09-07",
	})
	if defaultRec.VisitType != "outpatient" || defaultRec.VisitTypeText != "门诊" {
		t.Fatalf("默认就诊类型异常: %+v", defaultRec)
	}

	// 校验：非法就诊类型、负费用、超长病历号
	env.mustStatus("POST", fmt.Sprintf("/api/v1/members/%d/records", member.ID), map[string]any{
		"record_type": "outpatient", "visit_type": "bad", "title": "非法就诊类型", "visit_date": "2026-09-08",
	}, http.StatusBadRequest)
	for _, field := range []string{"total_amount", "insurance_payment", "personal_account_payment", "cash_payment", "self_expense", "self_pay"} {
		env.mustStatus("POST", fmt.Sprintf("/api/v1/members/%d/records", member.ID), map[string]any{
			"record_type": "outpatient", "title": "负费用", "visit_date": "2026-09-08", field: -0.01,
		}, http.StatusBadRequest)
	}
	env.mustStatus("POST", fmt.Sprintf("/api/v1/members/%d/records", member.ID), map[string]any{
		"record_type": "outpatient", "title": "超长病历号", "visit_date": "2026-09-08",
		"medical_record_no": strings.Repeat("1", 61),
	}, http.StatusBadRequest)

	// 局部更新：扩展字段与费用
	rawUpdated := env.mustOK("PUT", fmt.Sprintf("/api/v1/records/%d", rec.ID), map[string]any{
		"visit_type":       "inpatient",
		"treatment_result": "痊愈出院",
		"total_amount":     1000.5,
		"self_pay":         200.25,
	})
	updated := decodeData[recordData](t, rawUpdated)
	if updated.VisitTypeText != "住院" || updated.TreatmentResult != "痊愈出院" ||
		updated.TotalAmount == nil || *updated.TotalAmount != 1000.5 || updated.InsurancePayment == nil || *updated.InsurancePayment != insurance {
		t.Fatalf("更新扩展字段异常: %+v", updated)
	}
	env.mustStatus("PUT", fmt.Sprintf("/api/v1/records/%d", rec.ID), map[string]any{"visit_type": "bad"}, http.StatusBadRequest)
	env.mustStatus("PUT", fmt.Sprintf("/api/v1/records/%d", rec.ID), map[string]any{"total_amount": -1}, http.StatusBadRequest)

	// 档案概览摘要带就诊类型
	rawSummary := env.mustOK("GET", fmt.Sprintf("/api/v1/members/%d/summary", member.ID), nil)
	summary := decodeData[summaryData](t, rawSummary)
	if summary.LatestRecord == nil || summary.LatestRecord.Title != "普通门诊" {
		t.Fatalf("概览最近就诊异常: %+v", summary)
	}
}

func TestMemberDeleteCascade(t *testing.T) {
	env := newTestEnv(t)
	member := env.createMember("赵强")
	rec := env.createRecord(member.ID, map[string]any{
		"record_type": "vaccine", "title": "流感疫苗接种", "visit_date": "2026-10-01",
	})
	upRec, upResp := env.upload(rec.ID, uploadFile{name: "接种凭证.png", content: append([]byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n'}, []byte("img")...)})
	if upRec.Code != http.StatusOK || upResp.Code != 0 {
		t.Fatalf("上传附件失败: %s", upRec.Body.String())
	}
	upAtts := decodeData[[]attachmentData](t, upResp.Data)
	if len(upAtts) != 1 {
		t.Fatalf("上传返回异常: %+v", upAtts)
	}
	// 成员删除前应该能访问病历与附件
	env.mustOK("GET", fmt.Sprintf("/api/v1/records/%d", rec.ID), nil)

	env.mustOK("DELETE", fmt.Sprintf("/api/v1/members/%d", member.ID), nil)

	// 成员、病历、附件记录均不可访问
	env.mustStatus("GET", fmt.Sprintf("/api/v1/members/%d", member.ID), nil, http.StatusNotFound)
	env.mustStatus("GET", fmt.Sprintf("/api/v1/members/%d/summary", member.ID), nil, http.StatusNotFound)
	env.mustStatus("GET", fmt.Sprintf("/api/v1/members/%d/records", member.ID), nil, http.StatusNotFound)
	env.mustStatus("GET", fmt.Sprintf("/api/v1/records/%d", rec.ID), nil, http.StatusNotFound)
	env.mustStatus("GET", upAtts[0].DownloadURL, nil, http.StatusNotFound)

	// 成员列表不再包含该成员
	rawList := env.mustOK("GET", "/api/v1/members", nil)
	list := decodeData[[]memberData](t, rawList)
	if len(list) != 0 {
		t.Fatalf("删除成员后列表应为空: %+v", list)
	}

	// 软删除校验：直接检查数据库记录仍存在但已带删除时间
	var count int64
	if err := env.db.Table("members").Where("id = ?", member.ID).Count(&count).Error; err != nil {
		t.Fatalf("查询数据库失败: %v", err)
	}
	if count != 1 {
		t.Fatalf("成员应为软删除，数据库中应仍保留记录，实际 count=%d", count)
	}
	var deletedCount int64
	if err := env.db.Table("members").Where("id = ? AND deleted_at IS NOT NULL", member.ID).Count(&deletedCount).Error; err != nil {
		t.Fatalf("查询软删除标记失败: %v", err)
	}
	if deletedCount != 1 {
		t.Fatalf("成员未写入 deleted_at")
	}
}

func TestAuthLoginProtectionAndBruteForce(t *testing.T) {
	env := newTestEnv(t)

	// 未登录访问受保护接口统一返回 401
	protectedCases := []struct {
		method string
		path   string
		body   any
	}{
		{"GET", "/api/v1/members", nil},
		{"GET", "/api/v1/auth/me", nil},
		{"GET", "/api/v1/accounts", nil},
		{"POST", "/api/v1/accounts", map[string]any{"username": "hacker", "password": "hacker123"}},
		{"GET", "/api/v1/attachments/1/preview", nil},
		{"GET", "/api/v1/attachments/1/download", nil},
		{"POST", "/api/v1/auth/logout", nil},
	}
	for _, tc := range protectedCases {
		rec, ar := env.doWithoutAuth(tc.method, tc.path, tc.body)
		if rec.Code != http.StatusUnauthorized || ar.Code != http.StatusUnauthorized {
			t.Fatalf("%s %s 未登录应返回 401，实际 status=%d code=%d message=%s",
				tc.method, tc.path, rec.Code, ar.Code, ar.Message)
		}
		if ar.Message != "未登录或登录已过期" {
			t.Fatalf("%s %s 未登录提示异常: %s", tc.method, tc.path, ar.Message)
		}
	}

	// 登录参数缺失返回 400
	rec400, _ := env.doWithoutAuth("POST", "/api/v1/auth/login", map[string]any{"username": testAccountUsername})
	if rec400.Code != http.StatusBadRequest {
		t.Fatalf("缺少密码应返回 400，实际 %d", rec400.Code)
	}

	// 准备禁用账号
	rawDis := env.mustOK("POST", "/api/v1/accounts", map[string]any{"username": "disabled_user", "password": "disabled123"})
	disAcc := decodeData[accountData](t, rawDis)
	env.mustOK("PUT", fmt.Sprintf("/api/v1/accounts/%d", disAcc.ID), map[string]any{"status": "disabled"})

	// 不存在账号 / 错误密码 / 禁用账号 均返回完全一致的 401 与 message
	failCases := []map[string]any{
		{"username": "no_such_user", "password": "whatever123"},
		{"username": testAccountUsername, "password": "wrongpass"},
		{"username": "disabled_user", "password": "disabled123"},
	}
	var firstMsg string
	for i, body := range failCases {
		rec, ar := env.doWithoutAuth("POST", "/api/v1/auth/login", body)
		if rec.Code != http.StatusUnauthorized || ar.Code != http.StatusUnauthorized {
			t.Fatalf("登录失败场景 %d 应返回 401，实际 status=%d code=%d", i, rec.Code, ar.Code)
		}
		if ar.Message != "账号或密码错误" {
			t.Fatalf("登录失败提示不统一: %s", ar.Message)
		}
		if i == 0 {
			firstMsg = ar.Message
		} else if ar.Message != firstMsg {
			t.Fatalf("不同失败场景提示不一致: %s vs %s", ar.Message, firstMsg)
		}
	}

	// 测试账号登录成功，Cookie 属性与 /auth/me 正常
	loginRec, loginResp := env.doWithoutAuth("POST", "/api/v1/auth/login", map[string]any{
		"username": testAccountUsername, "password": testAccountPassword,
	})
	if loginRec.Code != http.StatusOK || loginResp.Code != 0 {
		t.Fatalf("测试账号登录失败: status=%d body=%s", loginRec.Code, loginRec.Body.String())
	}
	var loginCookie *http.Cookie
	for _, c := range loginRec.Result().Cookies() {
		if c.Name == "hm_session" {
			loginCookie = c
		}
	}
	if loginCookie == nil || !loginCookie.HttpOnly || loginCookie.SameSite != http.SameSiteLaxMode || loginCookie.MaxAge != 604800 {
		t.Fatalf("会话 Cookie 属性异常: %+v", loginCookie)
	}
	if strings.Contains(loginRec.Body.String(), loginCookie.Value) {
		t.Fatalf("响应体不应返回会话 token 明文")
	}
	loginParsed := decodeData[struct {
		Account accountData `json:"account"`
	}](t, loginResp.Data)
	if loginParsed.Account.Username != testAccountUsername || loginParsed.Account.Status != "active" ||
		loginParsed.Account.StatusText != "启用" || loginParsed.Account.LastLoginAt == nil {
		t.Fatalf("登录返回账号异常: %+v", loginParsed.Account)
	}

	meRec, meResp := env.doWithCookie("GET", "/api/v1/auth/me", nil, loginCookie)
	if meRec.Code != http.StatusOK || meResp.Code != 0 {
		t.Fatalf("auth/me 异常: status=%d body=%s", meRec.Code, meRec.Body.String())
	}
	meAcc := decodeData[accountData](t, meResp.Data)
	if meAcc.Username != testAccountUsername {
		t.Fatalf("auth/me 账号异常: %+v", meAcc)
	}

	// 登出后 Cookie 失效
	logoutRec, logoutResp := env.doWithCookie("POST", "/api/v1/auth/logout", nil, loginCookie)
	if logoutRec.Code != http.StatusOK || logoutResp.Code != 0 {
		t.Fatalf("登出失败: status=%d body=%s", logoutRec.Code, logoutRec.Body.String())
	}
	afterLogoutRec, _ := env.doWithCookie("GET", "/api/v1/auth/me", nil, loginCookie)
	if afterLogoutRec.Code != http.StatusUnauthorized {
		t.Fatalf("登出后会话应失效，实际 %d", afterLogoutRec.Code)
	}

	// 同一 IP + 用户名连续失败 5 次后锁定，即使密码正确也返回统一 401
	rawBF := env.mustOK("POST", "/api/v1/accounts", map[string]any{"username": "bf_user", "password": "bf_pass123"})
	if decodeData[accountData](t, rawBF).Username != "bf_user" {
		t.Fatalf("创建防爆破测试账号失败")
	}
	for i := 0; i < 5; i++ {
		rec, ar := env.doWithoutAuth("POST", "/api/v1/auth/login", map[string]any{
			"username": "bf_user", "password": "wrong_password",
		})
		if rec.Code != http.StatusUnauthorized || ar.Message != "账号或密码错误" {
			t.Fatalf("第 %d 次失败应返回统一 401，实际 status=%d message=%s", i+1, rec.Code, ar.Message)
		}
	}
	lockedRec, lockedResp := env.doWithoutAuth("POST", "/api/v1/auth/login", map[string]any{
		"username": "bf_user", "password": "bf_pass123",
	})
	if lockedRec.Code != http.StatusUnauthorized || lockedResp.Message != "账号或密码错误" {
		t.Fatalf("锁定后即使密码正确也应返回统一 401，实际 status=%d message=%s", lockedRec.Code, lockedResp.Message)
	}

	// 其他用户名仍可正常登录（锁定按 IP+用户名隔离）
	otherRec, otherResp := env.doWithoutAuth("POST", "/api/v1/auth/login", map[string]any{
		"username": testAccountUsername, "password": testAccountPassword,
	})
	if otherRec.Code != http.StatusOK || otherResp.Code != 0 {
		t.Fatalf("其他用户登录不应受影响: status=%d body=%s", otherRec.Code, otherRec.Body.String())
	}
}

func TestAccountManagement(t *testing.T) {
	env := newTestEnv(t)

	// 创建账号
	raw := env.mustOK("POST", "/api/v1/accounts", map[string]any{
		"username": "family_doc", "password": "docpass123",
	})
	acc := decodeData[accountData](t, raw)
	if acc.ID == 0 || acc.Username != "family_doc" || acc.Status != "active" || acc.StatusText != "启用" {
		t.Fatalf("创建账号返回异常: %+v", acc)
	}

	// 重名 409、非法参数 400
	env.mustStatus("POST", "/api/v1/accounts", map[string]any{"username": "family_doc", "password": "another123"}, http.StatusConflict)
	env.mustStatus("POST", "/api/v1/accounts", map[string]any{"username": "ab", "password": "another123"}, http.StatusBadRequest)
	env.mustStatus("POST", "/api/v1/accounts", map[string]any{"username": "bad name", "password": "another123"}, http.StatusBadRequest)
	env.mustStatus("POST", "/api/v1/accounts", map[string]any{"username": "valid_name", "password": "123"}, http.StatusBadRequest)
	env.mustStatus("POST", "/api/v1/accounts", map[string]any{"username": "valid_name", "password": "another123", "status": "bad"}, http.StatusBadRequest)
	env.mustStatus("PUT", fmt.Sprintf("/api/v1/accounts/%d", acc.ID), map[string]any{}, http.StatusBadRequest)
	env.mustStatus("PUT", "/api/v1/accounts/99999", map[string]any{"status": "disabled"}, http.StatusNotFound)
	env.mustStatus("PUT", fmt.Sprintf("/api/v1/accounts/%d", acc.ID), map[string]any{"status": "bad"}, http.StatusBadRequest)

	// 列表不泄露密码字段
	listRec, listResp := env.do("GET", "/api/v1/accounts", nil)
	if listRec.Code != http.StatusOK || listResp.Code != 0 {
		t.Fatalf("账号列表失败: %s", listRec.Body.String())
	}
	body := listRec.Body.String()
	if strings.Contains(body, "password") || strings.Contains(body, "docpass123") || strings.Contains(body, "$2a$") {
		t.Fatalf("账号列表泄露密码信息: %s", body)
	}
	list := decodeData[[]accountData](t, listResp.Data)
	if len(list) != 2 {
		t.Fatalf("账号列表数量异常: %+v", list)
	}

	// 新账号登录成功
	loginRec, loginResp := env.doWithoutAuth("POST", "/api/v1/auth/login", map[string]any{
		"username": "family_doc", "password": "docpass123",
	})
	if loginRec.Code != http.StatusOK || loginResp.Code != 0 {
		t.Fatalf("新账号登录失败: %s", loginRec.Body.String())
	}
	var docCookie *http.Cookie
	for _, c := range loginRec.Result().Cookies() {
		if c.Name == "hm_session" {
			docCookie = c
		}
	}
	if docCookie == nil {
		t.Fatalf("新账号登录未下发 Cookie")
	}

	// 修改密码：旧会话失效、旧密码失效、新密码可登录
	env.mustOK("PUT", fmt.Sprintf("/api/v1/accounts/%d", acc.ID), map[string]any{"password": "newpass456"})
	oldSessRec, _ := env.doWithCookie("GET", "/api/v1/auth/me", nil, docCookie)
	if oldSessRec.Code != http.StatusUnauthorized {
		t.Fatalf("改密后旧会话应失效，实际 %d", oldSessRec.Code)
	}
	oldPwdRec, oldPwdResp := env.doWithoutAuth("POST", "/api/v1/auth/login", map[string]any{
		"username": "family_doc", "password": "docpass123",
	})
	if oldPwdRec.Code != http.StatusUnauthorized || oldPwdResp.Message != "账号或密码错误" {
		t.Fatalf("旧密码应无法登录，实际 status=%d message=%s", oldPwdRec.Code, oldPwdResp.Message)
	}
	newLoginRec, newLoginResp := env.doWithoutAuth("POST", "/api/v1/auth/login", map[string]any{
		"username": "family_doc", "password": "newpass456",
	})
	if newLoginRec.Code != http.StatusOK || newLoginResp.Code != 0 {
		t.Fatalf("新密码登录失败: %s", newLoginRec.Body.String())
	}
	var docCookie2 *http.Cookie
	for _, c := range newLoginRec.Result().Cookies() {
		if c.Name == "hm_session" {
			docCookie2 = c
		}
	}

	// 禁用后会话失效且无法登录
	env.mustOK("PUT", fmt.Sprintf("/api/v1/accounts/%d", acc.ID), map[string]any{"status": "disabled"})
	disSessRec, _ := env.doWithCookie("GET", "/api/v1/auth/me", nil, docCookie2)
	if disSessRec.Code != http.StatusUnauthorized {
		t.Fatalf("禁用后旧会话应失效，实际 %d", disSessRec.Code)
	}
	disLoginRec, disLoginResp := env.doWithoutAuth("POST", "/api/v1/auth/login", map[string]any{
		"username": "family_doc", "password": "newpass456",
	})
	if disLoginRec.Code != http.StatusUnauthorized || disLoginResp.Message != "账号或密码错误" {
		t.Fatalf("禁用账号应无法登录，实际 status=%d message=%s", disLoginRec.Code, disLoginResp.Message)
	}

	// 启用后恢复登录
	env.mustOK("PUT", fmt.Sprintf("/api/v1/accounts/%d", acc.ID), map[string]any{"status": "active"})
	reLoginRec, reLoginResp := env.doWithoutAuth("POST", "/api/v1/auth/login", map[string]any{
		"username": "family_doc", "password": "newpass456",
	})
	if reLoginRec.Code != http.StatusOK || reLoginResp.Code != 0 {
		t.Fatalf("启用后登录失败: %s", reLoginRec.Body.String())
	}

	// 禁止禁用/删除当前登录账号
	env.mustStatus("PUT", fmt.Sprintf("/api/v1/accounts/%d", env.accountID), map[string]any{"status": "disabled"}, http.StatusBadRequest)
	env.mustStatus("DELETE", fmt.Sprintf("/api/v1/accounts/%d", env.accountID), nil, http.StatusBadRequest)

	// 删除账号后可重复删除 404，且无法再登录
	env.mustOK("DELETE", fmt.Sprintf("/api/v1/accounts/%d", acc.ID), nil)
	env.mustStatus("DELETE", fmt.Sprintf("/api/v1/accounts/%d", acc.ID), nil, http.StatusNotFound)
	delLoginRec, delLoginResp := env.doWithoutAuth("POST", "/api/v1/auth/login", map[string]any{
		"username": "family_doc", "password": "newpass456",
	})
	if delLoginRec.Code != http.StatusUnauthorized || delLoginResp.Message != "账号或密码错误" {
		t.Fatalf("已删除账号应无法登录，实际 status=%d message=%s", delLoginRec.Code, delLoginResp.Message)
	}
}
