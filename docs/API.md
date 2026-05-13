# REST API 文档

## 概述

本系统提供完整的车辆调度与使用服务 REST API，采用 JSON 格式进行数据交互。

- **基础路径**: `/api/v1`
- **数据格式**: `application/json`
- **字符编码**: `UTF-8`

---

## 统一响应格式

### 成功响应
```json
{
  "code": 200,
  "message": "success",
  "data": {
    ...
  }
}
```

### 分页响应
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "list": [],
    "pagination": {
      "page": 1,
      "page_size": 10,
      "total": 100,
      "total_page": 10
    }
  }
}
```

### 错误响应
```json
{
  "code": 400,
  "message": "错误描述信息"
}
```

### 状态码说明
| 状态码 | 说明 |
|--------|------|
| 200 | 请求成功 |
| 400 | 请求参数错误 |
| 401 | 未授权 |
| 403 | 禁止访问 |
| 404 | 资源不存在 |
| 409 | 资源冲突 |
| 500 | 服务器内部错误 |

---

## 1. 车辆管理 API

### 1.1 创建车辆

**POST** `/api/v1/vehicles`

**请求体:**
```json
{
  "plate_number": "京A12345",
  "brand": "大众",
  "model": "帕萨特",
  "year": 2022,
  "color": "黑色",
  "vehicle_type": "car",
  "current_mileage": 15000.50,
  "max_daily_mileage": 200,
  "hourly_rate": 50,
  "daily_rate": 300,
  "over_mileage_fee": 2,
  "vin": "VW123456789012345",
  "insurance_expiry": "2025-12-31T23:59:59Z",
  "maintenance_date": "2024-01-15T00:00:00Z",
  "description": "公司行政用车"
}
```

**响应:**
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "plate_number": "京A12345",
    "brand": "大众",
    "model": "帕萨特",
    "year": 2022,
    "color": "黑色",
    "vehicle_type": "car",
    "status": "available",
    "current_mileage": 15000.50,
    "max_daily_mileage": 200,
    "hourly_rate": 50,
    "daily_rate": 300,
    "over_mileage_fee": 2,
    "vin": "VW123456789012345",
    "insurance_expiry": "2025-12-31T23:59:59Z",
    "maintenance_date": "2024-01-15T00:00:00Z",
    "description": "公司行政用车",
    "created_at": "2024-01-15T10:30:00Z",
    "updated_at": "2024-01-15T10:30:00Z"
  }
}
```

**字段说明:**
| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| plate_number | string | 是 | 车牌号 (唯一) |
| brand | string | 是 | 品牌 |
| model | string | 是 | 型号 |
| year | int | 是 | 年份 |
| color | string | 否 | 颜色 |
| vehicle_type | string | 是 | 车辆类型: car/suv/truck/van/bus |
| current_mileage | float | 否 | 当前里程 (默认0) |
| max_daily_mileage | float | 否 | 每日最大里程 (默认200) |
| hourly_rate | float | 否 | 小时费率 (默认50) |
| daily_rate | float | 否 | 日费率 (默认300) |
| over_mileage_fee | float | 否 | 超里程费/公里 (默认2) |
| vin | string | 是 | 车架号 (唯一) |
| insurance_expiry | string | 否 | 保险到期时间 (ISO 8601) |
| maintenance_date | string | 否 | 保养日期 (ISO 8601) |
| description | string | 否 | 描述 |

---

### 1.2 查询车辆列表

**GET** `/api/v1/vehicles`

**查询参数:**
| 参数 | 类型 | 必填 | 说明 |
|------|------|------|------|
| page | int | 否 | 页码 (默认1) |
| page_size | int | 否 | 每页条数 (默认10) |
| status | string | 否 | 车辆状态筛选 |
| vehicle_type | string | 否 | 车辆类型筛选 |

