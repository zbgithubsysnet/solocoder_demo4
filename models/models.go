package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type BaseModel struct {
	ID        uuid.UUID      `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`
}

type VehicleType string

const (
	VehicleTypeCar    VehicleType = "car"
	VehicleTypeSUV    VehicleType = "suv"
	VehicleTypeTruck  VehicleType = "truck"
	VehicleTypeVan    VehicleType = "van"
	VehicleTypeBus    VehicleType = "bus"
)

type VehicleStatus string

const (
	VehicleStatusAvailable  VehicleStatus = "available"
	VehicleStatusReserved   VehicleStatus = "reserved"
	VehicleStatusInUse      VehicleStatus = "in_use"
	VehicleStatusMaintenance VehicleStatus = "maintenance"
	VehicleStatusDamaged    VehicleStatus = "damaged"
	VehicleStatusRetired    VehicleStatus = "retired"
)

type Vehicle struct {
	BaseModel
	PlateNumber    string        `gorm:"uniqueIndex;size:20;not null" json:"plate_number"`
	Brand          string        `gorm:"size:50;not null" json:"brand"`
	Model          string        `gorm:"size:50;not null" json:"model"`
	Year           int           `gorm:"not null" json:"year"`
	Color          string        `gorm:"size:30" json:"color"`
	VehicleType    VehicleType   `gorm:"type:varchar(20);not null" json:"vehicle_type"`
	Status         VehicleStatus `gorm:"type:varchar(20);default:'available';not null" json:"status"`
	CurrentMileage float64       `gorm:"type:decimal(10,2);default:0;not null" json:"current_mileage"`
	MaxDailyMileage float64      `gorm:"type:decimal(10,2);default:200;not null" json:"max_daily_mileage"`
	HourlyRate     float64       `gorm:"type:decimal(10,2);default:50;not null" json:"hourly_rate"`
	DailyRate      float64       `gorm:"type:decimal(10,2);default:300;not null" json:"daily_rate"`
	OverMileageFee float64       `gorm:"type:decimal(10,2);default:2;not null" json:"over_mileage_fee"`
	VIN            string        `gorm:"uniqueIndex;size:50;not null" json:"vin"`
	InsuranceExpiry *time.Time   `json:"insurance_expiry"`
	MaintenanceDate *time.Time   `json:"maintenance_date"`
	Description    string        `gorm:"type:text" json:"description"`
}

type Driver struct {
	BaseModel
	Name           string    `gorm:"size:100;not null" json:"name"`
	Phone          string    `gorm:"size:20;uniqueIndex;not null" json:"phone"`
	Email          string    `gorm:"size:100;uniqueIndex" json:"email"`
	IDCardNumber   string    `gorm:"size:30;uniqueIndex;not null" json:"id_card_number"`
	LicenseNumber  string    `gorm:"size:30;uniqueIndex;not null" json:"license_number"`
	LicenseType    string    `gorm:"size:10;not null" json:"license_type"`
	LicenseExpiry  time.Time `json:"license_expiry"`
	DepositAmount  float64   `gorm:"type:decimal(10,2);default:0;not null" json:"deposit_amount"`
	DepositPaid    bool      `gorm:"default:false;not null" json:"deposit_paid"`
	Qualification  bool      `gorm:"default:false;not null" json:"qualification"`
	QualificationReason string `gorm:"type:text" json:"qualification_reason"`
	Status         string    `gorm:"type:varchar(20);default:'active';not null" json:"status"`
}

type DispatchStatus string

const (
	DispatchStatusDraft     DispatchStatus = "draft"
	DispatchStatusPending   DispatchStatus = "pending"
	DispatchStatusConfirmed DispatchStatus = "confirmed"
	DispatchStatusInProgress DispatchStatus = "in_progress"
	DispatchStatusCompleted DispatchStatus = "completed"
	DispatchStatusCancelled DispatchStatus = "cancelled"
)

type DispatchOrder struct {
	BaseModel
	OrderNo            string         `gorm:"uniqueIndex;size:50;not null" json:"order_no"`
	VehicleID          uuid.UUID      `gorm:"type:uuid;not null;index" json:"vehicle_id"`
	DriverID           uuid.UUID      `gorm:"type:uuid;not null;index" json:"driver_id"`
	StartTime          time.Time      `gorm:"not null" json:"start_time"`
	EndTime            time.Time      `gorm:"not null" json:"end_time"`
	ActualStartTime    *time.Time     `json:"actual_start_time"`
	ActualEndTime      *time.Time     `json:"actual_end_time"`
	StartMileage       float64        `gorm:"type:decimal(10,2)" json:"start_mileage"`
	EndMileage         float64        `gorm:"type:decimal(10,2)" json:"end_mileage"`
	StartLocation      string         `gorm:"size:200;not null" json:"start_location"`
	EndLocation        string         `gorm:"size:200" json:"end_location"`
	Purpose            string         `gorm:"size:500" json:"purpose"`
	Status             DispatchStatus `gorm:"type:varchar(20);default:'draft';not null;index" json:"status"`
	TotalAmount        float64        `gorm:"type:decimal(10,2);default:0;not null" json:"total_amount"`
	OvertimeFee        float64        `gorm:"type:decimal(10,2);default:0;not null" json:"overtime_fee"`
	OverMileageFee     float64        `gorm:"type:decimal(10,2);default:0;not null" json:"over_mileage_fee"`
	DamageFee          float64        `gorm:"type:decimal(10,2);default:0;not null" json:"damage_fee"`
	ViolationFee       float64        `gorm:"type:decimal(10,2);default:0;not null" json:"violation_fee"`
	PaidAmount         float64        `gorm:"type:decimal(10,2);default:0;not null" json:"paid_amount"`
	Remarks            string         `gorm:"type:text" json:"remarks"`
	OperatorID         *uuid.UUID     `gorm:"type:uuid;index" json:"operator_id"`
	OperatorName       string         `gorm:"size:100" json:"operator_name"`

	Vehicle Vehicle `gorm:"foreignKey:VehicleID" json:"vehicle,omitempty"`
	Driver  Driver  `gorm:"foreignKey:DriverID" json:"driver,omitempty"`
}

