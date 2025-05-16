# Frontend - Hệ thống IAM

Giao diện người dùng React cho hệ thống Quản lý Danh tính và Truy cập (IAM).

## Cài đặt và chạy

### Phát triển

1. Cài đặt các gói phụ thuộc:

```bash
npm install
```

2. Tạo file `.env` từ mẫu:

```bash
cp .env.example .env
```

3. Chỉnh sửa file `.env` theo môi trường của bạn (ví dụ: cập nhật URL API Gateway)

4. Khởi động môi trường phát triển:

```bash
npm start
```

### Triển khai

#### Cách 1: Triển khai với Node.js

1. Xây dựng ứng dụng:

```bash
npm run build
```

2. Phục vụ ứng dụng đã xây dựng:

```bash
npx serve -s build
```

#### Cách 2: Triển khai với Docker (độc lập)

1. Sử dụng script triển khai có sẵn:

```bash
cd frontend
./deployment/deploy-standalone.sh
```

2. Hoặc chạy lệnh Docker Compose thủ công:

```bash
cd frontend
docker-compose up -d
```

#### Cách 3: Triển khai với Nginx

1. Xây dựng ứng dụng:

```bash
npm run build
```

2. Sao chép thư mục build vào thư mục gốc của Nginx:

```bash
./deployment/deploy.sh --nginx /đường/dẫn/đến/thư/mục/nginx
```

## Cấu trúc thư mục

- `/src`: Mã nguồn React
  - `/components`: Các thành phần UI có thể tái sử dụng
  - `/pages`: Các trang chính
  - `/services`: Các dịch vụ giao tiếp với API
  - `/utils`: Các công cụ và tiện ích
- `/public`: Tài nguyên tĩnh
- `/deployment`: Các script và cấu hình triển khai

## Kết nối với Backend

Frontend được cấu hình để giao tiếp với API Gateway chạy tại `http://localhost:8080/api` (hoặc URL được cấu hình trong `.env`).

Đảm bảo rằng các dịch vụ backend đang chạy trước khi sử dụng frontend:

- API Gateway: cổng 8080
- Auth Service: cổng 8081
- User Service: cổng 8082
- Role Service: cổng 8083
- MFA Service: cổng 8084

## Môi trường

Frontend hỗ trợ các biến môi trường sau thông qua file `.env`:

- `REACT_APP_API_URL`: URL cơ sở của API Gateway
- `REACT_APP_AUTH_URL`: URL cho dịch vụ xác thực
- `REACT_APP_USER_URL`: URL cho dịch vụ quản lý người dùng
- `REACT_APP_ROLE_URL`: URL cho dịch vụ quản lý vai trò
- `REACT_APP_MFA_URL`: URL cho dịch vụ xác thực đa yếu tố

## Xử lý sự cố

### Frontend không tải được dữ liệu từ API

- Kiểm tra xem API Gateway có đang chạy không
- Xác minh URL API trong file `.env`
- Kiểm tra logs của container frontend: `docker-compose logs -f frontend`
- Kiểm tra CORS configuration trong API Gateway

### Lỗi xây dựng

Nếu gặp lỗi xây dựng:

```bash
# Xóa node_modules và cài đặt lại
rm -rf node_modules
npm ci

# Xóa cache và thử lại
npm cache clean --force
npm run build
```