package handler

import (
	"github.com/gin-gonic/gin"

	"health-manegment/internal/service"
)

// MemberHandler 成员档案接口
type MemberHandler struct {
	svc *service.MemberService
}

func NewMemberHandler(svc *service.MemberService) *MemberHandler {
	return &MemberHandler{svc: svc}
}

// Create 创建成员
func (h *MemberHandler) Create(c *gin.Context) {
	var in service.MemberCreateInput
	if !bindJSON(c, &in) {
		return
	}
	dto, err := h.svc.Create(in)
	if err != nil {
		Fail(c, err)
		return
	}
	OK(c, dto)
}

// List 成员列表
func (h *MemberHandler) List(c *gin.Context) {
	list, err := h.svc.List()
	if err != nil {
		Fail(c, err)
		return
	}
	OK(c, list)
}

// Get 成员详情
func (h *MemberHandler) Get(c *gin.Context) {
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

// Update 更新成员基本信息
func (h *MemberHandler) Update(c *gin.Context) {
	id, ok := parseIDParam(c)
	if !ok {
		return
	}
	var in service.MemberUpdateInput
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

// Delete 删除成员
func (h *MemberHandler) Delete(c *gin.Context) {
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

// Summary 成员档案概览
func (h *MemberHandler) Summary(c *gin.Context) {
	id, ok := parseIDParam(c)
	if !ok {
		return
	}
	dto, err := h.svc.Summary(id)
	if err != nil {
		Fail(c, err)
		return
	}
	OK(c, dto)
}
