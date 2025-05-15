from .jwt_auth import generate_tokens, validate_jwt, refresh_jwt_token
from .oauth_auth import setup_oauth, oauth_callback, get_oauth_redirect_url
from .saml_auth import setup_saml, saml_callback, get_saml_login_url
from .utils import (
    create_audit_log, 
    get_request_ip, 
    get_request_user_agent, 
    hash_password, 
    verify_password,
    get_current_user,
    get_default_user_role,
    get_admin_role,
    requires_role
)

__all__ = [
    'generate_tokens',
    'validate_jwt',
    'refresh_jwt_token',
    'setup_oauth',
    'oauth_callback',
    'get_oauth_redirect_url',
    'setup_saml',
    'saml_callback',
    'get_saml_login_url',
    'create_audit_log',
    'get_request_ip',
    'get_request_user_agent',
    'hash_password',
    'verify_password',
    'get_current_user',
    'get_default_user_role',
    'get_admin_role',
    'requires_role'
]
