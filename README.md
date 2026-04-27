# ICU 床位隔离战棋格

将 ICU 床位以战棋格形式呈现，实时计算隔离约束（如 MRSA 患者周围不能有免疫抑制患者），标注危险区域。可作为日常管理工具和培训教具。

**核心特点**：纯规则引擎，无 LLM 依赖，确定性计算，适合医院实际部署。

## 功能特性

### 核心功能

- **战棋格可视化**：将 ICU 床位以棋盘网格形式展示，直观呈现床位布局
- **隔离约束计算**：实时检测隔离规则冲突，如感染患者与免疫抑制患者的距离约束
- **危险区域标注**：自动标注高风险区域，红色边框提示约束冲突
- **实时预警通知**：当发生约束冲突时，即时推送预警消息

### 隔离规则

系统内置 8 条常见隔离规则：

| 规则 | 类型 | 说明 |
|------|------|------|
| MRSA 距离约束 | distance | MRSA 患者周围 2 格不能有免疫抑制患者 |
| VRE 距离约束 | distance | VRE 患者周围 2 格不能有免疫缺陷患者 |
| CRE 相邻约束 | adjacency | CRE 患者不能与感染患者相邻 |
| 艰难梭菌排他约束 | exclusive | 艰难梭菌患者周围 1 格不能有任何患者 |
| 多重耐药距离约束 | distance | 多重耐药患者周围 1 格不能有免疫抑制患者 |
| 疑似感染相邻约束 | adjacency | 疑似感染患者不能与确诊感染患者相邻 |
| ESBL 距离约束 | distance | ESBL 患者周围 1 格不能有免疫抑制患者 |
| 感染定植相邻约束 | adjacency | 感染定植患者不能与免疫缺陷患者相邻 |

### 培训模式

- **预设场景**：基础、中级、高级三种难度
- **评分系统**：正确分配 +5 分，产生冲突 -10 分/个
- **等级评定**：A/B/C/D/F 五个等级
- **实时反馈**：操作后即时显示约束检测结果
- **场景重置**：随时重新开始练习

### 辅助功能

- **拖拽分配**：拖拽患者到目标床位，自动检测冲突
- **数据导出**：支持 JSON、CSV、PDF 格式
- **操作日志**：记录所有操作便于追溯
- **深色/浅色主题**：一键切换
- **响应式布局**：适配桌面、平板、手机

## 技术架构

### 后端（Golang）

- **框架**：Gin Web 框架
- **数据库**：SQLite（纯 Go 实现，无 CGO 依赖）
- **实时推送**：WebSocket
- **规则引擎**：纯规则计算，无 LLM 依赖

### 前端（React + TypeScript）

- **构建工具**：Vite
- **UI 组件库**：Material-UI v6
- **网格渲染**：Canvas 2D
- **拖拽交互**：React DnD

### 测试覆盖

- 后端测试：54 个测试用例
- 前端测试：19 个测试用例
- 集成测试：41 个子测试

## 安装说明

### 环境要求
- Go 1.21+
- Node.js 18+
- npm 9+

### 后端安装

```bash
cd backend
go mod download
go run cmd/server/main.go
```

后端服务默认运行在 `http://localhost:8080`

### 前端安装

```bash
cd frontend
npm install
npm run dev
```

前端服务默认运行在 `http://localhost:5173`

### Docker 部署

#### 生产环境部署

```bash
# 构建并启动所有服务
docker-compose up -d

# 查看服务状态
docker-compose ps

# 查看日志
docker-compose logs -f

# 停止服务
docker-compose down
```

服务启动后：
- 前端访问地址：`http://localhost`
- 后端 API 地址：`http://localhost:8080`

#### 开发环境部署

```bash
# 使用开发配置启动（支持热重载）
docker-compose -f docker-compose.dev.yml up -d

# 查看前端日志
docker-compose -f docker-compose.dev.yml logs -f frontend

# 停止开发环境
docker-compose -f docker-compose.dev.yml down
```

开发环境特点：
- 后端支持配置文件热更新
- 前端支持代码热重载
- 前端开发服务器：`http://localhost:5173`

#### Docker 环境变量

