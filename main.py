from flask import Flask, render_template, jsonify, redirect
import os

app = Flask(__name__)

# Vai trò: Cầu nối tạm thời cho docker-compose
# Role: Temporary bridge for docker-compose setup

@app.route('/')
def index():
    """Hiển thị trang chuyển tiếp về microservice architecture"""
    # Redirect to API gateway or show info page
    return render_template('redirect.html', url='http://localhost:8080')

@app.route('/api')
def api_info():
    """API information endpoint"""
    return redirect('http://localhost:8080/api/health')

@app.route('/health')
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

if __name__ == '__main__':
    app.run(host='0.0.0.0', port=5000)