package tests

import (
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"vehicle-dispatch/config"
	"vehicle-dispatch/models"
	"vehicle-dispatch/services"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func setupTestDB(t *testing.T) *gorm.DB {
	dsn := "host=localhost port=5432 user=postgres password=postgres dbname=vehicle_dispatch_test sslmode=disable"
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Skip("Test database not available, skipping test")
	}

	db.Exec("CREATE EXTENSION IF NOT EXISTS \"uuid-ossp\"")
	db.AutoMigrate(&models.Vehicle{}, &models.Driver{}, &models.DispatchOrder{}, &models.UsageRecord{})
	config.DB = db
	return db
}

func cleanupTestDB(db *gorm.DB) {
	db.Exec("DELETE FROM dispatch_orders")
	db.Exec("DELETE FROM usage_records")
	db.Exec("DELETE FROM vehicles")
	db.Exec("DELETE FROM drivers")
}

func TestConcurrentVehicleDispatch(t *testing.T) {
	db := setupTestDB(t)
	defer cleanupTestDB(db)

	vehicle := &models.Vehicle{
		PlateNumber:     "TEST001",
		Brand:           "测试",
		Model:           "车辆",
		Year:            2024,
		VehicleType:     models.VehicleTypeCar,
		Status:          models.VehicleStatusAvailable,
		CurrentMileage:  10000,
		MaxDailyMileage: 200,
		HourlyRate:      50,
		DailyRate:       300,
		OverMileageFee:  2,
		VIN:             "TESTVIN0000000001",
	}
	db.Create(vehicle)

	driver := &models.Driver{
		Name:           "测试司机",
		Phone:          "13900000001",
		Email:          "test@test.com",
		IDCardNumber:   "110101199001010001",
		LicenseNumber:  "TESTLICENSE001",
		LicenseType:    "C1",
		LicenseExpiry:  time.Now().AddDate(1, 0, 0),
		DepositAmount:  2000,
		DepositPaid:    true,
		Qualification:  true,
		Status:         "active",
	}
	db.Create(driver)

	const numConcurrent = 10
	var wg sync.WaitGroup
	var successCount int32
	var failCount int32
	var orderIDs []uuid.UUID
	var mu sync.Mutex

	dispatchService := services.NewDispatchService()

	wg.Add(numConcurrent)
	for i := 0; i < numConcurrent; i++ {
		go func(idx int) {
			defer wg.Done()

			order := &models.DispatchOrder{
				VehicleID:     vehicle.ID,
				DriverID:      driver.ID,
				StartTime:     time.Now().Add(time.Duration(idx) * time.Minute),
				EndTime:       time.Now().Add(time.Duration(idx+2) * time.Minute),
				StartLocation: "公司",
				EndLocation:   "机场",
				Purpose:       fmt.Sprintf("测试调度 %d", idx),
			}

			err := dispatchService.Create(order)
			if err != nil {
				atomic.AddInt32(&failCount, 1)
				return
			}

			mu.Lock()
			orderIDs = append(orderIDs, order.ID)
			mu.Unlock()

			_, err = dispatchService.ConfirmDispatch(order.ID)
			if err != nil {
				atomic.AddInt32(&failCount, 1)
				return
			}

			_, err = dispatchService.DispatchVehicle(order.ID, 10050+float64(idx), fmt.Sprintf("操作员%d", idx))
			if err != nil {
				atomic.AddInt32(&failCount, 1)
			} else {
				atomic.AddInt32(&successCount, 1)
			}
		}(i)
	}

	wg.Wait()

	t.Logf("Success: %d, Fail: %d", successCount, failCount)
	t.Logf("Total orders created: %d", len(orderIDs))

	assert.True(t, successCount <= 1, "Expected at most 1 successful dispatch for same vehicle, got %d", successCount)
	assert.True(t, successCount+failCount == int32(numConcurrent), "Total should equal numConcurrent")

	var activeCount int64
	db.Model(&models.DispatchOrder{}).
		Where("vehicle_id = ? AND status = ?", vehicle.ID, models.DispatchStatusInProgress).
		Count(&activeCount)

	assert.Equal(t, int64(1), activeCount, "Expected exactly 1 in_progress order")
}

