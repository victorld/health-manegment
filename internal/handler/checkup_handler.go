package handler

import (
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"health-manegment/internal/apperr"
	"health-manegment/internal/service"
)

// CheckupHandler 体检记录接口
type CheckupHandler struct {
	svc *service.CheckupService
}

func NewCheckupHandler(svc *service.CheckupService) *CheckupHandler {
	return &CheckupHandler{svc: svc}
}

func parseOptionalUintQuery(c *gin.Context, key string) (uint, bool) {
	v := strings.TrimSpace(c.Query(key))
	if v == "" {
		return 0, true
	}
	n, err := strconv.ParseUint(v, 10, 64)
	if err != nil || n == 0 {
		Fail(c, apperr.BadRequest("无效的 "+key))
		return 0, false
	}
	return uint(n), true
}

func queryBool(c *gin.Context, key string) bool {
	v := strings.ToLower(strings.TrimSpace(c.Query(key)))
	return v == "1" || v == "true" || v == "yes"
}

func (h *CheckupHandler) buildResultFilter(c *gin.Context) (service.CheckupResultFilter, bool) {
	indicatorID, ok := parseOptionalUintQuery(c, "indicator_id")
	if !ok {
		return service.CheckupResultFilter{}, false
	}
	return service.CheckupResultFilter{
		OnlyAbnormal: queryBool(c, "abnormal"),
		Category:     strings.TrimSpace(c.Query("category")),
		Keyword:      strings.TrimSpace(c.Query("keyword")),
		IndicatorID:  indicatorID,
	}, true
}

// ListExams 查询成员体检记录列表
func (h *CheckupHandler) ListExams(c *gin.Context) {
	memberID, ok := parseIDParam(c)
	if !ok {
		return
	}
	list, err := h.svc.ListExams(memberID)
	if err != nil {
		Fail(c, err)
		return
	}
	OK(c, list)
}

// CreateExam 新增体检记录
func (h *CheckupHandler) CreateExam(c *gin.Context) {
	memberID, ok := parseIDParam(c)
	if !ok {
		return
	}
	var in service.CheckupCreateInput
	if !bindJSON(c, &in) {
		return
	}
	dto, err := h.svc.Create(memberID, in)
	if err != nil {
		Fail(c, err)
		return
	}
	OK(c, dto)
}

// GetExam 体检详情（支持 abnormal/category/keyword/indicator_id 筛选结果）
func (h *CheckupHandler) GetExam(c *gin.Context) {
	id, ok := parseIDParam(c)
	if !ok {
		return
	}
	filter, ok := h.buildResultFilter(c)
	if !ok {
		return
	}
	dto, err := h.svc.GetExam(id, filter)
	if err != nil {
		Fail(c, err)
		return
	}
	OK(c, dto)
}

// UpdateExam 更新体检记录
func (h *CheckupHandler) UpdateExam(c *gin.Context) {
	id, ok := parseIDParam(c)
	if !ok {
		return
	}
	var in service.CheckupUpdateInput
	if !bindJSON(c, &in) {
		return
	}
	dto, err := h.svc.UpdateExam(id, in)
	if err != nil {
		Fail(c, err)
		return
	}
	OK(c, dto)
}

// DeleteExam 删除体检记录
func (h *CheckupHandler) DeleteExam(c *gin.Context) {
	id, ok := parseIDParam(c)
	if !ok {
		return
	}
	if err := h.svc.DeleteExam(id); err != nil {
		Fail(c, err)
		return
	}
	OK(c, gin.H{"deleted": true})
}

// AddResult 新增指标结果
func (h *CheckupHandler) AddResult(c *gin.Context) {
	examID, ok := parseIDParam(c)
	if !ok {
		return
	}
	var in service.CheckupResultInput
	if !bindJSON(c, &in) {
		return
	}
	dto, err := h.svc.AddResult(examID, in)
	if err != nil {
		Fail(c, err)
		return
	}
	OK(c, dto)
}

// UpdateResult 更新指标结果
func (h *CheckupHandler) UpdateResult(c *gin.Context) {
	id, ok := parseIDParam(c)
	if !ok {
		return
	}
	var in service.CheckupResultUpdateInput
	if !bindJSON(c, &in) {
		return
	}
	dto, err := h.svc.UpdateResult(id, in)
	if err != nil {
		Fail(c, err)
		return
	}
	OK(c, dto)
}

// DeleteResult 删除指标结果
func (h *CheckupHandler) DeleteResult(c *gin.Context) {
	id, ok := parseIDParam(c)
	if !ok {
		return
	}
	if err := h.svc.DeleteResult(id); err != nil {
		Fail(c, err)
		return
	}
	OK(c, gin.H{"deleted": true})
}