**响应:**
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "list": [
      {
        "id": "550e8400-e29b-41d4-a716-446655440000",
        "plate_number": "京A12345",
        "brand": "大众",
        "model": "帕萨特",
        "year": 2022,
        "color": "黑色",
        "vehicle_type": "car",
        "status": "available",
        "current_mileage": 15000.50,
        "max_daily_mileage": 200,
        "hourly_rate": 50,
        "daily_rate": 300,
        "over_mileage_fee": 2,
        "vin": "VW123456789012345",
        "created_at": "2024-01-15T10:30:00Z",
        "updated_at": "2024-01-15T10:30:00Z"
      }
    ],
    "pagination": {
      "page": 1,
      "page_size": 10,
      "total": 50,
      "total_page": 5
    }
  }
}
```

**车辆状态枚举:**
- `available` - 可用
- `reserved` - 已预订
- `in_use` - 使用中
- `maintenance` - 维修中
- `damaged` - 损坏
- `retired` - 已退役

---

### 1.3 查询单个车辆

**GET** `/api/v1/vehicles/:id`

**路径参数:**
| 参数 | 类型 | 必填 | 说明 |
|------|------|------|------|
| id | UUID | 是 | 车辆ID |

**响应:** 同创建车辆响应

---

### 1.4 更新车辆

**PUT** `/api/v1/vehicles/:id`

**请求体:** 支持部分字段更新
```json
{
  "status": "maintenance",
  "current_mileage": 16000.50
}
```

**响应:**
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "message": "updated successfully"
  }
}
```

---

### 1.5 删除车辆

**DELETE** `/api/v1/vehicles/:id`

**响应:**
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "message": "deleted successfully"
  }
}
```

> 注意: 采用软删除策略

---

### 1.6 检查车辆可用性

**GET** `/api/v1/vehicles/:id/availability`

**响应:**
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "available": true
  }
}
```

---

## 2. 驾驶员管理 API

### 2.1 创建驾驶员

**POST** `/api/v1/drivers`

**请求体:**
```json
{
  "name": "张三",
  "phone": "13800138001",
  "email": "zhangsan@example.com",
  "id_card_number": "110101199001011234",
  "license_number": "A1234567890",
  "license_type": "C1",
  "license_expiry": "2025-12-31T23:59:59Z",
  "deposit_amount": 2000,
  "deposit_paid": true,
  "qualification": true,
  "qualification_reason": "资质审核通过",
  "status": "active"
}
```

**字段说明:**
| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| name | string | 是 | 姓名 |
| phone | string | 是 | 手机号 (唯一) |
| email | string | 否 | 邮箱 (唯一) |
| id_card_number | string | 是 | 身份证号 (唯一) |
| license_number | string | 是 | 驾驶证号 (唯一) |
| license_type | string | 是 | 准驾车型 |
| license_expiry | string | 是 | 驾驶证到期时间 |
| deposit_amount | float | 否 | 押金金额 (默认0) |
| deposit_paid | bool | 否 | 是否已缴纳押金 (默认false) |
| qualification | bool | 否 | 资质是否通过 (默认false) |
| qualification_reason | string | 否 | 资质审核备注 |
| status | string | 否 | 状态 (默认active) |

---

### 2.2 查询驾驶员列表

**GET** `/api/v1/drivers`

**查询参数:**
| 参数 | 类型 | 必填 | 说明 |
|------|------|------|------|
| page | int | 否 | 页码 |
| page_size | int | 否 | 每页条数 |
| status | string | 否 | 状态筛选 |

**驾驶员状态:**
- `active` - 激活
- `inactive` - 未激活
- `suspended` - 停用

---

### 2.3 查询单个驾驶员

**GET** `/api/v1/drivers/:id`

---

### 2.4 更新驾驶员

**PUT** `/api/v1/drivers/:id`

---

### 2.5 删除驾驶员

**DELETE** `/api/v1/drivers/:id`

---

### 2.6 检查驾驶员资质

**GET** `/api/v1/drivers/:id/qualification`

