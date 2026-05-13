package handlers

import (
	"strconv"

	"vehicle-dispatch/models"
	"vehicle-dispatch/services"
	"vehicle-dispatch/utils"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type InspectionHandler struct {
	service *services.InspectionService
}

func NewInspectionHandler() *InspectionHandler {
	return &InspectionHandler{
		service: services.NewInspectionService(),
	}
}

func (h *InspectionHandler) GetByDispatchID(c *gin.Context) {
	dispatchIDStr := c.Param("dispatch_id")
	dispatchID, err := uuid.Parse(dispatchIDStr)
	if err != nil {
		utils.BadRequest(c, "invalid dispatch order id")
		return
	}

	inspection, err := h.service.GetByDispatchID(dispatchID)
	if err != nil {
		utils.NotFound(c, "inspection not found")
		return
	}

	c.Set("resource_id", inspection.ID)
	utils.Success(c, inspection)
}

func (h *InspectionHandler) List(c *gin.Context) {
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

	var status *models.InspectionStatus
	if statusStr := c.Query("status"); statusStr != "" {
		s := models.InspectionStatus(statusStr)
		status = &s
	}

	inspections, total, err := h.service.List(page, pageSize, status)
	if err != nil {
		utils.InternalServerError(c, err.Error())
		return
	}

	utils.SuccessWithPagination(c, inspections, page, pageSize, total)
}

func (h *InspectionHandler) Submit(c *gin.Context) {
	dispatchIDStr := c.Param("dispatch_id")
	dispatchID, err := uuid.Parse(dispatchIDStr)
	if err != nil {
		utils.BadRequest(c, "invalid dispatch order id")
		return
	}

	var req services.SubmitInspectionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, err.Error())
		return
	}

	inspection, err := h.service.SubmitInspection(dispatchID, req)
	if err != nil {
		utils.BadRequest(c, err.Error())
		return
	}

	c.Set("resource_id", inspection.ID)
	utils.Success(c, inspection)
}
