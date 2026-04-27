# API 接口文档

本文档详细说明 ICU 床位隔离战棋格系统的 REST API 接口。

## 基础信息

- **Base URL**: `http://localhost:8080/api`
- **Content-Type**: `application/json`
- **字符编码**: UTF-8

## 通用响应格式

### 成功响应

```json
{
  "data": { ... },
  "message": "操作成功"
}
```

### 错误响应

```json
{
  "error": "错误信息",
  "code": 400
}
```

## 床位管理 API

### 获取所有床位

```
GET /api/beds
```

**响应示例**：

```json
{
  "beds": [
    {
      "id": "A01",
      "row": 0,
      "col": 0,
      "status": "empty",
      "patient_id": null,
      "zone": "",
      "notes": ""
    }
  ],
  "count": 48
}
```

### 获取单个床位

```
GET /api/beds/:id
```

**路径参数**：
- `id`: 床位 ID（如 A01）

**响应示例**：

```json
{
  "bed": {
    "id": "A01",
    "row": 0,
    "col": 0,
    "status": "occupied",
    "patient_id": "P001",
    "zone": "",
    "notes": ""
  },
  "patient": {
    "id": "P001",
    "name": "张三",
    "infection_status": "confirmed",
    "immune_status": "normal",
    "infection_types": ["MRSA"]
  }
}
```

### 获取床位统计

```
GET /api/beds/statistics
```

**响应示例**：

```json
{
  "totalBeds": 48,
  "statusCount": {
    "empty": 45,
    "occupied": 3,
    "reserved": 0,
    "cleaning": 0,
    "blocked": 0
  }
}
```

### 获取空床位

```
GET /api/beds/empty
```

**响应示例**：

```json
{
  "beds": [...],
  "count": 45
}
```

### 获取已占用床位

```
GET /api/beds/occupied
```

### 分配患者到床位

```
POST /api/beds/:id/patient
```

**请求体**：

```json
{
  "patient_id": "P001"
}
```

**响应示例**：

```json
{
  "message": "患者已分配到床位 A01",
  "bed": { ... }
}
```

### 创建新患者并分配到床位

```
POST /api/beds/:id/patient/new
```

**请求体**：

```json
{
  "name": "张三",
  "gender": "male",
  "age": 45,
  "infection_status": "confirmed",
  "immune_status": "normal",
  "infection_types": ["MRSA"]
}
```

**响应示例**：

```json
{
  "message": "患者已创建并分配到床位 A01",
  "patient": { ... },
  "bed": { ... }
}
```

### 移除床位上的患者

```
DELETE /api/beds/:id/patient
```

**响应示例**：

```json
{
  "message": "患者已从床位 A01 移除"
}
```

### 更新床位状态

```
PUT /api/beds/:id/status
```

**请求体**：

```json
{
  "status": "cleaning"
}
```

**状态值**：`empty` | `occupied` | `reserved` | `cleaning` | `blocked`

### 更新床位备注

```
PUT /api/beds/:id/notes
```

**请求体**：

```json
{
  "notes": "等待清洁"
}
```

### 获取床位周围半径内的床位

```
GET /api/beds/:id/radius/:radius
```

**路径参数**：
- `id`: 床位 ID
- `radius`: 半径（曼哈顿距离）

**响应示例**：

```json
{
  "beds": [
    { "id": "A02", "distance": 1 },
    { "id": "B01", "distance": 1 }
  ],
  "count": 2
}
```

## 患者管理 API

### 获取所有患者

```
GET /api/patients
```

**响应示例**：

```json
{
  "patients": [
    {
      "id": "P001",
      "name": "张三",
      "gender": "male",
      "age": 45,
      "infection_status": "confirmed",
      "immune_status": "normal",
      "infection_types": ["MRSA"],
      "current_bed": "A01",
      "isolation_level": 2
    }
  ],
  "count": 1
}
```

### 获取单个患者

```
GET /api/patients/:id
```

### 创建患者

```
POST /api/patients
```

**请求体**：

```json
{
  "name": "张三",
  "gender": "male",
  "age": 45,
  "infection_status": "confirmed",
  "immune_status": "normal",
  "infection_types": ["MRSA"]
}
```

**感染状态值**：`none` | `suspected` | `confirmed` | `colonized` | `cleared`

**免疫状态值**：`normal` | `suppressed` | `compromised`

**感染类型值**：`MRSA` | `VRE` | `CRE` | `CDiff` | `ESBL` | `MDR` | `Other`

### 更新患者信息

```
PUT /api/patients/:id
```

**请求体**（支持部分更新）：

```json
{
  "name": "李四",
  "infection_status": "cleared"
}
```

### 删除患者

```
DELETE /api/patients/:id
```

### 获取患者统计

```
GET /api/patients/statistics
```

**响应示例**：

```json
{
  "totalPatients": 5,
  "infectionStatusCount": {
    "none": 2,
    "suspected": 1,
    "confirmed": 2
  },
  "immuneStatusCount": {
    "normal": 3,
    "suppressed": 1,
    "compromised": 1
  },
  "infectedCount": 2,
  "immuneSuppressedCount": 2
}
```

