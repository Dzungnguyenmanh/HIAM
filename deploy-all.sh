#!/bin/bash

# Script triển khai đầy đủ toàn bộ hệ thống IAM

echo "===== TRIỂN KHAI HỆ THỐNG IAM - BẮT ĐẦU ====="

# Kiểm tra xem Docker đã cài đặt chưa
if ! command -v docker &> /dev/null; then
    echo "Lỗi: Docker không được tìm thấy. Vui lòng cài đặt Docker trước khi tiếp tục."
    exit 1
fi

# Kiểm tra xem Docker Compose đã cài đặt chưa
if ! command -v docker-compose &> /dev/null; then
    echo "Lỗi: Docker Compose không được tìm thấy. Vui lòng cài đặt Docker Compose trước khi tiếp tục."
    exit 1
fi

# Kiểm tra file .env
if [ ! -f .env ]; then
    echo "Đang tạo file .env từ mẫu .env.example..."
    cp .env.example .env
    echo "Đã tạo file .env. Vui lòng kiểm tra và chỉnh sửa nếu cần."
    echo "CẢNH BÁO: Hãy thay đổi JWT_SECRET và các mật khẩu mặc định trước khi triển khai!"
    exit 0
fi

# Tạo thư mục .env cho frontend nếu cần
if [ ! -f frontend/.env ]; then
    echo "Đang tạo file .env cho frontend..."
    cp frontend/.env.example frontend/.env
    
    # Tự động cấu hình API URL
    sed -i 's|REACT_APP_API_URL=.*|REACT_APP_API_URL=http://localhost:8080/api|g' frontend/.env
    echo "Đã tạo file .env cho frontend."
fi

# Bước 1: Build và khởi động các dịch vụ backend
echo "===== BƯỚC 1: TRIỂN KHAI BACKEND ====="
docker-compose build
docker-compose up -d db redis
echo "Đợi cơ sở dữ liệu khởi động..."
sleep 10

echo "Chạy database migrator..."
docker-compose up migrator

echo "Khởi động các dịch vụ backend..."
docker-compose up -d auth-service user-service role-service mfa-service api-gateway

# Bước 2: Build và khởi động frontend
echo "===== BƯỚC 2: TRIỂN KHAI FRONTEND ====="
docker-compose up -d frontend

# Bước 3: Kiểm tra trạng thái
echo "===== BƯỚC 3: KIỂM TRA TRẠNG THÁI ====="
docker-compose ps

# Hiển thị thông tin kết nối
echo ""
echo "===== TRIỂN KHAI HOÀN TẤT ====="
echo "Hệ thống IAM đã được triển khai!"
echo "Truy cập:"
echo "- Frontend: http://localhost"
echo "- API Gateway: http://localhost:8080"
echo ""
echo "Tài khoản mặc định:"
echo "- Username: admin"
echo "- Password: Admin@123 (hoặc giá trị tùy chỉnh trong .env)"
echo ""
echo "Kiểm tra logs: docker-compose logs -f [service_name]"
echo "Dừng hệ thống: docker-compose down"
echo "Khởi động lại: docker-compose restart"
echo "====================================="

# Tùy chọn: hiển thị logs (nếu được yêu cầu)
if [ "$1" == "--logs" ]; then
    echo "Hiển thị logs của tất cả các dịch vụ..."
    docker-compose logs -f
fi