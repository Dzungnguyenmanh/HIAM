import logging
from flask import request, jsonify
from flask_jwt_extended import jwt_required
from werkzeug.security import generate_password_hash
from schemas import UserSchema, UserCreateSchema, UserUpdateSchema, RoleSchema
from models import User, Role, AuditLog
from app import db
from auth import create_audit_log, get_current_user
from api import admin_bp

logger = logging.getLogger(__name__)

def admin_required(f):
    """Decorator to check if user has admin role"""
    @jwt_required()
    def decorated_function(*args, **kwargs):
        current_user = get_current_user()
        
        if not current_user:
            return jsonify({"error": "User not authenticated"}), 401
            
        if not current_user.has_role('admin'):
            return jsonify({"error": "Admin privileges required"}), 403
            
        return f(*args, **kwargs)
    
    # Preserve the function's metadata
    decorated_function.__name__ = f.__name__
    return decorated_function


@admin_bp.route('/users', methods=['GET'])
@admin_required
def get_users():
    """Get all users (admin only)"""
    try:
        page = request.args.get('page', 1, type=int)
        per_page = request.args.get('per_page', 20, type=int)
        
        # Get query parameters for filtering
        email = request.args.get('email')
        provider = request.args.get('provider')
        role = request.args.get('role')
        
        # Base query
        query = User.query
        
        # Apply filters
        if email:
            query = query.filter(User.email.ilike(f'%{email}%'))
        if provider:
            query = query.filter(User.provider == provider)
        if role:
            query = query.join(User.roles).filter(Role.name == role)
        
        # Paginate results
        pagination = query.order_by(User.id).paginate(page=page, per_page=per_page)
        
        # Serialize users
        schema = UserSchema(many=True)
        result = schema.dump(pagination.items)
        
        return jsonify({
            "users": result,
            "page": pagination.page,
            "per_page": pagination.per_page,
            "total": pagination.total,
            "pages": pagination.pages
        })
    except Exception as e:
        logger.error(f"Error getting users: {str(e)}")
        return jsonify({"error": "Failed to get users"}), 500


@admin_bp.route('/users/<int:user_id>', methods=['GET'])
@admin_required
def get_user(user_id):
    """Get a specific user (admin only)"""
    try:
        user = User.query.get(user_id)
        if not user:
            return jsonify({"error": "User not found"}), 404
        
        # Serialize user
        schema = UserSchema()
        result = schema.dump(user)
        
        return jsonify(result)
    except Exception as e:
        logger.error(f"Error getting user: {str(e)}")
        return jsonify({"error": "Failed to get user"}), 500


@admin_bp.route('/users', methods=['POST'])
@admin_required
def create_user():
    """Create a new user (admin only)"""
    try:
        current_user = get_current_user()
        
        # Validate request data
        schema = UserCreateSchema()
        data = schema.load(request.json)
        
        # Check if email already exists
        existing_user = User.query.filter_by(email=data['email']).first()
        if existing_user:
            return jsonify({"error": "Email already registered"}), 409
        
        # Create new user
        user = User(
            email=data['email'],
            full_name=data['full_name'],
            password_hash=generate_password_hash(data['password']),
            provider='local',
            is_active=True
        )
        
        # Add roles if provided
        role_names = request.json.get('roles', ['user'])
        for role_name in role_names:
            role = Role.query.filter_by(name=role_name).first()
            if role:
                user.roles.append(role)
            else:
                # Create role if it doesn't exist
                new_role = Role(name=role_name, description=f"{role_name} role")
                db.session.add(new_role)
                db.session.flush()
                user.roles.append(new_role)
        
        db.session.add(user)
        db.session.commit()
        
        # Create audit log
        create_audit_log(
            user_id=current_user.id,
            action='create_user',
            resource_type='user',
            resource_id=str(user.id),
            details=f"Created user with email {user.email}"
        )
        
        # Return created user
        schema = UserSchema()
        result = schema.dump(user)
        
        return jsonify(result), 201
    except Exception as e:
        logger.error(f"Error creating user: {str(e)}")
        db.session.rollback()
        return jsonify({"error": f"Failed to create user: {str(e)}"}), 500


