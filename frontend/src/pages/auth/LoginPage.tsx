import React, { useState } from 'react';
import { useNavigate } from 'react-router-dom';
import * as Icon from 'react-feather';
import { useAuth } from '../../contexts/AuthContext';
import './LoginPage.css';

const LoginPage: React.FC = () => {
  const navigate = useNavigate();
  const { login } = useAuth();
  const [activeTab, setActiveTab] = useState<'login' | 'register'>('login');
  const [passwordVisible, setPasswordVisible] = useState(false);
  const [confirmPasswordVisible, setConfirmPasswordVisible] = useState(false);
  const [passwordStrength, setPasswordStrength] = useState(0);
  
  // Form state
  const [loginForm, setLoginForm] = useState({
    email: '',
    password: '',
    rememberMe: false
  });
  
  const [registerForm, setRegisterForm] = useState({
    firstName: '',
    lastName: '',
    email: '',
    password: '',
    confirmPassword: '',
    agreeTerms: false
  });
  
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [showMfa, setShowMfa] = useState(false);
  const [mfaCode, setMfaCode] = useState('');
  const [mfaToken, setMfaToken] = useState('');
  
  // Handle login input changes
  const handleLoginChange = (e: React.ChangeEvent<HTMLInputElement>) => {
    const { id, value, type, checked } = e.target;
    const fieldName = id === 'loginEmail' ? 'email' : id === 'loginPassword' ? 'password' : 'rememberMe';
    setLoginForm({
      ...loginForm,
      [fieldName]: type === 'checkbox' ? checked : value
    });
  };
  
  // Handle login submission
  const handleLogin = async (e: React.FormEvent) => {
    e.preventDefault();
    setError(null);
    setLoading(true);
    
    try {
      // Gọi hàm login từ context
      await login(loginForm.email, loginForm.password);
      navigate('/dashboard');
    } catch (err: any) {
      if (err.response?.status === 401) {
        setError('Email hoặc mật khẩu không đúng.');
      } else if (err.response?.status === 403 && err.response?.data?.mfa_required) {
        // MFA is required
        setShowMfa(true);
        setMfaToken(err.response.data.mfa_token);
      } else {
        setError('Đã xảy ra lỗi khi đăng nhập. Vui lòng thử lại sau.');
      }
    } finally {
      setLoading(false);
    }
  };
  
  // Handle MFA verification
  const handleMfaVerify = async (e: React.FormEvent) => {
    e.preventDefault();
    setError(null);
    setLoading(true);
    
    try {
      // Call MFA verification API here
      // In a real implementation, you would call authService.verifyMfa
      // For example: await authService.verifyMfa({ code: mfaCode, mfaToken });
      navigate('/dashboard');
    } catch (err) {
      setError('Mã xác thực không hợp lệ. Vui lòng thử lại.');
    } finally {
      setLoading(false);
    }
  };
  
  // Handle register input changes
  const handleRegisterChange = (e: React.ChangeEvent<HTMLInputElement>) => {
    const { id, value, type, checked } = e.target;
    const fieldName = id.replace('register', '');
    
    // Convert the first letter to lowercase
    const camelCaseFieldName = fieldName.charAt(0).toLowerCase() + fieldName.slice(1);
    
    setRegisterForm({
      ...registerForm,
      [camelCaseFieldName]: type === 'checkbox' ? checked : value
    });
    
    if (id === 'registerPassword') {
      checkPasswordStrength(value);
    }
  };
  
  // Handle register submission
  const handleRegister = async (e: React.FormEvent) => {
    e.preventDefault();
    setError(null);
    
    // Check if passwords match
    if (registerForm.password !== registerForm.confirmPassword) {
      setError('Mật khẩu xác nhận không khớp.');
      return;
    }
    
    setLoading(true);
    
    try {
      // Call register API here
      // In a real implementation, you would call userService.createUser
      // For example: await userService.createUser({...});
      setActiveTab('login');
      // Show success message
    } catch (err: any) {
      if (err.response?.status === 409) {
        setError('Email này đã được sử dụng.');
      } else {
        setError('Đã xảy ra lỗi khi đăng ký. Vui lòng thử lại sau.');
      }
    } finally {
      setLoading(false);
    }
  };
  
  const checkPasswordStrength = (password: string) => {
    let strength = 0;
    
    if (password.length >= 8) strength += 25;
    if (password.match(/[A-Z]/)) strength += 25;
    if (password.match(/[0-9]/)) strength += 25;
    if (password.match(/[^A-Za-z0-9]/)) strength += 25;
    
    setPasswordStrength(strength);
  };
  
  return (
    <div className="auth-background">
      <div className="auth-card card">
        <div className="card-header">
          <div className="login-logo">
            <Icon.Shield size={80} color="#0d6efd" />
          </div>
          <div className="login-brand">
            <h1>IAM System</h1>
            <p>Đăng nhập để quản lý tài khoản của bạn</p>
          </div>
        </div>
        <div className="card-body">
          {/* Authentication Tabs */}
          <ul className="nav nav-tabs nav-fill mb-4" role="tablist">
            <li className="nav-item" role="presentation">
              <button 
                className={`nav-link ${activeTab === 'login' ? 'active' : ''}`} 
                onClick={() => setActiveTab('login')}
                type="button"
              >
                Đăng Nhập
              </button>
            </li>
            <li className="nav-item" role="presentation">
              <button 
                className={`nav-link ${activeTab === 'register' ? 'active' : ''}`} 
                onClick={() => setActiveTab('register')}
                type="button"
              >
                Đăng Ký
              </button>
            </li>
          </ul>
          
          {/* Login Tab */}
          {activeTab === 'login' && (
            <form onSubmit={handleLogin}>
              {error && (
                <div className="alert alert-danger mb-3">
                  <Icon.AlertCircle size={16} className="me-2" />
                  {error}
                </div>
              )}
              
              <div className="form-floating mb-3">
                <input 
                  type="email" 
                  className="form-control" 
                  id="loginEmail" 
                  placeholder="name@example.com" 
                  required 
                  value={loginForm.email}
                  onChange={handleLoginChange}
                  disabled={loading || showMfa}
                />
                <label htmlFor="loginEmail">Email</label>
              </div>
              
              <div className="form-floating position-relative mb-3">
                <input 
                  type={passwordVisible ? "text" : "password"} 
                  className="form-control" 
                  id="loginPassword" 
                  placeholder="Password" 
                  required 
                  value={loginForm.password}
                  onChange={handleLoginChange}
                  disabled={loading || showMfa}
                />
                <label htmlFor="loginPassword">Mật khẩu</label>
                <span 
                  className="password-toggle" 
                  onClick={() => setPasswordVisible(!passwordVisible)}
                >
                  {passwordVisible ? <Icon.EyeOff size={18} /> : <Icon.Eye size={18} />}
                </span>
              </div>
              
              {showMfa && (
                <div className="form-floating mb-3">
                  <input 
                    type="text" 
                    className="form-control" 
                    id="mfaCode" 
                    placeholder="000000" 
                    required 
                    value={mfaCode}
                    onChange={(e) => setMfaCode(e.target.value)}
                    disabled={loading}
                    maxLength={6}
                    autoComplete="one-time-code"
                  />
                  <label htmlFor="mfaCode">Mã xác thực (6 ký tự)</label>
                </div>
              )}
              
              <div className="d-flex justify-content-between align-items-center mb-4">
                <div className="form-check">
                  <input 
                    className="form-check-input" 
                    type="checkbox" 
                    id="rememberMe" 
                    checked={loginForm.rememberMe}
                    onChange={handleLoginChange}
                    disabled={loading || showMfa}
                  />
                  <label className="form-check-label" htmlFor="rememberMe">
                    Ghi nhớ đăng nhập
                  </label>
                </div>
                <a href="#" className="link-primary text-decoration-none">Quên mật khẩu?</a>
              </div>
              
              {showMfa ? (
                <button 
                  type="button" 
                  className="btn btn-primary w-100 py-2"
                  onClick={handleMfaVerify}
                  disabled={loading || mfaCode.length < 6}
                >
                  {loading && <span className="spinner-border spinner-border-sm me-2" role="status" aria-hidden="true"></span>}
                  Xác nhận
                </button>
              ) : (
                <button 
                  type="submit" 
                  className="btn btn-primary w-100 py-2"
                  disabled={loading}
                >
                  {loading && <span className="spinner-border spinner-border-sm me-2" role="status" aria-hidden="true"></span>}
                  Đăng Nhập
                </button>
              )}
              
              <div className="auth-divider mt-4">hoặc</div>
              
              <div className="social-buttons">
                <a href="#" className="social-button google">
                  <span className="icon">
                    <Icon.Mail size={18} />
                  </span>
                  Tiếp tục với Google
                </a>
                
                <a href="#" className="social-button github">
                  <span className="icon">
                    <Icon.GitHub size={18} />
                  </span>
                  Tiếp tục với GitHub
                </a>
                
                <a href="#" className="social-button saml">
                  <span className="icon">
                    <Icon.Lock size={18} />
                  </span>
                  Đăng nhập doanh nghiệp (SAML SSO)
                </a>
              </div>
            </form>
          )}
          
          {/* Register Tab */}
          {activeTab === 'register' && (
            <form onSubmit={handleRegister}>
              <div className="row mb-3">
                <div className="col-md-6 mb-3 mb-md-0">
                  <div className="form-floating">
                    <input type="text" className="form-control" id="registerFirstName" placeholder="First Name" required />
                    <label htmlFor="registerFirstName">Họ</label>
                  </div>
                </div>
                <div className="col-md-6">
                  <div className="form-floating">
                    <input type="text" className="form-control" id="registerLastName" placeholder="Last Name" required />
                    <label htmlFor="registerLastName">Tên</label>
                  </div>
                </div>
              </div>
              
              <div className="form-floating mb-3">
                <input type="email" className="form-control" id="registerEmail" placeholder="name@example.com" required />
                <label htmlFor="registerEmail">Email</label>
              </div>
              
              <div className="form-floating position-relative mb-3">
                <input 
                  type={passwordVisible ? "text" : "password"} 
                  className="form-control" 
                  id="registerPassword" 
                  placeholder="Password" 
                  required 
                  minLength={8}
                  onChange={(e) => checkPasswordStrength(e.target.value)}
                />
                <label htmlFor="registerPassword">Mật khẩu</label>
                <span 
                  className="password-toggle"
                  onClick={() => setPasswordVisible(!passwordVisible)}
                >
                  {passwordVisible ? <Icon.EyeOff size={18} /> : <Icon.Eye size={18} />}
                </span>
                
                <div className="password-strength mt-2">
                  <div className="progress" style={{ height: '6px' }}>
                    <div 
                      className={`progress-bar ${
                        passwordStrength <= 25 ? 'bg-danger' :
                        passwordStrength <= 50 ? 'bg-warning' :
                        passwordStrength <= 75 ? 'bg-info' : 'bg-success'
                      }`}
                      style={{ width: `${passwordStrength}%` }}
                    />
                  </div>
                  <small className="form-text mt-1">
                    {
                      passwordStrength === 0 ? 'Mật khẩu phải có ít nhất 8 ký tự' :
                      passwordStrength <= 25 ? 'Mật khẩu yếu' :
                      passwordStrength <= 50 ? 'Mật khẩu trung bình' :
                      passwordStrength <= 75 ? 'Mật khẩu khá mạnh' : 'Mật khẩu mạnh'
                    }
                  </small>
                </div>
              </div>
              
              <div className="form-floating position-relative mb-4">
                <input 
                  type={confirmPasswordVisible ? "text" : "password"} 
                  className="form-control" 
                  id="registerConfirmPassword" 
                  placeholder="Confirm Password" 
                  required 
                />
                <label htmlFor="registerConfirmPassword">Xác nhận mật khẩu</label>
                <span 
                  className="password-toggle"
                  onClick={() => setConfirmPasswordVisible(!confirmPasswordVisible)}
                >
                  {confirmPasswordVisible ? <Icon.EyeOff size={18} /> : <Icon.Eye size={18} />}
                </span>
              </div>
              
              <div className="form-check mb-4">
                <input className="form-check-input" type="checkbox" id="agreeTerms" required />
                <label className="form-check-label" htmlFor="agreeTerms">
                  Tôi đồng ý với <a href="#" className="link-primary">Điều khoản dịch vụ</a> và <a href="#" className="link-primary">Chính sách riêng tư</a>
                </label>
              </div>
              
              <button type="submit" className="btn btn-primary w-100 py-2">Đăng Ký</button>
            </form>
          )}
        </div>
        <div className="card-footer text-center">
          <p className="mb-0 text-muted">
            &copy; {new Date().getFullYear()} IAM System. 
            Bảo mật bởi <a href="#" className="link-primary">Công nghệ mã hóa hiện đại</a>
          </p>
        </div>
      </div>
    </div>
  );
};

export default LoginPage;