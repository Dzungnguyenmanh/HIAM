# Hệ thống Quản lý Danh tính và Truy cập (IAM)

Một hệ thống quản lý danh tính và truy cập doanh nghiệp toàn diện được thiết kế để cung cấp bảo mật mạnh mẽ với giao diện người dùng hiện đại, trực quan.

## Mô tả dự án

Hệ thống IAM này là một giải pháp quản lý danh tính và truy cập toàn diện, được xây dựng bằng kiến trúc microservice. Nó cung cấp các tính năng xác thực và ủy quyền mạnh mẽ, quản lý người dùng và vai trò, cùng với nhiều phương thức xác thực đa yếu tố.

### Tính năng chính

- **Nhiều phương thức xác thực**: JWT, SAML 2.0, OAuth 2.0/OpenID Connect, LDAP
- **Xác thực đa yếu tố (MFA)**: TOTP, WebAuthn/FIDO2, SMS, Email, mã khôi phục
- **Quản lý người dùng toàn diện**: Tìm kiếm, lọc, quản lý hàng loạt, thông tin chi tiết
- **Kiểm soát truy cập dựa trên vai trò (RBAC)**: Quản lý vai trò và quyền linh hoạt
- **Phát hành và quản lý token JWT**
- **Tương thích REST API** cho các hệ thống khách
- **Tích hợp liền mạch** với các ứng dụng khác

## Công nghệ sử dụng

- **Backend**: Go (Golang) - Kiến trúc sạch, module hóa
- **Frontend**: React/TypeScript - Giao diện người dùng hiện đại và đáp ứng
- **Cơ sở dữ liệu**: PostgreSQL
- **Caching**: Redis
- **Containerization**: Docker & Docker Compose
- **Xác thực**: JWT, SAML 2.0, OAuth 2.0/OpenID Connect, LDAP
- **Xác thực đa yếu tố**: TOTP, WebAuthn/FIDO2

## Kiến trúc

Hệ thống được xây dựng theo mô hình microservice với các thành phần sau:

- **API Gateway**: Điểm truy cập duy nhất cho tất cả các dịch vụ
- **Auth Service**: Xử lý xác thực và phát hành token
- **User Service**: Quản lý thông tin người dùng
- **Role Service**: Quản lý vai trò và quyền hạn
- **MFA Service**: Quản lý xác thực đa yếu tố

## Bắt đầu

Xem hướng dẫn chi tiết trong [tài liệu triển khai](DEPLOYMENT.md).

### Cài đặt nhanh với Docker

```bash
# Clone repository
git clone https://github.com/your-organization/iam-system.git
cd iam-system

# Tạo file .env từ mẫu
cp .env.example .env

# Chỉnh sửa file .env nếu cần

# Khởi động toàn bộ hệ thống
docker-compose up -d
```

### Truy cập giao diện người dùng

Sau khi khởi động, bạn có thể truy cập:

- **Frontend**: http://localhost
- **API Gateway**: http://localhost:8080
- **API Documentation**: http://localhost:8080/api/docs

## Tích hợp với ứng dụng khác

Hệ thống IAM cung cấp nhiều cách tích hợp:

- **OAuth 2.0/OpenID Connect**: Cho ứng dụng web và mobile
- **SAML 2.0**: Cho ứng dụng doanh nghiệp
- **JWT Validation**: Cho API microservice
- **API Đồng bộ hóa**: Cho đồng bộ người dùng và vai trò

Xem chi tiết trong [tài liệu tích hợp](./docs/integration.md).

## Bảo mật

Hệ thống tuân thủ các thực hành bảo mật tốt nhất:

- Mã hóa dữ liệu nhạy cảm
- Lưu trữ mật khẩu an toàn (bcrypt)
- Bảo vệ khỏi tấn công phổ biến (CSRF, XSS, SQL Injection)
- Khóa tài khoản sau nhiều lần đăng nhập thất bại
- Logging và giám sát bảo mật

## License

Bản quyền © 2025 IAM System