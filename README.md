# Hertz Auth System

基于CloudWeGo Hertz框架的用户认证系统，采用分层架构设计，提供完整的用户注册、登录、认证功能。

## 项目特性

- 🚀 基于高性能的Hertz HTTP框架
- 🏗️ 清晰的分层架构设计
- 🔐 JWT认证机制
- 🛡️ Argon2id密码加密
- 📊 MySQL数据持久化
- ⚡ Redis缓存支持
- 🔧 完善的中间件系统
- 📝 统一的响应格式
- 🎯 RESTful API设计
- 💻 强大的CLI命令行工具
- 🛠️ 灵活的数据库迁移管理
- 👤 交互式管理员用户创建

## 项目结构

```
hertz-auth-system/
├── config/          # 配置管理
│   ├── config.go    # 配置结构和加载
│   └── application.yaml # 应用配置文件
├── dao/             # 数据访问层
│   ├── db.go        # 数据库连接管理
│   └── user.go      # 用户数据访问
├── handler/         # 控制器层
│   ├── user_handler.go    # 用户API处理器
│   └── health_handler.go  # 健康检查处理器
├── middleware/      # 中间件
│   ├── auth.go      # JWT认证中间件
│   ├── cors.go      # CORS跨域中间件
│   └── logger.go    # 日志中间件
├── models/          # 数据模型
│   └── user.go      # 用户模型
├── router/          # 路由配置
│   └── router.go    # 路由设置
├── service/         # 业务逻辑层
│   └── user_service.go # 用户业务逻辑
├── utils/           # 工具类
│   ├── response.go  # 响应工具
│   ├── jwt.go       # JWT工具
│   ├── password.go  # 密码工具
│   └── cli.go       # CLI命令行工具
├── main.go          # 程序入口
├── go.mod           # Go模块文件
├── CLI_USAGE.md     # CLI使用指南
└── README.md        # 项目文档
```

## 技术栈