func TestConcurrentVehicleAvailability(t *testing.T) {
	db := setupTestDB(t)
	defer cleanupTestDB(db)

	vehicle := &models.Vehicle{
		PlateNumber:     "TEST002",
		Brand:           "测试",
		Model:           "车辆",
		Year:            2024,
		VehicleType:     models.VehicleTypeCar,
		Status:          models.VehicleStatusAvailable,
		CurrentMileage:  10000,
		MaxDailyMileage: 200,
		HourlyRate:      50,
		DailyRate:       300,
		OverMileageFee:  2,
		VIN:             "TESTVIN0000000002",
	}
	db.Create(vehicle)

	driver := &models.Driver{
		Name:           "测试司机2",
		Phone:          "13900000002",
		Email:          "test2@test.com",
		IDCardNumber:   "110101199001010002",
		LicenseNumber:  "TESTLICENSE002",
		LicenseType:    "C1",
		LicenseExpiry:  time.Now().AddDate(1, 0, 0),
		DepositAmount:  2000,
		DepositPaid:    true,
		Qualification:  true,
		Status:         "active",
	}
	db.Create(driver)

	vehicleService := services.NewVehicleService()

	const numChecks = 50
	var wg sync.WaitGroup
	var availableTrue int32
	var availableFalse int32

	wg.Add(numChecks)
	for i := 0; i < numChecks; i++ {
		go func() {
			defer wg.Done()
			available, err := vehicleService.CheckAvailability(vehicle.ID)
			if err == nil {
				if available {
					atomic.AddInt32(&availableTrue, 1)
				} else {
					atomic.AddInt32(&availableFalse, 1)
				}
			}
		}()
	}

	wg.Wait()

	t.Logf("Available true: %d, false: %d", availableTrue, availableFalse)

	order := &models.DispatchOrder{
		VehicleID:     vehicle.ID,
		DriverID:      driver.ID,
		StartTime:     time.Now(),
		EndTime:       time.Now().Add(2 * time.Hour),
		StartLocation: "公司",
		Purpose:       "测试",
		Status:        models.DispatchStatusInProgress,
	}
	db.Create(order)

	available, err := vehicleService.CheckAvailability(vehicle.ID)
	assert.NoError(t, err)
	assert.False(t, available, "Vehicle should not be available when there's an in_progress order")
}

func TestConcurrentReturnAndDispatch(t *testing.T) {
	db := setupTestDB(t)
	defer cleanupTestDB(db)

	vehicle := &models.Vehicle{
		PlateNumber:     "TEST003",
		Brand:           "测试",
		Model:           "车辆",
		Year:            2024,
		VehicleType:     models.VehicleTypeCar,
		Status:          models.VehicleStatusInUse,
		CurrentMileage:  10100,
		MaxDailyMileage: 200,
		HourlyRate:      50,
		DailyRate:       300,
		OverMileageFee:  2,
		VIN:             "TESTVIN0000000003",
	}
	db.Create(vehicle)

	driver := &models.Driver{
		Name:           "测试司机3",
		Phone:          "13900000003",
		Email:          "test3@test.com",
		IDCardNumber:   "110101199001010003",
		LicenseNumber:  "TESTLICENSE003",
		LicenseType:    "C1",
		LicenseExpiry:  time.Now().AddDate(1, 0, 0),
		DepositAmount:  2000,
		DepositPaid:    true,
		Qualification:  true,
		Status:         "active",
	}
	db.Create(driver)

	order := &models.DispatchOrder{
		OrderNo:         "DO20240101000001",
		VehicleID:       vehicle.ID,
		DriverID:        driver.ID,
		StartTime:       time.Now().Add(-1 * time.Hour),
		EndTime:         time.Now(),
		ActualStartTime: time.Now().Add(-1 * time.Hour),
		StartMileage:    10000,
		StartLocation:   "公司",
		Purpose:         "测试",
		Status:          models.DispatchStatusInProgress,
	}
	db.Create(order)

	dispatchService := services.NewDispatchService()

	var wg sync.WaitGroup
	var returnSuccess int32
	var newDispatchSuccess int32

	wg.Add(2)

	go func() {
		defer wg.Done()
		_, _, err := dispatchService.ReturnVehicle(order.ID, 10200, "操作员A")
		if err == nil {
			atomic.AddInt32(&returnSuccess, 1)
		} else {
			t.Logf("Return error: %v", err)
		}
	}()

	go func() {
		defer wg.Done()
		time.Sleep(100 * time.Millisecond)

		newOrder := &models.DispatchOrder{
			VehicleID:     vehicle.ID,
			DriverID:      driver.ID,
			StartTime:     time.Now().Add(1 * time.Hour),
			EndTime:       time.Now().Add(3 * time.Hour),
			StartLocation: "公司",
			Purpose:       "新调度",
		}
		err := dispatchService.Create(newOrder)
		if err != nil {
			return
		}

		_, err = dispatchService.ConfirmDispatch(newOrder.ID)
		if err != nil {
			t.Logf("New dispatch confirm error: %v", err)
			return
		}

		_, err = dispatchService.DispatchVehicle(newOrder.ID, 10200, "操作员B")
		if err == nil {
			atomic.AddInt32(&newDispatchSuccess, 1)
		} else {
			t.Logf("New dispatch error: %v", err)
		}
	}()

	wg.Wait()

	t.Logf("Return success: %d, New dispatch success: %d", returnSuccess, newDispatchSuccess)

	var finalStatus models.VehicleStatus
	db.Model(&models.Vehicle{}).Where("id = ?", vehicle.ID).Select("status").Scan(&finalStatus)

	t.Logf("Final vehicle status: %s", finalStatus)
}

