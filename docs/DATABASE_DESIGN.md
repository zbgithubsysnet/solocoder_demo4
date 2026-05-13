# 数据库表结构设计文档

## 概述

本系统使用 PostgreSQL 作为数据库，采用 UUID 作为主键，使用软删除策略。

## 表结构

### 1. 车辆表 (vehicles)

用于存储车辆库存信息。

| 字段名 | 类型 | 约束 | 说明 |
|--------|------|------|------|
| id | UUID | PRIMARY KEY, DEFAULT uuid_generate_v4() | 主键 |
| plate_number | VARCHAR(20) | NOT NULL, UNIQUE | 车牌号 |
| brand | VARCHAR(50) | NOT NULL | 品牌 |
| model | VARCHAR(50) | NOT NULL | 型号 |
| year | INTEGER | NOT NULL | 年份 |
| color | VARCHAR(30) | | 颜色 |
| vehicle_type | VARCHAR(20) | NOT NULL | 车辆类型 (car/suv/truck/van/bus) |
| status | VARCHAR(20) | NOT NULL, DEFAULT 'available' | 状态 |
| current_mileage | DECIMAL(10,2) | NOT NULL, DEFAULT 0 | 当前里程 |
| max_daily_mileage | DECIMAL(10,2) | NOT NULL, DEFAULT 200 | 每日最大里程限制 |
| hourly_rate | DECIMAL(10,2) | NOT NULL, DEFAULT 50 | 小时费率 |
| daily_rate | DECIMAL(10,2) | NOT NULL, DEFAULT 300 | 日费率 |
| over_mileage_fee | DECIMAL(10,2) | NOT NULL, DEFAULT 2 | 超里程费 (元/公里) |
| vin | VARCHAR(50) | NOT NULL, UNIQUE | 车架号 |
| insurance_expiry | TIMESTAMP | | 保险到期时间 |
| maintenance_date | TIMESTAMP | | 保养日期 |
| description | TEXT | | 描述 |
| created_at | TIMESTAMP | NOT NULL, DEFAULT CURRENT_TIMESTAMP | 创建时间 |
| updated_at | TIMESTAMP | NOT NULL, DEFAULT CURRENT_TIMESTAMP | 更新时间 |
| deleted_at | TIMESTAMP | | 删除时间 (软删除) |

**状态枚举 (status):**
- `available` - 可用
- `reserved` - 已预订
- `in_use` - 使用中
- `maintenance` - 维修中
- `damaged` - 损坏
- `retired` - 已退役

**索引:**
- idx_vehicles_status (status)
- idx_vehicles_type (vehicle_type)
- idx_vehicles_deleted (deleted_at)
- UNIQUE (plate_number)
- UNIQUE (vin)

---

### 2. 驾驶员表 (drivers)

用于存储驾驶员信息和资质状态。

| 字段名 | 类型 | 约束 | 说明 |
|--------|------|------|------|
| id | UUID | PRIMARY KEY, DEFAULT uuid_generate_v4() | 主键 |
| name | VARCHAR(100) | NOT NULL | 姓名 |
| phone | VARCHAR(20) | NOT NULL, UNIQUE | 手机号 |
| email | VARCHAR(100) | UNIQUE | 邮箱 |
| id_card_number | VARCHAR(30) | NOT NULL, UNIQUE | 身份证号 |
| license_number | VARCHAR(30) | NOT NULL, UNIQUE | 驾驶证号 |
| license_type | VARCHAR(10) | NOT NULL | 准驾车型 |
| license_expiry | TIMESTAMP | NOT NULL | 驾驶证到期时间 |
| deposit_amount | DECIMAL(10,2) | NOT NULL, DEFAULT 0 | 押金金额 |
| deposit_paid | BOOLEAN | NOT NULL, DEFAULT FALSE | 是否已缴纳押金 |
| qualification | BOOLEAN | NOT NULL, DEFAULT FALSE | 资质是否通过 |
| qualification_reason | TEXT | | 资质审核备注 |
| status | VARCHAR(20) | NOT NULL, DEFAULT 'active' | 状态 |
| created_at | TIMESTAMP | NOT NULL, DEFAULT CURRENT_TIMESTAMP | 创建时间 |
| updated_at | TIMESTAMP | NOT NULL, DEFAULT CURRENT_TIMESTAMP | 更新时间 |
| deleted_at | TIMESTAMP | | 删除时间 (软删除) |

