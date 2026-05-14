## GoCop - Go Authentication Service

基于 Go + Gin + MySQL + JWT 的用户认证系统

### 功能特性

- ✅ 用户注册（用户名、邮箱、密码）
- ✅ 用户登录（用户名或邮箱 + 密码）
- ✅ JWT Token 认证
- ✅ 获取用户信息
- ✅ 用户登出
- ✅ CORS 跨域支持
- ✅ bcrypt 密码加密
- ✅ MySQL 数据库

### 项目结构

```
gocop/
├── config/          # 数据库配置
├── handlers/        # 业务逻辑处理器
├── middleware/      # 中间件（JWT认证、CORS）
├── models/          # 数据模型和请求/响应结构
├── routes/          # 路由配置
├── utils/           # 工具函数（密码加密、JWT）
├── main.go          # 应用入口
├── .env.example     # 环境变量示例
├── go.mod           # Go模块定义
└── README.md        # 项目文档
```

### 环境配置

复制 `.env.example` 为 `.env`，并修改配置：

```bash
cp .env.example .env
```

编辑 `.env` 文件：

```
DB_HOST=localhost
DB_PORT=3306
DB_USER=root
DB_PASSWORD=your_password
DB_NAME=gocop
DB_CHARSET=utf8mb4

JWT_SECRET=your-secret-key-change-this-in-production
JWT_EXPIRE_HOURS=24

SERVER_PORT=8080
GIN_MODE=debug
```

### 安装依赖

```bash
go mod download
go mod tidy
```

### 创建数据库

```sql
CREATE DATABASE gocop CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
```

### 运行应用

```bash
go run main.go
```

服务器将在 `http://localhost:8080` 启动

### API 端点

#### 1. 用户注册

**请求:**
```bash
POST /api/auth/register
Content-Type: application/json

{
  "username": "testuser",
  "email": "test@example.com",
  "password": "password123",
  "confirm_password": "password123"
}
```

**响应 (201):**
```json
{
  "code": 201,
  "message": "User registered successfully",
  "data": {
    "id": 1,
    "username": "testuser",
    "email": "test@example.com"
  }
}
```

#### 2. 用户登录

**请求:**
```bash
POST /api/auth/login
Content-Type: application/json

{
  "identity": "testuser",
  "password": "password123"
}
```

或使用邮箱登录：
```json
{
  "identity": "test@example.com",
  "password": "password123"
}
```

**响应 (200):**
```json
{
  "code": 200,
  "message": "Login successful",
  "data": {
    "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "user": {
      "id": 1,
      "username": "testuser",
      "email": "test@example.com"
    },
    "expires_at": 1715761234
  }
}
```

#### 3. 获取用户信息

**请求:**
```bash
GET /api/auth/profile
Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...
```

**响应 (200):**
```json
{
  "code": 200,
  "message": "Profile retrieved successfully",
  "data": {
    "id": 1,
    "username": "testuser",
    "email": "test@example.com"
  }
}
```

#### 4. 用户登出

**请求:**
```bash
POST /api/auth/logout
Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...
```

**响应 (200):**
```json
{
  "code": 200,
  "message": "Logout successful",
  "data": null
}
```

#### 5. 健康检查

**请求:**
```bash
GET /health
```

**响应 (200):**
```json
{
  "status": "ok"
}
```

### 错误处理

常见错误响应：

**无效请求 (400):**
```json
{
  "code": 400,
  "message": "Invalid request data"
}
```

**用户已存在 (409):**
```json
{
  "code": 409,
  "message": "Username or email already exists"
}
```

**登录失败 (401):**
```json
{
  "code": 401,
  "message": "Invalid username/email or password"
}
```

**认证失败 (401):**
```json
{
  "code": 401,
  "message": "Invalid or expired token"
}
```

**服务器错误 (500):**
```json
{
  "code": 500,
  "message": "Internal server error"
}
```

### 使用 cURL 测试

```bash
# 注册
curl -X POST http://localhost:8080/api/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "username":"testuser",
    "email":"test@example.com",
    "password":"password123",
    "confirm_password":"password123"
  }'

# 登录
curl -X POST http://localhost:8080/api/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "identity":"testuser",
    "password":"password123"
  }'

# 获取用户信息（需要将TOKEN替换为实际的token）
curl -X GET http://localhost:8080/api/auth/profile \
  -H "Authorization: Bearer YOUR_TOKEN_HERE"

# 登出
curl -X POST http://localhost:8080/api/auth/logout \
  -H "Authorization: Bearer YOUR_TOKEN_HERE"
```

### 使用 Postman 测试

1. 导入 API 集合（可选）
2. 在 Postman 中创建以下请求：
   - `POST` /api/auth/register
   - `POST` /api/auth/login
   - `GET` /api/auth/profile (设置 Authorization: Bearer Token)
   - `POST` /api/auth/logout (设置 Authorization: Bearer Token)

### 技术栈

- **Web Framework**: Gin
- **Database**: MySQL + GORM
- **Authentication**: JWT (HS256)
- **Password Hashing**: bcrypt
- **Environment**: godotenv

### 安全特性

- ✅ 密码使用 bcrypt 加密存储
- ✅ JWT Token 签名验证（HS256）
- ✅ Token 过期时间设置（默认24小时）
- ✅ 用户名和邮箱唯一性检查
- ✅ 防止 SQL 注入（使用 GORM 参数化查询）
- ✅ CORS 跨域保护

### 扩展建议

- [ ] 添加刷新 Token 机制
- [ ] 实现密码重置功能
- [ ] 添加邮箱验证
- [ ] 实现二步验证
- [ ] 添加用户角色和权限
- [ ] 实现日志记录
- [ ] 添加请求速率限制
- [ ] 实现用户头像上传

### License

MIT
