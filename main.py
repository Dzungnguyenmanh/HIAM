from flask import Flask, render_template, jsonify, redirect, send_from_directory, request
import os
import json
from flask_cors import CORS

app = Flask(__name__)
CORS(app)  # Enable CORS for all routes

# Permission risk levels
RISK_LEVELS = ["critical", "high", "medium", "low", "safe"]

# Sample permissions data
permissions_data = [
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
    },
    {
        "id": "full_database_access",
        "name": "Truy cập toàn quyền vào cơ sở dữ liệu",
        "description": "Cho phép thực hiện các truy vấn trực tiếp đến cơ sở dữ liệu và thay đổi dữ liệu.",
        "riskLevel": "critical",
        "category": "Cơ sở dữ liệu",
        "isGranted": False
    },
    {
        "id": "modify_user_roles",
        "name": "Sửa đổi vai trò người dùng",
        "description": "Cho phép thay đổi vai trò của người dùng, có thể dẫn đến việc cấp quyền không phù hợp.",
        "riskLevel": "high",
        "category": "Quản lý người dùng",
        "isGranted": True
    },
    {
        "id": "create_api_keys",
        "name": "Tạo API keys",
        "description": "Cho phép tạo API keys với các quyền tương đương với người dùng tạo ra chúng.",
        "riskLevel": "high",
        "category": "API & Tích hợp",
        "isGranted": True
    },
    {
        "id": "modify_oauth_settings",
        "name": "Sửa đổi cài đặt OAuth",
        "description": "Cho phép thay đổi cài đặt OAuth, có thể ảnh hưởng đến quy trình đăng nhập.",
        "riskLevel": "high",
        "category": "Xác thực & Ủy quyền",
        "isGranted": False
    },
    {
        "id": "view_audit_logs",
        "name": "Xem nhật ký kiểm toán",
        "description": "Cho phép xem các hoạt động của người dùng trong hệ thống, bao gồm dữ liệu nhạy cảm.",
        "riskLevel": "medium",
        "category": "Kiểm toán & Tuân thủ",
        "isGranted": True
    },
    {
        "id": "reset_user_passwords",
        "name": "Đặt lại mật khẩu người dùng",
        "description": "Cho phép đặt lại mật khẩu của người dùng khác mà không cần xác minh danh tính.",
        "riskLevel": "medium",
        "category": "Quản lý người dùng",
        "isGranted": False
    },
    {
        "id": "modify_mfa_settings",
        "name": "Sửa đổi cài đặt MFA",
        "description": "Cho phép thay đổi cài đặt xác thực đa yếu tố cho người dùng.",
        "riskLevel": "medium",
        "category": "Xác thực & Ủy quyền",
        "isGranted": True
    },
    {
        "id": "create_users",
        "name": "Tạo người dùng",
        "description": "Cho phép tạo người dùng mới trong hệ thống.",
        "riskLevel": "low",
        "category": "Quản lý người dùng",
        "isGranted": True
    },
    {
        "id": "view_system_health",
        "name": "Xem tình trạng hệ thống",
        "description": "Cho phép xem các chỉ số sức khỏe hệ thống, thông tin hiệu suất và trạng thái dịch vụ.",
        "riskLevel": "low",
        "category": "Giám sát",
        "isGranted": True
    },
    {
        "id": "manage_announcements",
        "name": "Quản lý thông báo",
        "description": "Cho phép tạo, chỉnh sửa và xóa các thông báo hệ thống hiển thị cho người dùng.",
        "riskLevel": "low",
        "category": "Nội dung",
        "isGranted": False
    },
    {
        "id": "view_own_profile",
        "name": "Xem hồ sơ cá nhân",
        "description": "Cho phép người dùng xem thông tin hồ sơ cá nhân của mình.",
        "riskLevel": "safe",
        "category": "Hồ sơ người dùng",
        "isGranted": True
    },
    {
        "id": "change_own_password",
        "name": "Thay đổi mật khẩu cá nhân",
        "description": "Cho phép người dùng thay đổi mật khẩu của tài khoản mình.",
        "riskLevel": "safe",
        "category": "Hồ sơ người dùng",
        "isGranted": True
    },
    {
        "id": "view_documentation",
        "name": "Xem tài liệu",
        "description": "Cho phép truy cập vào tài liệu hệ thống và hướng dẫn sử dụng.",
        "riskLevel": "safe",
        "category": "Tài liệu",
        "isGranted": True
    }
]

@app.route('/')
def index():
    """Landing page with demo"""
    return render_template('risk_demo.html')

@app.route('/api/permissions')
def get_permissions():
    """API endpoint to get permissions data"""
    return jsonify({"permissions": permissions_data})

@app.route('/api/permissions/<string:permission_id>', methods=['PUT'])
def update_permission(permission_id):
    """API endpoint to update permission grant status"""
    data = request.get_json()
    if not data or 'isGranted' not in data:
        return jsonify({"error": "Missing isGranted field"}), 400
    
    for permission in permissions_data:
        if permission['id'] == permission_id:
            permission['isGranted'] = data['isGranted']
            return jsonify({"success": True, "permission": permission})
    
    return jsonify({"error": "Permission not found"}), 404

@app.route('/api/permissions/stats')
def get_permission_stats():
    """Get statistics about permissions by risk level"""
    stats = {
        "total": len(permissions_data),
        "granted": sum(1 for p in permissions_data if p['isGranted']),
        "byRiskLevel": {}
    }
    
    # Count permissions by risk level
    for level in RISK_LEVELS:
        stats["byRiskLevel"][level] = {
            "total": sum(1 for p in permissions_data if p['riskLevel'] == level),
            "granted": sum(1 for p in permissions_data if p['riskLevel'] == level and p['isGranted'])
        }
    
    # Calculate overall risk score
    weights = {
        "critical": 100,
        "high": 50,
        "medium": 20,
        "low": 5,
        "safe": 0
    }
    
    risk_score = sum(
        weights[p['riskLevel']] for p in permissions_data if p['isGranted']
    )
    
    # Determine risk level based on score
    if stats["byRiskLevel"]["critical"]["granted"] > 0:
        stats["riskScore"] = "critical"
    elif risk_score >= 100:
        stats["riskScore"] = "high"
    elif risk_score >= 50:
        stats["riskScore"] = "medium"
    elif risk_score >= 20:
        stats["riskScore"] = "low"
    else:
        stats["riskScore"] = "safe"
    
    stats["score"] = risk_score
    
    return jsonify(stats)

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