package handlers

import (
	"strconv"

	"vehicle-dispatch/models"
	"vehicle-dispatch/services"
	"vehicle-dispatch/utils"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type CompensationHandler struct {
	service *services.CompensationService
}

func NewCompensationHandler() *CompensationHandler {
	return &CompensationHandler{
		service: services.NewCompensationService(),
	}
}

func (h *CompensationHandler) GetByID(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		utils.BadRequest(c, "invalid compensation id")
		return
	}

	record, err := h.service.GetByID(id)
	if err != nil {
		utils.NotFound(c, "compensation not found")
		return
	}

	c.Set("resource_id", record.ID)
	utils.Success(c, record)
}

func (h *CompensationHandler) List(c *gin.Context) {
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

	var status *models.CompensationStatus
	if statusStr := c.Query("status"); statusStr != "" {
		s := models.CompensationStatus(statusStr)
		status = &s
	}

	var driverID *uuid.UUID
	if driverIDStr := c.Query("driver_id"); driverIDStr != "" {
		if did, err := uuid.Parse(driverIDStr); err == nil {
			driverID = &did
		}
	}

	records, total, err := h.service.List(page, pageSize, status, driverID)
	if err != nil {
		utils.InternalServerError(c, err.Error())
		return
	}

	utils.SuccessWithPagination(c, records, page, pageSize, total)
}

func (h *CompensationHandler) Pay(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		utils.BadRequest(c, "invalid compensation id")
		return
	}

	var req struct {
		PaymentMethod string `json:"payment_method" binding:"required"`
		TransactionNo string `json:"transaction_no"`
		ProcessedBy   string `json:"processed_by" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, err.Error())
		return
	}

	record, err := h.service.Pay(id, req.PaymentMethod, req.TransactionNo, req.ProcessedBy)
	if err != nil {
		utils.BadRequest(c, err.Error())
		return
	}

	c.Set("resource_id", record.ID)
	utils.Success(c, record)
}

func (h *CompensationHandler) Waive(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		utils.BadRequest(c, "invalid compensation id")
		return
	}

	var req struct {
		Remarks     string `json:"remarks"`
		ProcessedBy string `json:"processed_by" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, err.Error())
		return
	}

	record, err := h.service.Waive(id, req.Remarks, req.ProcessedBy)
	if err != nil {
		utils.BadRequest(c, err.Error())
		return
	}

	c.Set("resource_id", record.ID)
	utils.Success(c, record)
}

func (h *CompensationHandler) GetByDispatchID(c *gin.Context) {
	dispatchIDStr := c.Param("dispatch_id")
	dispatchID, err := uuid.Parse(dispatchIDStr)
	if err != nil {
		utils.BadRequest(c, "invalid dispatch order id")
		return
	}

	records, err := h.service.GetByDispatchID(dispatchID)
	if err != nil {
		utils.InternalServerError(c, err.Error())
		return
	}

	utils.Success(c, records)
}
