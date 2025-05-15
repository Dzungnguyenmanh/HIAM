# Hệ thống Quản trị Người dùng (User Management System)

Hệ thống quản trị người dùng xây dựng bằng Go theo kiến trúc microservice/modular, hỗ trợ nhiều cơ chế xác thực và quản lý người dùng mạnh mẽ.

## Tính năng

- **Xác thực đa dạng**:
  - Xác thực cơ bản với username/password
  - Hỗ trợ LDAP
  - Hỗ trợ SAML 2.0
  - Hỗ trợ OAuth 2.0/OpenID Connect
  - Hỗ trợ xác thực nhiều yếu tố (MFA)

- **Xác thực nhiều yếu tố (MFA)**:
  - TOTP (Time-based One-Time Password)
  - WebAuthn (FIDO2) cho xác thực sinh trắc học và bảo mật phần cứng
  - Hỗ trợ đăng ký và quản lý nhiều thiết bị

- **Quản lý người dùng**:
  - Tạo, đọc, cập nhật, xóa người dùng
  - Quản lý vai trò và quyền hạn
  - Phân quyền chi tiết (RBAC)
  - Theo dõi hoạt động người dùng (audit logs)

- **Bảo mật mạnh mẽ**:
  - JWT cho truy cập API an toàn
  - Refresh token rotations
  - Mã hóa mật khẩu với bcrypt
  - Bảo vệ chống tấn công CSRF và session hijacking
  - Hỗ trợ rate limiting

- **API RESTful**:
  - API rõ ràng và tài liệu đầy đủ
  - Chuẩn hóa lỗi và response
  - Hỗ trợ phân trang và lọc dữ liệu

## Kiến trúc

Hệ thống được xây dựng theo kiến trúc Clean Architecture, tách biệt rõ ràng giữa:

1. **Domain Layer**: Các business entities và use cases
2. **Infrastructure Layer**: Triển khai các giao diện từ domain layer
3. **API Layer**: REST API endpoints và handlers
4. **Presentation Layer**: Các handlers và middleware cho HTTP

### Cấu trúc thư mục

```
/
├── cmd/                       # Entry points cho các service
│   └── app/                   # Main application
├── domain/                    # Domain layer
│   ├── entity/                # Business entities
│   ├── repository/            # Repository interfaces
│   └── usecase/               # Business use cases
├── infrastructure/            # Infrastructure layer
│   ├── auth/                  # Authentication implementations
│   │   └── mfa/               # Multi-factor authentication
│   ├── persistence/           # Database implementations
│   └── session/               # Session management
├── api/                       # API layer
│   ├── handler/               # Request handlers
│   ├── middleware/            # HTTP middlewares
│   └── router/                # HTTP routes
├── pkg/                       # Shared packages
│   └── util/                  # Utility functions
```

## Cài đặt và Chạy

### Yêu cầu

- Go 1.22+
- PostgreSQL
- Redis (cho session management)

### Cài đặt

1. Clone repository
```bash
git clone https://github.com/yourusername/user-management-system.git
cd user-management-system
```

2. Cài đặt dependencies
```bash
go mod download
```

3. Thiết lập biến môi trường
```bash
export DATABASE_URL=postgresql://user:password@localhost:5432/usermanagement
export REDIS_URL=redis://localhost:6379
```

4. Chạy migrations
```bash
go run cmd/migrator/main.go
```

5. Chạy ứng dụng
```bash
go run cmd/app/main.go
```

## Tài liệu API

API được tài liệu hóa đầy đủ và có thể truy cập sau khi chạy ứng dụng tại:

```
http://localhost:8080/api/docs
```

## Triển khai trong sản xuất

### Cài đặt Docker

1. Build Docker image
```bash
docker build -t user-management-system .
```

2. Chạy container
```bash
docker run -p 8080:8080 \
  -e DATABASE_URL=postgresql://user:password@db:5432/usermanagement \
  -e REDIS_URL=redis://redis:6379 \
  user-management-system
```

### Kubernetes

Mẫu cấu hình Kubernetes có sẵn trong thư mục `deployments/kubernetes/`.