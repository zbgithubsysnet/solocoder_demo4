# 车辆调度与使用服务

基于 Go + Gin + PostgreSQL 的车辆调度与使用管理系统。

## 功能特性

- ✅ 车辆库存管理（CRUD）
- ✅ 驾驶员管理与资质审核
- ✅ 调度单创建、确认、出车、归还
- ✅ 用车记录追踪
- ✅ 归还车况检查
- ✅ 违章/损坏赔偿处理
- ✅ 超期/超里程自动查询与费用计算
- ✅ 操作审计日志
- ✅ 并发调度竞态条件测试

## 技术栈

- **语言**: Go 1.21+
- **Web 框架**: Gin
- **数据库**: PostgreSQL
- **ORM**: GORM
- **数据库迁移**: 原生 SQL 脚本
- **测试**: testify

## 项目结构

```
solocoder_demo4/
├── config/                  # 配置模块
│   ├── config.go            # 配置加载
│   └── database.go          # 数据库连接
├── models/                  # 数据模型
│   └── models.go            # 所有表结构定义
├── services/                # 业务逻辑层
│   ├── vehicle_service.go   # 车辆服务
│   ├── driver_service.go    # 驾驶员服务
│   ├── dispatch_service.go  # 调度服务
│   ├── inspection_service.go# 检查服务
│   ├── compensation_service.go # 赔偿服务
│   └── query_service.go     # 查询统计服务
├── handlers/                # HTTP 控制器
│   ├── vehicle_handler.go
│   ├── driver_handler.go
│   ├── dispatch_handler.go
│   ├── inspection_handler.go
│   ├── compensation_handler.go
│   └── query_handler.go
├── middleware/              # 中间件
│   └── audit.go             # 审计日志中间件
├── utils/                   # 工具类
│   └── response.go          # 统一响应格式
├── router/                  # 路由
│   └── router.go            # 路由配置
├── migrations/              # 数据库迁移脚本
│   ├── 001_init_schema.up.sql
│   └── 002_seed_data.sql    # 测试数据
├── tests/                   # 测试用例
│   └── dispatch_concurrent_test.go
├── docs/                    # 文档
│   ├── DATABASE_DESIGN.md   # 数据库设计文档
│   └── API.md               # REST API 文档
├── main.go                  # 程序入口
├── go.mod
├── go.sum
├── .env.example             # 环境变量示例
└── README.md
```

## 快速开始

### 1. 环境准备

确保已安装：
- Go 1.21+
- PostgreSQL 12+

### 2. 数据库准备

```sql
-- 创建数据库
CREATE DATABASE vehicle_dispatch;

-- 连接到数据库
\c vehicle_dispatch

-- 创建 UUID 扩展
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
```

### 3. 配置环境变量

复制环境变量示例文件：

```bash
cp .env.example .env
```

编辑 `.env` 文件：

```env
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=vehicle_dispatch
DB_SSLMODE=disable

SERVER_PORT=8080
LOG_LEVEL=info
```

### 4. 执行数据库迁移

使用 PostgreSQL 客户端执行迁移脚本：

```bash
psql -U postgres -d vehicle_dispatch -f migrations/001_init_schema.up.sql
```

### 5. （可选）导入测试数据

```bash
psql -U postgres -d vehicle_dispatch -f migrations/002_seed_data.sql
```

### 6. 安装依赖并启动项目

```bash
# 安装依赖
go mod tidy

# 启动服务
go run main.go
```

服务将在 `http://localhost:8080` 启动。

### 7. 健康检查

```bash
curl http://localhost:8080/health
```

响应：
```json
{
  "status": "ok"
}
```

## 核心业务流程

### 完整调度流程

