# 安装部署指南

本文档详细说明 ICU 床位隔离战棋格系统的安装和部署方法。

## 环境要求

### 开发环境

| 组件 | 版本要求 | 说明 |
|------|----------|------|
| Go | 1.21+ | 后端开发语言 |
| Node.js | 18+ | 前端运行环境 |
| npm | 9+ | 前端包管理器 |
| Git | 2.0+ | 版本控制 |

### 生产环境

| 组件 | 版本要求 | 说明 |
|------|----------|------|
| Docker | 20.10+ | 容器运行时 |
| Docker Compose | 2.0+ | 容器编排工具 |

## 快速开始

### 方式一：本地开发运行

#### 1. 克隆项目

```bash
git clone <repository-url>
cd icu-bed-isolation-grid
```

#### 2. 启动后端

```bash
cd backend

# 下载依赖
go mod download

# 运行服务
go run cmd/server/main.go
```

后端服务默认运行在 `http://localhost:8080`

#### 3. 启动前端

打开新终端：

```bash
cd frontend

# 安装依赖
npm install

# 运行开发服务器
npm run dev
```

前端服务默认运行在 `http://localhost:5173`

#### 4. 访问应用

打开浏览器访问 `http://localhost:5173`

### 方式二：Docker 部署

#### 生产环境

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

#### 开发环境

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

## 配置说明

### 后端配置

#### 环境变量

| 变量名 | 默认值 | 说明 |
|--------|--------|------|
| PORT | 8080 | 后端服务端口 |
| HOST | 0.0.0.0 | 后端服务监听地址 |
| GRID_ROWS | 6 | 网格行数（1-26） |
| GRID_COLS | 8 | 网格列数（1-99） |
| DB_PATH | ./data/icu.db | SQLite 数据库路径 |
| LOG_LEVEL | info | 日志级别（debug/info/warn/error） |

#### 配置文件

创建 `backend/config.yaml`：

```yaml
server:
  port: 8080
  host: "0.0.0.0"

database:
  path: "./data/icu.db"

grid:
  rows: 6
  cols: 8

logging:
  level: "info"
```

### 前端配置

#### 环境变量

创建 `frontend/.env`：

```env
VITE_API_URL=http://localhost:8080/api
```

创建 `frontend/.env.production`：

```env
VITE_API_URL=/api
```

## 数据库初始化

系统首次启动时会自动创建 SQLite 数据库和必要的表结构。

### 数据表说明

| 表名 | 说明 |
|------|------|
| beds | 床位信息 |
| patients | 患者信息 |
| rules | 隔离规则 |
| conflicts | 约束冲突记录 |
| audit_logs | 操作审计日志 |

## 验证安装

### 检查后端服务

```bash
# 健康检查
curl http://localhost:8080/health

# 预期返回
{"status":"ok","message":"ICU Bed Isolation Grid API is running","grid_rows":6,"grid_cols":8}
```

### 检查前端服务

```bash
# 访问前端页面
curl http://localhost:5173

# 应返回 HTML 页面
```

### 检查 API 接口

```bash
# 获取床位列表
curl http://localhost:8080/api/beds

# 获取规则列表
curl http://localhost:8080/api/rules

# 获取网格配置
curl http://localhost:8080/api/grid
```

## 常见问题

### 1. 端口被占用

**问题**：启动时报错 `bind: address already in use`

**解决方案**：
```bash
# 查找占用端口的进程
# Windows
netstat -ano | findstr :8080

# Linux/Mac
lsof -i :8080

# 更改端口
PORT=9090 go run cmd/server/main.go
```

### 2. 数据库锁定

**问题**：SQLite 数据库锁定错误

**解决方案**：
- 确保只有一个后端实例在运行
- 检查数据库文件权限

### 3. 前端无法连接后端

**问题**：前端显示网络错误

**解决方案**：
- 检查后端服务是否正常运行
- 检查 CORS 配置
- 确认 `VITE_API_URL` 配置正确

### 4. Docker 构建失败

**问题**：Docker 构建时报网络错误

**解决方案**：
```bash
# 使用国内镜像源
docker build --build-arg GOPROXY=https://goproxy.cn,direct -t icu-backend ./backend
```

## 生产部署建议

### 安全配置

1. **启用 HTTPS**：配置反向代理（如 Nginx）启用 SSL
2. **限制访问**：配置防火墙规则，仅开放必要端口
3. **数据备份**：定期备份 SQLite 数据库文件

### 性能优化

1. **启用 Gzip 压缩**：Nginx 配置 gzip 压缩
2. **静态资源缓存**：配置浏览器缓存策略
3. **数据库优化**：定期执行 VACUUM 清理 SQLite

### 监控告警

1. **健康检查**：配置 `/health` 端点监控
2. **日志收集**：集中收集和分析日志
3. **资源监控**：监控 CPU、内存、磁盘使用情况

## 升级指南

### 备份数据

```bash
# 备份数据库
cp backend/data/icu.db backend/data/icu.db.backup

# 备份配置文件
cp backend/config.yaml backend/config.yaml.backup
```

### 更新代码

```bash
git pull origin main
```

### 更新依赖

```bash
# 后端
cd backend
go mod download

# 前端
cd frontend
npm install
```

### 重启服务

```bash
# Docker 部署
docker-compose down
docker-compose up -d

# 本地部署
# 重启后端和前端服务
```