**响应:**
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "qualified": true,
    "message": "资质审核通过"
  }
}
```

**资质检查条件:**
1. 驾驶员状态为 `active`
2. `qualification = true` (资质审核通过)
3. `deposit_paid = true` (押金已缴纳)

---

## 3. 调度单管理 API

### 3.1 创建调度单

**POST** `/api/v1/dispatch-orders`

**请求体:**
```json
{
  "vehicle_id": "550e8400-e29b-41d4-a716-446655440000",
  "driver_id": "550e8400-e29b-41d4-a716-446655440001",
  "start_time": "2024-01-20T09:00:00Z",
  "end_time": "2024-01-20T18:00:00Z",
  "start_location": "公司总部",
  "end_location": "首都机场T3",
  "purpose": "接送客户",
  "operator_name": "调度员小王"
}
```

**字段说明:**
| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| vehicle_id | UUID | 是 | 车辆ID |
| driver_id | UUID | 是 | 驾驶员ID |
| start_time | string | 是 | 计划开始时间 |
| end_time | string | 是 | 计划结束时间 |
| start_location | string | 是 | 出发地点 |
| end_location | string | 否 | 目的地 |
| purpose | string | 否 | 用车目的 |
| operator_name | string | 否 | 操作员姓名 |

**调度单状态流转:**
```
draft (草稿) → confirmed (已确认) → in_progress (进行中) → completed (已完成)
    ↓
cancelled (已取消)
```

---

### 3.2 查询调度单列表

**GET** `/api/v1/dispatch-orders`

**查询参数:**
| 参数 | 类型 | 必填 | 说明 |
|------|------|------|------|
| page | int | 否 | 页码 |
| page_size | int | 否 | 每页条数 |
| status | string | 否 | 状态筛选 |
| vehicle_id | UUID | 否 | 车辆ID筛选 |
| driver_id | UUID | 否 | 驾驶员ID筛选 |

---

### 3.3 查询单个调度单

**GET** `/api/v1/dispatch-orders/:id`

---

### 3.4 更新调度单

**PUT** `/api/v1/dispatch-orders/:id`

> 注意: 只能更新草稿状态的调度单

---

### 3.5 确认调度单

**POST** `/api/v1/dispatch-orders/:id/confirm`

**响应:**
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "order_no": "DO20240115103000",
    "status": "confirmed",
    ...
  }
}
```

**操作:**
- 调度单状态: `draft` → `confirmed`
- 车辆状态: `available` → `reserved`

---

### 3.6 校验调度单

**GET** `/api/v1/dispatch-orders/:id/validate`

**校验内容:**
1. 调度单状态是否为 `confirmed`
2. 车辆是否未被其他调度单占用
3. 驾驶员资质是否通过
4. 车辆状态是否可用

**响应:**
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "valid": true
  }
}
```

**错误响应示例:**
```json
{
  "code": 400,
  "message": "该车辆已被其他调度单占用"
}
```

---

### 3.7 调度出车

**POST** `/api/v1/dispatch-orders/:id/dispatch`

**请求体:**
```json
{
  "start_mileage": 15050.50,
  "operator_name": "调度员小王"
}
```

**操作:**
1. 执行校验 (同 3.6)
2. 调度单状态: `confirmed` → `in_progress`
3. 记录 `actual_start_time`
4. 记录 `start_mileage`
5. 创建用车记录 (record_type: dispatch)
6. 车辆状态: `reserved` → `in_use`

**响应:**
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "status": "in_progress",
    "actual_start_time": "2024-01-20T09:00:00Z",
    "start_mileage": 15050.50,
    ...
  }
}
```

---

### 3.8 车辆归还

**POST** `/api/v1/dispatch-orders/:id/return`

**请求体:**
```json
{
  "end_mileage": 15300.00,
  "operator_name": "调度员小王"
}
```

**自动处理:**

1. **超时费用计算:**
   - 如果 `actual_end_time > end_time`
   - 超时小时数 = `ceil((actual_end_time - end_time).hours)`
   - 超时费用 = `超时小时数 * hourly_rate`

2. **超里程费用计算:**
   - 实际里程 = `end_mileage - start_mileage`
   - 允许里程 = `max_daily_mileage * 天数`
   - 超里程 = `max(0, 实际里程 - 允许里程)`
   - 超里程费用 = `超里程 * over_mileage_fee`

3. **创建归还检查记录:**
   - 检查状态默认为 `pending`

