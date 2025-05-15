import logging
import json
from datetime import datetime, timedelta
from flask import current_app, url_for, session, request, jsonify, redirect, Response
from models import User, ExternalLogin
from app import db
from .utils import create_audit_log, get_request_ip, get_request_user_agent, get_default_user_role

logger = logging.getLogger(__name__)

def setup_oauth(app):
    """Setup mock OAuth provider configurations"""
    logger.warning("Using mock OAuth implementation")
    return None

def get_oauth_redirect_url(provider):
    """Generate mock OAuth authorization URL for the specified provider"""
    try:
        # Store provider in session for callback
        session['oauth_provider'] = provider
        session['oauth_redirect_uri'] = url_for('auth_bp.oauth_callback', provider=provider, _external=True)
        
        # Return a simple HTML page with a form that simulates the OAuth consent screen
        html = f"""
        <html>
        <head>
            <title>Mock {provider.capitalize()} OAuth</title>
            <style>
                body {{ font-family: Arial, sans-serif; margin: 40px; }}
                .form-container {{ max-width: 400px; margin: 0 auto; padding: 20px; border: 1px solid #ddd; border-radius: 5px; }}
                .form-group {{ margin-bottom: 15px; }}
                label {{ display: block; margin-bottom: 5px; }}
                input[type="text"], input[type="email"] {{ width: 100%; padding: 8px; box-sizing: border-box; }}
                button {{ padding: 10px 15px; background-color: #4CAF50; color: white; border: none; cursor: pointer; }}
                .provider-header {{ 
                    padding: 10px; 
                    margin-bottom: 20px; 
                    color: white;
                    text-align: center;
                    border-radius: 4px;
                }}
                .google {{ background-color: #4285F4; }}
                .facebook {{ background-color: #1877F2; }}
            </style>
        </head>
        <body>
            <div class="form-container">
                <div class="provider-header {provider}">
                    <h2>Mock {provider.capitalize()} OAuth</h2>
                </div>
                <p>This is a simulated OAuth consent screen for testing purposes.</p>
                <form method="post" action="/api/auth/oauth/{provider}/callback">
                    <div class="form-group">
                        <label for="email">Email:</label>
                        <input type="email" id="email" name="email" value="{provider}_user@example.com" required>
                    </div>
                    <div class="form-group">
                        <label for="fullName">Full Name:</label>
                        <input type="text" id="fullName" name="fullName" value="{provider.capitalize()} Test User" required>
                    </div>
                    <div class="form-group">
                        <label for="userId">User ID:</label>
                        <input type="text" id="userId" name="userId" value="mock_{provider}_123456" readonly>
                    </div>
                    <button type="submit">Authorize Access</button>
                </form>
            </div>
        </body>
        </html>
        """
        return Response(html, content_type='text/html')
    except Exception as e:
        logger.error(f"OAuth redirect error for {provider}: {str(e)}")
        return {"error": f"OAuth error: {str(e)}"}, 500

def oauth_callback(provider):
    """Handle OAuth callback from providers (mock implementation)"""
    try:
        # Get user details from form post parameters
        email = request.form.get('email', f'{provider}_user@example.com')
        full_name = request.form.get('fullName', f'{provider.capitalize()} Test User')
        provider_user_id = request.form.get('userId', f'mock_{provider}_123456')
        
        if not email or not provider_user_id:
            return {"error": "Could not get required user information from provider"}, 400
        
        # Check if we already have this external login
        external_login = ExternalLogin.query.filter_by(
            provider='oauth',
            provider_name=provider,
            provider_key=provider_user_id
        ).first()
        
        # Create a mock token
        mock_token = {
            'access_token': f'mock_{provider}_token_{datetime.utcnow().timestamp()}',
            'token_type': 'bearer',
            'expires_in': 3600,
            'scope': 'email profile',
            'provider': provider,
            'mock': True
        }
        
        if external_login:
            # Existing user, update token
            user = external_login.user
            # Update token in database
            external_login.token = json.dumps(mock_token)
            external_login.expires_at = datetime.utcnow() + timedelta(seconds=3600)
            db.session.commit()
        else:
            # Check if user with this email exists
            user = User.query.filter_by(email=email).first()
            
            if not user:
                # Create new user
                new_user = User()
                new_user.email = email
                new_user.full_name = full_name
                new_user.provider = 'oauth'
                new_user.provider_user_id = provider_user_id
                new_user.is_active = True
                
                # Add default user role
                role = get_default_user_role()
                new_user.roles.append(role)
                db.session.add(new_user)
                db.session.commit()
                
                # Get the newly created user
                user = User.query.filter_by(email=email).first()
            
            # Create new external login
            new_external_login = ExternalLogin()
            new_external_login.user_id = user.id
            new_external_login.provider = 'oauth'
            new_external_login.provider_name = provider
            new_external_login.provider_key = provider_user_id
            new_external_login.token = json.dumps(mock_token)
            new_external_login.expires_at = datetime.utcnow() + timedelta(seconds=3600)
            
            db.session.add(new_external_login)
            db.session.commit()
        
        # Update last login timestamp
        user.last_login_at = datetime.utcnow()
        db.session.commit()
        
        # Create audit log
        create_audit_log(
            user_id=user.id,
            action='login',
            resource_type='user',
            resource_id=str(user.id),
            ip_address=get_request_ip(),
            user_agent=get_request_user_agent(),
            details=f"Logged in via {provider} OAuth (mock)"
        )
        
        # Generate JWT tokens
        from .jwt_auth import generate_tokens
        tokens = generate_tokens(user)
        
        # Return tokens in response
        response = jsonify({
            "message": "OAuth authentication successful",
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
        logger.error(f"OAuth callback error for {provider}: {str(e)}")
        db.session.rollback()
        return {"error": f"OAuth authentication error: {str(e)}"}, 500