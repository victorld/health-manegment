package handler

import (
	"github.com/gin-gonic/gin"

	"health-manegment/internal/middleware"
	"health-manegment/internal/service"
)

// AccountHandler 账号管理接口（均需登录）
type AccountHandler struct {
	svc *service.AccountService
}

func NewAccountHandler(svc *service.AccountService) *AccountHandler {
	return &AccountHandler{svc: svc}
}

// List 账号列表
func (h *AccountHandler) List(c *gin.Context) {
	list, err := h.svc.List()
	if err != nil {
		Fail(c, err)
		return
	}
	OK(c, list)
}

// Create 创建账号
func (h *AccountHandler) Create(c *gin.Context) {
	var in service.AccountCreateInput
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

// Update 更新账号密码或状态
func (h *AccountHandler) Update(c *gin.Context) {
	id, ok := parseIDParam(c)
	if !ok {
		return
	}
	var in service.AccountUpdateInput
	if !bindJSON(c, &in) {
		return
	}
	dto, err := h.svc.Update(id, in, middleware.CurrentAccountID(c), middleware.SessionToken(c))
	if err != nil {
		Fail(c, err)
		return
	}
	OK(c, dto)
}

// Delete 删除账号
func (h *AccountHandler) Delete(c *gin.Context) {
	id, ok := parseIDParam(c)
	if !ok {
		return
	}
	if err := h.svc.Delete(id, middleware.CurrentAccountID(c)); err != nil {
		Fail(c, err)
		return
	}
	OK(c, gin.H{"deleted": true})
}
