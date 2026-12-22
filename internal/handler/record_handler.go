package handler

import (
	"github.com/gin-gonic/gin"

	"health-manegment/internal/service"
)

// RecordHandler 病历接口
type RecordHandler struct {
	svc *service.RecordService
}

func NewRecordHandler(svc *service.RecordService) *RecordHandler {
	return &RecordHandler{svc: svc}
}

// Create 为指定成员新增病历
func (h *RecordHandler) Create(c *gin.Context) {
	memberID, ok := parseIDParam(c)
	if !ok {
		return
	}
	var in service.RecordCreateInput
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

// List 查询成员病历列表
func (h *RecordHandler) List(c *gin.Context) {
	memberID, ok := parseIDParam(c)
	if !ok {
		return
	}
	q := service.RecordListQuery{
		RecordType: c.Query("record_type"),
		StartDate:  c.Query("start_date"),
		EndDate:    c.Query("end_date"),
		Keyword:    c.Query("keyword"),
		Page:       queryInt(c, "page", 1),
		PageSize:   queryInt(c, "page_size", 20),
	}
	page, err := h.svc.List(memberID, q)
	if err != nil {
		Fail(c, err)
		return
	}
	OK(c, page)
}

// Timeline 成员病历时间线
func (h *RecordHandler) Timeline(c *gin.Context) {
	memberID, ok := parseIDParam(c)
	if !ok {
		return
	}
	page, err := h.svc.Timeline(memberID, queryInt(c, "page", 1), queryInt(c, "page_size", 20))
	if err != nil {
		Fail(c, err)
		return
	}
	OK(c, page)
}

// Get 病历详情
func (h *RecordHandler) Get(c *gin.Context) {
	id, ok := parseIDParam(c)
	if !ok {
		return
	}
	dto, err := h.svc.Get(id)
	if err != nil {
		Fail(c, err)
		return
	}
	OK(c, dto)
}

// Update 更新病历
func (h *RecordHandler) Update(c *gin.Context) {
	id, ok := parseIDParam(c)
	if !ok {
		return
	}
	var in service.RecordUpdateInput
	if !bindJSON(c, &in) {
		return
	}
	dto, err := h.svc.Update(id, in)
	if err != nil {
		Fail(c, err)
		return
	}
	OK(c, dto)
}

// Delete 删除病历
func (h *RecordHandler) Delete(c *gin.Context) {
	id, ok := parseIDParam(c)
	if !ok {
		return
	}
	if err := h.svc.Delete(id); err != nil {
		Fail(c, err)
		return
	}
	OK(c, gin.H{"deleted": true})
}
