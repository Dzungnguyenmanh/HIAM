from flask import Flask, render_template, jsonify, redirect, send_from_directory
import os
import subprocess
import threading
import time

app = Flask(__name__, static_folder='frontend/build', static_url_path='')

# Vai trò: Cầu nối tạm thời cho docker-compose và phát triển frontend
# Role: Temporary bridge for docker-compose setup and frontend development

def run_react_dev_server():
    """Khởi chạy React dev server"""
    try:
        # Kiểm tra nếu build folder tồn tại
        build_folder = os.path.join('frontend', 'build')
        if not os.path.exists(build_folder):
            print("Building React frontend...")
            # Thực hiện build React app
            os.chdir('frontend')
            subprocess.run(['npm', 'run', 'build'], check=True)
            os.chdir('..')
    except Exception as e:
        print(f"Error setting up React frontend: {e}")

# Khởi chạy React dev server trong một thread riêng
threading.Thread(target=run_react_dev_server, daemon=True).start()

@app.route('/', defaults={'path': ''})
@app.route('/<path:path>')
def serve(path):
    """Phục vụ ứng dụng React"""
    static_folder = app.static_folder
    if path and os.path.exists(os.path.join(static_folder, path)):
        return send_from_directory(static_folder, path)
    else:
        # Kiểm tra nếu build folder tồn tại
        if os.path.exists(os.path.join(static_folder, 'index.html')):
            return send_from_directory(static_folder, 'index.html')
        else:
            # Nếu chưa build, hiển thị trang chuyển tiếp
            return render_template('redirect.html', url='/api')

@app.route('/api')
def api_info():
    """API information endpoint"""
    return jsonify({
        "status": "ok",
        "message": "IAM System API is running",
        "endpoints": {
            "/api": "API information",
            "/api/health": "Health check",
            "/api/users": "Users API",
            "/api/roles": "Roles API",
            "/api/permissions": "Permissions API",
            "/api/auth": "Authentication API"
        }
    })

@app.route('/api/health')
def health():
    """Health check endpoint"""
    return jsonify({
        "status": "ok",
        "message": "IAM System bridge is running",
        "architecture": "microservices",
        "components": {
            "api_gateway": "http://localhost:8080",
            "auth_service": "http://localhost:8081",
            "user_service": "http://localhost:8082",
            "role_service": "http://localhost:8083",
            "mfa_service": "http://localhost:8084",
            "frontend": "http://localhost"
        }
    })

@app.route('/api/permissions')
def permissions():
    """Mock permissions API endpoint"""
    return jsonify({
        "permissions": [
            {
                "id": "delete_all_users",
                "name": "Xóa tất cả người dùng",
                "description": "Cho phép xóa tất cả người dùng trong hệ thống, bao gồm cả quản trị viên.",
                "riskLevel": "critical",
                "category": "Quản lý người dùng",
                "isGranted": False
            },
            {
                "id": "modify_system_config",
                "name": "Sửa đổi cấu hình hệ thống",
                "description": "Cho phép thay đổi các cài đặt quan trọng của hệ thống, có thể ảnh hưởng đến tính khả dụng.",
                "riskLevel": "critical",
                "category": "Cấu hình hệ thống",
                "isGranted": False
            }
        ]
    })

if __name__ == '__main__':
    app.run(host='0.0.0.0', port=5000)