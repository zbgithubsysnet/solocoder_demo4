package handlers

import (
	"strconv"
	"time"

	"vehicle-dispatch/services"
	"vehicle-dispatch/utils"

	"github.com/gin-gonic/gin"
)

type QueryHandler struct {
	queryService *services.QueryService
	usageService *services.UsageRecordService
	auditService *services.AuditLogService
}

func NewQueryHandler() *QueryHandler {
	return &QueryHandler{
		queryService: services.NewQueryService(),
		usageService: services.NewUsageRecordService(),
		auditService: services.NewAuditLogService(),
	}
}

func (h *QueryHandler) QueryOverdueOrders(c *gin.Context) {
	results, err := h.queryService.QueryOverdueOrders()
	if err != nil {
		utils.InternalServerError(c, err.Error())
		return
	}

	utils.Success(c, results)
}

func (h *QueryHandler) QueryOverMileageOrders(c *gin.Context) {
	results, err := h.queryService.QueryOverMileageOrders()
	if err != nil {
		utils.InternalServerError(c, err.Error())
		return
	}

	utils.Success(c, results)
}

func (h *QueryHandler) ListUsageRecords(c *gin.Context) {
	page := 1
	pageSize := 10

	if pageStr := c.Query("page"); pageStr != "" {
		if p, err := strconv.Atoi(pageStr); err == nil && p > 0 {
			page = p
		}
	}
	if pageSizeStr := c.Query("page_size"); pageSizeStr != "" {
		if ps, err := strconv.Atoi(pageSizeStr); err == nil && ps > 0 {
			pageSize = ps
		}
	}

	var dispatchID *string
	if dispatchIDStr := c.Query("dispatch_order_id"); dispatchIDStr != "" {
		dispatchID = &dispatchIDStr
	}

	var vehicleID *string
	if vehicleIDStr := c.Query("vehicle_id"); vehicleIDStr != "" {
		vehicleID = &vehicleIDStr
	}

	var driverID *string
	if driverIDStr := c.Query("driver_id"); driverIDStr != "" {
		driverID = &driverIDStr
	}

	records, total, err := h.usageService.List(page, pageSize, dispatchID, vehicleID, driverID)
	if err != nil {
		utils.InternalServerError(c, err.Error())
		return
	}

	utils.SuccessWithPagination(c, records, page, pageSize, total)
}

func (h *QueryHandler) ListAuditLogs(c *gin.Context) {
	page := 1
	pageSize := 10

	if pageStr := c.Query("page"); pageStr != "" {
		if p, err := strconv.Atoi(pageStr); err == nil && p > 0 {
			page = p
		}
	}
	if pageSizeStr := c.Query("page_size"); pageSizeStr != "" {
		if ps, err := strconv.Atoi(pageSizeStr); err == nil && ps > 0 {
			pageSize = ps
		}
	}

	var module *string
	if moduleStr := c.Query("module"); moduleStr != "" {
		module = &moduleStr
	}

	var action *string
	if actionStr := c.Query("action"); actionStr != "" {
		action = &actionStr
	}

	var userID *string
	if userIDStr := c.Query("user_id"); userIDStr != "" {
		userID = &userIDStr
	}

	var startTime *time.Time
	if startTimeStr := c.Query("start_time"); startTimeStr != "" {
		if t, err := time.Parse(time.RFC3339, startTimeStr); err == nil {
			startTime = &t
		}
	}

	var endTime *time.Time
	if endTimeStr := c.Query("end_time"); endTimeStr != "" {
		if t, err := time.Parse(time.RFC3339, endTimeStr); err == nil {
			endTime = &t
		}
	}

	logs, total, err := h.auditService.List(page, pageSize, module, action, userID, startTime, endTime)
	if err != nil {
		utils.InternalServerError(c, err.Error())
		return
	}

	utils.SuccessWithPagination(c, logs, page, pageSize, total)
}

func (h *QueryHandler) GetAuditLogByID(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		utils.BadRequest(c, "invalid audit log id")
		return
	}

	log, err := h.auditService.GetByID(uint(id))
	if err != nil {
		utils.NotFound(c, "audit log not found")
		return
	}

	utils.Success(c, log)
}