type UsageRecord struct {
	BaseModel
	DispatchOrderID  uuid.UUID `gorm:"type:uuid;not null;index" json:"dispatch_order_id"`
	VehicleID        uuid.UUID `gorm:"type:uuid;not null;index" json:"vehicle_id"`
	DriverID         uuid.UUID `gorm:"type:uuid;not null;index" json:"driver_id"`
	RecordTime       time.Time `gorm:"not null;index" json:"record_time"`
	Location         string    `gorm:"size:200" json:"location"`
	Mileage          float64   `gorm:"type:decimal(10,2)" json:"mileage"`
	FuelLevel        float64   `gorm:"type:decimal(5,2)" json:"fuel_level"`
	Description      string    `gorm:"type:text" json:"description"`
	RecordType       string    `gorm:"type:varchar(20);not null" json:"record_type"`
}

type DamageType string

const (
	DamageTypeScratch  DamageType = "scratch"
	DamageTypeDent     DamageType = "dent"
	DamageTypeGlass    DamageType = "glass"
	DamageTypeTire     DamageType = "tire"
	DamageTypeInterior DamageType = "interior"
	DamageTypeEngine   DamageType = "engine"
	DamageTypeOther    DamageType = "other"
)

type DamageSeverity string

const (
	SeverityMinor   DamageSeverity = "minor"
	SeverityModerate DamageSeverity = "moderate"
	SeverityMajor   DamageSeverity = "major"
	SeverityCritical DamageSeverity = "critical"
)

type InspectionStatus string

const (
	InspectionStatusPending  InspectionStatus = "pending"
	InspectionStatusPassed   InspectionStatus = "passed"
	InspectionStatusDamaged  InspectionStatus = "damaged"
	InspectionStatusResolved InspectionStatus = "resolved"
)

type ReturnInspection struct {
	BaseModel
	DispatchOrderID uuid.UUID         `gorm:"type:uuid;not null;uniqueIndex" json:"dispatch_order_id"`
	VehicleID       uuid.UUID         `gorm:"type:uuid;not null;index" json:"vehicle_id"`
	DriverID        uuid.UUID         `gorm:"type:uuid;not null;index" json:"driver_id"`
	InspectionTime  time.Time         `gorm:"not null" json:"inspection_time"`
	InspectorName   string            `gorm:"size:100;not null" json:"inspector_name"`
	InspectionStatus InspectionStatus `gorm:"type:varchar(20);not null" json:"inspection_status"`
	EndMileage      float64           `gorm:"type:decimal(10,2);not null" json:"end_mileage"`
	FuelLevel       float64           `gorm:"type:decimal(5,2)" json:"fuel_level"`
	HasDamage       bool              `gorm:"default:false;not null" json:"has_damage"`
	DamageDetails   string            `gorm:"type:text" json:"damage_details"`
	HasViolation    bool              `gorm:"default:false;not null" json:"has_violation"`
	ViolationDetails string           `gorm:"type:text" json:"violation_details"`
	Remarks         string            `gorm:"type:text" json:"remarks"`

	Damages []DamageRecord `gorm:"foreignKey:InspectionID" json:"damages,omitempty"`
}

type DamageRecord struct {
	BaseModel
	InspectionID    uuid.UUID       `gorm:"type:uuid;not null;index" json:"inspection_id"`
	VehicleID       uuid.UUID       `gorm:"type:uuid;not null;index" json:"vehicle_id"`
	DispatchOrderID uuid.UUID       `gorm:"type:uuid;not null;index" json:"dispatch_order_id"`
	DamageType      DamageType      `gorm:"type:varchar(20);not null" json:"damage_type"`
	Location        string          `gorm:"size:100" json:"location"`
	Severity        DamageSeverity  `gorm:"type:varchar(20);not null" json:"severity"`
	Description     string          `gorm:"type:text;not null" json:"description"`
	EstimatedCost   float64         `gorm:"type:decimal(10,2);default:0;not null" json:"estimated_cost"`
	ActualCost      float64         `gorm:"type:decimal(10,2);default:0;not null" json:"actual_cost"`
	Resolved        bool            `gorm:"default:false;not null" json:"resolved"`
	ResolvedAt      *time.Time      `json:"resolved_at"`
	ResolvedBy      string          `gorm:"size:100" json:"resolved_by"`
	Remarks         string          `gorm:"type:text" json:"remarks"`
}