**响应:**
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "order": {
      "id": "550e8400-e29b-41d4-a716-446655440000",
      "status": "in_progress",
      "actual_end_time": "2024-01-20T18:30:00Z",
      "end_mileage": 15300.00,
      "overtime_fee": 50,
      "over_mileage_fee": 100,
      "total_amount": 450,
      ...
    },
    "inspection": {
      "id": "550e8400-e29b-41d4-a716-446655440002",
      "dispatch_order_id": "550e8400-e29b-41d4-a716-446655440000",
      "inspection_status": "pending",
      "end_mileage": 15300.00,
      ...
    }
  }
}
```

---

### 3.9 取消调度单

**POST** `/api/v1/dispatch-orders/:id/cancel`

**请求体:**
```json
{
  "reason": "客户取消订单"
}
```

**可取消状态:**
- `draft` - 草稿
- `pending` - 待确认
- `confirmed` - 已确认

**操作:**
- 调度单状态: `*` → `cancelled`
- 车辆状态: `reserved/in_use` → `available`

---

## 4. 归还检查 API

### 4.1 查询检查列表

**GET** `/api/v1/inspections`

**查询参数:**
| 参数 | 类型 | 必填 | 说明 |
|------|------|------|------|
| page | int | 否 | 页码 |
| page_size | int | 否 | 每页条数 |
| status | string | 否 | 检查状态 |

**检查状态:**
- `pending` - 待检查
- `passed` - 通过
- `damaged` - 有损坏
- `resolved` - 已解决

---

### 4.2 查询调度单的检查记录

**GET** `/api/v1/inspections/dispatch/:dispatch_id`

---

### 4.3 提交检查结果

**POST** `/api/v1/inspections/dispatch/:dispatch_id/submit`

**请求体:**
```json
{
  "has_damage": true,
  "damage_details": "车身右侧有明显划痕",
  "damages": [
    {
      "damage_type": "scratch",
      "location": "右前车门",
      "severity": "minor",
      "description": "车身右侧有20cm长划痕",
      "estimated_cost": 500
    }
  ],
  "has_violation": true,
  "violation_details": "存在超速违章",
  "violations": [
    {
      "violation_time": "2024-01-20T14:30:00Z",
      "violation_type": "speeding",
      "location": "京藏高速100公里处",
      "description": "超速20%",
      "fine_amount": 200,
      "points_deducted": 3
    }
  ],
  "remarks": "需要驾驶员赔偿车损和违章"
}
```

**字段说明:**

**损坏记录 (damages):**
| 字段 | 类型 | 说明 |
|------|------|------|
| damage_type | string | 类型: scratch/dent/glass/tire/interior/engine/other |
| location | string | 损坏位置 |
| severity | string | 程度: minor/moderate/major/critical |
| description | string | 详细描述 |
| estimated_cost | float | 预估费用 |

**违章记录 (violations):**
| 字段 | 类型 | 说明 |
|------|------|------|
| violation_time | string | 违章时间 |
| violation_type | string | 类型: speeding/red_light/illegal_parking/overload/drunk_driving/other |
| location | string | 违章地点 |
| description | string | 描述 |
| fine_amount | float | 罚款金额 |
| points_deducted | int | 扣分 |

**自动处理:**
1. 如果有损坏:
   - 创建 `damage_records`
   - 创建 `compensation_records` (类型: damage)
   - 更新 `dispatch_orders.damage_fee`
   - 车辆状态: `in_use` → `damaged`
2. 如果有违章:
   - 创建 `violation_records`
   - 创建 `compensation_records` (类型: violation)
   - 更新 `dispatch_orders.violation_fee`
3. 调度单状态: `in_progress` → `completed`
4. 无损坏时车辆状态: `in_use` → `available`

---

## 5. 赔偿管理 API

### 5.1 查询赔偿列表

**GET** `/api/v1/compensations`

**查询参数:**
| 参数 | 类型 | 必填 | 说明 |
|------|------|------|------|
| page | int | 否 | 页码 |
| page_size | int | 否 | 每页条数 |
| status | string | 否 | 状态筛选 |
| driver_id | UUID | 否 | 驾驶员ID筛选 |

**赔偿状态:**
- `pending` - 待支付
- `paid` - 已支付
- `waived` - 已减免
- `disputed` - 有争议
- `resolved` - 已解决

**赔偿类型:**
- `damage` - 车损赔偿
- `violation` - 违章赔偿
- `overtime` - 超时赔偿
- `over_mileage` - 超里程赔偿
- `other` - 其他

---

### 5.2 查询单个赔偿

**GET** `/api/v1/compensations/:id`

---

### 5.3 查询调度单的所有赔偿

**GET** `/api/v1/compensations/dispatch/:dispatch_id`

---

### 5.4 确认支付

**POST** `/api/v1/compensations/:id/pay`

**请求体:**
```json
{
  "payment_method": "cash",
  "transaction_no": "TXN2024012000001",
  "processed_by": "财务小李"
}
```

**操作:**
- 状态: `pending` → `paid`
- 记录支付时间和方式

---

### 5.5 减免赔偿

**POST** `/api/v1/compensations/:id/waive`

**请求体:**
```json
{
  "remarks": "首次违规，予以减免",
  "processed_by": "经理小王"
}
```

**操作:**
- 状态: `pending` → `waived`

---

## 6. 查询统计 API

### 6.1 查询超期调度单

**GET** `/api/v1/overdue-query`

**说明:** 查询所有已超过计划归还时间但未归还的调度单

**响应:**
```json
{
  "code": 200,
  "message": "success",
  "data": [
    {
      "dispatch_order": {
        "id": "550e8400-e29b-41d4-a716-446655440000",
        "order_no": "DO20240120090000",
        "end_time": "2024-01-20T18:00:00Z",
        ...
      },
      "overdue_hours": 2.5,
      "overdue_minutes": 150
    }
  ]
}
```

---

### 6.2 查询超里程调度单

**GET** `/api/v1/overmileage-query`

**说明:** 查询所有使用中但已超过每日里程限制的调度单

**响应:**
```json
{
  "code": 200,
  "message": "success",
  "data": [
    {
      "dispatch_order": {
        "id": "550e8400-e29b-41d4-a716-446655440000",
        "order_no": "DO20240120090000",
        ...
      },
      "actual_mileage": 350,
      "allowed_mileage": 200,
      "over_mileage": 150,
      "over_mileage_fee": 300
    }
  ]
}
```

**计算规则:**
- 实际里程 = 当前车辆里程 - 出车时里程
- 允许里程 = 每日最大里程 × 使用天数
- 超里程 = 实际里程 - 允许里程
- 超里程费用 = 超里程 × 超里程费

---

## 7. 用车记录 API

### 7.1 查询用车记录列表

**GET** `/api/v1/usage-records`

**查询参数:**
| 参数 | 类型 | 必填 | 说明 |
|------|------|------|------|
| page | int | 否 | 页码 |
| page_size | int | 否 | 每页条数 |
| dispatch_order_id | UUID | 否 | 调度单ID筛选 |
| vehicle_id | UUID | 否 | 车辆ID筛选 |
| driver_id | UUID | 否 | 驾驶员ID筛选 |

**记录类型 (record_type):**
- `dispatch` - 出车记录
- `return` - 归还记录
- `checkpoint` - 中间检查点

---

## 8. 审计日志 API

### 8.1 查询审计日志列表

**GET** `/api/v1/audit-logs`

**查询参数:**
| 参数 | 类型 | 必填 | 说明 |
|------|------|------|------|
| page | int | 否 | 页码 |
| page_size | int | 否 | 每页条数 |
| module | string | 否 | 模块筛选 |
| action | string | 否 | 操作类型筛选 |
| user_id | string | 否 | 用户ID筛选 |
| start_time | string | 否 | 开始时间 (ISO 8601) |
| end_time | string | 否 | 结束时间 (ISO 8601) |

**模块枚举 (module):**
- `vehicle` - 车辆
- `driver` - 驾驶员
- `dispatch_order` - 调度单
- `usage_record` - 用车记录
- `return_inspection` - 归还检查
- `damage_record` - 损坏记录
- `compensation_record` - 赔偿记录
- `violation_record` - 违章记录
- `audit_log` - 审计日志

**操作类型 (action):**
- `create` - 创建
- `update` - 更新
- `delete` - 删除
- `query` - 查询
- `dispatch` - 调度
- `return` - 归还

**响应:**
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "list": [
      {
        "id": 1,
        "user_id": "user_001",
        "user_name": "管理员",
        "action": "create",
        "module": "dispatch_order",
        "resource_id": "550e8400-e29b-41d4-a716-446655440000",
        "request_id": "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
        "ip_address": "192.168.1.100",
        "user_agent": "Mozilla/5.0 ...",
        "method": "POST",
        "path": "/api/v1/dispatch-orders",
        "before": null,
        "after": "{\"id\":\"...\",\"status\":\"draft\"}",
        "status": "success",
        "error_msg": null,
        "duration": 150,
        "created_at": "2024-01-20T10:30:00Z"
      }
    ],
    "pagination": {
      ...
    }
  }
}
```

