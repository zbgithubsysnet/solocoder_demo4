package services

import (
	"time"

	"vehicle-dispatch/config"
	"vehicle-dispatch/models"
)

type QueryService struct{}

func NewQueryService() *QueryService {
	return &QueryService{}
}

type OverdueOrderResult struct {
	DispatchOrder  models.DispatchOrder `json:"dispatch_order"`
	OverdueHours   float64              `json:"overdue_hours"`
	OverdueMinutes float64              `json:"overdue_minutes"`
}

func (s *QueryService) QueryOverdueOrders() ([]OverdueOrderResult, error) {
	var orders []models.DispatchOrder
	now := time.Now()

	err := config.DB.Preload("Vehicle").Preload("Driver").
		Where("status = ? AND end_time < ?", models.DispatchStatusInProgress, now).
		Order("end_time ASC").
		Find(&orders).Error

	if err != nil {
		return nil, err
	}

	var results []OverdueOrderResult
	for _, order := range orders {
		overdueDuration := now.Sub(order.EndTime)
		results = append(results, OverdueOrderResult{
			DispatchOrder:  order,
			OverdueHours:   overdueDuration.Hours(),
			OverdueMinutes: overdueDuration.Minutes(),
		})
	}

	return results, nil
}

type OverMileageResult struct {
	DispatchOrder     models.DispatchOrder `json:"dispatch_order"`
	ActualMileage     float64              `json:"actual_mileage"`
	AllowedMileage    float64              `json:"allowed_mileage"`
	OverMileage       float64              `json:"over_mileage"`
	OverMileageFee    float64              `json:"over_mileage_fee"`
}

func (s *QueryService) QueryOverMileageOrders() ([]OverMileageResult, error) {
	var orders []models.DispatchOrder

	err := config.DB.Preload("Vehicle").Preload("Driver").
		Where("status = ?", models.DispatchStatusInProgress).
		Order("created_at DESC").
		Find(&orders).Error

	if err != nil {
		return nil, err
	}

	var results []OverMileageResult
	now := time.Now()

	for _, order := range orders {
		if order.StartMileage == 0 || order.Vehicle.CurrentMileage <= order.StartMileage {
			continue
		}

		actualMileage := order.Vehicle.CurrentMileage - order.StartMileage
		usedDays := now.Sub(order.StartTime).Hours() / 24
		if usedDays < 1 {
			usedDays = 1
		}
		allowedMileage := order.Vehicle.MaxDailyMileage * usedDays

		if actualMileage > allowedMileage {
			overMileage := actualMileage - allowedMileage
			results = append(results, OverMileageResult{
				DispatchOrder:  order,
				ActualMileage:  actualMileage,
				AllowedMileage: allowedMileage,
				OverMileage:    overMileage,
				OverMileageFee: overMileage * order.Vehicle.OverMileageFee,
			})
		}
	}

	return results, nil
}

type UsageRecordService struct{}

func NewUsageRecordService() *UsageRecordService {
	return &UsageRecordService{}
}

func (s *UsageRecordService) List(page, pageSize int, dispatchID *string, vehicleID *string, driverID *string) ([]models.UsageRecord, int64, error) {
	var records []models.UsageRecord
	var total int64

	query := config.DB.Model(&models.UsageRecord{})

	if dispatchID != nil {
		query = query.Where("dispatch_order_id = ?", *dispatchID)
	}
	if vehicleID != nil {
		query = query.Where("vehicle_id = ?", *vehicleID)
	}
	if driverID != nil {
		query = query.Where("driver_id = ?", *driverID)
	}

	query.Count(&total)

	offset := (page - 1) * pageSize
	err := query.Offset(offset).Limit(pageSize).
		Order("record_time DESC").
		Find(&records).Error

	return records, total, err
}

func (s *UsageRecordService) Create(record *models.UsageRecord) error {
	return config.DB.Create(record).Error
}

type AuditLogService struct{}

func NewAuditLogService() *AuditLogService {
	return &AuditLogService{}
}

func (s *AuditLogService) List(page, pageSize int, module, action, userID *string, startTime, endTime *time.Time) ([]models.AuditLog, int64, error) {
	var logs []models.AuditLog
	var total int64

	query := config.DB.Model(&models.AuditLog{})

	if module != nil {
		query = query.Where("module = ?", *module)
	}
	if action != nil {
		query = query.Where("action = ?", *action)
	}
	if userID != nil {
		query = query.Where("user_id = ?", *userID)
	}
	if startTime != nil {
		query = query.Where("created_at >= ?", *startTime)
	}
	if endTime != nil {
		query = query.Where("created_at <= ?", *endTime)
	}

	query.Count(&total)

	offset := (page - 1) * pageSize
	err := query.Offset(offset).Limit(pageSize).
		Order("created_at DESC").
		Find(&logs).Error

	return logs, total, err
}

func (s *AuditLogService) GetByID(id uint) (*models.AuditLog, error) {
	var log models.AuditLog
	err := config.DB.First(&log, id).Error
	if err != nil {
		return nil, err
	}
	return &log, nil
}
