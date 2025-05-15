import logging
import json
from datetime import datetime, timedelta
from flask import current_app, request, redirect, session, jsonify, Response
from models import User, ExternalLogin
from app import db
from .utils import create_audit_log, get_request_ip, get_request_user_agent, get_default_user_role

logger = logging.getLogger(__name__)

def setup_saml(app):
    """Setup mock SAML authentication based on configuration"""
    logger.warning("Using mock SAML implementation")
    return None

def get_saml_login_url():
    """Generate SAML login URL to redirect to IdP (mock implementation)"""
    # For testing, instead of redirecting to an IdP, we'll simulate
    # a successful login with a test user
    try:
        # Store the return URL
        session['saml_login_next'] = request.args.get('next', '/')
        
        # Provide a simple login form that will post to saml_callback
        html = """
        <html>
        <head>
            <title>Mock SAML Login</title>
            <style>
                body { font-family: Arial, sans-serif; margin: 40px; }
                .form-container { max-width: 400px; margin: 0 auto; padding: 20px; border: 1px solid #ddd; border-radius: 5px; }
                .form-group { margin-bottom: 15px; }
                label { display: block; margin-bottom: 5px; }
                input[type="text"], input[type="email"] { width: 100%; padding: 8px; box-sizing: border-box; }
                button { padding: 10px 15px; background-color: #4CAF50; color: white; border: none; cursor: pointer; }
            </style>
        </head>
        <body>
            <div class="form-container">
                <h2>Mock SAML Login</h2>
                <p>This is a simulated SAML login for testing purposes.</p>
                <form method="post" action="/api/auth/saml/callback">
                    <div class="form-group">
                        <label for="email">Email:</label>
                        <input type="email" id="email" name="email" value="saml_user@example.com" required>
                    </div>
                    <div class="form-group">
                        <label for="fullName">Full Name:</label>
                        <input type="text" id="fullName" name="fullName" value="SAML Test User" required>
                    </div>
                    <button type="submit">Login with SAML</button>
                </form>
            </div>
        </body>
        </html>
        """
        return Response(html, content_type='text/html')
    except Exception as e:
        logger.error(f"Mock SAML login error: {str(e)}")
        return {"error": f"SAML error: {str(e)}"}, 500

def saml_callback():
    """Handle SAML authentication response from IdP (mock implementation)"""
    try:
        # Get user details from form post parameters instead of SAML response
        email = request.form.get('email', 'saml_user@example.com')
        full_name = request.form.get('fullName', 'SAML Test User')
        name_id = email  # Use email as the unique identifier
        
        if not email:
            return {"error": "Email not provided in SAML response"}, 400
        
        # Find or create user
        user = User.query.filter_by(email=email).first()
        
        if not user:
            # Create new user
            new_user = User()
            new_user.email = email
            new_user.full_name = full_name
            new_user.provider = 'saml'
            new_user.provider_user_id = name_id
            new_user.is_active = True
            
            # Add default user role
            role = get_default_user_role()
            new_user.roles.append(role)
            db.session.add(new_user)
            db.session.commit()
            
            # Get the newly created user
            user = User.query.filter_by(email=email).first()
            
            # Create external login record
            external_login = ExternalLogin()
            external_login.user_id = user.id
            external_login.provider = 'saml'
            external_login.provider_name = 'default'
            external_login.provider_key = name_id
            external_login.token = json.dumps({'mock': True})
            external_login.expires_at = datetime.utcnow() + timedelta(hours=8)
            
            db.session.add(external_login)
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
            details="Logged in via SAML (mock)"
        )
        
        # Generate JWT tokens
        from .jwt_auth import generate_tokens
        tokens = generate_tokens(user)
        
        # Return tokens in response
        response = jsonify({
            "message": "SAML authentication successful",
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
        
        # Redirect to the original destination if set
        next_url = session.pop('saml_login_next', '/')
        return redirect(next_url)
    except Exception as e:
        logger.error(f"SAML callback error: {str(e)}")
        db.session.rollback()
        return {"error": f"SAML authentication error: {str(e)}"}, 500