// ListIndicators 指标字典列表
func (h *CheckupHandler) ListIndicators(c *gin.Context) {
	list, err := h.svc.ListIndicators(strings.TrimSpace(c.Query("category")), strings.TrimSpace(c.Query("keyword")))
	if err != nil {
		Fail(c, err)
		return
	}
	OK(c, list)
}

// UpdateIndicator 更新指标字典
func (h *CheckupHandler) UpdateIndicator(c *gin.Context) {
	id, ok := parseIDParam(c)
	if !ok {
		return
	}
	var in service.CheckupIndicatorUpdateInput
	if !bindJSON(c, &in) {
		return
	}
	dto, err := h.svc.UpdateIndicator(id, in)
	if err != nil {
		Fail(c, err)
		return
	}
	OK(c, dto)
}

// ListMemberIndicators 成员有结果的指标汇总
func (h *CheckupHandler) ListMemberIndicators(c *gin.Context) {
	memberID, ok := parseIDParam(c)
	if !ok {
		return
	}
	list, err := h.svc.ListMemberIndicators(memberID)
	if err != nil {
		Fail(c, err)
		return
	}
	OK(c, list)
}

// IndicatorHistory 指标历史对比
func (h *CheckupHandler) IndicatorHistory(c *gin.Context) {
	memberID, ok := parseIDParam(c)
	if !ok {
		return
	}
	raw := strings.TrimSpace(c.Param("indicator_id"))
	v, err := strconv.ParseUint(raw, 10, 64)
	if err != nil || v == 0 {
		Fail(c, apperr.BadRequest("无效的 indicator_id"))
		return
	}
	dto, err := h.svc.IndicatorHistory(memberID, uint(v))
	if err != nil {
		Fail(c, err)
		return
	}
	OK(c, dto)
}

// ListMemberResults 跨体检结果筛选（异常指标汇总）
func (h *CheckupHandler) ListMemberResults(c *gin.Context) {
	memberID, ok := parseIDParam(c)
	if !ok {
		return
	}
	filter, ok := h.buildResultFilter(c)
	if !ok {
		return
	}
	examID, ok := parseOptionalUintQuery(c, "exam_id")
	if !ok {
		return
	}
	filter.ExamID = examID
	page, err := h.svc.ListMemberResults(memberID, service.CheckupMemberResultQuery{
		CheckupResultFilter: filter,
		Page:                queryInt(c, "page", 1),
		PageSize:            queryInt(c, "page_size", 20),
	})
	if err != nil {
		Fail(c, err)
		return
	}
	OK(c, page)
}

// UploadAttachment 上传体检报告 PDF（multipart 字段 files）
func (h *CheckupHandler) UploadAttachment(c *gin.Context) {
	examID, ok := parseIDParam(c)
	if !ok {
		return
	}
	maxBody := h.svc.MaxBytes()*10 + 1<<20
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxBody)
	form, err := c.MultipartForm()
	if err != nil {
		Fail(c, apperr.BadRequest("上传请求格式错误或内容超过大小限制"))
		return
	}
	files := form.File["files"]
	dtos, err := h.svc.UploadAttachment(examID, files)
	if err != nil {
		Fail(c, err)
		return
	}
	OK(c, dtos)
}

// PreviewAttachment 页内预览体检报告 PDF
func (h *CheckupHandler) PreviewAttachment(c *gin.Context) {
	id, ok := parseIDParam(c)
	if !ok {
		return
	}
	att, path, err := h.svc.GetAttachmentInfo(id)
	if err != nil {
		Fail(c, err)
		return
	}
	c.Header("Content-Type", att.FileType)
	c.Header("Content-Disposition", "inline; filename*=UTF-8''"+url.PathEscape(att.FileName))
	c.Header("X-Content-Type-Options", "nosniff")
	c.Header("Cache-Control", "private, max-age=3600")
	c.File(path)
}

// DownloadAttachment 下载体检报告 PDF
func (h *CheckupHandler) DownloadAttachment(c *gin.Context) {
	id, ok := parseIDParam(c)
	if !ok {
		return
	}
	att, path, err := h.svc.GetAttachmentInfo(id)
	if err != nil {
		Fail(c, err)
		return
	}
	c.FileAttachment(path, att.FileName)
}

// DeleteAttachment 删除体检报告附件
func (h *CheckupHandler) DeleteAttachment(c *gin.Context) {
	id, ok := parseIDParam(c)
	if !ok {
		return
	}
	if err := h.svc.DeleteAttachment(id); err != nil {
		Fail(c, err)
		return
	}
	OK(c, gin.H{"deleted": true})
}
