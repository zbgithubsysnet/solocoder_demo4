package services

import (
	"errors"
	"time"

	"vehicle-dispatch/config"
	"vehicle-dispatch/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type InspectionService struct {
	dispatchService *DispatchService
}

func NewInspectionService() *InspectionService {
	return &InspectionService{
		dispatchService: NewDispatchService(),
	}
}

func (s *InspectionService) GetByDispatchID(dispatchID uuid.UUID) (*models.ReturnInspection, error) {
	var inspection models.ReturnInspection
	err := config.DB.Preload("Damages").First(&inspection, "dispatch_order_id = ?", dispatchID).Error
	if err != nil {
		return nil, err
	}
	return &inspection, nil
}

func (s *InspectionService) SubmitInspection(dispatchID uuid.UUID, req SubmitInspectionRequest) (*models.ReturnInspection, error) {
	inspection, err := s.GetByDispatchID(dispatchID)
	if err != nil {
		return nil, err
	}

	if inspection.InspectionStatus != models.InspectionStatusPending {
		return nil, errors.New("检查已完成，不能重复提交")
	}

	order, err := s.dispatchService.GetByID(dispatchID)
	if err != nil {
		return nil, err
	}

	err = config.DB.Transaction(func(tx *gorm.DB) error {
		inspection.InspectionStatus = models.InspectionStatusPending
		inspection.HasDamage = req.HasDamage
		inspection.DamageDetails = req.DamageDetails
		inspection.HasViolation = req.HasViolation
		inspection.ViolationDetails = req.ViolationDetails
		inspection.Remarks = req.Remarks

		if req.HasDamage {
			inspection.InspectionStatus = models.InspectionStatusDamaged
		} else {
			inspection.InspectionStatus = models.InspectionStatusPassed
		}

		if err := tx.Save(inspection).Error; err != nil {
			return err
		}

		for _, d := range req.Damages {
			damage := &models.DamageRecord{
				InspectionID:    inspection.ID,
				VehicleID:       inspection.VehicleID,
				DispatchOrderID: dispatchID,
				DamageType:      d.DamageType,
				Location:        d.Location,
				Severity:        d.Severity,
				Description:     d.Description,
				EstimatedCost:   d.EstimatedCost,
			}
			if err := tx.Create(damage).Error; err != nil {
				return err
			}

			if d.EstimatedCost > 0 {
				compensation := &models.CompensationRecord{
					DispatchOrderID:  dispatchID,
					DamageRecordID:   &damage.ID,
					DriverID:         inspection.DriverID,
					VehicleID:        inspection.VehicleID,
					CompensationType: "damage",
					Amount:           d.EstimatedCost,
					Status:           models.CompensationStatusPending,
					Description:      d.Description,
				}
				if err := tx.Create(compensation).Error; err != nil {
					return err
				}

				order.DamageFee += d.EstimatedCost
			}
		}

		if req.HasViolation {
			for _, v := range req.Violations {
				violation := &models.ViolationRecord{
					DispatchOrderID: dispatchID,
					VehicleID:       inspection.VehicleID,
					DriverID:        inspection.DriverID,
					ViolationTime:   v.ViolationTime,
					ViolationType:   v.ViolationType,
					Location:        v.Location,
					Description:     v.Description,
					FineAmount:      v.FineAmount,
					PointsDeducted:  v.PointsDeducted,
					Status:          "pending",
				}
				if err := tx.Create(violation).Error; err != nil {
					return err
				}

				if v.FineAmount > 0 {
					compensation := &models.CompensationRecord{
						DispatchOrderID:  dispatchID,
						DriverID:         inspection.DriverID,
						VehicleID:        inspection.VehicleID,
						CompensationType: "violation",
						Amount:           v.FineAmount,
						Status:           models.CompensationStatusPending,
						Description:      v.Description,
					}
					if err := tx.Create(compensation).Error; err != nil {
						return err
					}

					order.ViolationFee += v.FineAmount
				}
			}
		}

		order.TotalAmount = order.TotalAmount + order.DamageFee + order.ViolationFee
		order.Status = models.DispatchStatusCompleted
		if err := tx.Save(order).Error; err != nil {
			return err
		}

		var vehicleStatus models.VehicleStatus
		if req.HasDamage {
			vehicleStatus = models.VehicleStatusDamaged
		} else {
			vehicleStatus = models.VehicleStatusAvailable
		}

		return tx.Model(&models.Vehicle{}).
			Where("id = ?", inspection.VehicleID).
			Updates(map[string]interface{}{
				"status":          vehicleStatus,
				"current_mileage": inspection.EndMileage,
			}).Error
	})

	if err != nil {
		return nil, err
	}

	return inspection, nil
}

func (s *InspectionService) List(page, pageSize int, status *models.InspectionStatus) ([]models.ReturnInspection, int64, error) {
	var inspections []models.ReturnInspection
	var total int64

	query := config.DB.Model(&models.ReturnInspection{})

	if status != nil {
		query = query.Where("inspection_status = ?", *status)
	}

	query.Count(&total)

	offset := (page - 1) * pageSize
	err := query.Preload("Damages").
		Offset(offset).Limit(pageSize).
		Order("created_at DESC").
		Find(&inspections).Error

	return inspections, total, err
}

type DamageRequest struct {
	DamageType    models.DamageType     `json:"damage_type" binding:"required"`
	Location      string                `json:"location"`
	Severity      models.DamageSeverity `json:"severity" binding:"required"`
	Description   string                `json:"description" binding:"required"`
	EstimatedCost float64               `json:"estimated_cost"`
}

type ViolationRequest struct {
	ViolationTime  time.Time            `json:"violation_time" binding:"required"`
	ViolationType  models.ViolationType `json:"violation_type" binding:"required"`
	Location       string               `json:"location"`
	Description    string               `json:"description"`
	FineAmount     float64              `json:"fine_amount"`
	PointsDeducted int                  `json:"points_deducted"`
}

type SubmitInspectionRequest struct {
	HasDamage        bool              `json:"has_damage"`
	DamageDetails    string            `json:"damage_details"`
	Damages          []DamageRequest   `json:"damages"`
	HasViolation     bool              `json:"has_violation"`
	ViolationDetails string            `json:"violation_details"`
	Violations       []ViolationRequest `json:"violations"`
	Remarks          string            `json:"remarks"`
}
