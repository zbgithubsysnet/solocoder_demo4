package handlers

import (
	"strconv"

	"vehicle-dispatch/models"
	"vehicle-dispatch/services"
	"vehicle-dispatch/utils"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type DispatchHandler struct {
	service *services.DispatchService
}

func NewDispatchHandler() *DispatchHandler {
	return &DispatchHandler{
		service: services.NewDispatchService(),
	}
}

func (h *DispatchHandler) Create(c *gin.Context) {
	var order models.DispatchOrder
	if err := c.ShouldBindJSON(&order); err != nil {
		utils.BadRequest(c, err.Error())
		return
	}

	if err := h.service.Create(&order); err != nil {
		utils.InternalServerError(c, err.Error())
		return
	}

	c.Set("resource_id", order.ID)
	utils.Success(c, order)
}

func (h *DispatchHandler) GetByID(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		utils.BadRequest(c, "invalid dispatch order id")
		return
	}

	order, err := h.service.GetByID(id)
	if err != nil {
		utils.NotFound(c, "dispatch order not found")
		return
	}

	c.Set("resource_id", order.ID)
	utils.Success(c, order)
}

func (h *DispatchHandler) List(c *gin.Context) {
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

	var status *models.DispatchStatus
	if statusStr := c.Query("status"); statusStr != "" {
		s := models.DispatchStatus(statusStr)
		status = &s
	}

	var vehicleID *uuid.UUID
	if vehicleIDStr := c.Query("vehicle_id"); vehicleIDStr != "" {
		if vid, err := uuid.Parse(vehicleIDStr); err == nil {
			vehicleID = &vid
		}
	}

	var driverID *uuid.UUID
	if driverIDStr := c.Query("driver_id"); driverIDStr != "" {
		if did, err := uuid.Parse(driverIDStr); err == nil {
			driverID = &did
		}
	}

	orders, total, err := h.service.List(page, pageSize, status, vehicleID, driverID)
	if err != nil {
		utils.InternalServerError(c, err.Error())
		return
	}

	utils.SuccessWithPagination(c, orders, page, pageSize, total)
}

func (h *DispatchHandler) Update(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		utils.BadRequest(c, "invalid dispatch order id")
		return
	}

	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		utils.BadRequest(c, err.Error())
		return
	}

	if err := h.service.Update(id, updates); err != nil {
		utils.InternalServerError(c, err.Error())
		return
	}

	c.Set("resource_id", id)
	utils.Success(c, gin.H{"message": "updated successfully"})
}

func (h *DispatchHandler) Confirm(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		utils.BadRequest(c, "invalid dispatch order id")
		return
	}

	order, err := h.service.ConfirmDispatch(id)
	if err != nil {
		utils.BadRequest(c, err.Error())
		return
	}

	c.Set("resource_id", order.ID)
	utils.Success(c, order)
}

func (h *DispatchHandler) DispatchVehicle(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		utils.BadRequest(c, "invalid dispatch order id")
		return
	}

	var req struct {
		StartMileage float64 `json:"start_mileage" binding:"required"`
		OperatorName string  `json:"operator_name" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, err.Error())
		return
	}

	order, err := h.service.DispatchVehicle(id, req.StartMileage, req.OperatorName)
	if err != nil {
		utils.BadRequest(c, err.Error())
		return
	}

	c.Set("resource_id", order.ID)
	utils.Success(c, order)
}

func (h *DispatchHandler) ReturnVehicle(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		utils.BadRequest(c, "invalid dispatch order id")
		return
	}

	var req struct {
		EndMileage   float64 `json:"end_mileage" binding:"required"`
		OperatorName string  `json:"operator_name" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, err.Error())
		return
	}

	order, inspection, err := h.service.ReturnVehicle(id, req.EndMileage, req.OperatorName)
	if err != nil {
		utils.BadRequest(c, err.Error())
		return
	}

	c.Set("resource_id", order.ID)
	utils.Success(c, gin.H{
		"order":      order,
		"inspection": inspection,
	})
}

func (h *DispatchHandler) Cancel(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		utils.BadRequest(c, "invalid dispatch order id")
		return
	}

	var req struct {
		Reason string `json:"reason"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		req.Reason = ""
	}

	if err := h.service.Cancel(id, req.Reason); err != nil {
		utils.BadRequest(c, err.Error())
		return
	}

	c.Set("resource_id", id)
	utils.Success(c, gin.H{"message": "cancelled successfully"})
}

func (h *DispatchHandler) Validate(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		utils.BadRequest(c, "invalid dispatch order id")
		return
	}

	err = h.service.ValidateDispatch(id)
	if err != nil {
		utils.BadRequest(c, err.Error())
		return
	}

	utils.Success(c, gin.H{"valid": true})
}
