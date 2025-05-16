#!/bin/bash

# Script triển khai frontend riêng biệt

# Cài đặt các dependency
echo "Cài đặt các dependency..."
npm ci

# Build ứng dụng
echo "Build ứng dụng React..."
npm run build

# Kiểm tra thư mục build
if [ ! -d "build" ]; then
    echo "Lỗi: Không tìm thấy thư mục build. Quá trình build thất bại."
    exit 1
fi

# Tùy chọn: Triển khai lên Nginx
if [ "$1" == "--nginx" ]; then
    echo "Sao chép file build vào thư mục Nginx..."
    if [ -z "$2" ]; then
        NGINX_PATH="/usr/share/nginx/html"
    else
        NGINX_PATH="$2"
    fi
    
    # Kiểm tra quyền truy cập
    if [ ! -w "$NGINX_PATH" ]; then
        echo "Lỗi: Không có quyền ghi vào thư mục $NGINX_PATH"
        echo "Vui lòng chạy lệnh với quyền sudo hoặc kiểm tra lại đường dẫn."
        exit 1
    fi
    
    # Sao chép các file
    cp -r build/* "$NGINX_PATH"
    echo "Đã sao chép file vào $NGINX_PATH"
    
    # Khởi động lại Nginx nếu cần
    if command -v nginx &> /dev/null; then
        echo "Khởi động lại Nginx..."
        sudo systemctl restart nginx
    fi
fi

echo "Triển khai frontend hoàn tất!"
echo "Bạn có thể truy cập ứng dụng tại URL được cấu hình trong Nginx"
echo "Hoặc chạy 'npx serve -s build' để khởi động một web server tạm thời."