@admin_bp.route('/users/<int:user_id>', methods=['PUT', 'PATCH'])
@admin_required
def update_user(user_id):
    """Update a user (admin only)"""
    try:
        current_user = get_current_user()
        
        user = User.query.get(user_id)
        if not user:
            return jsonify({"error": "User not found"}), 404
        
        # Validate request data
        schema = UserUpdateSchema()
        data = schema.load(request.json)
        
        # Update user fields
        if 'full_name' in data:
            user.full_name = data['full_name']
            
        if 'email' in data and data['email'] != user.email:
            # Check if email already exists
            existing_user = User.query.filter_by(email=data['email']).first()
            if existing_user and existing_user.id != user.id:
                return jsonify({"error": "Email already in use"}), 409
            user.email = data['email']
            
        if 'is_active' in data:
            user.is_active = data['is_active']
        
        # Update roles if provided
        if 'roles' in request.json:
            role_names = request.json['roles']
            
            # Clear existing roles
            user.roles = []
            
            # Add new roles
            for role_name in role_names:
                role = Role.query.filter_by(name=role_name).first()
                if role:
                    user.roles.append(role)
                else:
                    # Create role if it doesn't exist
                    new_role = Role(name=role_name, description=f"{role_name} role")
                    db.session.add(new_role)
                    db.session.flush()
                    user.roles.append(new_role)
        
        # Update password if provided
        if 'password' in request.json:
            user.password_hash = generate_password_hash(request.json['password'])
        
        db.session.commit()
        
        # Create audit log
        create_audit_log(
            user_id=current_user.id,
            action='update_user',
            resource_type='user',
            resource_id=str(user.id),
            details=f"Updated user with email {user.email}"
        )
        
        # Return updated user
        schema = UserSchema()
        result = schema.dump(user)
        
        return jsonify(result)
    except Exception as e:
        logger.error(f"Error updating user: {str(e)}")
        db.session.rollback()
        return jsonify({"error": "Failed to update user"}), 500


@admin_bp.route('/users/<int:user_id>', methods=['DELETE'])
@admin_required
def delete_user(user_id):
    """Delete a user (admin only)"""
    try:
        current_user = get_current_user()
        
        # Prevent deleting self
        if current_user.id == user_id:
            return jsonify({"error": "Cannot delete your own account"}), 400
        
        user = User.query.get(user_id)
        if not user:
            return jsonify({"error": "User not found"}), 404
        
        # Store user email for audit log
        user_email = user.email
        
        # Delete user
        db.session.delete(user)
        db.session.commit()
        
        # Create audit log
        create_audit_log(
            user_id=current_user.id,
            action='delete_user',
            resource_type='user',
            resource_id=str(user_id),
            details=f"Deleted user with email {user_email}"
        )
        
        return jsonify({"message": "User deleted successfully"})
    except Exception as e:
        logger.error(f"Error deleting user: {str(e)}")
        db.session.rollback()
        return jsonify({"error": "Failed to delete user"}), 500


@admin_bp.route('/roles', methods=['GET'])
@admin_required
def get_roles():
    """Get all roles (admin only)"""
    try:
        roles = Role.query.all()
        
        # Serialize roles
        schema = RoleSchema(many=True)
        result = schema.dump(roles)
        
        return jsonify(result)
    except Exception as e:
        logger.error(f"Error getting roles: {str(e)}")
        return jsonify({"error": "Failed to get roles"}), 500


@admin_bp.route('/audit-logs', methods=['GET'])
@admin_required
def get_audit_logs():
    """Get audit logs (admin only)"""
    try:
        page = request.args.get('page', 1, type=int)
        per_page = request.args.get('per_page', 20, type=int)
        
        # Get query parameters for filtering
        user_id = request.args.get('user_id', type=int)
        action = request.args.get('action')
        start_date = request.args.get('start_date')
        end_date = request.args.get('end_date')
        
        # Base query
        query = AuditLog.query
        
        # Apply filters
        if user_id:
            query = query.filter(AuditLog.user_id == user_id)
        if action:
            query = query.filter(AuditLog.action == action)
        if start_date:
            query = query.filter(AuditLog.timestamp >= start_date)
        if end_date:
            query = query.filter(AuditLog.timestamp <= end_date)
        
        # Paginate results
        pagination = query.order_by(AuditLog.timestamp.desc()).paginate(page=page, per_page=per_page)
        
        # Prepare results
        audit_logs = []
        for log in pagination.items:
            user_email = None
            if log.user:
                user_email = log.user.email
                
            audit_logs.append({
                "id": log.id,
                "user_id": log.user_id,
                "user_email": user_email,
                "action": log.action,
                "resource_type": log.resource_type,
                "resource_id": log.resource_id,
                "ip_address": log.ip_address,
                "user_agent": log.user_agent,
                "timestamp": log.timestamp.isoformat(),
                "details": log.details
            })
        
        return jsonify({
            "audit_logs": audit_logs,
            "page": pagination.page,
            "per_page": pagination.per_page,
            "total": pagination.total,
            "pages": pagination.pages
        })
    except Exception as e:
        logger.error(f"Error getting audit logs: {str(e)}")
        return jsonify({"error": "Failed to get audit logs"}), 500
