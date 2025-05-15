from flask import Blueprint

# Authentication routes
auth_bp = Blueprint('auth_bp', __name__)

# User management routes
user_bp = Blueprint('user_bp', __name__)

# Admin routes
admin_bp = Blueprint('admin_bp', __name__)

# Import routes to register them with blueprints
from .auth_routes import *
from .user_routes import *
from .admin_routes import *

__all__ = ['auth_bp', 'user_bp', 'admin_bp']