---

### 8.2 查询单个审计日志

**GET** `/api/v1/audit-logs/:id`

---

## 9. 健康检查

### 9.1 服务健康检查

**GET** `/health`

**响应:**
```json
{
  "status": "ok"
}
```

---

## 业务流程示例

### 完整调度流程

1. **创建调度单** (POST `/api/v1/dispatch-orders`)
   - 状态: `draft`

2. **确认调度单** (POST `/api/v1/dispatch-orders/:id/confirm`)
   - 状态: `draft` → `confirmed`
   - 车辆状态: `available` → `reserved`

3. **校验调度单** (GET `/api/v1/dispatch-orders/:id/validate`)
   - 检查车辆是否可用
   - 检查驾驶员资质

4. **调度出车** (POST `/api/v1/dispatch-orders/:id/dispatch`)
   - 状态: `confirmed` → `in_progress`
   - 车辆状态: `reserved` → `in_use`
   - 记录出车里程

5. **车辆归还** (POST `/api/v1/dispatch-orders/:id/return`)
   - 自动计算超时/超里程费用
   - 创建待检查记录

6. **车况检查** (POST `/api/v1/inspections/dispatch/:id/submit`)
   - 记录车损/违章
   - 自动创建赔偿记录
   - 调度单状态: `in_progress` → `completed`
   - 车辆状态: `in_use` → `available` 或 `damaged`

