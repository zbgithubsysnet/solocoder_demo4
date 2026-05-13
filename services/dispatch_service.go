package services

import (
	"errors"
	"fmt"
	"math"
	"time"

	"vehicle-dispatch/config"
	"vehicle-dispatch/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type DispatchService struct {
	vehicleService *VehicleService
	driverService  *DriverService
}

func NewDispatchService() *DispatchService {
	return &DispatchService{
		vehicleService: NewVehicleService(),
		driverService:  NewDriverService(),
	}
}

func generateOrderNo() string {
	return fmt.Sprintf("DO%s", time.Now().Format("20060102150405"))
}

func (s *DispatchService) Create(order *models.DispatchOrder) error {
	order.OrderNo = generateOrderNo()
	order.Status = models.DispatchStatusDraft
	return config.DB.Create(order).Error
}

func (s *DispatchService) GetByID(id uuid.UUID) (*models.DispatchOrder, error) {
	var order models.DispatchOrder
	err := config.DB.Preload("Vehicle").Preload("Driver").First(&order, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &order, nil
}

func (s *DispatchService) GetByOrderNo(orderNo string) (*models.DispatchOrder, error) {
	var order models.DispatchOrder
	err := config.DB.Preload("Vehicle").Preload("Driver").First(&order, "order_no = ?", orderNo).Error
	if err != nil {
		return nil, err
	}
	return &order, nil
}

func (s *DispatchService) List(page, pageSize int, status *models.DispatchStatus, vehicleID, driverID *uuid.UUID) ([]models.DispatchOrder, int64, error) {
	var orders []models.DispatchOrder
	var total int64

	query := config.DB.Model(&models.DispatchOrder{})

	if status != nil {
		query = query.Where("status = ?", *status)
	}
	if vehicleID != nil {
		query = query.Where("vehicle_id = ?", *vehicleID)
	}
	if driverID != nil {
		query = query.Where("driver_id = ?", *driverID)
	}

	query.Count(&total)

	offset := (page - 1) * pageSize
	err := query.Preload("Vehicle").Preload("Driver").
		Offset(offset).Limit(pageSize).
		Order("created_at DESC").
		Find(&orders).Error

	return orders, total, err
}

func (s *DispatchService) ValidateDispatch(orderID uuid.UUID) error {
	order, err := s.GetByID(orderID)
	if err != nil {
		return err
	}

	if order.Status != models.DispatchStatusConfirmed {
		if order.Status == models.DispatchStatusDraft {
			return errors.New("调度单未确认，请先确认调度单")
		}
		return errors.New("调度单不是已确认状态，无法出车")
	}

	available, err := s.vehicleService.CheckAvailability(order.VehicleID, order.ID)
	if err != nil {
		return err
	}
	if !available {
		return errors.New("该车辆已被其他调度单占用")
	}

	qualified, msg := s.driverService.CheckQualification(order.DriverID)
	if !qualified {
		return errors.New(msg)
	}

	vehicle, err := s.vehicleService.GetByID(order.VehicleID)
	if err != nil {
		return err
	}

	if vehicle.Status != models.VehicleStatusAvailable && vehicle.Status != models.VehicleStatusReserved {
		return errors.New("车辆状态不可用")
	}

	return nil
}

func (s *DispatchService) ConfirmDispatch(orderID uuid.UUID) (*models.DispatchOrder, error) {
	order, err := s.GetByID(orderID)
	if err != nil {
		return nil, err
	}

	if order.Status != models.DispatchStatusDraft {
		return nil, errors.New("只能确认草稿状态的调度单")
	}

	err = config.DB.Transaction(func(tx *gorm.DB) error {
		order.Status = models.DispatchStatusConfirmed
		if err := tx.Save(order).Error; err != nil {
			return err
		}

		return tx.Model(&models.Vehicle{}).
			Where("id = ?", order.VehicleID).
			Update("status", models.VehicleStatusReserved).Error
	})

	if err != nil {
		return nil, err
	}

	return order, nil
}

func (s *DispatchService) DispatchVehicle(orderID uuid.UUID, startMileage float64, operatorName string) (*models.DispatchOrder, error) {
	if err := s.ValidateDispatch(orderID); err != nil {
		return nil, err
	}

	order, err := s.GetByID(orderID)
	if err != nil {
		return nil, err
	}

	now := time.Now()

	err = config.DB.Transaction(func(tx *gorm.DB) error {
		order.Status = models.DispatchStatusInProgress
		order.ActualStartTime = &now
		order.StartMileage = startMileage
		order.OperatorName = operatorName
		if err := tx.Save(order).Error; err != nil {
			return err
		}

		usageRecord := &models.UsageRecord{
			DispatchOrderID: order.ID,
			VehicleID:       order.VehicleID,
			DriverID:        order.DriverID,
			RecordTime:      now,
			Location:        order.StartLocation,
			Mileage:         startMileage,
			RecordType:      "dispatch",
			Description:     "车辆调度出车",
		}
		if err := tx.Create(usageRecord).Error; err != nil {
			return err
		}

		if err := tx.Model(&models.Vehicle{}).
			Where("id = ?", order.VehicleID).
			Updates(map[string]interface{}{
				"status":          models.VehicleStatusInUse,
				"current_mileage": startMileage,
			}).Error; err != nil {
			return err
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	return order, nil
}

func (s *DispatchService) ReturnVehicle(orderID uuid.UUID, endMileage float64, operatorName string) (*models.DispatchOrder, *models.ReturnInspection, error) {
	order, err := s.GetByID(orderID)
	if err != nil {
		return nil, nil, err
	}

	if order.Status != models.DispatchStatusInProgress {
		return nil, nil, errors.New("调度单未在使用中，无法归还")
	}

	now := time.Now()

	var inspection *models.ReturnInspection
	var overtimeFee, overMileageFee float64

	err = config.DB.Transaction(func(tx *gorm.DB) error {
		order.Status = models.DispatchStatusCompleted
		order.ActualEndTime = &now
		order.EndMileage = endMileage

		if order.EndTime.Before(now) {
			overHours := now.Sub(order.EndTime).Hours()
			overtimeFee = math.Ceil(overHours) * order.Vehicle.HourlyRate
			order.OvertimeFee = overtimeFee
		}

		actualMileage := endMileage - order.StartMileage
		maxMileage := order.Vehicle.MaxDailyMileage * order.EndTime.Sub(order.StartTime).Hours() / 24
		if actualMileage > maxMileage && maxMileage > 0 {
			overMileage := actualMileage - maxMileage
			overMileageFee = overMileage * order.Vehicle.OverMileageFee
			order.OverMileageFee = overMileageFee
		}

		baseDays := math.Ceil(order.EndTime.Sub(order.StartTime).Hours() / 24)
		if baseDays < 1 {
			baseDays = 1
		}
		baseAmount := baseDays * order.Vehicle.DailyRate
		order.TotalAmount = baseAmount + overtimeFee + overMileageFee

		inspection = &models.ReturnInspection{
			DispatchOrderID:  order.ID,
			VehicleID:        order.VehicleID,
			DriverID:         order.DriverID,
			InspectionTime:   now,
			InspectorName:    operatorName,
			InspectionStatus: models.InspectionStatusPending,
			EndMileage:       endMileage,
			HasDamage:        false,
			HasViolation:     false,
		}
		if err := tx.Create(inspection).Error; err != nil {
			return err
		}

		usageRecord := &models.UsageRecord{
			DispatchOrderID: order.ID,
			VehicleID:       order.VehicleID,
			DriverID:        order.DriverID,
			RecordTime:      now,
			Location:        order.EndLocation,
			Mileage:         endMileage,
			RecordType:      "return",
			Description:     "车辆归还",
		}
		if err := tx.Create(usageRecord).Error; err != nil {
			return err
		}

		if err := tx.Save(order).Error; err != nil {
			return err
		}

		return tx.Model(&models.Vehicle{}).
			Where("id = ?", order.VehicleID).
			Updates(map[string]interface{}{
				"status":          models.VehicleStatusAvailable,
				"current_mileage": endMileage,
			}).Error
	})

	if err != nil {
		return nil, nil, err
	}

	return order, inspection, nil
}

func (s *DispatchService) Update(id uuid.UUID, updates map[string]interface{}) error {
	return config.DB.Model(&models.DispatchOrder{}).Where("id = ?", id).Updates(updates).Error
}

func (s *DispatchService) Cancel(id uuid.UUID, reason string) error {
	var order models.DispatchOrder
	if err := config.DB.First(&order, "id = ?", id).Error; err != nil {
		return err
	}

	if order.Status != models.DispatchStatusDraft && order.Status != models.DispatchStatusPending && order.Status != models.DispatchStatusConfirmed {
		return errors.New("只能取消草稿、待确认或已确认状态的调度单")
	}

	return config.DB.Transaction(func(tx *gorm.DB) error {
		order.Status = models.DispatchStatusCancelled
		if reason != "" {
			order.Remarks = reason
		}
		if err := tx.Save(&order).Error; err != nil {
			return err
		}

		return tx.Model(&models.Vehicle{}).
			Where("id = ?", order.VehicleID).
			Where("status IN ?", []models.VehicleStatus{models.VehicleStatusReserved, models.VehicleStatusInUse}).
			Update("status", models.VehicleStatusAvailable).Error
	})
}
