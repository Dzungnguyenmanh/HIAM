import logging
import datetime
from flask import jsonify, request
from flask_jwt_extended import (
    create_access_token,
    create_refresh_token,
    get_jwt_identity,
    jwt_required
)
from models import User, RefreshToken
from app import db, jwt

logger = logging.getLogger(__name__)

@jwt.user_identity_loader
def user_identity_lookup(user):
    """Define what the identity of a JWT token is"""
    if isinstance(user, dict):
        return user.get('id')
    return user.id

@jwt.user_lookup_loader
def user_lookup_callback(_jwt_header, jwt_data):
    """Load user from database when a JWT token is provided"""
    identity = jwt_data["sub"]
    return User.query.filter_by(id=identity).first()

def generate_tokens(user):
    """Generate access and refresh tokens for a user"""
    try:
        # Identity payload
        identity = {'id': user.id, 'email': user.email}
        
        # Generate tokens
        access_token = create_access_token(identity=identity)
        refresh_token_value = create_refresh_token(identity=identity)
        
        # Store refresh token in database
        expiration = datetime.datetime.utcnow() + datetime.timedelta(days=30)
        refresh_token = RefreshToken(
            token=refresh_token_value,
            user_id=user.id,
            expires_at=expiration
        )
        db.session.add(refresh_token)
        db.session.commit()
        
        return {
            'access_token': access_token,
            'refresh_token': refresh_token_value,
            'token_type': 'bearer',
            'expires_in': 3600
        }
    except Exception as e:
        logger.error(f"Error generating tokens: {str(e)}")
        db.session.rollback()
        raise

def validate_jwt():
    """Validate JWT token from requests"""
    @jwt_required()
    def decorated_function(*args, **kwargs):
        # JWT middleware verifies token
        current_user = get_jwt_identity()
        return current_user
    
    return decorated_function()

@jwt_required(refresh=True)
def refresh_jwt_token():
    """Refresh access token using refresh token"""
    try:
        identity = get_jwt_identity()
        user = User.query.get(identity)
        
        if not user:
            return jsonify({"error": "User not found"}), 404
        
        if not user.is_active:
            return jsonify({"error": "User is inactive"}), 401
        
        # Check if refresh token exists and is not revoked
        refresh_token = request.cookies.get("refresh_token") or request.headers.get("X-Refresh-Token")
        if not refresh_token:
            return jsonify({"error": "Refresh token not provided"}), 401
        
        token_record = RefreshToken.query.filter_by(
            token=refresh_token,
            user_id=user.id,
            revoked=False
        ).first()
        
        if not token_record:
            return jsonify({"error": "Invalid refresh token"}), 401
        
        if token_record.expires_at < datetime.datetime.utcnow():
            return jsonify({"error": "Expired refresh token"}), 401
        
        # Generate new access token
        new_access_token = create_access_token(identity={'id': user.id, 'email': user.email})
        
        return {
            'access_token': new_access_token,
            'token_type': 'bearer',
            'expires_in': 3600
        }
    except Exception as e:
        logger.error(f"Error refreshing token: {str(e)}")
        return jsonify({"error": "Error refreshing token"}), 500