**状态枚举 (status):**
- `active` - 激活
- `inactive` - 未激活
- `suspended` - 停用

**索引:**
- idx_drivers_status (status)
- idx_drivers_phone (phone)
- idx_drivers_deleted (deleted_at)
- UNIQUE (phone)
- UNIQUE (email)
- UNIQUE (id_card_number)
- UNIQUE (license_number)

---

### 3. 调度单表 (dispatch_orders)

核心业务表，用于管理车辆调度订单。

| 字段名 | 类型 | 约束 | 说明 |
|--------|------|------|------|
| id | UUID | PRIMARY KEY, DEFAULT uuid_generate_v4() | 主键 |
| order_no | VARCHAR(50) | NOT NULL, UNIQUE | 订单编号 |
| vehicle_id | UUID | NOT NULL, REFERENCES vehicles(id) | 车辆ID |
| driver_id | UUID | NOT NULL, REFERENCES drivers(id) | 驾驶员ID |
| start_time | TIMESTAMP | NOT NULL | 计划开始时间 |
| end_time | TIMESTAMP | NOT NULL | 计划结束时间 |
| actual_start_time | TIMESTAMP | | 实际开始时间 |
| actual_end_time | TIMESTAMP | | 实际结束时间 |
| start_mileage | DECIMAL(10,2) | | 出车时里程 |
| end_mileage | DECIMAL(10,2) | | 归还时里程 |
| start_location | VARCHAR(200) | NOT NULL | 出发地点 |
| end_location | VARCHAR(200) | | 目的地 |
| purpose | VARCHAR(500) | | 用车目的 |
| status | VARCHAR(20) | NOT NULL, DEFAULT 'draft' | 状态 |
| total_amount | DECIMAL(10,2) | NOT NULL, DEFAULT 0 | 总费用 |
| overtime_fee | DECIMAL(10,2) | NOT NULL, DEFAULT 0 | 超时费用 |
| over_mileage_fee | DECIMAL(10,2) | NOT NULL, DEFAULT 0 | 超里程费用 |
| damage_fee | DECIMAL(10,2) | NOT NULL, DEFAULT 0 | 车损赔偿费 |
| violation_fee | DECIMAL(10,2) | NOT NULL, DEFAULT 0 | 违章罚款 |
| paid_amount | DECIMAL(10,2) | NOT NULL, DEFAULT 0 | 已支付金额 |
| remarks | TEXT | | 备注 |
| operator_id | UUID | REFERENCES users(id) | 操作员ID |
| operator_name | VARCHAR(100) | | 操作员姓名 |
| created_at | TIMESTAMP | NOT NULL, DEFAULT CURRENT_TIMESTAMP | 创建时间 |
| updated_at | TIMESTAMP | NOT NULL, DEFAULT CURRENT_TIMESTAMP | 更新时间 |
| deleted_at | TIMESTAMP | | 删除时间 (软删除) |

**状态枚举 (status):**
- `draft` - 草稿
- `pending` - 待确认
- `confirmed` - 已确认
- `in_progress` - 进行中
- `completed` - 已完成
- `cancelled` - 已取消

**索引:**
- idx_dispatch_orders_status (status)
- idx_dispatch_orders_vehicle (vehicle_id)
- idx_dispatch_orders_driver (driver_id)
- idx_dispatch_orders_start (start_time)
- idx_dispatch_orders_end (end_time)
- idx_dispatch_orders_deleted (deleted_at)
- UNIQUE (order_no)

---

### 4. 用车记录表 (usage_records)

记录车辆使用过程中的状态快照。

| 字段名 | 类型 | 约束 | 说明 |
|--------|------|------|------|
| id | UUID | PRIMARY KEY, DEFAULT uuid_generate_v4() | 主键 |
| dispatch_order_id | UUID | NOT NULL, REFERENCES dispatch_orders(id) | 调度单ID |
| vehicle_id | UUID | NOT NULL, REFERENCES vehicles(id) | 车辆ID |
| driver_id | UUID | NOT NULL, REFERENCES drivers(id) | 驾驶员ID |
| record_time | TIMESTAMP | NOT NULL | 记录时间 |
| location | VARCHAR(200) | | 位置 |
| mileage | DECIMAL(10,2) | | 里程数 |
| fuel_level | DECIMAL(5,2) | | 油量 (0-100%) |
| description | TEXT | | 描述 |
| record_type | VARCHAR(20) | NOT NULL | 记录类型 |
| created_at | TIMESTAMP | NOT NULL, DEFAULT CURRENT_TIMESTAMP | 创建时间 |
| updated_at | TIMESTAMP | NOT NULL, DEFAULT CURRENT_TIMESTAMP | 更新时间 |
| deleted_at | TIMESTAMP | | 删除时间 (软删除) |

