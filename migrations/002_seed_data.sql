INSERT INTO vehicles (id, plate_number, brand, model, year, color, vehicle_type, status, current_mileage, max_daily_mileage, hourly_rate, daily_rate, over_mileage_fee, vin, insurance_expiry, maintenance_date, description) VALUES
(uuid_generate_v4(), '京A12345', '大众', '帕萨特', 2022, '黑色', 'car', 'available', 15000.50, 200, 50, 300, 2, 'VW123456789012345', NOW() + INTERVAL '365 days', NOW() - INTERVAL '30 days', '公司行政用车'),
(uuid_generate_v4(), '京A67890', '丰田', '凯美瑞', 2023, '白色', 'car', 'available', 8500.25, 200, 50, 300, 2, 'TOYOTA12345678901', NOW() + INTERVAL '300 days', NOW() - INTERVAL '15 days', '商务接待用车'),
(uuid_generate_v4(), '京B11111', '奔驰', 'GLC', 2024, '银色', 'suv', 'available', 3200.00, 300, 80, 500, 3, 'BENZ1234567890123', NOW() + INTERVAL '720 days', NOW(), 'VIP接待用车'),
(uuid_generate_v4(), '京B22222', '宝马', 'X5', 2023, '黑色', 'suv', 'available', 12000.00, 300, 80, 500, 3, 'BMW12345678901234', NOW() + INTERVAL '400 days', NOW() - INTERVAL '60 days', '高管用车'),
(uuid_generate_v4(), '京C33333', '福特', '全顺', 2021, '白色', 'van', 'available', 45000.00, 400, 100, 600, 2.5, 'FORD1234567890123', NOW() + INTERVAL '180 days', NOW() - INTERVAL '45 days', '物流运输用车'),
(uuid_generate_v4(), '京C44444', '斯柯达', '明锐', 2022, '红色', 'car', 'available', 28000.00, 200, 50, 300, 2, 'SKODA12345678901', NOW() + INTERVAL '250 days', NOW() - INTERVAL '20 days', '日常办公用车');

INSERT INTO drivers (id, name, phone, email, id_card_number, license_number, license_type, license_expiry, deposit_amount, deposit_paid, qualification, qualification_reason, status) VALUES
(uuid_generate_v4(), '张三', '13800138001', 'zhangsan@example.com', '110101199001011234', 'A1234567890', 'C1', NOW() + INTERVAL '365 days', 2000.00, true, true, NULL, 'active'),
(uuid_generate_v4(), '李四', '13800138002', 'lisi@example.com', '110101199002022345', 'A1234567891', 'C1', NOW() + INTERVAL '180 days', 2000.00, true, true, NULL, 'active'),
(uuid_generate_v4(), '王五', '13800138003', 'wangwu@example.com', '110101199003033456', 'A1234567892', 'B2', NOW() + INTERVAL '720 days', 3000.00, true, true, NULL, 'active'),
(uuid_generate_v4(), '赵六', '13800138004', 'zhaoliu@example.com', '110101199004044567', 'A1234567893', 'A1', NOW() + INTERVAL '300 days', 5000.00, true, true, NULL, 'active'),
(uuid_generate_v4(), '钱七', '13800138005', 'qianqi@example.com', '110101199005055678', 'A1234567894', 'C1', NOW() + INTERVAL '90 days', 2000.00, false, false, '押金未缴纳', 'inactive'),
(uuid_generate_v4(), '孙八', '13800138006', 'sunba@example.com', '110101199006066789', 'A1234567895', 'C1', NOW() - INTERVAL '30 days', 2000.00, true, false, '驾驶证已过期', 'inactive');