- **Web框架**: [CloudWeGo Hertz](https://github.com/cloudwego/hertz)
- **数据库**: MySQL + [GORM](https://gorm.io/)
- **缓存**: Redis
- **认证**: JWT (golang-jwt/jwt)
- **密码加密**: Argon2id
- **配置**: YAML

## 快速开始

### 1. 环境要求

- Go 1.24+
- MySQL 8.0+
- Redis 6.0+

### 2. 安装依赖

```bash
go mod tidy
```

### 3. 配置数据库

修改 `config/application.yaml` 中的数据库配置：

```yaml
database:
  host: "localhost"
  port: "3306"
  username: "your_mysql_username"
  password: "your_mysql_password"
  dbname: "hertz_auth_db"
```

### 4. 配置Redis

修改 `config/application.yaml` 中的Redis配置：

```yaml
redis:
  host: "localhost"
  port: "6379"
  password: "your_redis_password"
  db: 0
```

### 5. 创建数据库

```sql
CREATE DATABASE hertz_auth_db CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
```

### 6. 初始化系统

#### 方式一：使用CLI工具（推荐）

```bash
# 编译项目
go build -o hertz-auth-system.exe .

# 执行数据库迁移
./hertz-auth-system.exe -migrate

# 创建管理员用户
./hertz-auth-system.exe -create-admin

# 或者一次性完成初始化
./hertz-auth-system.exe -init
```

#### 方式二：直接启动（开发模式）

```bash
go run main.go
```

**注意**: 直接启动时不会自动执行数据库迁移，需要手动使用CLI工具进行迁移。

### 7. 启动服务

```bash
# 使用编译后的可执行文件
./hertz-auth-system.exe

# 或使用go run（开发模式）
go run main.go
```

服务将在 `http://localhost:8080` 启动。

## CLI命令行工具

本项目提供了强大的CLI工具，支持数据库迁移、管理员用户创建等功能。

### 命令行选项

- `-config string`: 指定配置文件路径（默认: `config/application.yaml`）
- `-migrate`: 执行数据库迁移
- `-create-admin`: 创建管理员用户（交互式）
- `-init`: 初始化系统（数据库迁移 + 创建管理员用户）
- `-help`: 显示帮助信息

### 使用示例

```bash
# 显示帮助信息
./hertz-auth-system.exe -help

# 执行数据库迁移
./hertz-auth-system.exe -migrate

# 创建管理员用户
./hertz-auth-system.exe -create-admin

# 系统初始化
./hertz-auth-system.exe -init

# 使用自定义配置文件
./hertz-auth-system.exe -config /path/to/config.yaml

# 启动服务器（默认模式）
./hertz-auth-system.exe
```

### CLI特性

- 🔒 **安全的密码输入**: 创建管理员时密码输入会被隐藏
- ✅ **数据验证**: 自动检查用户名、邮箱重复，密码强度验证
- 🛡️ **错误处理**: 完善的错误提示和处理机制
- 📋 **交互式操作**: 友好的用户交互界面

详细的CLI使用说明请参考 [CLI_USAGE.md](CLI_USAGE.md)。

## API接口

### 健康检查

- `GET /health` - 健康检查
- `GET /ping` - 简单ping检查
- `GET /ready` - 就绪检查
- `GET /live` - 存活检查

### 用户认证

- `POST /api/v1/users/register` - 用户注册
- `POST /api/v1/users/login` - 用户登录
- `POST /api/v1/users/refresh-token` - 刷新token

### 用户管理（需要认证）

- `GET /api/v1/users/profile` - 获取用户资料
- `PUT /api/v1/users/profile` - 更新用户资料
- `POST /api/v1/users/change-password` - 修改密码
- `POST /api/v1/users/logout` - 用户登出

### 管理员功能（需要认证）

- `GET /api/v1/users/admin/list` - 获取用户列表
- `GET /api/v1/users/admin/search` - 搜索用户

## API示例

### 用户注册

```bash
curl -X POST http://localhost:8080/api/v1/users/register \
  -H "Content-Type: application/json" \
  -d '{
    "username": "testuser",
    "email": "test@example.com",
    "password": "Test123456",
    "confirm_password": "Test123456",
    "nickname": "测试用户"
  }'
```

### 用户登录

```bash
curl -X POST http://localhost:8080/api/v1/users/login \
  -H "Content-Type: application/json" \
  -d '{
    "account": "testuser",
    "password": "Test123456"
  }'
```

### 获取用户资料

```bash
curl -X GET http://localhost:8080/api/v1/users/profile \
  -H "Authorization: Bearer YOUR_JWT_TOKEN"
```

## 配置说明

### 服务器配置

```yaml
server:
  host: "0.0.0.0"    # 监听地址
  port: "8080"       # 监听端口
  mode: "debug"      # 运行模式: debug, release, test
```

### JWT配置

```yaml
jwt:
  secret: "your_jwt_secret_key"  # JWT密钥
  expire_time: 24                # 过期时间（小时）
  issuer: "hertz-auth-system"    # 签发者
```

### 日志配置

```yaml
log:
  level: "info"      # 日志级别: debug, info, warn, error
  format: "text"     # 日志格式: json, text
  output: "stdout"   # 输出方式: stdout, file
  filename: "logs/app.log"  # 日志文件名
```

## 开发指南

### 添加新的API接口

1. 在 `models/` 中定义请求和响应结构
2. 在 `dao/` 中添加数据访问方法
3. 在 `service/` 中实现业务逻辑
4. 在 `handler/` 中添加HTTP处理器
5. 在 `router/` 中注册路由

### 添加新的中间件

在 `middleware/` 目录下创建新的中间件文件，然后在 `router/router.go` 中注册使用。

## 部署

### 生产环境配置

1. 修改 `server.mode` 为 `release`
2. 设置强密码和密钥
3. 配置HTTPS
4. 设置适当的数据库连接池参数
5. 配置日志文件输出

### 生产环境部署流程

1. **编译应用**:
   ```bash
   go build -o hertz-auth-system .
   ```

2. **初始化数据库**:
   ```bash
   ./hertz-auth-system -migrate
   ```

3. **创建管理员用户**:
   ```bash
   ./hertz-auth-system -create-admin
   ```

4. **启动服务**:
   ```bash
   ./hertz-auth-system -config /path/to/production/config.yaml
   ```

**注意**: 生产环境中建议将数据库迁移和服务启动分离，避免在服务启动时执行数据库变更操作。