from marshmallow import Schema, fields, validate, validates, ValidationError


class UserSchema(Schema):
    """Schema for User model serialization/deserialization"""
    id = fields.Integer(dump_only=True)
    email = fields.Email(required=True)
    full_name = fields.String(required=True, validate=validate.Length(min=3, max=100))
    provider = fields.String(dump_only=True)
    is_active = fields.Boolean(dump_only=True)
    roles = fields.List(fields.Nested(lambda: RoleSchema(only=("name",))), dump_only=True)
    created_at = fields.DateTime(dump_only=True)
    updated_at = fields.DateTime(dump_only=True)
    last_login_at = fields.DateTime(dump_only=True)


class UserCreateSchema(UserSchema):
    """Schema for creating a new user"""
    password = fields.String(required=True, load_only=True, validate=validate.Length(min=8))
    confirm_password = fields.String(required=True, load_only=True)
    
    @validates('confirm_password')
    def validate_confirm_password(self, value):
        if 'password' in self.data and value != self.data['password']:
            raise ValidationError('Passwords must match')


class UserUpdateSchema(Schema):
    """Schema for updating an existing user"""
    full_name = fields.String(validate=validate.Length(min=3, max=100))
    email = fields.Email()
    is_active = fields.Boolean()
    
    
class UserLoginSchema(Schema):
    """Schema for user login"""
    email = fields.Email(required=True)
    password = fields.String(required=True, load_only=True)


class RoleSchema(Schema):
    """Schema for Role model serialization/deserialization"""
    id = fields.Integer(dump_only=True)
    name = fields.String(required=True)
    description = fields.String()


class ExternalLoginSchema(Schema):
    """Schema for ExternalLogin model serialization/deserialization"""
    id = fields.Integer(dump_only=True)
    provider = fields.String(required=True)
    provider_name = fields.String(required=True)
    provider_key = fields.String(dump_only=True)
    created_at = fields.DateTime(dump_only=True)
    expires_at = fields.DateTime(dump_only=True)


class AuditLogSchema(Schema):
    """Schema for AuditLog model serialization/deserialization"""
    id = fields.Integer(dump_only=True)
    user_id = fields.Integer(dump_only=True)
    action = fields.String(dump_only=True)
    resource_type = fields.String(dump_only=True)
    resource_id = fields.String(dump_only=True)
    ip_address = fields.String(dump_only=True)
    timestamp = fields.DateTime(dump_only=True)
    details = fields.String(dump_only=True)