### 搜索患者

```
GET /api/patients/search?q=张三
```

### 获取感染患者

```
GET /api/patients/infected
```

### 获取免疫抑制患者

```
GET /api/patients/immune-suppressed
```

### 更新感染状态

```
PUT /api/patients/:id/infection-status
```

**请求体**：

```json
{
  "status": "cleared"
}
```

### 更新免疫状态

```
PUT /api/patients/:id/immune-status
```

### 添加感染类型

```
POST /api/patients/:id/infection-types
```

**请求体**：

```json
{
  "type": "VRE"
}
```

### 移除感染类型

```
DELETE /api/patients/:id/infection-types
```

**请求体**：

```json
{
  "type": "VRE"
}
```

## 规则管理 API

### 获取所有规则

```
GET /api/rules
```

**响应示例**：

```json
{
  "rules": [
    {
      "id": "RULE001",
      "name": "MRSA患者距离约束",
      "description": "MRSA患者周围2格不能有免疫抑制患者",
      "type": "distance",
      "priority": 10,
      "enabled": true,
      "condition": {
        "infection_types": ["MRSA"],
        "min_distance": 2
      },
      "target": {
        "immune_status": ["suppressed", "compromised"]
      }
    }
  ],
  "count": 8
}
```

### 获取单个规则

```
GET /api/rules/:id
```

### 获取规则统计

```
GET /api/rules/statistics
```

**响应示例**：

```json
{
  "totalCount": 8,
  "enabledCount": 8,
  "disabledCount": 0,
  "typeCounts": {
    "distance": 4,
    "adjacency": 3,
    "exclusive": 1
  }
}
```

### 获取启用的规则

```
GET /api/rules/enabled
```

### 按类型获取规则

```
GET /api/rules/type/:type
```

**类型值**：`distance` | `adjacency` | `exclusive` | `zone`

### 创建规则

```
POST /api/rules
```

**请求体**：

```json
{
  "id": "RULE009",
  "name": "自定义规则",
  "description": "规则描述",
  "type": "distance",
  "priority": 5,
  "enabled": true,
  "condition": {
    "infection_types": ["MRSA"],
    "min_distance": 3
  },
  "target": {
    "immune_status": ["suppressed"]
  }
}
```

### 更新规则

```
PUT /api/rules/:id
```

**请求体**（支持部分更新）：

```json
{
  "name": "更新后的规则名",
  "priority": 8
}
```

### 删除规则

```
DELETE /api/rules/:id
```

### 切换规则状态

```
PUT /api/rules/:id/toggle
```

**响应示例**：

```json
{
  "message": "规则已禁用",
  "rule": { ... }
}
```

### 保存规则到文件

```
POST /api/rules/save
```

### 从文件加载规则

```
POST /api/rules/load
```

## 冲突检测 API

### 获取当前所有冲突

```
GET /api/conflicts
```

**响应示例**：

```json
{
  "conflicts": [
    {
      "id": "conflict-001",
      "rule_id": "RULE001",
      "rule_name": "MRSA患者距离约束",
      "conflict_type": "distance",
      "severity": "high",
      "source_bed": "A01",
      "target_bed": "A02",
      "description": "MRSA患者A01周围2格内有免疫抑制患者A02",
      "suggestion": "将患者A02移至距离A01超过2格的床位"
    }
  ],
  "count": 1
}
```

### 获取床位冲突

```
GET /api/conflicts/bed/:id
```

### 获取冲突统计

```
GET /api/conflicts/statistics
```

**响应示例**：

```json
{
  "totalConflicts": 3,
  "severityCount": {
    "high": 1,
    "medium": 1,
    "low": 1
  }
}
```

### 获取高风险冲突

```
GET /api/conflicts/high
```

### 按严重程度获取冲突

```
GET /api/conflicts/severity/:severity
```

**严重程度值**：`high` | `medium` | `low`

### 清除所有冲突

```
DELETE /api/conflicts
```

### 检查潜在分配冲突

```
POST /api/conflicts/check-assignment
```

**请求体**：

```json
{
  "bed_id": "A02",
  "patient_id": "P002"
}
```

**响应示例**：

```json
{
  "hasConflicts": true,
  "conflicts": [
    {
      "rule_name": "MRSA患者距离约束",
      "severity": "high",
      "description": "..."
    }
  ]
}
```

## 预警 API

### 获取预警列表

```
GET /api/alerts
```

**响应示例**：

```json
{
  "alerts": [
    {
      "id": "alert-001",
      "level": "high",
      "title": "⚠️ 高风险预警",
      "message": "检测到1个高风险冲突",
      "conflicts": [...],
      "affected_beds": ["A01", "A02"],
      "status": "active",
      "created_at": "2026-04-27T10:30:00Z"
    }
  ],
  "count": 1
}
```

### 获取活跃预警

```
GET /api/alerts/active
```

### 获取高风险预警

```
GET /api/alerts/high
```

### 按级别获取预警

