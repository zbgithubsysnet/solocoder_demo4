package router

import (
	"vehicle-dispatch/handlers"
	"vehicle-dispatch/middleware"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func SetupRouter() *gin.Engine {
	r := gin.Default()

	r.Static("/web", "./web")

	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"*"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"*"},
		ExposeHeaders:    []string{"Content-Length", "X-Request-ID"},
		AllowCredentials: true,
	}))

	r.Use(middleware.AuditMiddleware())

	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	r.GET("/", func(c *gin.Context) {
		c.Redirect(302, "/web/index.html")
	})

	api := r.Group("/api/v1")
	{
		vehicleHandler := handlers.NewVehicleHandler()
		driverHandler := handlers.NewDriverHandler()
		dispatchHandler := handlers.NewDispatchHandler()
		inspectionHandler := handlers.NewInspectionHandler()
		compensationHandler := handlers.NewCompensationHandler()
		queryHandler := handlers.NewQueryHandler()

		vehicles := api.Group("/vehicles")
		{
			vehicles.GET("", vehicleHandler.List)
			vehicles.POST("", vehicleHandler.Create)
			vehicles.GET("/:id", vehicleHandler.GetByID)
			vehicles.PUT("/:id", vehicleHandler.Update)
			vehicles.DELETE("/:id", vehicleHandler.Delete)
			vehicles.GET("/:id/availability", vehicleHandler.CheckAvailability)
		}

		drivers := api.Group("/drivers")
		{
			drivers.GET("", driverHandler.List)
			drivers.POST("", driverHandler.Create)
			drivers.GET("/:id", driverHandler.GetByID)
			drivers.PUT("/:id", driverHandler.Update)
			drivers.DELETE("/:id", driverHandler.Delete)
			drivers.GET("/:id/qualification", driverHandler.CheckQualification)
		}

		dispatchOrders := api.Group("/dispatch-orders")
		{
			dispatchOrders.GET("", dispatchHandler.List)
			dispatchOrders.POST("", dispatchHandler.Create)
			dispatchOrders.GET("/:id", dispatchHandler.GetByID)
			dispatchOrders.PUT("/:id", dispatchHandler.Update)
			dispatchOrders.POST("/:id/confirm", dispatchHandler.Confirm)
			dispatchOrders.POST("/:id/dispatch", dispatchHandler.DispatchVehicle)
			dispatchOrders.POST("/:id/return", dispatchHandler.ReturnVehicle)
			dispatchOrders.POST("/:id/cancel", dispatchHandler.Cancel)
			dispatchOrders.GET("/:id/validate", dispatchHandler.Validate)
		}

		inspections := api.Group("/inspections")
		{
			inspections.GET("", inspectionHandler.List)
			inspections.GET("/dispatch/:dispatch_id", inspectionHandler.GetByDispatchID)
			inspections.POST("/dispatch/:dispatch_id/submit", inspectionHandler.Submit)
		}

		compensations := api.Group("/compensations")
		{
			compensations.GET("", compensationHandler.List)
			compensations.GET("/:id", compensationHandler.GetByID)
			compensations.POST("/:id/pay", compensationHandler.Pay)
			compensations.POST("/:id/waive", compensationHandler.Waive)
			compensations.GET("/dispatch/:dispatch_id", compensationHandler.GetByDispatchID)
		}

		usageRecords := api.Group("/usage-records")
		{
			usageRecords.GET("", queryHandler.ListUsageRecords)
		}

		api.GET("/overdue-query", queryHandler.QueryOverdueOrders)
		api.GET("/overmileage-query", queryHandler.QueryOverMileageOrders)

		auditLogs := api.Group("/audit-logs")
		{
			auditLogs.GET("", queryHandler.ListAuditLogs)
			auditLogs.GET("/:id", queryHandler.GetAuditLogByID)
		}
	}

	return r
}
