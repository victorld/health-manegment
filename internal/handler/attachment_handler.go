package handler

import (
	"net/http"
	"net/url"

	"github.com/gin-gonic/gin"

	"health-manegment/internal/apperr"
	"health-manegment/internal/service"
)

// AttachmentHandler 附件接口
type AttachmentHandler struct {
	svc *service.AttachmentService
}

func NewAttachmentHandler(svc *service.AttachmentService) *AttachmentHandler {
	return &AttachmentHandler{svc: svc}
}

// Upload 上传病历附件（multipart 字段名 files，支持多文件）
func (h *AttachmentHandler) Upload(c *gin.Context) {
	recordID, ok := parseIDParam(c)
	if !ok {
		return
	}
	// 限制请求体最大为 10 个单文件上限 + 1MB 表单开销
	maxBody := h.svc.MaxBytes()*10 + 1<<20
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxBody)

	form, err := c.MultipartForm()
	if err != nil {
		Fail(c, apperr.BadRequest("上传请求格式错误或内容超过大小限制"))
		return
	}
	files := form.File["files"]
	category := ""
	if vals := form.Value["category"]; len(vals) > 0 {
		category = vals[0]
	}
	dtos, err := h.svc.Upload(recordID, files, category)
	if err != nil {
		Fail(c, err)
		return
	}
	OK(c, dtos)
}

// Download 下载附件
func (h *AttachmentHandler) Download(c *gin.Context) {
	id, ok := parseIDParam(c)
	if !ok {
		return
	}
	att, path, err := h.svc.GetDownloadInfo(id)
	if err != nil {
		Fail(c, err)
		return
	}
	c.FileAttachment(path, att.FileName)
}

// Preview 页内预览附件，按原始类型内联输出
func (h *AttachmentHandler) Preview(c *gin.Context) {
	id, ok := parseIDParam(c)
	if !ok {
		return
	}
	att, path, err := h.svc.GetDownloadInfo(id)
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

// Delete 删除附件
func (h *AttachmentHandler) Delete(c *gin.Context) {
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
