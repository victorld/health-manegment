package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"health-manegment/internal/service"
)

const (
	contextKeyAccount     = "current_account"
	contextKeyAccountID   = "current_account_id"
	contextKeySessionToken = "session_token"
)

// RequireAuth 校验登录会话 Cookie，未登录统一返回 401
func RequireAuth(authSvc *service.AuthService) gin.HandlerFunc {
	return func(c *gin.Context) {
		token, err := c.Cookie(service.SessionCookieName)
		if err != nil || token == "" {
			abortUnauthorized(c)
			return
		}
		dto, accountID, err := authSvc.VerifySession(token)
		if err != nil {
			abortUnauthorized(c)
			return
		}
		c.Set(contextKeyAccount, dto)
		c.Set(contextKeyAccountID, accountID)
		c.Set(contextKeySessionToken, token)
		c.Next()
	}
}

func abortUnauthorized(c *gin.Context) {
	c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
		"code":    http.StatusUnauthorized,
		"message": "未登录或登录已过期",
		"data":    nil,
	})
}

// CurrentAccount 从上下文读取当前登录账号
func CurrentAccount(c *gin.Context) *service.AccountDTO {
	v, ok := c.Get(contextKeyAccount)
	if !ok {
		return nil
	}
	dto, _ := v.(*service.AccountDTO)
	return dto
}

// CurrentAccountID 从上下文读取当前登录账号 ID
func CurrentAccountID(c *gin.Context) uint {
	v, ok := c.Get(contextKeyAccountID)
	if !ok {
		return 0
	}
	id, _ := v.(uint)
	return id
}

// SessionToken 从上下文读取当前会话原始 token
func SessionToken(c *gin.Context) string {
	v, ok := c.Get(contextKeySessionToken)
	if !ok {
		return ""
	}
	token, _ := v.(string)
	return token
}