7. **赔偿处理** (POST `/api/v1/compensations/:id/pay` 或 `/waive`)
   - 处理赔偿支付或减免

---

## 常见错误

| 错误信息 | 说明 |
|----------|------|
| 该车辆已被其他调度单占用 | 车辆冲突，需要选择其他车辆 |
| 驾驶员资质未审核通过 | 需要先完成驾驶员资质审核 |
| 驾驶员押金未缴纳 | 需要先缴纳押金 |
| 调度单不是草稿或待确认状态，无法出车 | 状态校验失败 |
| 只能取消草稿、待确认或已确认状态的调度单 | 进行中/已完成的调度单不可取消 |
| 检查已完成，不能重复提交 | 检查记录已存在 |

---

## 并发控制

### 调度并发保护

系统采用以下机制防止同一车辆被重复调度：

1. **数据库事务隔离**: 使用 GORM 事务确保原子性
2. **状态检查**: 出车前检查车辆是否有进行中的调度单
3. **车辆状态同步**: 调度单状态与车辆状态联动

### 并发测试用例

详见 `tests/dispatch_concurrent_test.go`

测试覆盖场景：
- 多并发同时调度同一辆车
- 并发检查车辆可用性
- 归还与新调度的并发
- 数据库事务隔离级别

---

## 请求头

| 头名称 | 说明 |
|--------|------|
| Content-Type | `application/json` |
| X-Request-ID | 响应头，包含请求追踪ID |

---

## 响应头

| 头名称 | 说明 |
|--------|------|
| X-Request-ID | 请求唯一标识，用于问题排查 |

---

## 版本历史

| 版本 | 日期 | 说明 |
|------|------|------|
| 1.0.0 | 2024-01-15 | 初始版本 |
