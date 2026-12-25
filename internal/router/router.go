package router

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"health-manegment/internal/config"
	"health-manegment/internal/handler"
	"health-manegment/internal/middleware"
	"health-manegment/internal/repository"
	"health-manegment/internal/service"
	"health-manegment/web"
)

// New 组装依赖并注册全部路由
func New(cfg *config.Config, db *gorm.DB) *gin.Engine {
	r := gin.New()
	r.Use(middleware.Recovery(), middleware.Logger(), middleware.CORS())

	memberRepo := repository.NewMemberRepository(db)
	recordRepo := repository.NewRecordRepository(db)
	attachmentRepo := repository.NewAttachmentRepository(db)
	accountRepo := repository.NewAccountRepository(db)
	sessionRepo := repository.NewSessionRepository(db)
	checkupRepo := repository.NewCheckupRepository(db)

	memberSvc := service.NewMemberService(memberRepo, recordRepo)
	recordSvc := service.NewRecordService(recordRepo, memberRepo, cfg.UploadDir)
	attachmentSvc := service.NewAttachmentService(attachmentRepo, recordRepo, cfg.UploadDir, cfg.MaxUploadMB)
	checkupSvc := service.NewCheckupService(checkupRepo, memberRepo, cfg.UploadDir, cfg.MaxUploadMB)
	accountSvc := service.NewAccountService(accountRepo, sessionRepo)
	authSvc := service.NewAuthService(accountRepo, sessionRepo, accountSvc, service.NewDefaultLoginGuard())

	memberHandler := handler.NewMemberHandler(memberSvc)
	recordHandler := handler.NewRecordHandler(recordSvc)
	attachmentHandler := handler.NewAttachmentHandler(attachmentSvc)
	checkupHandler := handler.NewCheckupHandler(checkupSvc)
	authHandler := handler.NewAuthHandler(authSvc)
	accountHandler := handler.NewAccountHandler(accountSvc)

	r.GET("/healthz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})
	r.GET("/", func(c *gin.Context) {
		data, err := web.Files.ReadFile("index.html")
		if err != nil {
			c.String(http.StatusInternalServerError, "前端页面加载失败")
			return
		}
		c.Data(http.StatusOK, "text/html; charset=utf-8", data)
	})

	api := r.Group("/api/v1")
	api.POST("/auth/login", authHandler.Login)

	auth := api.Group("")
	auth.Use(middleware.RequireAuth(authSvc))
	{
		auth.POST("/auth/logout", authHandler.Logout)
		auth.GET("/auth/me", authHandler.Me)

		auth.GET("/accounts", accountHandler.List)
		auth.POST("/accounts", accountHandler.Create)
		auth.PUT("/accounts/:id", accountHandler.Update)
		auth.DELETE("/accounts/:id", accountHandler.Delete)

		auth.POST("/members", memberHandler.Create)
		auth.GET("/members", memberHandler.List)
		auth.GET("/members/:id", memberHandler.Get)
		auth.PUT("/members/:id", memberHandler.Update)
		auth.DELETE("/members/:id", memberHandler.Delete)
		auth.GET("/members/:id/summary", memberHandler.Summary)

		auth.POST("/members/:id/records", recordHandler.Create)
		auth.GET("/members/:id/records", recordHandler.List)
		auth.GET("/members/:id/timeline", recordHandler.Timeline)

		auth.GET("/records/:id", recordHandler.Get)
		auth.PUT("/records/:id", recordHandler.Update)
		auth.DELETE("/records/:id", recordHandler.Delete)
		auth.POST("/records/:id/attachments", attachmentHandler.Upload)

		auth.GET("/attachments/:id/preview", attachmentHandler.Preview)
		auth.GET("/attachments/:id/download", attachmentHandler.Download)
		auth.PUT("/attachments/:id/invoice-amount", attachmentHandler.UpdateInvoiceAmount)
		auth.DELETE("/attachments/:id", attachmentHandler.Delete)

		// 体检记录模块
		auth.GET("/members/:id/checkups", checkupHandler.ListExams)
		auth.POST("/members/:id/checkups", checkupHandler.CreateExam)
		auth.GET("/members/:id/checkup-indicators", checkupHandler.ListMemberIndicators)
		auth.GET("/members/:id/checkup-indicators/:indicator_id/history", checkupHandler.IndicatorHistory)
		auth.GET("/members/:id/checkup-results", checkupHandler.ListMemberResults)
		auth.GET("/checkups/:id", checkupHandler.GetExam)
		auth.PUT("/checkups/:id", checkupHandler.UpdateExam)
		auth.DELETE("/checkups/:id", checkupHandler.DeleteExam)
		auth.POST("/checkups/:id/results", checkupHandler.AddResult)
		auth.POST("/checkups/:id/attachments", checkupHandler.UploadAttachment)
		auth.PUT("/checkup-results/:id", checkupHandler.UpdateResult)
		auth.DELETE("/checkup-results/:id", checkupHandler.DeleteResult)
		auth.GET("/checkup-indicators", checkupHandler.ListIndicators)
		auth.PUT("/checkup-indicators/:id", checkupHandler.UpdateIndicator)
		auth.GET("/checkup-attachments/:id/preview", checkupHandler.PreviewAttachment)
		auth.GET("/checkup-attachments/:id/download", checkupHandler.DownloadAttachment)
		auth.DELETE("/checkup-attachments/:id", checkupHandler.DeleteAttachment)
	}
	return r
}
