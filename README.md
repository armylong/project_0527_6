# 表资产轮值覆盖率 API 服务

数据平台后端服务，用于汇总 owner 轮值、缺席、换班和订阅人影响，为内部门户提供覆盖率和风险接口。

## 技术栈

- **语言**: Go 1.21+
- **Web框架**: Gin
- **数据库**: SQLite
- **架构**: 分层架构 (Handler -> Service -> Repository)

## 项目结构

```
.
├── src/
│   ├── database/          # 数据库连接和迁移
│   ├── handlers/          # HTTP 处理器
│   ├── models/            # 领域模型
│   ├── repositories/      # 数据访问层
│   ├── routes/            # 路由配置
│   ├── schemas/           # DTO 和请求/响应结构
│   ├── seed/              # 种子数据
│   └── services/          # 业务逻辑层
├── tests/                 # 测试文件
├── go.mod
├── LICENSE
├── NOTICE
└── README.md
```

## 核心功能

### 1. 轮值管理
- 轮值记录导入接口
- 轮值确认和取消
- 换班审计日志

### 2. 覆盖率计算
- 按核心表权重计算覆盖率（tier 越高权重越大）
- 缺席风险判定
- 员工过载检测（超过 6 张核心表主 owner）

### 3. 订阅人影响
- 查询受影响订阅人
- 通知偏好管理

### 4. 周报聚合
- 周报生成和归档
- 覆盖率快照

## 业务规则

1. **覆盖率权重计算**
   - Tier 5: 权重 2.0
   - Tier 4: 权重 1.5
   - Tier 3: 权重 1.2
   - Tier 2: 权重 1.0
   - Tier 1: 权重 0.8

2. **过载检测**
   - 同一员工同时承担超过 6 张核心表主 owner 时返回过载提示

3. **换班联动**
   - 换班记录确认后写入审计日志
   - 自动触发覆盖率快照重算

## 安装与初始化

### 1. 安装依赖

```bash
go mod tidy
```

### 2. 初始化数据库

```bash
go run main.go -init
```

### 3. 启动服务

```bash
go run main.go
```

服务默认运行在 `http://localhost:8080`

## API 接口

### 表资产

```bash
# 创建表资产
curl -X POST http://localhost:8080/api/v1/assets \
  -H "Content-Type: application/json" \
  -d '{
    "fullName": "ods_user_behavior_log",
    "domain": "ods",
    "tier": 5,
    "slaHour": 4,
    "ownerGroup": "data_team_a",
    "downstreamReports": "dws_user_summary",
    "activePartitionPattern": "yyyyMMdd"
  }'

# 获取表资产列表
curl http://localhost:8080/api/v1/assets

# 获取核心表资产
curl http://localhost:8080/api/v1/assets/critical

# 获取单个表资产
curl http://localhost:8080/api/v1/assets/1

# 更新表资产
curl -X PUT http://localhost:8080/api/v1/assets/1 \
  -H "Content-Type: application/json" \
  -d '{"tier": 4}'

# 删除表资产
curl -X DELETE http://localhost:8080/api/v1/assets/1
```

### 轮值管理

```bash
# 创建轮值记录
curl -X POST http://localhost:8080/api/v1/shifts \
  -H "Content-Type: application/json" \
  -d '{
    "assetFullName": "ods_user_behavior_log",
    "weekNo": "2025-W21",
    "primaryEmployeeNo": "EMP001",
    "backupEmployeeNo": "EMP002"
  }'

# 批量导入轮值
curl -X POST http://localhost:8080/api/v1/shifts/import \
  -H "Content-Type: application/json" \
  -d '{
    "shifts": [
      {"assetFullName": "dws_user_summary", "weekNo": "2025-W21", "primaryEmployeeNo": "EMP001"},
      {"assetFullName": "ads_user_dashboard", "weekNo": "2025-W21", "primaryEmployeeNo": "EMP002"}
    ]
  }'

# 获取轮值列表
curl "http://localhost:8080/api/v1/shifts?weekNo=2025-W21"

# 确认轮值（触发覆盖率重算）
curl -X POST http://localhost:8080/api/v1/shifts/1/confirm \
  -H "Content-Type: application/json" \
  -d '{"operator": "admin", "reason": "确认轮值安排"}'

# 取消轮值
curl -X POST "http://localhost:8080/api/v1/shifts/1/cancel?reason=员工离职"
```

### 请假记录

```bash
# 创建请假记录
curl -X POST http://localhost:8080/api/v1/leaves \
  -H "Content-Type: application/json" \
  -d '{
    "employeeNo": "EMP001",
    "leaveType": "annual",
    "fromAt": "2025-06-01T00:00:00Z",
    "toAt": "2025-06-05T00:00:00Z",
    "approvalTicket": "LEAVE-2025-001"
  }'

# 审批请假
curl -X POST http://localhost:8080/api/v1/leaves/1/approve
curl -X POST http://localhost:8080/api/v1/leaves/1/reject
```

### 订阅人管理

