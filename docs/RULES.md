# 隔离规则配置说明

本文档详细说明 ICU 床位隔离战棋格系统的隔离规则配置方法。

## 规则概述

隔离规则用于检测床位分配中的约束冲突，帮助医护人员合理安置感染患者和免疫抑制患者。

## 规则类型

### 1. 距离约束（distance）

限制特定感染类型患者与特定免疫状态患者之间的最小距离。

**适用场景**：
- 空气传播病原体（如 MRSA）
- 需要距离隔离的多重耐药菌

**配置参数**：

| 参数 | 类型 | 说明 |
|------|------|------|
| infection_types | []string | 触发规则的感染类型 |
| min_distance | int | 最小距离（曼哈顿距离） |
| immune_status | []string | 受保护的免疫状态 |

**示例**：

```json
{
  "id": "RULE001",
  "name": "MRSA患者距离约束",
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
```

**规则含义**：MRSA 感染患者周围 2 格（曼哈顿距离）内不能有免疫抑制或免疫缺陷患者。

### 2. 相邻约束（adjacency）

限制特定感染类型患者与特定状态患者相邻。

**适用场景**：
- 接触传播病原体
- 需要单间隔离的情况

**配置参数**：

| 参数 | 类型 | 说明 |
|------|------|------|
| infection_types | []string | 触发规则的感染类型 |
| infection_status | []string | 受影响的感染状态 |
| immune_status | []string | 受影响的免疫状态 |

**示例**：

```json
{
  "id": "RULE003",
  "name": "CRE患者相邻约束",
  "type": "adjacency",
  "priority": 10,
  "enabled": true,
  "condition": {
    "infection_types": ["CRE"]
  },
  "target": {
    "infection_status": ["confirmed", "suspected", "colonized"]
  }
}
```

**规则含义**：CRE 感染患者不能与任何已感染、疑似感染或定植患者相邻。

### 3. 排他约束（exclusive）

限制特定感染类型患者周围一定范围内不能有任何其他患者。

**适用场景**：
- 高传染性病原体（如艰难梭菌）
- 需要严格隔离的情况

**配置参数**：

| 参数 | 类型 | 说明 |
|------|------|------|
| infection_types | []string | 触发规则的感染类型 |
| min_distance | int | 排他半径 |

**示例**：

```json
{
  "id": "RULE004",
  "name": "艰难梭菌排他约束",
  "type": "exclusive",
  "priority": 10,
  "enabled": true,
  "condition": {
    "infection_types": ["CDiff"],
    "min_distance": 1
  },
  "target": {}
}
```

**规则含义**：艰难梭菌感染患者周围 1 格内不能有任何其他患者。

### 4. 区域约束（zone）

限制特定感染类型患者只能在特定区域。

**适用场景**：
- 负压病房要求
- 区域隔离要求

**配置参数**：

| 参数 | 类型 | 说明 |
|------|------|------|
| infection_types | []string | 触发规则的感染类型 |
| required_zones | []string | 允许的区域 |
| excluded_zones | []string | 禁止的区域 |

**示例**：

```json
{
  "id": "RULE010",
  "name": "呼吸道感染区域约束",
  "type": "zone",
  "priority": 8,
  "enabled": true,
  "condition": {
    "infection_types": ["MDR"]
  },
  "target": {
    "required_zones": ["negative_pressure"]
  }
}
```

**规则含义**：多重耐药菌感染患者只能在负压区域。

## 感染类型

系统支持以下感染类型：

| 代码 | 名称 | 说明 |
|------|------|------|
| MRSA | 耐甲氧西林金黄色葡萄球菌 | 需接触隔离 |
| VRE | 耐万古霉素肠球菌 | 需接触隔离 |
| CRE | 耐碳青霉烯肠杆菌科细菌 | 需严格隔离 |
| CDiff | 艰难梭菌 | 需接触隔离，高传染性 |
| ESBL | 超广谱β-内酰胺酶 | 需接触隔离 |
| MDR | 多重耐药菌 | 泛指多重耐药 |
| Other | 其他感染类型 | 自定义类型 |

## 感染状态

| 代码 | 名称 | 说明 |
|------|------|------|
| none | 无感染 | 未检测到感染 |
| suspected | 疑似感染 | 待确诊 |
| confirmed | 确诊感染 | 已确诊感染 |
| colonized | 定植 | 携带病原体但未发病 |
| cleared | 已清除 | 感染已治愈 |

## 免疫状态

| 代码 | 名称 | 说明 |
|------|------|------|
| normal | 正常 | 免疫功能正常 |
| suppressed | 免疫抑制 | 使用免疫抑制剂或化疗 |
| compromised | 免疫缺陷 | 先天或后天免疫缺陷 |

## 规则优先级

优先级范围：1-10，数值越高优先级越高。

**优先级建议**：

