import logging
from datetime import datetime
from flask import request, jsonify, render_template, url_for, redirect, current_app
from flask_jwt_extended import jwt_required, get_jwt_identity
from werkzeug.security import generate_password_hash
from schemas import UserLoginSchema, UserCreateSchema
from models import User, RefreshToken
from app import db
from auth import (
    generate_tokens, 
    verify_password, 
    create_audit_log, 
    get_request_ip, 
    get_request_user_agent,
    get_oauth_redirect_url,
    oauth_callback as oauth_auth_callback,
    get_saml_login_url,
    saml_callback as saml_auth_callback
)
from api import auth_bp

logger = logging.getLogger(__name__)

@auth_bp.route('/login', methods=['GET'])
def login_page():
    """Render login page"""
    return render_template('login.html')

@auth_bp.route('/login', methods=['POST'])
def login():
    """Login with email and password"""
    try:
        # Validate request data
        schema = UserLoginSchema()
        data = schema.load(request.json)
        
        # Find user by email
        user = User.query.filter_by(email=data['email']).first()
        
        # Check if user exists and password is correct
        if not user or not verify_password(user, data['password']):
            create_audit_log(
                user_id=user.id if user else None,
                action='login_failed',
                resource_type='user',
                resource_id=str(user.id) if user else None,
                details="Invalid email or password"
            )
            return jsonify({"error": "Invalid email or password"}), 401
        
        # Check if user is active
        if not user.is_active:
            create_audit_log(
                user_id=user.id,
                action='login_failed',
                resource_type='user',
                resource_id=str(user.id),
                details="Account is inactive"
            )
            return jsonify({"error": "Account is inactive"}), 401
        
        # Update last login timestamp
        user.last_login_at = datetime.utcnow()
        db.session.commit()
        
        # Generate tokens
        tokens = generate_tokens(user)
        
        # Create audit log
        create_audit_log(
            user_id=user.id,
            action='login',
            resource_type='user',
            resource_id=str(user.id),
            details="Logged in via password"
        )
        
        # Return tokens in response
        response = jsonify({
            "message": "Login successful",
            "user": {
                "id": user.id,
                "email": user.email,
                "full_name": user.full_name
            },
            "access_token": tokens['access_token']
        })
        
        # Set refresh token in HTTP-only cookie
        response.set_cookie(
            'refresh_token',
            tokens['refresh_token'],
            httponly=True,
            secure=current_app.config['JWT_COOKIE_SECURE'],
            samesite=current_app.config['JWT_COOKIE_SAMESITE'],
            max_age=30 * 24 * 60 * 60  # 30 days
        )
        
        return response
    except Exception as e:
        logger.error(f"Login error: {str(e)}")
        return jsonify({"error": "Login failed"}), 500


@auth_bp.route('/register', methods=['POST'])
def register():
    """Register a new user"""
    try:
        # Validate request data
        schema = UserCreateSchema()
        data = schema.load(request.json)
        
        # Check if email already exists
        existing_user = User.query.filter_by(email=data['email']).first()
        if existing_user:
            return jsonify({"error": "Email already registered"}), 409
        
        # Create new user
        from auth.utils import get_default_user_role
        user = User(
            email=data['email'],
            full_name=data['full_name'],
            password_hash=generate_password_hash(data['password']),
            provider='local',
            is_active=True
        )
        # Add default user role
        user.roles.append(get_default_user_role())
        
        db.session.add(user)
        db.session.commit()
        
        # Create audit log
        create_audit_log(
            user_id=user.id,
            action='register',
            resource_type='user',
            resource_id=str(user.id),
            details="Registered new account"
        )
        
        # Generate tokens
        tokens = generate_tokens(user)
        
        # Return tokens in response
        response = jsonify({
            "message": "Registration successful",
            "user": {
                "id": user.id,
                "email": user.email,
                "full_name": user.full_name
            },
            "access_token": tokens['access_token']
        })
        
        # Set refresh token in HTTP-only cookie
        response.set_cookie(
            'refresh_token',
            tokens['refresh_token'],
            httponly=True,
            secure=current_app.config['JWT_COOKIE_SECURE'],
            samesite=current_app.config['JWT_COOKIE_SAMESITE'],
            max_age=30 * 24 * 60 * 60  # 30 days
        )
        
        return response
    except Exception as e:
        logger.error(f"Registration error: {str(e)}")
        db.session.rollback()
        return jsonify({"error": "Registration failed"}), 500


@auth_bp.route('/logout', methods=['POST'])
@jwt_required()
def logout():
    """Logout user and revoke refresh token"""
    try:
        identity = get_jwt_identity()
        user_id = identity['id'] if isinstance(identity, dict) else identity
        
        # Get refresh token from cookie or header
        refresh_token = request.cookies.get("refresh_token") or request.headers.get("X-Refresh-Token")
        
        if refresh_token:
            # Revoke refresh token
            token_record = RefreshToken.query.filter_by(
                token=refresh_token,
                user_id=user_id,
                revoked=False
            ).first()
            
            if token_record:
                token_record.revoked = True
                db.session.commit()
        
        # Create audit log
        create_audit_log(
            user_id=user_id,
            action='logout',
            resource_type='user',
            resource_id=str(user_id),
            details="User logged out"
        )
        
        # Clear cookies
        response = jsonify({"message": "Logged out successfully"})
        response.delete_cookie('refresh_token')
        
        return response
    except Exception as e:
        logger.error(f"Logout error: {str(e)}")
        return jsonify({"error": "Logout failed"}), 500


@auth_bp.route('/refresh', methods=['POST'])
def refresh_token():
    """Refresh access token using refresh token"""
    from auth.jwt_auth import refresh_jwt_token
    return refresh_jwt_token()


@auth_bp.route('/me', methods=['GET'])
@jwt_required()
def get_current_user():
    """Get current user information"""
    try:
        identity = get_jwt_identity()
        user_id = identity['id'] if isinstance(identity, dict) else identity
        
        user = User.query.get(user_id)
        if not user:
            return jsonify({"error": "User not found"}), 404
        
        # Return user information
        return jsonify({
            "id": user.id,
            "email": user.email,
            "full_name": user.full_name,
            "provider": user.provider,
            "roles": [role.name for role in user.roles],
            "is_active": user.is_active,
            "created_at": user.created_at.isoformat() if user.created_at else None,
            "last_login_at": user.last_login_at.isoformat() if user.last_login_at else None
        })
    except Exception as e:
        logger.error(f"Error getting user info: {str(e)}")
        return jsonify({"error": "Failed to get user information"}), 500


@auth_bp.route('/oauth/<provider>', methods=['GET'])
def oauth_login(provider):
    """Initiate OAuth login flow"""
    if provider not in ['google', 'facebook']:
        return jsonify({"error": "Unsupported OAuth provider"}), 400
    
    return get_oauth_redirect_url(provider)


@auth_bp.route('/oauth/<provider>/callback', methods=['GET'])
def oauth_callback(provider):
    """Handle OAuth callback"""
    if provider not in ['google', 'facebook']:
        return jsonify({"error": "Unsupported OAuth provider"}), 400
    
    return oauth_auth_callback(provider)


@auth_bp.route('/saml', methods=['GET'])
def saml_login():
    """Initiate SAML login flow"""
    return get_saml_login_url()


@auth_bp.route('/saml/callback', methods=['POST'])
def saml_callback():
    """Handle SAML callback"""
    return saml_auth_callback()