**记录类型 (record_type):**
- `dispatch` - 出车记录
- `return` - 归还记录
- `checkpoint` - 中间检查点

**索引:**
- idx_usage_records_dispatch (dispatch_order_id)
- idx_usage_records_vehicle (vehicle_id)
- idx_usage_records_time (record_time)
- idx_usage_records_deleted (deleted_at)

---

### 5. 归还检查表 (return_inspections)

车辆归还时的车况检查记录。

| 字段名 | 类型 | 约束 | 说明 |
|--------|------|------|------|
| id | UUID | PRIMARY KEY, DEFAULT uuid_generate_v4() | 主键 |
| dispatch_order_id | UUID | NOT NULL, UNIQUE, REFERENCES dispatch_orders(id) | 调度单ID |
| vehicle_id | UUID | NOT NULL, REFERENCES vehicles(id) | 车辆ID |
| driver_id | UUID | NOT NULL, REFERENCES drivers(id) | 驾驶员ID |
| inspection_time | TIMESTAMP | NOT NULL | 检查时间 |
| inspector_name | VARCHAR(100) | NOT NULL | 检查员姓名 |
| inspection_status | VARCHAR(20) | NOT NULL | 检查状态 |
| end_mileage | DECIMAL(10,2) | NOT NULL | 归还时里程 |
| fuel_level | DECIMAL(5,2) | | 油量 |
| has_damage | BOOLEAN | NOT NULL, DEFAULT FALSE | 是否有损坏 |
| damage_details | TEXT | | 损坏详情 |
| has_violation | BOOLEAN | NOT NULL, DEFAULT FALSE | 是否有违章 |
| violation_details | TEXT | | 违章详情 |
| remarks | TEXT | | 备注 |
| created_at | TIMESTAMP | NOT NULL, DEFAULT CURRENT_TIMESTAMP | 创建时间 |
| updated_at | TIMESTAMP | NOT NULL, DEFAULT CURRENT_TIMESTAMP | 更新时间 |
| deleted_at | TIMESTAMP | | 删除时间 (软删除) |

**检查状态 (inspection_status):**
- `pending` - 待检查
- `passed` - 通过
- `damaged` - 有损坏
- `resolved` - 已解决

**索引:**
- idx_return_inspections_dispatch (dispatch_order_id)
- idx_return_inspections_vehicle (vehicle_id)
- idx_return_inspections_status (inspection_status)
- idx_return_inspections_deleted (deleted_at)
- UNIQUE (dispatch_order_id)

---

### 6. 损坏记录表 (damage_records)

记录车辆损坏详情。

| 字段名 | 类型 | 约束 | 说明 |
|--------|------|------|------|
| id | UUID | PRIMARY KEY, DEFAULT uuid_generate_v4() | 主键 |
| inspection_id | UUID | NOT NULL, REFERENCES return_inspections(id) | 检查ID |
| vehicle_id | UUID | NOT NULL, REFERENCES vehicles(id) | 车辆ID |
| dispatch_order_id | UUID | NOT NULL, REFERENCES dispatch_orders(id) | 调度单ID |
| damage_type | VARCHAR(20) | NOT NULL | 损坏类型 |
| location | VARCHAR(100) | | 损坏位置 |
| severity | VARCHAR(20) | NOT NULL | 严重程度 |
| description | TEXT | NOT NULL | 描述 |
| estimated_cost | DECIMAL(10,2) | NOT NULL, DEFAULT 0 | 预估费用 |
| actual_cost | DECIMAL(10,2) | NOT NULL, DEFAULT 0 | 实际费用 |
| resolved | BOOLEAN | NOT NULL, DEFAULT FALSE | 是否已解决 |
| resolved_at | TIMESTAMP | | 解决时间 |
| resolved_by | VARCHAR(100) | | 解决人 |
| remarks | TEXT | | 备注 |
| created_at | TIMESTAMP | NOT NULL, DEFAULT CURRENT_TIMESTAMP | 创建时间 |
| updated_at | TIMESTAMP | NOT NULL, DEFAULT CURRENT_TIMESTAMP | 更新时间 |
| deleted_at | TIMESTAMP | | 删除时间 (软删除) |