```
1. 创建调度单 (POST /api/v1/dispatch-orders)
   └─ 状态: draft

2. 确认调度单 (POST /api/v1/dispatch-orders/:id/confirm)
   ├─ 调度单状态: draft → confirmed
   └─ 车辆状态: available → reserved

3. 校验调度单 (GET /api/v1/dispatch-orders/:id/validate)
   ├─ 检查车辆是否可用
   ├─ 检查驾驶员资质
   └─ 检查车辆状态

4. 调度出车 (POST /api/v1/dispatch-orders/:id/dispatch)
   ├─ 调度单状态: confirmed → in_progress
   ├─ 车辆状态: reserved → in_use
   ├─ 记录出车里程
   └─ 创建用车记录

5. 车辆归还 (POST /api/v1/dispatch-orders/:id/return)
   ├─ 自动计算超时费用
   ├─ 自动计算超里程费用
   └─ 创建归还检查记录

6. 车况检查 (POST /api/v1/inspections/dispatch/:id/submit)
   ├─ 记录车损/违章
   ├─ 自动创建赔偿记录
   ├─ 调度单状态: in_progress → completed
   └─ 车辆状态: in_use → available 或 damaged

7. 赔偿处理 (POST /api/v1/compensations/:id/pay 或 /waive)
   └─ 处理赔偿支付或减免
```

### 调度校验规则

出车前必须满足以下条件：

1. **调度单状态**: 必须是 `confirmed`（已确认）
2. **车辆可用性**: 同一车辆不能有其他进行中的调度单
3. **驾驶员资质**:
   - 驾驶员状态为 `active`
   - `qualification = true`（资质审核通过）
   - `deposit_paid = true`（押金已缴纳）
4. **车辆状态**: 必须是 `available`

### 自动费用计算

#### 超时费用
```
超时小时数 = ceil((实际归还时间 - 计划归还时间).hours)
超时费用 = 超时小时数 × 小时费率
```

#### 超里程费用
```
实际里程 = 归还时里程 - 出车时里程
允许里程 = 每日最大里程 × 使用天数
超里程 = max(0, 实际里程 - 允许里程)
超里程费用 = 超里程 × 超里程费(元/公里)
```

## API 使用示例

### 1. 查询可用车辆

```bash
curl -X GET http://localhost:8080/api/v1/vehicles?status=available
```

### 2. 创建驾驶员

```bash
curl -X POST http://localhost:8080/api/v1/drivers \
  -H "Content-Type: application/json" \
  -d '{
    "name": "张三",
    "phone": "13800138001",
    "id_card_number": "110101199001011234",
    "license_number": "A1234567890",
    "license_type": "C1",
    "license_expiry": "2025-12-31T23:59:59Z",
    "deposit_amount": 2000,
    "deposit_paid": true,
    "qualification": true,
    "status": "active"
  }'
```

### 3. 创建调度单

```bash
curl -X POST http://localhost:8080/api/v1/dispatch-orders \
  -H "Content-Type: application/json" \
  -d '{
    "vehicle_id": "550e8400-e29b-41d4-a716-446655440000",
    "driver_id": "550e8400-e29b-41d4-a716-446655440001",
    "start_time": "2024-01-20T09:00:00Z",
    "end_time": "2024-01-20T18:00:00Z",
    "start_location": "公司总部",
    "end_location": "首都机场T3",
    "purpose": "接送客户",
    "operator_name": "调度员小王"
  }'
```

### 4. 确认调度单

```bash
curl -X POST http://localhost:8080/api/v1/dispatch-orders/<order_id>/confirm
```

### 5. 调度出车

```bash
curl -X POST http://localhost:8080/api/v1/dispatch-orders/<order_id>/dispatch \
  -H "Content-Type: application/json" \
  -d '{
    "start_mileage": 15050.50,
    "operator_name": "调度员小王"
  }'
```

### 6. 车辆归还

```bash
curl -X POST http://localhost:8080/api/v1/dispatch-orders/<order_id>/return \
  -H "Content-Type: application/json" \
  -d '{
    "end_mileage": 15300.00,
    "operator_name": "调度员小王"
  }'
```

### 7. 提交车况检查

```bash
curl -X POST http://localhost:8080/api/v1/inspections/dispatch/<order_id>/submit \
  -H "Content-Type: application/json" \
  -d '{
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
  }'
```

### 8. 查询超期调度单

```bash
curl http://localhost:8080/api/v1/overdue-query
```

### 9. 查询超里程调度单

