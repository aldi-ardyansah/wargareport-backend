package router

import (
	"github.com/aldi-ardyansah/wargareport-backend/internal/controller"
	"github.com/aldi-ardyansah/wargareport-backend/internal/middleware"
	"github.com/aldi-ardyansah/wargareport-backend/internal/repository"
	"github.com/aldi-ardyansah/wargareport-backend/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

func Setup(server *gin.Engine, pool *pgxpool.Pool) {
	ctrl := controller.NewController(
		service.NewService(
			repository.NewRepository(pool),
		),
	)

	auth := server.Group("/auth")
	auth.POST("/register", ctrl.Register)
	auth.POST("/login", ctrl.Login)
	auth.POST("/logout", middleware.Auth(pool), ctrl.Logout)

	server.GET("/reports/recent", ctrl.GetRecentReports)
	server.GET("/reports", ctrl.GetReports)
	server.GET("/reports/tracking/:reference", ctrl.GetReportByReference)
	server.GET("/categories", ctrl.GetCategories)
	server.GET("/agencies", ctrl.GetAgencies)

	user := server.Group("/")
	user.Use(middleware.Auth(pool, "user"))

	user.POST("/reports", ctrl.CreateReport)
	user.GET("/users/notifications", ctrl.GetUserNotifications)
	user.GET("/users/reports", ctrl.GetUserReports)
	user.GET("/users/profile", ctrl.GetUserProfile)
	user.PUT("/users/profile", ctrl.UpdateUserProfile)
	user.PUT("/users/password", ctrl.UpdatePassword)

	adminOfficer := server.Group("/")
	adminOfficer.Use(middleware.Auth(pool, "admin", "officer"))

	adminOfficer.GET("/admin/reports", ctrl.GetEscalationReports)
	adminOfficer.PATCH("/reports/:id", ctrl.UpdateReport)
	admin := server.Group("/")
	admin.Use(middleware.Auth(pool, "admin"))
	admin.GET("/admin/sla", ctrl.GetAdminSLABenchmark)

	officer := server.Group("/")
	officer.Use(middleware.Auth(pool, "officer"))
	officer.GET("/officers/sla", ctrl.GetOfficerSLABenchmark)

	adminOfficer.GET("/officers/account", ctrl.GetOfficerAccount)

	adminOfficer.GET(
		"/officers/queue",
		middleware.Auth(pool, "officer"),
		ctrl.GetOfficerQueue,
	)

	admin.POST("/categories", ctrl.CreateCategory)
	admin.PUT("/categories/:id", ctrl.UpdateCategory)
	admin.POST("/agencies", ctrl.CreateAgency)
	admin.PUT("/agencies/:id", ctrl.UpdateAgency)
	admin.GET("/admin/officers", ctrl.GetOfficers)
	admin.POST("/admin/officers", ctrl.CreateOfficer)
}