| 变量名 | 默认值 | 说明 |
|--------|--------|------|
| PORT | 8080 | 后端服务端口 |
| HOST | 0.0.0.0 | 后端服务监听地址 |
| GRID_ROWS | 6 | 网格行数 |
| GRID_COLS | 8 | 网格列数 |
| LOG_LEVEL | info | 日志级别 |

## 使用方法

### 日常管理
1. 打开主界面，查看当前 ICU 床位网格
2. 点击床位查看详情，可分配或移除患者
3. 系统自动检测约束冲突，红色边框标注危险区域
4. 预警消息实时显示在右上角

### 培训模式
1. 切换到「培训模式」页面
2. 选择预设场景，点击「加载场景」
3. 根据场景目标，合理分配患者到床位
4. 完成后查看评分和操作反馈

### 规则配置
1. 进入「设置」页面
2. 查看、新增、编辑隔离规则
3. 可启用/禁用特定规则
4. 规则变更立即生效

## 项目结构

```
icu-bed-isolation-grid/
├── backend/                 # Go 后端
│   ├── cmd/server/          # 服务入口
│   ├── internal/
│   │   ├── config/          # 配置管理
│   │   ├── database/        # 数据库
│   │   ├── handlers/        # API 处理器
│   │   ├── models/          # 数据模型
│   │   └── services/        # 业务逻辑
│   └── data/                # 数据文件
├── frontend/                # React 前端
│   ├── src/
│   │   ├── api/             # API 客户端
│   │   ├── components/      # UI 组件
│   │   ├── context/         # 状态管理
│   │   ├── hooks/           # 自定义 Hooks
│   │   ├── locales/         # 国际化
│   │   ├── pages/           # 页面组件
│   │   ├── theme/           # 主题配置
│   │   └── utils/           # 工具函数
│   └── public/              # 静态资源
├── docs/                    # 文档
└── data/                    # 示例数据
```

## API 接口

### 床位管理
- `GET /api/beds` - 获取所有床位
- `GET /api/beds/:id` - 获取单个床位
- `POST /api/beds/:id/patient` - 分配患者到床位
- `DELETE /api/beds/:id/patient` - 移除床位上的患者

### 患者管理
- `GET /api/patients` - 获取所有患者
- `GET /api/patients/:id` - 获取单个患者
- `POST /api/patients` - 创建患者
- `PUT /api/patients/:id` - 更新患者信息

### 规则管理
- `GET /api/rules` - 获取所有规则
- `POST /api/rules` - 创建规则
- `PUT /api/rules/:id` - 更新规则

### 冲突检测
- `GET /api/conflicts` - 获取当前所有冲突
- `GET /api/alerts` - 获取预警列表

### 网格配置
- `GET /api/grid` - 获取网格状态
- `POST /api/grid/init` - 初始化网格

## 开发指南

### 后端开发
```bash
cd backend
# 运行测试
go test ./...
# 代码检查
golangci-lint run
```

### 前端开发
```bash
cd frontend
# 运行测试
npm test
# 代码检查
npm run lint
# 构建
npm run build
```

## 文档

详细文档请参阅 `docs/` 目录：

- [安装部署指南](docs/INSTALLATION.md)：环境要求、安装步骤、Docker 部署
- [用户操作手册](docs/USER_GUIDE.md)：界面操作、功能使用、培训模式
- [API 接口文档](docs/API.md)：REST API 接口详细说明
- [隔离规则配置](docs/RULES.md)：规则类型、参数说明、自定义规则

## 许可证

MIT License

---

## 支持作者

如果您觉得这个项目对您有帮助，欢迎打赏支持！
Wechat:gdgdmp
![Buy Me a Coffee](buymeacoffee.png)

**Buy me a coffee (crypto)**

| 币种 | 地址 |
|------|------|
| BTC | `bc1qc0f5tv577z7yt59tw8sqaq3tey98xehy32frzd` |
| ETH / USDT | `0x3b7b6c47491e4778157f0756102f134d05070704` |
| SOL | `6Xuk373zc6x6XWcAAuqvbWW92zabJdCmN3CSwpsVM6sd` |
