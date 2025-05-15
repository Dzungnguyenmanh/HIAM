import os
import logging
from flask import Flask, redirect, url_for
from flask_sqlalchemy import SQLAlchemy
from sqlalchemy.orm import DeclarativeBase
from flask_jwt_extended import JWTManager
from flask_cors import CORS
from flask_talisman import Talisman
from werkzeug.middleware.proxy_fix import ProxyFix
from config import config


# Configure logging
logging.basicConfig(level=logging.DEBUG)
logger = logging.getLogger(__name__)


class Base(DeclarativeBase):
    pass


# Initialize extensions
db = SQLAlchemy(model_class=Base)
jwt = JWTManager()


def create_app(config_name="default"):
    """Application factory function"""
    app = Flask(__name__)
    
    # Load configuration
    app_config = config[config_name]
    app.config.from_object(app_config)
    
    # Set up secret key
    app.secret_key = os.environ.get("SESSION_SECRET")
    
    # Setup proxy for HTTPS
    app.wsgi_app = ProxyFix(app.wsgi_app, x_proto=1, x_host=1)
    
    # Initialize extensions
    db.init_app(app)
    jwt.init_app(app)
    
    # Setup CORS if enabled
    if app.config.get("CORS_ENABLED"):
        cors_origins = app.config.get("ALLOWED_ORIGINS", ["*"])
        CORS(app, resources={r"/api/*": {"origins": cors_origins}})
    
    # Setup content security policy with Talisman
    csp = {
        'default-src': ['\'self\'', 'cdn.replit.com'],
        'script-src': ['\'self\'', '\'unsafe-inline\'', 'cdn.replit.com'],
        'style-src': ['\'self\'', '\'unsafe-inline\'', 'cdn.replit.com'],
        'img-src': ['\'self\'', 'data:', 'cdn.replit.com'],
        'font-src': ['\'self\'', 'data:', 'cdn.replit.com'],
    }
    
    Talisman(app, 
             content_security_policy=csp, 
             content_security_policy_nonce_in=['script-src'],
             force_https=app.config.get("SSL_REDIRECT", False))
    
    # Add template context processor
    @app.context_processor
    def inject_now():
        from datetime import datetime
        return {'now': datetime.utcnow()}
    
    # Register blueprints
    from api import auth_bp, user_bp, admin_bp
    app.register_blueprint(auth_bp, url_prefix='/api/auth')
    app.register_blueprint(user_bp, url_prefix='/api/users')
    app.register_blueprint(admin_bp, url_prefix='/api/admin')
    
    # Error handlers
    @app.errorhandler(404)
    def page_not_found(e):
        return {"error": "Resource not found"}, 404
    
    @app.errorhandler(500)
    def internal_server_error(e):
        logger.error(f"Server error: {str(e)}")
        return {"error": "Internal server error"}, 500
    
    @app.route('/')
    def index():
        return redirect(url_for('auth_bp.login_page'))
    
    # Create database tables
    with app.app_context():
        # Import models to register with SQLAlchemy
        import models  # noqa: F401
        
        db.create_all()
        
        # Create default admin user if it doesn't exist
        from models import User, Role
        from werkzeug.security import generate_password_hash
        
        admin_role = Role.query.filter_by(name='admin').first()
        if not admin_role:
            admin_role = Role(name='admin', description='Administrator')
            db.session.add(admin_role)
        
        user_role = Role.query.filter_by(name='user').first()
        if not user_role:
            user_role = Role(name='user', description='Regular user')
            db.session.add(user_role)
            
        db.session.commit()
        
        admin = User.query.filter_by(email='admin@example.com').first()
        if not admin:
            admin = User(
                email='admin@example.com',
                full_name='Admin User',
                password_hash=generate_password_hash('admin'),
                provider='local',
                is_active=True
            )
            admin.roles.append(admin_role)
            db.session.add(admin)
            db.session.commit()
            logger.info("Created default admin user")
    
    return app


app = create_app(os.environ.get('FLASK_ENV', 'default'))
