package handlers

import (
	"strconv"

	"vehicle-dispatch/models"
	"vehicle-dispatch/services"
	"vehicle-dispatch/utils"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type DriverHandler struct {
	service *services.DriverService
}

func NewDriverHandler() *DriverHandler {
	return &DriverHandler{
		service: services.NewDriverService(),
	}
}

func (h *DriverHandler) Create(c *gin.Context) {
	var driver models.Driver
	if err := c.ShouldBindJSON(&driver); err != nil {
		utils.BadRequest(c, err.Error())
		return
	}

	if err := h.service.Create(&driver); err != nil {
		utils.InternalServerError(c, err.Error())
		return
	}

	c.Set("resource_id", driver.ID)
	utils.Success(c, driver)
}

func (h *DriverHandler) GetByID(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		utils.BadRequest(c, "invalid driver id")
		return
	}

	driver, err := h.service.GetByID(id)
	if err != nil {
		utils.NotFound(c, "driver not found")
		return
	}

	c.Set("resource_id", driver.ID)
	utils.Success(c, driver)
}

func (h *DriverHandler) List(c *gin.Context) {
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

	var status *string
	if statusStr := c.Query("status"); statusStr != "" {
		status = &statusStr
	}

	drivers, total, err := h.service.List(page, pageSize, status)
	if err != nil {
		utils.InternalServerError(c, err.Error())
		return
	}

	utils.SuccessWithPagination(c, drivers, page, pageSize, total)
}

func (h *DriverHandler) Update(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		utils.BadRequest(c, "invalid driver id")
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

func (h *DriverHandler) Delete(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		utils.BadRequest(c, "invalid driver id")
		return
	}

	if err := h.service.Delete(id); err != nil {
		utils.InternalServerError(c, err.Error())
		return
	}

	c.Set("resource_id", id)
	utils.Success(c, gin.H{"message": "deleted successfully"})
}

func (h *DriverHandler) CheckQualification(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		utils.BadRequest(c, "invalid driver id")
		return
	}

	qualified, msg := h.service.CheckQualification(id)
	utils.Success(c, gin.H{
		"qualified": qualified,
		"message":   msg,
	})
}
