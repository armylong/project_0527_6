package routes

import (
	"github.com/gin-gonic/gin"

	"table-asset-coverage/src/database"
	"table-asset-coverage/src/handlers"
	"table-asset-coverage/src/repositories"
	"table-asset-coverage/src/services"
)

func SetupRouter() *gin.Engine {
	router := gin.Default()

	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	db := database.GetDB()

	tableAssetRepo := repositories.NewTableAssetRepository(db)
	ownerShiftRepo := repositories.NewOwnerShiftRepository(db)
	leaveRecordRepo := repositories.NewLeaveRecordRepository(db)
	impactSubscriberRepo := repositories.NewImpactSubscriberRepository(db)
	coverageSnapshotRepo := repositories.NewCoverageSnapshotRepository(db)
	shiftAuditLogRepo := repositories.NewShiftAuditLogRepository(db)
	weeklyReportRepo := repositories.NewWeeklyReportRepository(db)
	employeeLoadRepo := repositories.NewEmployeeLoadRepository(db)

	coverageService := services.NewCoverageService(
		tableAssetRepo,
		ownerShiftRepo,
		leaveRecordRepo,
		impactSubscriberRepo,
		coverageSnapshotRepo,
		employeeLoadRepo,
	)

	tableAssetService := services.NewTableAssetService(tableAssetRepo)
	ownerShiftService := services.NewOwnerShiftService(ownerShiftRepo, tableAssetRepo, shiftAuditLogRepo, coverageService)
	leaveRecordService := services.NewLeaveRecordService(leaveRecordRepo)
	impactSubscriberService := services.NewImpactSubscriberService(impactSubscriberRepo)
	weeklyReportService := services.NewWeeklyReportService(weeklyReportRepo, coverageService, ownerShiftRepo, leaveRecordRepo, employeeLoadRepo)
	auditService := services.NewAuditService(shiftAuditLogRepo, ownerShiftRepo)
	employeeLoadService := services.NewEmployeeLoadService(employeeLoadRepo, ownerShiftRepo)

	tableAssetHandler := handlers.NewTableAssetHandler(tableAssetService)
	ownerShiftHandler := handlers.NewOwnerShiftHandler(ownerShiftService)
	leaveRecordHandler := handlers.NewLeaveRecordHandler(leaveRecordService)
	impactSubscriberHandler := handlers.NewImpactSubscriberHandler(impactSubscriberService)
	coverageHandler := handlers.NewCoverageHandler(coverageService)
	weeklyReportHandler := handlers.NewWeeklyReportHandler(weeklyReportService)
	auditHandler := handlers.NewAuditHandler(auditService)
	employeeLoadHandler := handlers.NewEmployeeLoadHandler(employeeLoadService)

	api := router.Group("/api/v1")
	{
		assets := api.Group("/assets")
		{
			assets.POST("", tableAssetHandler.Create)
			assets.GET("", tableAssetHandler.List)
			assets.GET("/critical", tableAssetHandler.GetCritical)
			assets.GET("/:id", tableAssetHandler.GetByID)
			assets.PUT("/:id", tableAssetHandler.Update)
			assets.DELETE("/:id", tableAssetHandler.Delete)
		}

		shifts := api.Group("/shifts")
		{
			shifts.POST("", ownerShiftHandler.Create)
			shifts.POST("/import", ownerShiftHandler.Import)
			shifts.GET("", ownerShiftHandler.List)
			shifts.GET("/:id", ownerShiftHandler.GetByID)
			shifts.PUT("/:id", ownerShiftHandler.Update)
			shifts.POST("/:id/confirm", ownerShiftHandler.Confirm)
			shifts.POST("/:id/cancel", ownerShiftHandler.Cancel)
			shifts.DELETE("/:id", ownerShiftHandler.Delete)
		}

		leaves := api.Group("/leaves")
		{
			leaves.POST("", leaveRecordHandler.Create)
			leaves.GET("", leaveRecordHandler.List)
			leaves.GET("/:id", leaveRecordHandler.GetByID)
			leaves.PUT("/:id", leaveRecordHandler.Update)
			leaves.POST("/:id/approve", leaveRecordHandler.Approve)
			leaves.POST("/:id/reject", leaveRecordHandler.Reject)
			leaves.DELETE("/:id", leaveRecordHandler.Delete)
		}

		subscribers := api.Group("/subscribers")
		{
			subscribers.POST("", impactSubscriberHandler.Create)
			subscribers.GET("", impactSubscriberHandler.List)
			subscribers.GET("/:id", impactSubscriberHandler.GetByID)
			subscribers.PUT("/:id", impactSubscriberHandler.Update)
			subscribers.DELETE("/:id", impactSubscriberHandler.Delete)
			subscribers.GET("/asset/:assetFullName", impactSubscriberHandler.GetByAsset)
		}

		coverage := api.Group("/coverage")
		{
			coverage.POST("/calculate", coverageHandler.Calculate)
			coverage.GET("/week/:weekNo", coverageHandler.GetByWeek)
			coverage.GET("/risk/:weekNo", coverageHandler.GetRisk)
			coverage.GET("/latest", coverageHandler.GetLatest)
			coverage.GET("", coverageHandler.List)
			coverage.GET("/impacts", coverageHandler.GetSubscriberImpacts)
			coverage.GET("/overload/:weekNo", coverageHandler.GetOverloadWarnings)
			coverage.GET("/loads/:weekNo", coverageHandler.GetEmployeeLoads)
			coverage.GET("/export/:weekNo", coverageHandler.ExportReport)
		}

		reports := api.Group("/reports")
		{
			reports.POST("/generate", weeklyReportHandler.Generate)
			reports.GET("/week/:weekNo", weeklyReportHandler.GetByWeek)
			reports.GET("/week/:weekNo/summary", weeklyReportHandler.GetSummary)
			reports.GET("/:id", weeklyReportHandler.GetByID)
			reports.GET("", weeklyReportHandler.List)
			reports.DELETE("/:id", weeklyReportHandler.Delete)
			reports.POST("/archive/:weekNo", weeklyReportHandler.Archive)
		}

		audit := api.Group("/audit")
		{
			audit.GET("", auditHandler.List)
			audit.GET("/:id", auditHandler.GetByID)
			audit.GET("/shift/:shiftId", auditHandler.GetByShiftID)
			audit.GET("/history/:shiftId", auditHandler.GetShiftHistory)
		}

		loads := api.Group("/loads")
		{
			loads.GET("", employeeLoadHandler.ListWithPage)
			loads.GET("/overload/:weekNo", employeeLoadHandler.GetOverloaded)
			loads.GET("/week/:weekNo", employeeLoadHandler.GetByWeek)
			loads.GET("/check/:employeeNo/:weekNo", employeeLoadHandler.CheckOverload)
			loads.GET("/:employeeNo/:weekNo", employeeLoadHandler.GetByEmployeeAndWeek)
		}
	}

	return router
}
