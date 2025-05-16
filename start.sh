#!/bin/bash

# Kiểm tra xem Docker đã cài đặt chưa
if ! command -v docker &> /dev/null; then
    echo "Docker không được tìm thấy. Vui lòng cài đặt Docker trước khi tiếp tục."
    exit 1
fi

# Kiểm tra xem Docker Compose đã cài đặt chưa
if ! command -v docker-compose &> /dev/null; then
    echo "Docker Compose không được tìm thấy. Vui lòng cài đặt Docker Compose trước khi tiếp tục."
    exit 1
fi

# Kiểm tra file .env
if [ ! -f .env ]; then
    echo "Tạo file .env từ mẫu .env.example..."
    cp .env.example .env
    echo "Đã tạo file .env. Vui lòng kiểm tra và chỉnh sửa nếu cần trước khi tiếp tục."
    exit 0
fi

# Chạy Docker Compose
echo "Khởi động hệ thống IAM..."
docker-compose up -d

# Kiểm tra trạng thái
echo "Kiểm tra trạng thái các dịch vụ..."
docker-compose ps

echo "==================================================================="
echo "Hệ thống IAM đã được khởi động!"
echo "Truy cập:"
echo "- Frontend: http://localhost"
echo "- API Gateway: http://localhost:8080"
echo "- API Documentation: http://localhost:8080/api/docs"
echo "==================================================================="
echo "Tài khoản mặc định:"
echo "- Username: admin"
echo "- Password: Admin@123 (hoặc giá trị từ .env)"
echo "==================================================================="
echo "Để dừng hệ thống: docker-compose down"
echo "Để xem logs: docker-compose logs -f"
echo "==================================================================="