# IAM System

Hệ thống quản lý danh tính và quyền truy cập (IAM) với backend Go và frontend React.

## Cấu trúc dự án

Dự án được chia thành hai phần chính:

### Backend (Go)

Backend được xây dựng với ngôn ngữ Go, sử dụng kiến trúc Clean Architecture:

```
backend/
├── api/            # API layer - HTTP handlers, middleware, routing
├── cmd/            # Command line applications
├── domain/         # Business domain (entities, repository interfaces, use cases) 
├── infrastructure/ # Implementation details (database, auth providers, etc.)
└── pkg/            # Shared utilities and helpers
```

### Frontend (React + TypeScript)

Frontend được xây dựng với React và TypeScript:

```
frontend/
├── public/         # Static assets
└── src/            # Application source code
    ├── components/ # Reusable React components
    ├── pages/      # Page components
    ├── services/   # API client and other services
    └── utils/      # Helper functions and utilities
```

## Tính năng

- Xác thực đa phương thức: JWT, SAML 2.0, OAuth 2.0/OpenID Connect, LDAP
- Xác thực đa yếu tố (MFA): TOTP, WebAuthn, và các phương thức khác
- Quản lý người dùng và phân quyền
- Quản lý vai trò (RBAC)
- Theo dõi hoạt động và ghi nhật ký kiểm toán
- RESTful API đầy đủ
- Giao diện người dùng hiện đại và thân thiện

## Công nghệ sử dụng

### Backend
- Go (Golang)
- Clean Architecture
- PostgreSQL (cơ sở dữ liệu)
- Redis (quản lý phiên và cache)
- JWT cho xác thực
- Các thư viện cho SAML, OAuth, LDAP

### Frontend
- React + TypeScript
- React Router cho điều hướng
- Bootstrap cho UI
- Axios cho HTTP client
- React Feather cho icons
- CSS modules cho styling

## Cài đặt và chạy

### Backend

```bash
cd backend
go mod tidy
go run cmd/app/main.go
```

### Frontend

```bash
cd frontend
npm install
npm start
```

## API Endpoints

API được tổ chức theo cấu trúc RESTful:

- `/api/v1/auth` - Endpoints xác thực
- `/api/v1/users` - Quản lý người dùng
- `/api/v1/roles` - Quản lý vai trò
- `/api/v1/permissions` - Quản lý quyền

## Tích hợp với các hệ thống khác

Xem tài liệu về kịch bản tích hợp IAM với các ứng dụng khác:
- OAuth 2.0/OpenID Connect
- SAML 2.0
- Webhooks cho đồng bộ dữ liệu người dùng
- Xử lý ngoại lệ và dự phòng