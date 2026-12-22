package handler

import (
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"health-manegment/internal/apperr"
	"health-manegment/internal/middleware"
	"health-manegment/internal/service"
)

// AuthHandler 登录认证接口
type AuthHandler struct {
	svc *service.AuthService
}

func NewAuthHandler(svc *service.AuthService) *AuthHandler {
	return &AuthHandler{svc: svc}
}

type loginInput struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

// Login 账号登录，成功后下发 HttpOnly 会话 Cookie
func (h *AuthHandler) Login(c *gin.Context) {
	var in loginInput
	if err := c.ShouldBindJSON(&in); err != nil {
		Fail(c, apperr.BadRequest("请求参数错误"))
		return
	}
	in.Username = strings.TrimSpace(in.Username)
	if in.Username == "" || in.Password == "" {
		Fail(c, apperr.BadRequest("请求参数错误"))
		return
	}
	token, expiresAt, acc, err := h.svc.Login(in.Username, in.Password, c.ClientIP())
	if err != nil {
		Fail(c, err)
		return
	}
	http.SetCookie(c.Writer, &http.Cookie{
		Name:     service.SessionCookieName,
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   int(service.SessionTTL.Seconds()),
		Expires:  expiresAt,
	})
	OK(c, gin.H{"account": acc})
}

// Logout 退出登录并清除会话 Cookie
func (h *AuthHandler) Logout(c *gin.Context) {
	token := middleware.SessionToken(c)
	if err := h.svc.Logout(token); err != nil {
		Fail(c, err)
		return
	}
	http.SetCookie(c.Writer, &http.Cookie{
		Name:     service.SessionCookieName,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   -1,
		Expires:  time.Unix(0, 0),
	})
	OK(c, gin.H{"logged_out": true})
}

// Me 返回当前登录账号
func (h *AuthHandler) Me(c *gin.Context) {
	acc := middleware.CurrentAccount(c)
	if acc == nil {
		Fail(c, apperr.Unauthorized("未登录或登录已过期"))
		return
	}
	OK(c, acc)
}
