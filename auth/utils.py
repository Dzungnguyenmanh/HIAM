import logging
from datetime import datetime
from flask import request, jsonify
from flask_jwt_extended import jwt_required, get_jwt_identity
from werkzeug.security import generate_password_hash, check_password_hash
from models import Role, AuditLog, User
from app import db

logger = logging.getLogger(__name__)

def hash_password(password):
    """Hash a password using werkzeug.security"""
    # Note: Using default algorithm (pbkdf2:sha256) as per guidelines
    return generate_password_hash(password)

def verify_password(user, password):
    """Verify a password against the stored hash"""
    if not user.password_hash:
        return False
    return check_password_hash(user.password_hash, password)

def get_request_ip():
    """Get client IP address from request"""
    if request.headers.get('X-Forwarded-For'):
        # If behind proxy, get real IP
        return request.headers.get('X-Forwarded-For').split(',')[0].strip()
    return request.remote_addr

def get_request_user_agent():
    """Get user agent from request"""
    return request.headers.get('User-Agent', '')

def create_audit_log(user_id, action, resource_type=None, resource_id=None, ip_address=None, user_agent=None, details=None):
    """Create an audit log entry"""
    try:
        audit_log = AuditLog(
            user_id=user_id,
            action=action,
            resource_type=resource_type,
            resource_id=resource_id,
            ip_address=ip_address or get_request_ip(),
            user_agent=user_agent or get_request_user_agent(),
            timestamp=datetime.utcnow(),
            details=details
        )
        db.session.add(audit_log)
        db.session.commit()
        return audit_log
    except Exception as e:
        logger.error(f"Error creating audit log: {str(e)}")
        db.session.rollback()
        return None

def get_default_user_role():
    """Get the default user role (create if it doesn't exist)"""
    role = Role.query.filter_by(name='user').first()
    if not role:
        role = Role(name='user', description='Regular user')
        db.session.add(role)
        db.session.commit()
    return role

def get_admin_role():
    """Get the admin role (create if it doesn't exist)"""
    role = Role.query.filter_by(name='admin').first()
    if not role:
        role = Role(name='admin', description='Administrator')
        db.session.add(role)
        db.session.commit()
    return role

def requires_role(role_name):
    """Decorator to check if user has a specific role"""
    def decorator(f):
        @jwt_required()
        def decorated_function(*args, **kwargs):
            # JWT middleware verifies token
            current_user = get_current_user()
            
            if not current_user:
                return jsonify({"error": "User not authenticated"}), 401
                
            if not current_user.has_role(role_name):
                return jsonify({"error": "Insufficient permissions"}), 403
                
            return f(*args, **kwargs)
        
        return decorated_function
    
    return decorator

def get_current_user():
    """Get current authenticated user from JWT"""
    from flask_jwt_extended import get_jwt_identity
    from models import User
    
    try:
        identity = get_jwt_identity()
        if isinstance(identity, dict):
            user_id = identity.get('id')
        else:
            user_id = identity
            
        return User.query.get(user_id)
    except:
        return None
