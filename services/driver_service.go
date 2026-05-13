package services

import (
	"vehicle-dispatch/config"
	"vehicle-dispatch/models"

	"github.com/google/uuid"
)

type DriverService struct{}

func NewDriverService() *DriverService {
	return &DriverService{}
}

func (s *DriverService) Create(driver *models.Driver) error {
	return config.DB.Create(driver).Error
}

func (s *DriverService) GetByID(id uuid.UUID) (*models.Driver, error) {
	var driver models.Driver
	err := config.DB.First(&driver, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &driver, nil
}

func (s *DriverService) GetByPhone(phone string) (*models.Driver, error) {
	var driver models.Driver
	err := config.DB.First(&driver, "phone = ?", phone).Error
	if err != nil {
		return nil, err
	}
	return &driver, nil
}

func (s *DriverService) List(page, pageSize int, status *string) ([]models.Driver, int64, error) {
	var drivers []models.Driver
	var total int64

	query := config.DB.Model(&models.Driver{})

	if status != nil {
		query = query.Where("status = ?", *status)
	}

	query.Count(&total)

	offset := (page - 1) * pageSize
	err := query.Offset(offset).Limit(pageSize).Find(&drivers).Error

	return drivers, total, err
}

func (s *DriverService) Update(id uuid.UUID, updates map[string]interface{}) error {
	return config.DB.Model(&models.Driver{}).Where("id = ?", id).Updates(updates).Error
}

func (s *DriverService) Delete(id uuid.UUID) error {
	return config.DB.Delete(&models.Driver{}, "id = ?", id).Error
}

func (s *DriverService) CheckQualification(id uuid.UUID) (bool, string) {
	var driver models.Driver
	err := config.DB.First(&driver, "id = ?", id).Error
	if err != nil {
		return false, "驾驶员不存在"
	}

	if driver.Status != "active" {
		return false, "驾驶员状态非激活"
	}

	if !driver.Qualification {
		if driver.QualificationReason != "" {
			return false, driver.QualificationReason
		}
		return false, "驾驶员资质未审核通过"
	}

	if !driver.DepositPaid {
		return false, "驾驶员押金未缴纳"
	}

	return true, ""
}
