# Hertz Auth System - CLI 使用指南

## 概述

Hertz Auth System 现在支持命令行参数，允许您通过命令行执行数据库迁移、创建管理员用户等操作。

## 命令行选项

### 基本选项

- `-config string`: 指定配置文件路径（默认: `config/application.yaml`）
- `-help`: 显示帮助信息

### 数据库操作

- `-migrate`: 执行数据库迁移
- `-create-admin`: 创建管理员用户（交互式）
- `-init`: 初始化系统（数据库迁移 + 创建管理员用户）

## 使用示例

### 1. 启动服务器（默认模式）

```bash
# 使用默认配置启动服务器
./hertz-auth-system.exe

# 使用自定义配置文件启动服务器
./hertz-auth-system.exe -config /path/to/custom/config.yaml
```

**注意**: 默认情况下，服务器启动时不会自动执行数据库迁移。

### 2. 数据库迁移

```bash
# 执行数据库迁移
./hertz-auth-system.exe -migrate
```

### 3. 创建管理员用户

```bash
# 创建管理员用户（交互式）
./hertz-auth-system.exe -create-admin
```

系统会提示您输入：
- 管理员用户名
- 管理员邮箱
- 管理员密码（隐藏输入）
- 确认密码

### 4. 系统初始化

```bash
# 一次性完成数据库迁移和管理员用户创建
./hertz-auth-system.exe -init
```

### 5. 显示帮助

```bash
# 显示帮助信息
./hertz-auth-system.exe -help
```

## 项目结构改进

新增了 `utils/cli.go` 文件，包含以下功能：

- `MigrateDatabase()`: 执行数据库迁移
- `CreateAdminUser()`: 创建管理员用户
- `InitializeSystem()`: 系统初始化
- `ShowHelp()`: 显示帮助信息

## 安全特性

- 密码输入时会隐藏显示（使用 `golang.org/x/term` 包）
- 自动检查用户名和邮箱是否已存在
- 密码长度验证（最少6位）
- 密码确认验证

## 注意事项

1. **默认行为变更**: 服务器启动时默认不执行数据库迁移，需要显式使用 `-migrate` 参数
2. **配置文件**: 所有操作都需要有效的配置文件来连接数据库
3. **权限**: 确保应用程序有足够的权限访问数据库和配置文件
4. **交互式输入**: 创建管理员用户时需要交互式输入，不适合自动化脚本

## 错误处理

CLI工具包含完善的错误处理：
- 数据库连接失败
- 用户名/邮箱重复
- 密码不匹配
- 配置文件加载失败

所有错误都会显示详细的错误信息，帮助快速定位问题。