**损坏类型 (damage_type):**
- `scratch` - 划痕
- `dent` - 凹陷
- `glass` - 玻璃破损
- `tire` - 轮胎损坏
- `interior` - 内饰损坏
- `engine` - 发动机故障
- `other` - 其他

**严重程度 (severity):**
- `minor` - 轻微
- `moderate` - 中等
- `major` - 严重
- `critical` - 危急

**索引:**
- idx_damage_records_inspection (inspection_id)
- idx_damage_records_vehicle (vehicle_id)
- idx_damage_records_dispatch (dispatch_order_id)
- idx_damage_records_resolved (resolved)
- idx_damage_records_deleted (deleted_at)

---

### 7. 赔偿记录表 (compensation_records)

管理各类赔偿/费用。

| 字段名 | 类型 | 约束 | 说明 |
|--------|------|------|------|
| id | UUID | PRIMARY KEY, DEFAULT uuid_generate_v4() | 主键 |
| dispatch_order_id | UUID | NOT NULL, REFERENCES dispatch_orders(id) | 调度单ID |
| damage_record_id | UUID | REFERENCES damage_records(id) | 损坏记录ID |
| driver_id | UUID | NOT NULL, REFERENCES drivers(id) | 驾驶员ID |
| vehicle_id | UUID | NOT NULL, REFERENCES vehicles(id) | 车辆ID |
| compensation_type | VARCHAR(30) | NOT NULL | 赔偿类型 |
| amount | DECIMAL(10,2) | NOT NULL | 金额 |
| status | VARCHAR(20) | NOT NULL, DEFAULT 'pending' | 状态 |
| paid_at | TIMESTAMP | | 支付时间 |
| payment_method | VARCHAR(50) | | 支付方式 |
| transaction_no | VARCHAR(100) | | 交易号 |
| description | TEXT | | 描述 |
| remarks | TEXT | | 备注 |
| processed_by | VARCHAR(100) | | 处理人 |
| created_at | TIMESTAMP | NOT NULL, DEFAULT CURRENT_TIMESTAMP | 创建时间 |
| updated_at | TIMESTAMP | NOT NULL, DEFAULT CURRENT_TIMESTAMP | 更新时间 |
| deleted_at | TIMESTAMP | | 删除时间 (软删除) |

**赔偿类型 (compensation_type):**
- `damage` - 车损赔偿
- `violation` - 违章赔偿
- `overtime` - 超时赔偿
- `over_mileage` - 超里程赔偿
- `other` - 其他

**状态枚举 (status):**
- `pending` - 待支付
- `paid` - 已支付
- `waived` - 已减免
- `disputed` - 有争议
- `resolved` - 已解决

**索引:**
- idx_compensation_dispatch (dispatch_order_id)
- idx_compensation_driver (driver_id)
- idx_compensation_status (status)
- idx_compensation_deleted (deleted_at)

---

### 8. 违章记录表 (violation_records)

记录交通违章信息。

| 字段名 | 类型 | 约束 | 说明 |
|--------|------|------|------|
| id | UUID | PRIMARY KEY, DEFAULT uuid_generate_v4() | 主键 |
| dispatch_order_id | UUID | NOT NULL, REFERENCES dispatch_orders(id) | 调度单ID |
| vehicle_id | UUID | NOT NULL, REFERENCES vehicles(id) | 车辆ID |
| driver_id | UUID | NOT NULL, REFERENCES drivers(id) | 驾驶员ID |
| violation_time | TIMESTAMP | NOT NULL | 违章时间 |
| violation_type | VARCHAR(30) | NOT NULL | 违章类型 |
| location | VARCHAR(200) | | 违章地点 |
| description | TEXT | | 描述 |
| fine_amount | DECIMAL(10,2) | NOT NULL, DEFAULT 0 | 罚款金额 |
| points_deducted | INTEGER | NOT NULL, DEFAULT 0 | 扣分 |
| status | VARCHAR(20) | NOT NULL, DEFAULT 'pending' | 状态 |
| processed_by | VARCHAR(100) | | 处理人 |
| remarks | TEXT | | 备注 |
| created_at | TIMESTAMP | NOT NULL, DEFAULT CURRENT_TIMESTAMP | 创建时间 |
| updated_at | TIMESTAMP | NOT NULL, DEFAULT CURRENT_TIMESTAMP | 更新时间 |
| deleted_at | TIMESTAMP | | 删除时间 (软删除) |

