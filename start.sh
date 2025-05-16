#!/bin/bash

# Kiểm tra xem có Go chưa
if ! command -v go &> /dev/null; then
    echo "Go chưa được cài đặt. Đang cài đặt Go..."
    # Cài đặt Go (có thể thay đổi tùy môi trường)
    # ... thêm lệnh cài đặt Go phù hợp với môi trường máy chủ
fi

# Build ứng dụng Go
echo "Đang build ứng dụng Go..."
go build -o iam-server main.go

# Kiểm tra kết quả build
if [ $? -eq 0 ]; then
    echo "Build thành công. Đang khởi động máy chủ IAM..."
    # Chạy máy chủ
    ./iam-server
else
    echo "Build thất bại. Kiểm tra lỗi ở trên."
    exit 1
fi