| 优先级 | 适用场景 |
|--------|----------|
| 10 | 高传染性、高致死率病原体（如 CRE、艰难梭菌） |
| 8-9 | 多重耐药菌（如 MRSA、VRE） |
| 5-7 | 一般感染类型 |
| 1-4 | 较低风险的约束 |

## 冲突严重程度

规则检测到冲突时，根据规则优先级和冲突类型自动计算严重程度：

| 严重程度 | 条件 | 显示颜色 |
|----------|------|----------|
| high | 规则优先级 ≥ 8 | 红色 |
| medium | 规则优先级 5-7 | 橙色 |
| low | 规则优先级 ≤ 4 | 蓝色 |

## 默认规则

系统内置 8 条默认隔离规则：

### RULE001: MRSA患者距离约束

- **类型**：distance
- **优先级**：10
- **条件**：MRSA 感染，最小距离 2
- **目标**：免疫抑制/免疫缺陷患者
- **说明**：MRSA 患者周围 2 格不能有免疫抑制患者

### RULE002: VRE患者距离约束

- **类型**：distance
- **优先级**：9
- **条件**：VRE 感染，最小距离 2
- **目标**：免疫缺陷患者
- **说明**：VRE 患者周围 2 格不能有免疫缺陷患者

### RULE003: CRE患者相邻约束

- **类型**：adjacency
- **优先级**：10
- **条件**：CRE 感染
- **目标**：已感染/疑似/定植患者
- **说明**：CRE 患者不能与感染患者相邻

### RULE004: 艰难梭菌排他约束

- **类型**：exclusive
- **优先级**：10
- **条件**：艰难梭菌感染，半径 1
- **目标**：所有患者
- **说明**：艰难梭菌患者周围 1 格不能有任何患者

### RULE005: 多重耐药患者距离约束

- **类型**：distance
- **优先级**：8
- **条件**：MDR 感染，最小距离 1
- **目标**：免疫抑制患者
- **说明**：多重耐药患者周围 1 格不能有免疫抑制患者

### RULE006: 疑似感染患者相邻约束

- **类型**：adjacency
- **优先级**：7
- **条件**：疑似感染
- **目标**：确诊感染患者
- **说明**：疑似感染患者不能与确诊感染患者相邻

### RULE007: ESBL患者距离约束

- **类型**：distance
- **优先级**：7
- **条件**：ESBL 感染，最小距离 1
- **目标**：免疫抑制患者
- **说明**：ESBL 患者周围 1 格不能有免疫抑制患者

### RULE008: 感染定植患者相邻约束

- **类型**：adjacency
- **优先级**：6
- **条件**：定植状态
- **目标**：免疫缺陷患者
- **说明**：感染定植患者不能与免疫缺陷患者相邻

## 自定义规则

### 通过 API 创建

```bash
curl -X POST http://localhost:8080/api/rules \
  -H "Content-Type: application/json" \
  -d '{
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
  }'
```

### 通过前端界面创建

1. 进入「规则管理」页面
2. 点击「新建规则」按钮
3. 填写规则信息
4. 点击「保存」

### 规则文件格式

规则保存在 `data/rules.json` 文件中：

```json
[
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
]
```

## 规则验证

创建或更新规则时，系统会自动验证：

1. **规则 ID**：不能为空，不能重复
2. **规则名称**：不能为空
3. **规则类型**：必须是有效类型
4. **优先级**：必须在 1-10 范围内
5. **条件**：必须包含有效的感染类型
6. **目标**：必须与规则类型匹配

## 规则生效

- 规则创建后立即生效
- 规则更新后立即生效
- 禁用规则后不再参与约束计算
- 删除规则后立即从系统中移除

## 最佳实践

### 规则设计原则

1. **基于循证**：规则应基于医院感染控制指南
2. **适度严格**：避免过于严格导致无法分配床位
3. **优先级合理**：高传染性病原体设置高优先级
4. **定期审核**：定期审核和更新规则

### 常见配置错误

1. **距离过大**：min_distance 设置过大导致大量冲突
2. **条件冲突**：多个规则条件相互矛盾
3. **目标遗漏**：target 配置不完整

### 规则测试

建议在培训模式下测试新规则：

1. 加载培训场景
2. 尝试各种床位分配
3. 观察冲突检测结果
4. 调整规则参数

## 规则导入导出

### 导出规则

```bash
curl -X POST http://localhost:8080/api/rules/save
```

### 导入规则

将规则文件放到 `data/rules.json`，然后：

```bash
curl -X POST http://localhost:8080/api/rules/load
```

## 规则版本管理

建议使用版本控制系统管理规则文件：

```bash
# 备份当前规则
cp data/rules.json data/rules.json.backup

# 编辑规则
# ...

# 提交更改
git add data/rules.json
git commit -m "更新隔离规则"
```
