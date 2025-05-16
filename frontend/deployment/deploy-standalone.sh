#!/bin/bash

# Script triển khai frontend độc lập với Docker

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

# Kiểm tra và tạo file .env
if [ ! -f .env ]; then
    echo "Tạo file .env từ mẫu .env.example..."
    cp .env.example .env
    echo "Đã tạo file .env. Vui lòng kiểm tra và chỉnh sửa nếu cần."
fi

echo "==== TRIỂN KHAI FRONTEND ===="

# Đi đến thư mục gốc của frontend
cd "$(dirname "$0")/.." || exit

echo "Đang build và khởi động container frontend..."
docker-compose build
docker-compose up -d

echo "Kiểm tra trạng thái container..."
docker-compose ps

echo "==== FRONTEND ĐÃ ĐƯỢC TRIỂN KHAI THÀNH CÔNG ===="
echo "Truy cập frontend tại: http://localhost"
echo "Lưu ý: Đảm bảo rằng API Gateway đang chạy tại http://localhost:8080"

# Hiển thị logs (tùy chọn)
if [ "$1" == "--logs" ]; then
    echo "Hiển thị logs của container frontend..."
    docker-compose logs -f
fi