type CompensationStatus string

const (
	CompensationStatusPending    CompensationStatus = "pending"
	CompensationStatusPaid       CompensationStatus = "paid"
	CompensationStatusWaived     CompensationStatus = "waived"
	CompensationStatusDisputed   CompensationStatus = "disputed"
	CompensationStatusResolved   CompensationStatus = "resolved"
)

type CompensationRecord struct {
	BaseModel
	DispatchOrderID uuid.UUID         `gorm:"type:uuid;not null;index" json:"dispatch_order_id"`
	DamageRecordID  *uuid.UUID        `gorm:"type:uuid;index" json:"damage_record_id"`
	DriverID        uuid.UUID         `gorm:"type:uuid;not null;index" json:"driver_id"`
	VehicleID       uuid.UUID         `gorm:"type:uuid;not null;index" json:"vehicle_id"`
	CompensationType string           `gorm:"type:varchar(30);not null" json:"compensation_type"`
	Amount          float64           `gorm:"type:decimal(10,2);not null" json:"amount"`
	Status          CompensationStatus `gorm:"type:varchar(20);default:'pending';not null;index" json:"status"`
	PaidAt          *time.Time        `json:"paid_at"`
	PaymentMethod   string            `gorm:"size:50" json:"payment_method"`
	TransactionNo   string            `gorm:"size:100" json:"transaction_no"`
	Description     string            `gorm:"type:text" json:"description"`
	Remarks         string            `gorm:"type:text" json:"remarks"`
	ProcessedBy     string            `gorm:"size:100" json:"processed_by"`
}

type ViolationType string

const (
	ViolationTypeSpeeding      ViolationType = "speeding"
	ViolationTypeRedLight      ViolationType = "red_light"
	ViolationTypeIllegalParking ViolationType = "illegal_parking"
	ViolationTypeOverload      ViolationType = "overload"
	ViolationTypeDrunkDriving  ViolationType = "drunk_driving"
	ViolationTypeOther         ViolationType = "other"
)

type ViolationRecord struct {
	BaseModel
	DispatchOrderID uuid.UUID     `gorm:"type:uuid;not null;index" json:"dispatch_order_id"`
	VehicleID       uuid.UUID     `gorm:"type:uuid;not null;index" json:"vehicle_id"`
	DriverID        uuid.UUID     `gorm:"type:uuid;not null;index" json:"driver_id"`
	ViolationTime   time.Time     `gorm:"not null" json:"violation_time"`
	ViolationType   ViolationType `gorm:"type:varchar(30);not null" json:"violation_type"`
	Location        string        `gorm:"size:200" json:"location"`
	Description     string        `gorm:"type:text" json:"description"`
	FineAmount      float64       `gorm:"type:decimal(10,2);default:0;not null" json:"fine_amount"`
	PointsDeducted  int           `gorm:"default:0;not null" json:"points_deducted"`
	Status          string        `gorm:"type:varchar(20);default:'pending';not null" json:"status"`
	ProcessedBy     string        `gorm:"size:100" json:"processed_by"`
	Remarks         string        `gorm:"type:text" json:"remarks"`
}

type AuditLog struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	UserID    string    `gorm:"size:100;index" json:"user_id"`
	UserName  string    `gorm:"size:100;index" json:"user_name"`
	Action    string    `gorm:"size:50;index;not null" json:"action"`
	Module    string    `gorm:"size:50;index;not null" json:"module"`
	ResourceID string   `gorm:"type:uuid;index" json:"resource_id"`
	RequestID string    `gorm:"size:100;index" json:"request_id"`
	IPAddress string    `gorm:"size:50" json:"ip_address"`
	UserAgent string    `gorm:"size:500" json:"user_agent"`
	Method    string    `gorm:"size:10" json:"method"`
	Path      string    `gorm:"size:200" json:"path"`
	Before    string    `gorm:"type:text" json:"before"`
	After     string    `gorm:"type:text" json:"after"`
	Status    string    `gorm:"size:20" json:"status"`
	ErrorMsg  string    `gorm:"type:text" json:"error_msg"`
	Duration  int64     `json:"duration"`
	CreatedAt time.Time `gorm:"index" json:"created_at"`
}

func (Vehicle) TableName() string         { return "vehicles" }
func (Driver) TableName() string          { return "drivers" }
func (DispatchOrder) TableName() string   { return "dispatch_orders" }
func (UsageRecord) TableName() string     { return "usage_records" }
func (ReturnInspection) TableName() string { return "return_inspections" }
func (DamageRecord) TableName() string    { return "damage_records" }
func (CompensationRecord) TableName() string { return "compensation_records" }
func (ViolationRecord) TableName() string { return "violation_records" }
func (AuditLog) TableName() string        { return "audit_logs" }