```bash
# 创建订阅人
curl -X POST http://localhost:8080/api/v1/subscribers \
  -H "Content-Type: application/json" \
  -d '{
    "assetFullName": "ods_user_behavior_log",
    "subscriberTeam": "growth_team",
    "reportSlug": "growth_daily_report",
    "businessContact": "growth_lead@company.com",
    "notifyPreference": "email"
  }'

# 按资产查询订阅人
curl http://localhost:8080/api/v1/subscribers/asset/ods_user_behavior_log
```

### 覆盖率

```bash
# 计算覆盖率
curl -X POST http://localhost:8080/api/v1/coverage/calculate \
  -H "Content-Type: application/json" \
  -d '{"weekNo": "2025-W21"}'

# 获取指定周覆盖率
curl http://localhost:8080/api/v1/coverage/week/2025-W21

# 获取覆盖率风险分析
curl http://localhost:8080/api/v1/coverage/risk/2025-W21

# 获取最新覆盖率
curl http://localhost:8080/api/v1/coverage/latest

# 获取过载警告
curl http://localhost:8080/api/v1/coverage/overload/2025-W21

# 获取订阅人影响
curl "http://localhost:8080/api/v1/coverage/impacts?weekNo=2025-W21"

# 导出覆盖率报告
curl http://localhost:8080/api/v1/coverage/export/2025-W21
```

### 周报

```bash
# 生成周报
curl -X POST http://localhost:8080/api/v1/reports/generate \
  -H "Content-Type: application/json" \
  -d '{"weekNo": "2025-W21"}'

# 获取周报
curl http://localhost:8080/api/v1/reports/week/2025-W21

# 获取周报摘要
curl http://localhost:8080/api/v1/reports/week/2025-W21/summary

# 归档周报
curl -X POST http://localhost:8080/api/v1/reports/archive/2025-W21
```

### 审计日志

```bash
# 获取审计日志列表
curl http://localhost:8080/api/v1/audit

# 获取轮值变更历史
curl http://localhost:8080/api/v1/audit/shift/1
```

### 员工负载

```bash
# 获取员工负载
curl http://localhost:8080/api/v1/loads/week/2025-W21

# 获取过载员工
curl http://localhost:8080/api/v1/loads/overload/2025-W21

# 检查员工是否过载
curl http://localhost:8080/api/v1/loads/check/EMP001/2025-W21
```

## 测试

### 运行所有测试

```bash
go test ./tests/... -v
```

### 运行集成测试

```bash
go test ./tests/integration_test.go -v
```

### 运行 API 测试

```bash
go test ./tests/api_test.go -v
```

## 验收演示步骤

### 场景 1：轮值确认触发覆盖率重算

1. 创建新的轮值记录
2. 确认轮值
3. 验证覆盖率快照已更新
4. 验证审计日志已创建

```bash
# 1. 创建轮值
curl -X POST http://localhost:8080/api/v1/shifts \
  -H "Content-Type: application/json" \
  -d '{"assetFullName": "ods_user_behavior_log", "weekNo": "2025-W30", "primaryEmployeeNo": "EMP001"}'

# 2. 确认轮值
curl -X POST http://localhost:8080/api/v1/shifts/1/confirm \
  -H "Content-Type: application/json" \
  -d '{"operator": "admin"}'

# 3. 查看覆盖率
curl http://localhost:8080/api/v1/coverage/week/2025-W30

# 4. 查看审计日志
curl http://localhost:8080/api/v1/audit/shift/1
```

### 场景 2：请假审批影响风险判定

1. 创建请假记录
2. 审批通过请假
3. 重新计算覆盖率
4. 验证风险资产增加

```bash
# 1. 创建请假
curl -X POST http://localhost:8080/api/v1/leaves \
  -H "Content-Type: application/json" \
  -d '{"employeeNo": "EMP001", "leaveType": "annual", "fromAt": "2025-06-01T00:00:00Z", "toAt": "2025-06-05T00:00:00Z"}'

# 2. 审批通过
curl -X POST http://localhost:8080/api/v1/leaves/1/approve

# 3. 重算覆盖率
curl -X POST http://localhost:8080/api/v1/coverage/calculate \
  -H "Content-Type: application/json" \
  -d '{"weekNo": "2025-W21"}'

# 4. 查看风险
curl http://localhost:8080/api/v1/coverage/risk/2025-W21
```

### 场景 3：员工过载检测

1. 为同一员工分配超过 6 张核心表
2. 计算覆盖率
3. 验证过载警告

```bash
# 查看过载警告
curl http://localhost:8080/api/v1/coverage/overload/2025-W21
```

## Seed 数据说明

Seed 数据包含以下状态覆盖：

- **正常状态**: 已确认的轮值记录
- **延期状态**: pending 状态的轮值
- **冲突状态**: 同一周同一资产多条记录
- **已关闭状态**: cancelled 状态的轮值

## 数据库 Schema

主要表结构：

- `table_assets`: 表资产
- `owner_shifts`: 轮值记录
- `leave_records`: 请假记录
- `impact_subscribers`: 订阅人
- `coverage_snapshots`: 覆盖率快照
- `shift_audit_logs`: 换班审计日志
- `weekly_reports`: 周报
- `employee_loads`: 员工负载

## 配置

服务配置通过环境变量：

- `DB_PATH`: 数据库文件路径（默认: `./coverage.db`）
- `PORT`: 服务端口（默认: `8080`）

## License

MIT License
