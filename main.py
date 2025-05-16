from flask import Flask, render_template, jsonify
import os
import subprocess
import threading
import time

app = Flask(__name__)

# Vai trò: Cầu nối tạm thời khi chuyển từ frontend cũ sang mới
# Role: Temporary bridge during frontend transition

@app.route('/')
def index():
    """Hiển thị trang chuyển tiếp hoặc chạy Go Backend"""
    return render_template('redirect.html', url='/frontend')

@app.route('/api/health')
def health():
    """Health check endpoint"""
    return jsonify({
        "status": "ok",
        "message": "IAM System bridge is running",
        "components": {
            "frontend": "redirecting to React app",
            "backend": "running Go backend"
        }
    })

# Start Go backend in a separate thread
def run_go_backend():
    time.sleep(2)  # Give Flask time to start
    os.chdir('backend')
    try:
        subprocess.run(["go", "run", "main.go"], check=True)
    except subprocess.CalledProcessError:
        print("Error starting Go backend")
    os.chdir('..')

# Start the backend thread when this module is imported
backend_thread = threading.Thread(target=run_go_backend)
backend_thread.daemon = True
backend_thread.start()

if __name__ == '__main__':
    app.run(host='0.0.0.0', port=5000)