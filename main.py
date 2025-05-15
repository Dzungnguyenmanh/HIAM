from flask import Flask, jsonify, send_from_directory
import os
import subprocess
import threading
import time

# Khởi tạo Flask app
app = Flask(__name__)

# Thông tin về server Go
go_server_process = None
go_server_url = "http://localhost:8080"  # URL của server Go

def start_go_server():
    """Khởi động server Go trong một thread riêng"""
    global go_server_process
    # Kiểm tra xem binary đã được biên dịch chưa
    if not os.path.exists("./bin/server"):
        # Nếu chưa, biên dịch main.go
        print("Biên dịch main.go...")
        try:
            subprocess.run(["go", "build", "-o", "bin/server", "./main.go"], check=True)
        except subprocess.CalledProcessError as e:
            print(f"Lỗi khi biên dịch: {e}")
            return
    
    # Khởi động server Go
    print("Khởi động server Go...")
    try:
        go_server_process = subprocess.Popen(["./bin/server"], stdout=subprocess.PIPE, stderr=subprocess.PIPE)
        print("Server Go đã khởi động thành công")
    except Exception as e:
        print(f"Lỗi khi khởi động server Go: {e}")

# Đảm bảo thư mục bin tồn tại
os.makedirs("bin", exist_ok=True)

# Khởi động server Go trong một thread riêng
threading.Thread(target=start_go_server, daemon=True).start()

# Đợi server Go khởi động
time.sleep(2)

@app.route('/')
def home():
    """Trang chủ"""
    return jsonify({
        "status": "ok",
        "message": "User Management System Bridge",
        "go_server": go_server_url,
        "api_health": f"{go_server_url}/api/health"
    })

@app.route('/api/health')
def health():
    """Kiểm tra trạng thái hệ thống"""
    return jsonify({
        "status": "ok",
        "message": "Flask bridge is working, Go server should be running at " + go_server_url
    })

@app.route('/static/<path:path>')
def send_static(path):
    """Phục vụ tệp tĩnh"""
    return send_from_directory('static', path)

if __name__ == '__main__':
    app.run(host='0.0.0.0', port=5000)