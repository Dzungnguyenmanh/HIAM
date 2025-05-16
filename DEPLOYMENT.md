# Hướng dẫn triển khai hệ thống IAM

Hệ thống IAM được thiết kế theo kiến trúc microservice, sử dụng Docker và Docker Compose để triển khai.

## Yêu cầu hệ thống

- Docker (phiên bản 20.10.0 trở lên)
- Docker Compose (phiên bản 2.0.0 trở lên)
- Git
- 4GB RAM trở lên
- 10GB dung lượng ổ đĩa trở lên

## Cấu trúc hệ thống

Hệ thống bao gồm các thành phần sau:

- **Frontend**: Ứng dụng React hiển thị giao diện người dùng
- **API Gateway**: Điểm truy cập duy nhất cho tất cả các dịch vụ
- **Auth Service**: Dịch vụ xác thực và ủy quyền
- **User Service**: Dịch vụ quản lý người dùng
- **Role Service**: Dịch vụ quản lý vai trò và quyền hạn
- **MFA Service**: Dịch vụ xác thực đa yếu tố
- **PostgreSQL**: Cơ sở dữ liệu quan hệ
- **Redis**: Bộ nhớ đệm và quản lý phiên

## Các bước triển khai

### 1. Clone mã nguồn

```bash
git clone https://github.com/your-organization/iam-system.git
cd iam-system
```

### 2. Cấu hình môi trường

Tạo file .env từ mẫu .env.example:

```bash
cp .env.example .env
```

Chỉnh sửa file .env để đặt các biến môi trường phù hợp với môi trường triển khai của bạn.

### 3. Build và khởi động các container

```bash
# Build các container
docker-compose build

# Khởi động toàn bộ hệ thống
docker-compose up -d
```

### 4. Kiểm tra trạng thái triển khai

```bash
# Kiểm tra trạng thái các container
docker-compose ps

# Xem logs của các dịch vụ
docker-compose logs -f
```

### 5. Truy cập hệ thống

Sau khi hoàn tất triển khai, bạn có thể truy cập hệ thống qua các URL sau:

- Frontend: http://localhost
- API Gateway: http://localhost:8080
- API Documentation: http://localhost:8080/api/docs

### 6. Tạo tài khoản quản trị viên ban đầu

Tài khoản quản trị viên mặc định:
- Username: admin
- Password: Admin@123

Bạn nên đổi mật khẩu ngay sau khi đăng nhập lần đầu.

## Cập nhật hệ thống

Để cập nhật hệ thống lên phiên bản mới:

```bash
# Pull code mới
git pull

# Rebuild và khởi động lại các container
docker-compose down
docker-compose build
docker-compose up -d
```

## Sao lưu dữ liệu

Để sao lưu dữ liệu:

```bash
# Sao lưu cơ sở dữ liệu PostgreSQL
docker-compose exec db pg_dump -U postgres usermanagement > backup_$(date +%Y%m%d).sql
```

## Khôi phục dữ liệu

Để khôi phục dữ liệu:

```bash
# Khôi phục cơ sở dữ liệu PostgreSQL
cat backup_YYYYMMDD.sql | docker-compose exec -T db psql -U postgres usermanagement
```

## Các cổng dịch vụ

- 80: Frontend (Nginx)
- 8080: API Gateway
- 8081: Auth Service
- 8082: User Service
- 8083: Role Service
- 8084: MFA Service
- 5432: PostgreSQL (chỉ truy cập nội bộ)
- 6379: Redis (chỉ truy cập nội bộ)

## Xử lý sự cố

### Các dịch vụ không khởi động

Kiểm tra logs:

```bash
docker-compose logs -f
```

### Lỗi kết nối cơ sở dữ liệu

Kiểm tra nếu PostgreSQL đang chạy:

```bash
docker-compose ps db
```

### Lỗi frontend không hiển thị

Kiểm tra logs của dịch vụ frontend:

```bash
docker-compose logs -f frontend
```

## Giám sát hệ thống

Có thể tích hợp với các công cụ giám sát như Prometheus và Grafana.