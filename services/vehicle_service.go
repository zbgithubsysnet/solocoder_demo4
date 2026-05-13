package services

import (
	"vehicle-dispatch/config"
	"vehicle-dispatch/models"

	"github.com/google/uuid"
)

type VehicleService struct{}

func NewVehicleService() *VehicleService {
	return &VehicleService{}
}

func (s *VehicleService) Create(vehicle *models.Vehicle) error {
	return config.DB.Create(vehicle).Error
}

func (s *VehicleService) GetByID(id uuid.UUID) (*models.Vehicle, error) {
	var vehicle models.Vehicle
	err := config.DB.First(&vehicle, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &vehicle, nil
}

func (s *VehicleService) GetByPlateNumber(plateNumber string) (*models.Vehicle, error) {
	var vehicle models.Vehicle
	err := config.DB.First(&vehicle, "plate_number = ?", plateNumber).Error
	if err != nil {
		return nil, err
	}
	return &vehicle, nil
}

func (s *VehicleService) List(page, pageSize int, status *models.VehicleStatus, vehicleType *models.VehicleType) ([]models.Vehicle, int64, error) {
	var vehicles []models.Vehicle
	var total int64

	query := config.DB.Model(&models.Vehicle{})

	if status != nil {
		query = query.Where("status = ?", *status)
	}
	if vehicleType != nil {
		query = query.Where("vehicle_type = ?", *vehicleType)
	}

	query.Count(&total)

	offset := (page - 1) * pageSize
	err := query.Offset(offset).Limit(pageSize).Find(&vehicles).Error

	return vehicles, total, err
}

func (s *VehicleService) Update(id uuid.UUID, updates map[string]interface{}) error {
	return config.DB.Model(&models.Vehicle{}).Where("id = ?", id).Updates(updates).Error
}

func (s *VehicleService) Delete(id uuid.UUID) error {
	return config.DB.Delete(&models.Vehicle{}, "id = ?", id).Error
}

func (s *VehicleService) CheckAvailability(id uuid.UUID, excludeOrderID ...uuid.UUID) (bool, error) {
	var count int64
	query := config.DB.Model(&models.DispatchOrder{}).
		Where("vehicle_id = ? AND status IN ?", id, []models.DispatchStatus{
			models.DispatchStatusPending,
			models.DispatchStatusConfirmed,
			models.DispatchStatusInProgress,
		})

	if len(excludeOrderID) > 0 {
		query = query.Where("id != ?", excludeOrderID[0])
	}

	err := query.Count(&count).Error
	if err != nil {
		return false, err
	}
	return count == 0, nil
}

func (s *VehicleService) UpdateStatus(id uuid.UUID, status models.VehicleStatus) error {
	return config.DB.Model(&models.Vehicle{}).
		Where("id = ?", id).
		Update("status", status).Error
}

func (s *VehicleService) UpdateMileage(id uuid.UUID, mileage float64) error {
	return config.DB.Model(&models.Vehicle{}).
		Where("id = ?", id).
		Update("current_mileage", mileage).Error
}
