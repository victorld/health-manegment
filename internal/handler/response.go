package handler

import (
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"health-manegment/internal/apperr"
)

// Response 统一响应结构
type Response struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    any    `json:"data"`
}

// OK 返回成功响应
func OK(c *gin.Context, data any) {
	c.JSON(http.StatusOK, Response{Code: 0, Message: "ok", Data: data})
}

// Fail 返回错误响应，统一转换业务错误与未知错误
func Fail(c *gin.Context, err error) {
	var ae *apperr.Error
	if errors.As(err, &ae) {
		c.JSON(ae.Status, Response{Code: ae.Status, Message: ae.Message})
		return
	}
	if errors.Is(err, gorm.ErrRecordNotFound) {
		c.JSON(http.StatusNotFound, Response{Code: http.StatusNotFound, Message: "资源不存在"})
		return
	}
	slog.Error("请求处理失败", "path", c.Request.URL.Path, "error", err)
	c.JSON(http.StatusInternalServerError, Response{Code: http.StatusInternalServerError, Message: "服务器内部错误"})
}

// bindJSON 绑定 JSON 请求体，失败时直接返回 400
func bindJSON(c *gin.Context, obj any) bool {
	if err := c.ShouldBindJSON(obj); err != nil {
		Fail(c, apperr.BadRequest("请求参数错误："+err.Error()))
		return false
	}
	return true
}

// parseIDParam 解析路径参数中的正整数 ID
func parseIDParam(c *gin.Context) (uint, bool) {
	v, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || v == 0 {
		Fail(c, apperr.BadRequest("无效的 id"))
		return 0, false
	}
	return uint(v), true
}

func queryInt(c *gin.Context, key string, def int) int {
	v := c.Query(key)
	if v == "" {
		return def
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return def
	}
	return n
}