func TestDatabaseTransactionIsolation(t *testing.T) {
	db := setupTestDB(t)
	defer cleanupTestDB(db)

	testVehicle := &models.Vehicle{
		PlateNumber:     "TEST004",
		Brand:           "测试",
		Model:           "车辆",
		Year:            2024,
		VehicleType:     models.VehicleTypeCar,
		Status:          models.VehicleStatusAvailable,
		CurrentMileage:  10000,
		MaxDailyMileage: 200,
		HourlyRate:      50,
		DailyRate:       300,
		OverMileageFee:  2,
		VIN:             "TESTVIN0000000004",
	}
	db.Create(testVehicle)

	driver := &models.Driver{
		Name:           "测试司机4",
		Phone:          "13900000004",
		Email:          "test4@test.com",
		IDCardNumber:   "110101199001010004",
		LicenseNumber:  "TESTLICENSE004",
		LicenseType:    "C1",
		LicenseExpiry:  time.Now().AddDate(1, 0, 0),
		DepositAmount:  2000,
		DepositPaid:    true,
		Qualification:  true,
		Status:         "active",
	}
	db.Create(driver)

	vehicleID := testVehicle.ID
	const numTx = 5
	var wg sync.WaitGroup
	var committed int32

	wg.Add(numTx)
	for i := 0; i < numTx; i++ {
		go func() {
			defer wg.Done()

			err := db.Transaction(func(tx *gorm.DB) error {
				var lockedVehicle := models.Vehicle{}
				if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&lockedVehicle, vehicleID).Error; err != nil {
					return err
				}

				if lockedVehicle.Status != models.VehicleStatusAvailable {
					return fmt.Errorf("vehicle not available")
				}

				order := &models.DispatchOrder{
					VehicleID:     vehicleID,
					DriverID:      driver.ID,
					StartTime:     time.Now(),
					EndTime:       time.Now().Add(2 * time.Hour),
					StartLocation: "公司",
					Status:        models.DispatchStatusConfirmed,
				}
				if err := tx.Create(order).Error; err != nil {
					return err
				}

				if err := tx.Model(&models.Vehicle{}).
					Where("id = ?", vehicleID).
					Update("status", models.VehicleStatusReserved).Error; err != nil {
					return err
				}

				time.Sleep(50 * time.Millisecond)
				return nil
			})

			if err == nil {
				atomic.AddInt32(&committed, 1)
			}
		}()
	}

	wg.Wait()

	t.Logf("Committed transactions: %d", committed)

	var orderCount int64
	db.Model(&models.DispatchOrder{}).Count(&orderCount)
	assert.Equal(t, int64(1), orderCount, "Expected only 1 order due to transaction isolation")

	var v models.Vehicle
	db.First(&v, testVehicle.ID)
	assert.Equal(t, models.VehicleStatusReserved, v.Status)
}