```bash
curl http://localhost:8080/api/v1/overmileage-query
```

### 10. 查询审计日志

```bash
curl "http://localhost:8080/api/v1/audit-logs?module=dispatch_order&action=create"
```

## 并发测试

### 运行测试

```bash
# 创建测试数据库
psql -U postgres -c "CREATE DATABASE vehicle_dispatch_test;"

# 运行并发测试
go test -v ./tests/...
```

### 测试用例说明

| 测试用例 | 说明 |
|---------|------|
| TestConcurrentVehicleDispatch | 多并发同时调度同一辆车，验证只有1个成功 |
| TestConcurrentVehicleAvailability | 并发检查车辆可用性 |
| TestConcurrentReturnAndDispatch | 归还与新调度的并发场景 |
| TestDatabaseTransactionIsolation | 数据库事务隔离级别测试 |

### 并发保护机制

系统通过以下方式防止并发调度冲突：

1. **数据库事务**: 所有关键操作在事务中执行
2. **状态检查**: 出车前检查车辆状态和活跃调度单
3. **原子更新**: 使用 GORM 的事务确保原子性
4. **状态联动**: 调度单状态与车辆状态同步更新

## 审计日志

系统自动记录所有操作日志，包含：

- 用户信息（用户ID、用户名）
- 操作信息（操作类型、模块、资源ID）
- 请求信息（请求ID、IP地址、User-Agent、方法、路径）
- 数据变更（操作前、操作后）
- 执行结果（状态、错误信息、耗时）

### 查询审计日志示例

```bash
# 查询调度模块的创建操作
curl "http://localhost:8080/api/v1/audit-logs?module=dispatch_order&action=create"

# 查询特定用户的操作
curl "http://localhost:8080/api/v1/audit-logs?user_id=user_001"

# 按时间范围查询
curl "http://localhost:8080/api/v1/audit-logs?start_time=2024-01-01T00:00:00Z&end_time=2024-01-31T23:59:59Z"
```

## API 文档

完整的 REST API 文档请参考 [docs/API.md](docs/API.md)

## 数据库设计

详细的数据库表结构设计请参考 [docs/DATABASE_DESIGN.md](docs/DATABASE_DESIGN.md)

### 核心表

| 表名 | 说明 |
|------|------|
| vehicles | 车辆库存表 |
| drivers | 驾驶员表 |
| dispatch_orders | 调度单表 |
| usage_records | 用车记录表 |
| return_inspections | 归还检查表 |
| damage_records | 损坏记录表 |
| compensation_records | 赔偿记录表 |
| violation_records | 违章记录表 |
| audit_logs | 审计日志表 |

## 枚举值说明

### 车辆状态 (vehicle_status)
- `available` - 可用
- `reserved` - 已预订
- `in_use` - 使用中
- `maintenance` - 维修中
- `damaged` - 损坏
- `retired` - 已退役

### 调度单状态 (dispatch_status)
- `draft` - 草稿
- `pending` - 待确认
- `confirmed` - 已确认
- `in_progress` - 进行中
- `completed` - 已完成
- `cancelled` - 已取消

### 检查状态 (inspection_status)
- `pending` - 待检查
- `passed` - 通过
- `damaged` - 有损坏
- `resolved` - 已解决

### 赔偿状态 (compensation_status)
- `pending` - 待支付
- `paid` - 已支付
- `waived` - 已减免
- `disputed` - 有争议
- `resolved` - 已解决

## 故障排查

### 常见问题

1. **数据库连接失败**
   - 检查 PostgreSQL 服务是否运行
   - 验证 `.env` 中的数据库配置
   - 确认数据库用户权限

2. **调度出车失败**
   - 检查车辆状态是否为 `available`
   - 确认驾驶员 `deposit_paid = true` 且 `qualification = true`
   - 检查是否有其他进行中的调度单占用该车辆

3. **并发调度冲突**
   - 系统已内置并发保护，同一车辆只能被成功调度一次
   - 查看返回的错误信息确定具体原因

## 许可证

本项目仅供学习和参考使用。

## 联系方式

如有问题或建议，请提交 Issue。
