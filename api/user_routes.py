import logging
from flask import request, jsonify
from flask_jwt_extended import jwt_required, get_jwt_identity
from werkzeug.security import generate_password_hash
from schemas import UserSchema, UserUpdateSchema
from models import User
from app import db
from auth import create_audit_log
from api import user_bp

logger = logging.getLogger(__name__)

@user_bp.route('/profile', methods=['GET'])
@jwt_required()
def get_profile():
    """Get user profile"""
    try:
        identity = get_jwt_identity()
        user_id = identity['id'] if isinstance(identity, dict) else identity
        
        user = User.query.get(user_id)
        if not user:
            return jsonify({"error": "User not found"}), 404
        
        # Serialize user data
        schema = UserSchema()
        result = schema.dump(user)
        
        return jsonify(result)
    except Exception as e:
        logger.error(f"Error getting profile: {str(e)}")
        return jsonify({"error": "Failed to get profile"}), 500


@user_bp.route('/profile', methods=['PUT', 'PATCH'])
@jwt_required()
def update_profile():
    """Update user profile"""
    try:
        identity = get_jwt_identity()
        user_id = identity['id'] if isinstance(identity, dict) else identity
        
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
        
        db.session.commit()
        
        # Create audit log
        create_audit_log(
            user_id=user.id,
            action='update_profile',
            resource_type='user',
            resource_id=str(user.id),
            details="Updated profile information"
        )
        
        # Return updated user
        schema = UserSchema()
        result = schema.dump(user)
        
        return jsonify(result)
    except Exception as e:
        logger.error(f"Error updating profile: {str(e)}")
        db.session.rollback()
        return jsonify({"error": "Failed to update profile"}), 500


@user_bp.route('/password', methods=['PUT'])
@jwt_required()
def change_password():
    """Change user password"""
    try:
        identity = get_jwt_identity()
        user_id = identity['id'] if isinstance(identity, dict) else identity
        
        user = User.query.get(user_id)
        if not user:
            return jsonify({"error": "User not found"}), 404
        
        # Validate request data
        data = request.json
        if not data or not all(k in data for k in ('current_password', 'new_password')):
            return jsonify({"error": "Missing required fields"}), 400
            
        # Verify current password
        from auth import verify_password
        if not verify_password(user, data['current_password']):
            return jsonify({"error": "Current password is incorrect"}), 401
            
        # Check password complexity
        if len(data['new_password']) < 8:
            return jsonify({"error": "Password must be at least 8 characters"}), 400
            
        # Update password
        user.password_hash = generate_password_hash(data['new_password'])
        db.session.commit()
        
        # Create audit log
        create_audit_log(
            user_id=user.id,
            action='change_password',
            resource_type='user',
            resource_id=str(user.id),
            details="Changed password"
        )
        
        return jsonify({"message": "Password changed successfully"})
    except Exception as e:
        logger.error(f"Error changing password: {str(e)}")
        db.session.rollback()
        return jsonify({"error": "Failed to change password"}), 500
