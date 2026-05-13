package handlers

import (
	"net/http"
	"strconv"

	"vehicle-dispatch/models"
	"vehicle-dispatch/services"
	"vehicle-dispatch/utils"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type VehicleHandler struct {
	service *services.VehicleService
}

func NewVehicleHandler() *VehicleHandler {
	return &VehicleHandler{
		service: services.NewVehicleService(),
	}
}

func (h *VehicleHandler) Create(c *gin.Context) {
	var vehicle models.Vehicle
	if err := c.ShouldBindJSON(&vehicle); err != nil {
		utils.BadRequest(c, err.Error())
		return
	}

	if err := h.service.Create(&vehicle); err != nil {
		utils.InternalServerError(c, err.Error())
		return
	}

	c.Set("resource_id", vehicle.ID)
	utils.Success(c, vehicle)
}

func (h *VehicleHandler) GetByID(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		utils.BadRequest(c, "invalid vehicle id")
		return
	}

	vehicle, err := h.service.GetByID(id)
	if err != nil {
		utils.NotFound(c, "vehicle not found")
		return
	}

	c.Set("resource_id", vehicle.ID)
	utils.Success(c, vehicle)
}

func (h *VehicleHandler) List(c *gin.Context) {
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

	var status *models.VehicleStatus
	if statusStr := c.Query("status"); statusStr != "" {
		s := models.VehicleStatus(statusStr)
		status = &s
	}

	var vehicleType *models.VehicleType
	if typeStr := c.Query("vehicle_type"); typeStr != "" {
		t := models.VehicleType(typeStr)
		vehicleType = &t
	}

	vehicles, total, err := h.service.List(page, pageSize, status, vehicleType)
	if err != nil {
		utils.InternalServerError(c, err.Error())
		return
	}

	utils.SuccessWithPagination(c, vehicles, page, pageSize, total)
}

func (h *VehicleHandler) Update(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		utils.BadRequest(c, "invalid vehicle id")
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

func (h *VehicleHandler) Delete(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		utils.BadRequest(c, "invalid vehicle id")
		return
	}

	if err := h.service.Delete(id); err != nil {
		utils.InternalServerError(c, err.Error())
		return
	}

	c.Set("resource_id", id)
	utils.Success(c, gin.H{"message": "deleted successfully"})
}

func (h *VehicleHandler) CheckAvailability(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		utils.BadRequest(c, "invalid vehicle id")
		return
	}

	available, err := h.service.CheckAvailability(id)
	if err != nil {
		utils.InternalServerError(c, err.Error())
		return
	}

	c.JSON(http.StatusOK, utils.Response{
		Code:    http.StatusOK,
		Message: "success",
		Data:    gin.H{"available": available},
	})
}
