CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

CREATE TABLE IF NOT EXISTS vehicles (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    plate_number VARCHAR(20) NOT NULL UNIQUE,
    brand VARCHAR(50) NOT NULL,
    model VARCHAR(50) NOT NULL,
    year INTEGER NOT NULL,
    color VARCHAR(30),
    vehicle_type VARCHAR(20) NOT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'available',
    current_mileage DECIMAL(10,2) NOT NULL DEFAULT 0,
    max_daily_mileage DECIMAL(10,2) NOT NULL DEFAULT 200,
    hourly_rate DECIMAL(10,2) NOT NULL DEFAULT 50,
    daily_rate DECIMAL(10,2) NOT NULL DEFAULT 300,
    over_mileage_fee DECIMAL(10,2) NOT NULL DEFAULT 2,
    vin VARCHAR(50) NOT NULL UNIQUE,
    insurance_expiry TIMESTAMP,
    maintenance_date TIMESTAMP,
    description TEXT,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_vehicles_status ON vehicles(status);
CREATE INDEX IF NOT EXISTS idx_vehicles_type ON vehicles(vehicle_type);
CREATE INDEX IF NOT EXISTS idx_vehicles_deleted ON vehicles(deleted_at);

CREATE TABLE IF NOT EXISTS drivers (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    name VARCHAR(100) NOT NULL,
    phone VARCHAR(20) NOT NULL UNIQUE,
    email VARCHAR(100) UNIQUE,
    id_card_number VARCHAR(30) NOT NULL UNIQUE,
    license_number VARCHAR(30) NOT NULL UNIQUE,
    license_type VARCHAR(10) NOT NULL,
    license_expiry TIMESTAMP NOT NULL,
    deposit_amount DECIMAL(10,2) NOT NULL DEFAULT 0,
    deposit_paid BOOLEAN NOT NULL DEFAULT FALSE,
    qualification BOOLEAN NOT NULL DEFAULT FALSE,
    qualification_reason TEXT,
    status VARCHAR(20) NOT NULL DEFAULT 'active',
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_drivers_status ON drivers(status);
CREATE INDEX IF NOT EXISTS idx_drivers_phone ON drivers(phone);
CREATE INDEX IF NOT EXISTS idx_drivers_deleted ON drivers(deleted_at);

CREATE TABLE IF NOT EXISTS dispatch_orders (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    order_no VARCHAR(50) NOT NULL UNIQUE,
    vehicle_id UUID NOT NULL REFERENCES vehicles(id),
    driver_id UUID NOT NULL REFERENCES drivers(id),
    start_time TIMESTAMP NOT NULL,
    end_time TIMESTAMP NOT NULL,
    actual_start_time TIMESTAMP,
    actual_end_time TIMESTAMP,
    start_mileage DECIMAL(10,2),
    end_mileage DECIMAL(10,2),
    start_location VARCHAR(200) NOT NULL,
    end_location VARCHAR(200),
    purpose VARCHAR(500),
    status VARCHAR(20) NOT NULL DEFAULT 'draft',
    total_amount DECIMAL(10,2) NOT NULL DEFAULT 0,
    overtime_fee DECIMAL(10,2) NOT NULL DEFAULT 0,
    over_mileage_fee DECIMAL(10,2) NOT NULL DEFAULT 0,
    damage_fee DECIMAL(10,2) NOT NULL DEFAULT 0,
    violation_fee DECIMAL(10,2) NOT NULL DEFAULT 0,
    paid_amount DECIMAL(10,2) NOT NULL DEFAULT 0,
    remarks TEXT,
    operator_id UUID,
    operator_name VARCHAR(100),
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_dispatch_orders_status ON dispatch_orders(status);
CREATE INDEX IF NOT EXISTS idx_dispatch_orders_vehicle ON dispatch_orders(vehicle_id);
CREATE INDEX IF NOT EXISTS idx_dispatch_orders_driver ON dispatch_orders(driver_id);
CREATE INDEX IF NOT EXISTS idx_dispatch_orders_start ON dispatch_orders(start_time);
CREATE INDEX IF NOT EXISTS idx_dispatch_orders_end ON dispatch_orders(end_time);
CREATE INDEX IF NOT EXISTS idx_dispatch_orders_deleted ON dispatch_orders(deleted_at);

CREATE TABLE IF NOT EXISTS usage_records (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    dispatch_order_id UUID NOT NULL REFERENCES dispatch_orders(id),
    vehicle_id UUID NOT NULL REFERENCES vehicles(id),
    driver_id UUID NOT NULL REFERENCES drivers(id),
    record_time TIMESTAMP NOT NULL,
    location VARCHAR(200),
    mileage DECIMAL(10,2),
    fuel_level DECIMAL(5,2),
    description TEXT,
    record_type VARCHAR(20) NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_usage_records_dispatch ON usage_records(dispatch_order_id);
CREATE INDEX IF NOT EXISTS idx_usage_records_vehicle ON usage_records(vehicle_id);
CREATE INDEX IF NOT EXISTS idx_usage_records_time ON usage_records(record_time);
CREATE INDEX IF NOT EXISTS idx_usage_records_deleted ON usage_records(deleted_at);

CREATE TABLE IF NOT EXISTS return_inspections (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    dispatch_order_id UUID NOT NULL UNIQUE REFERENCES dispatch_orders(id),
    vehicle_id UUID NOT NULL REFERENCES vehicles(id),
    driver_id UUID NOT NULL REFERENCES drivers(id),
    inspection_time TIMESTAMP NOT NULL,
    inspector_name VARCHAR(100) NOT NULL,
    inspection_status VARCHAR(20) NOT NULL,
    end_mileage DECIMAL(10,2) NOT NULL,
    fuel_level DECIMAL(5,2),
    has_damage BOOLEAN NOT NULL DEFAULT FALSE,
    damage_details TEXT,
    has_violation BOOLEAN NOT NULL DEFAULT FALSE,
    violation_details TEXT,
    remarks TEXT,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_return_inspections_dispatch ON return_inspections(dispatch_order_id);
CREATE INDEX IF NOT EXISTS idx_return_inspections_vehicle ON return_inspections(vehicle_id);
CREATE INDEX IF NOT EXISTS idx_return_inspections_status ON return_inspections(inspection_status);
CREATE INDEX IF NOT EXISTS idx_return_inspections_deleted ON return_inspections(deleted_at);

CREATE TABLE IF NOT EXISTS damage_records (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    inspection_id UUID NOT NULL REFERENCES return_inspections(id),
    vehicle_id UUID NOT NULL REFERENCES vehicles(id),
    dispatch_order_id UUID NOT NULL REFERENCES dispatch_orders(id),
    damage_type VARCHAR(20) NOT NULL,
    location VARCHAR(100),
    severity VARCHAR(20) NOT NULL,
    description TEXT NOT NULL,
    estimated_cost DECIMAL(10,2) NOT NULL DEFAULT 0,
    actual_cost DECIMAL(10,2) NOT NULL DEFAULT 0,
    resolved BOOLEAN NOT NULL DEFAULT FALSE,
    resolved_at TIMESTAMP,
    resolved_by VARCHAR(100),
    remarks TEXT,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_damage_records_inspection ON damage_records(inspection_id);
CREATE INDEX IF NOT EXISTS idx_damage_records_vehicle ON damage_records(vehicle_id);
CREATE INDEX IF NOT EXISTS idx_damage_records_dispatch ON damage_records(dispatch_order_id);
CREATE INDEX IF NOT EXISTS idx_damage_records_resolved ON damage_records(resolved);
CREATE INDEX IF NOT EXISTS idx_damage_records_deleted ON damage_records(deleted_at);

CREATE TABLE IF NOT EXISTS compensation_records (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    dispatch_order_id UUID NOT NULL REFERENCES dispatch_orders(id),
    damage_record_id UUID REFERENCES damage_records(id),
    driver_id UUID NOT NULL REFERENCES drivers(id),
    vehicle_id UUID NOT NULL REFERENCES vehicles(id),
    compensation_type VARCHAR(30) NOT NULL,
    amount DECIMAL(10,2) NOT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'pending',
    paid_at TIMESTAMP,
    payment_method VARCHAR(50),
    transaction_no VARCHAR(100),
    description TEXT,
    remarks TEXT,
    processed_by VARCHAR(100),
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_compensation_dispatch ON compensation_records(dispatch_order_id);
CREATE INDEX IF NOT EXISTS idx_compensation_driver ON compensation_records(driver_id);
CREATE INDEX IF NOT EXISTS idx_compensation_status ON compensation_records(status);
CREATE INDEX IF NOT EXISTS idx_compensation_deleted ON compensation_records(deleted_at);

CREATE TABLE IF NOT EXISTS violation_records (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    dispatch_order_id UUID NOT NULL REFERENCES dispatch_orders(id),
    vehicle_id UUID NOT NULL REFERENCES vehicles(id),
    driver_id UUID NOT NULL REFERENCES drivers(id),
    violation_time TIMESTAMP NOT NULL,
    violation_type VARCHAR(30) NOT NULL,
    location VARCHAR(200),
    description TEXT,
    fine_amount DECIMAL(10,2) NOT NULL DEFAULT 0,
    points_deducted INTEGER NOT NULL DEFAULT 0,
    status VARCHAR(20) NOT NULL DEFAULT 'pending',
    processed_by VARCHAR(100),
    remarks TEXT,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_violation_dispatch ON violation_records(dispatch_order_id);
CREATE INDEX IF NOT EXISTS idx_violation_vehicle ON violation_records(vehicle_id);
CREATE INDEX IF NOT EXISTS idx_violation_driver ON violation_records(driver_id);
CREATE INDEX IF NOT EXISTS idx_violation_time ON violation_records(violation_time);
CREATE INDEX IF NOT EXISTS idx_violation_status ON violation_records(status);
CREATE INDEX IF NOT EXISTS idx_violation_deleted ON violation_records(deleted_at);

CREATE TABLE IF NOT EXISTS audit_logs (
    id BIGSERIAL PRIMARY KEY,
    user_id VARCHAR(100),
    user_name VARCHAR(100),
    action VARCHAR(50) NOT NULL,
    module VARCHAR(50) NOT NULL,
    resource_id UUID,
    request_id VARCHAR(100),
    ip_address VARCHAR(50),
    user_agent VARCHAR(500),
    method VARCHAR(10),
    path VARCHAR(200),
    before TEXT,
    after TEXT,
    status VARCHAR(20),
    error_msg TEXT,
    duration BIGINT,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_audit_user ON audit_logs(user_id);
CREATE INDEX IF NOT EXISTS idx_audit_action ON audit_logs(action);
CREATE INDEX IF NOT EXISTS idx_audit_module ON audit_logs(module);
CREATE INDEX IF NOT EXISTS idx_audit_resource ON audit_logs(resource_id);
CREATE INDEX IF NOT EXISTS idx_audit_created ON audit_logs(created_at);

CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ language 'plpgsql';

CREATE TRIGGER update_vehicles_updated_at BEFORE UPDATE ON vehicles
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_drivers_updated_at BEFORE UPDATE ON drivers
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_dispatch_orders_updated_at BEFORE UPDATE ON dispatch_orders
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_usage_records_updated_at BEFORE UPDATE ON usage_records
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_return_inspections_updated_at BEFORE UPDATE ON return_inspections
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_damage_records_updated_at BEFORE UPDATE ON damage_records
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_compensation_records_updated_at BEFORE UPDATE ON compensation_records
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_violation_records_updated_at BEFORE UPDATE ON violation_records
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