```
GET /api/alerts/level/:level
```

**级别值**：`high` | `medium` | `low`

### 获取预警摘要

```
GET /api/alerts/summary
```

**响应示例**：

```json
{
  "totalAlerts": 3,
  "activeAlerts": 2,
  "highAlerts": 1,
  "mediumAlerts": 1,
  "lowAlerts": 1
}
```

### 实时检测预警

```
GET /api/alerts/check
```

**响应示例**：

```json
{
  "alerts": [...],
  "hasHighRisk": true
}
```

### 确认预警

```
PUT /api/alerts/:id/acknowledge
```

### 忽略预警

```
PUT /api/alerts/:id/ignore
```

### 解决预警

```
PUT /api/alerts/:id/resolve
```

### 刷新预警

```
POST /api/alerts/refresh
```

### 清除所有预警

```
DELETE /api/alerts
```

## 网格配置 API

### 获取网格状态

```
GET /api/grid
```

**响应示例**：

```json
{
  "config": {
    "rows": 6,
    "cols": 8
  },
  "beds": [...],
  "conflicts": [...],
  "statistics": {
    "totalBeds": 48,
    "occupiedBeds": 3
  }
}
```

### 获取网格配置

```
GET /api/grid/config
```

**响应示例**：

```json
{
  "rows": 6,
  "cols": 8
}
```

### 获取网格统计

```
GET /api/grid/statistics
```

### 初始化网格

```
POST /api/grid/init
```

**请求体**：

```json
{
  "rows": 4,
  "cols": 6,
  "zones": {
    "A": "负压区",
    "B": "普通区"
  }
}
```

### 重置网格

```
POST /api/grid/reset
```

## 模拟/培训 API

### 获取模拟状态

```
GET /api/simulation/status
```

**响应示例**：

```json
{
  "simulationMode": true,
  "currentScenario": "basic",
  "startTime": "2026-04-27T10:00:00Z"
}
```

### 启动模拟模式

```
POST /api/simulation/start
```

### 停止模拟模式

```
POST /api/simulation/stop
```

### 重置模拟

```
POST /api/simulation/reset
```

### 获取可用场景

```
GET /api/simulation/scenarios
```

**响应示例**：

```json
{
  "scenarios": [
    {
      "id": "basic",
      "name": "基础隔离训练",
      "difficulty": "easy",
      "description": "学习基本的隔离规则应用",
      "grid_config": { "rows": 4, "cols": 6 },
      "patient_count": 4
    }
  ]
}
```

### 获取单个场景

```
GET /api/simulation/scenarios/:id
```

### 加载场景

```
POST /api/simulation/load-scenario
```

**请求体**：

```json
{
  "scenario_id": "basic"
}
```

### 获取当前得分

```
GET /api/simulation/score
```

**响应示例**：

```json
{
  "score": 85,
  "grade": "B",
  "operationScore": 50,
  "objectiveScore": 35,
  "penalty": 0,
  "objectives": [
    {
      "id": "obj1",
      "description": "消除所有冲突",
      "completed": true
    }
  ]
}
```

### 获取操作历史

```
GET /api/simulation/operations
```

### 获取模拟中的冲突

```
GET /api/simulation/conflicts
```

## 审计日志 API

### 获取所有日志

```
GET /api/audit-logs
```

### 获取单个日志

```
GET /api/audit-logs/:id
```

### 按条件筛选日志

```
GET /api/audit-logs/filter?action=bed_assign&start_date=2026-04-01&end_date=2026-04-30
```

### 获取床位相关日志

```
GET /api/audit-logs/bed/:id
```

### 获取患者相关日志

```
GET /api/audit-logs/patient/:id
```

### 获取最近日志

```
GET /api/audit-logs/recent?limit=20
```

### 获取日志统计

```
GET /api/audit-logs/statistics
```

**响应示例**：

```json
{
  "totalLogs": 150,
  "todayLogs": 25,
  "lastHourLogs": 5,
  "actionCounts": {
    "bed_assign": 50,
    "bed_remove": 30,
    "patient_create": 20
  }
}
```

### 清除所有日志

```
DELETE /api/audit-logs
```

## WebSocket API

### 连接

```
ws://localhost:8080/ws
```

### 消息格式

```json
{
  "type": "bed_update",
  "data": { ... },
  "timestamp": "2026-04-27T10:30:00Z"
}
```

### 消息类型

| 类型 | 说明 |
|------|------|
| bed_update | 床位状态更新 |
| patient_update | 患者信息更新 |
| conflict_update | 冲突状态更新 |
| alert_update | 预警状态更新 |
| grid_update | 网格配置更新 |
| simulation_update | 模拟状态更新 |

### 心跳

客户端每 30 秒发送心跳：

```json
{
  "type": "ping"
}
```

服务端响应：

```json
{
  "type": "pong"
}
```

## 错误码

| 状态码 | 说明 |
|--------|------|
| 200 | 成功 |
| 400 | 请求参数错误 |
| 404 | 资源不存在 |
| 500 | 服务器内部错误 |