**违章类型 (violation_type):**
- `speeding` - 超速
- `red_light` - 闯红灯
- `illegal_parking` - 违停
- `overload` - 超载
- `drunk_driving` - 酒驾
- `other` - 其他

**索引:**
- idx_violation_dispatch (dispatch_order_id)
- idx_violation_vehicle (vehicle_id)
- idx_violation_driver (driver_id)
- idx_violation_time (violation_time)
- idx_violation_status (status)
- idx_violation_deleted (deleted_at)

---

### 9. 审计日志表 (audit_logs)

记录所有系统操作日志。

| 字段名 | 类型 | 约束 | 说明 |
|--------|------|------|------|
| id | BIGSERIAL | PRIMARY KEY | 主键 (自增) |
| user_id | VARCHAR(100) | | 用户ID |
| user_name | VARCHAR(100) | | 用户名 |
| action | VARCHAR(50) | NOT NULL | 操作类型 |
| module | VARCHAR(50) | NOT NULL | 模块 |
| resource_id | UUID | | 资源ID |
| request_id | VARCHAR(100) | | 请求ID |
| ip_address | VARCHAR(50) | | IP地址 |
| user_agent | VARCHAR(500) | | User-Agent |
| method | VARCHAR(10) | | HTTP方法 |
| path | VARCHAR(200) | | 请求路径 |
| before | TEXT | | 操作前数据 (JSON) |
| after | TEXT | | 操作后数据 (JSON) |
| status | VARCHAR(20) | | 状态 (success/error) |
| error_msg | TEXT | | 错误信息 |
| duration | BIGINT | | 耗时 (毫秒) |
| created_at | TIMESTAMP | NOT NULL, DEFAULT CURRENT_TIMESTAMP | 创建时间 |

**索引:**
- idx_audit_user (user_id)
- idx_audit_action (action)
- idx_audit_module (module)
- idx_audit_resource (resource_id)
- idx_audit_created (created_at)

---

## 触发器

### 自动更新时间戳触发器

所有表都有 `updated_at` 字段自动更新触发器：

```sql
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ language 'plpgsql';

CREATE TRIGGER update_<table>_updated_at BEFORE UPDATE ON <table>
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
```

---

## 业务规则

### 调度校验规则

1. **车辆重复调度校验**：同一车辆不能同时有两个进行中的调度单
   - 检查条件：`status IN ('pending', 'confirmed', 'in_progress')`

2. **调度单状态校验**：只有已确认 (`confirmed`) 的调度单才能出车

3. **驾驶员资质校验**：
   - 驾驶员状态必须为 `active`
   - `qualification = true` (资质审核通过)
   - `deposit_paid = true` (押金已缴纳)

4. **车辆状态校验**：车辆状态必须为 `available`

### 归还自动处理

1. **超时费用计算**：
   - 如果 `actual_end_time > end_time`
   - 超时小时数：`ceil((actual_end_time - end_time).hours)`
   - 超时费用：`超时小时数 * hourly_rate`

2. **超里程费用计算**：
   - 实际行驶里程：`end_mileage - start_mileage`
   - 允许最大里程：`max_daily_mileage * (end_time - start_time).days`
   - 超里程：`max(0, 实际里程 - 允许里程)`
   - 超里程费用：`超里程 * over_mileage_fee`

3. **车损处理**：
   - 创建 `damage_records` 记录
   - 创建 `compensation_records` 赔偿记录 (类型: damage)
   - 更新车辆状态为 `damaged`

4. **违章处理**：
   - 创建 `violation_records` 记录
   - 创建 `compensation_records` 赔偿记录 (类型: violation)

---

## 数据关系图

```
vehicles (1) <----- (N) dispatch_orders (N) -----> (1) drivers
    |                          |
    |                          |
    |                          +---- (1) <----- (N) usage_records
    |                          |
    |                          +---- (1) <----- (1) return_inspections
    |                                               |
    |                                               +---- (1) <----- (N) damage_records
    |                                                                    |
    +--------------------------------------------------------------------+
                                                                         |
                            compensation_records (N) --------------------+
                                    |
violation_records (N) -------------+
```
