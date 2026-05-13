package services

import (
	"errors"
	"time"

	"vehicle-dispatch/config"
	"vehicle-dispatch/models"

	"github.com/google/uuid"
)

type CompensationService struct{}

func NewCompensationService() *CompensationService {
	return &CompensationService{}
}

func (s *CompensationService) GetByID(id uuid.UUID) (*models.CompensationRecord, error) {
	var record models.CompensationRecord
	err := config.DB.First(&record, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &record, nil
}

func (s *CompensationService) List(page, pageSize int, status *models.CompensationStatus, driverID *uuid.UUID) ([]models.CompensationRecord, int64, error) {
	var records []models.CompensationRecord
	var total int64

	query := config.DB.Model(&models.CompensationRecord{})

	if status != nil {
		query = query.Where("status = ?", *status)
	}
	if driverID != nil {
		query = query.Where("driver_id = ?", *driverID)
	}

	query.Count(&total)

	offset := (page - 1) * pageSize
	err := query.Offset(offset).Limit(pageSize).
		Order("created_at DESC").
		Find(&records).Error

	return records, total, err
}

func (s *CompensationService) Pay(id uuid.UUID, paymentMethod, transactionNo, processedBy string) (*models.CompensationRecord, error) {
	record, err := s.GetByID(id)
	if err != nil {
		return nil, err
	}

	if record.Status != models.CompensationStatusPending {
		return nil, errors.New("只能处理待支付状态的赔偿记录")
	}

	now := time.Now()
	record.Status = models.CompensationStatusPaid
	record.PaidAt = &now
	record.PaymentMethod = paymentMethod
	record.TransactionNo = transactionNo
	record.ProcessedBy = processedBy

	if err := config.DB.Save(record).Error; err != nil {
		return nil, err
	}

	return record, nil
}

func (s *CompensationService) Waive(id uuid.UUID, remarks, processedBy string) (*models.CompensationRecord, error) {
	record, err := s.GetByID(id)
	if err != nil {
		return nil, err
	}

	if record.Status != models.CompensationStatusPending {
		return nil, errors.New("只能处理待支付状态的赔偿记录")
	}

	record.Status = models.CompensationStatusWaived
	record.Remarks = remarks
	record.ProcessedBy = processedBy

	if err := config.DB.Save(record).Error; err != nil {
		return nil, err
	}

	return record, nil
}

func (s *CompensationService) Update(id uuid.UUID, updates map[string]interface{}) error {
	return config.DB.Model(&models.CompensationRecord{}).Where("id = ?", id).Updates(updates).Error
}

func (s *CompensationService) GetByDispatchID(dispatchID uuid.UUID) ([]models.CompensationRecord, error) {
	var records []models.CompensationRecord
	err := config.DB.Where("dispatch_order_id = ?", dispatchID).Find(&records).Error
	return records, err
}
