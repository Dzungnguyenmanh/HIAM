import React, { useState } from 'react';
import { useNavigate } from 'react-router-dom';
import * as Icon from 'react-feather';
import './LoginPage.css';

const LoginPage: React.FC = () => {
  const navigate = useNavigate();
  const [activeTab, setActiveTab] = useState<'login' | 'register'>('login');
  const [passwordVisible, setPasswordVisible] = useState(false);
  const [confirmPasswordVisible, setConfirmPasswordVisible] = useState(false);
  const [passwordStrength, setPasswordStrength] = useState(0);
  
  const handleLogin = (e: React.FormEvent) => {
    e.preventDefault();
    // Handle login logic here
    navigate('/dashboard');
  };
  
  const handleRegister = (e: React.FormEvent) => {
    e.preventDefault();
    // Handle register logic here
    setActiveTab('login');
    // Show success message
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
              <div className="form-floating mb-3">
                <input type="email" className="form-control" id="loginEmail" placeholder="name@example.com" required />
                <label htmlFor="loginEmail">Email</label>
              </div>
              
              <div className="form-floating position-relative mb-3">
                <input 
                  type={passwordVisible ? "text" : "password"} 
                  className="form-control" 
                  id="loginPassword" 
                  placeholder="Password" 
                  required 
                />
                <label htmlFor="loginPassword">Mật khẩu</label>
                <span 
                  className="password-toggle" 
                  onClick={() => setPasswordVisible(!passwordVisible)}
                >
                  {passwordVisible ? <Icon.EyeOff size={18} /> : <Icon.Eye size={18} />}
                </span>
              </div>
              
              <div className="d-flex justify-content-between align-items-center mb-4">
                <div className="form-check">
                  <input className="form-check-input" type="checkbox" id="rememberMe" />
                  <label className="form-check-label" htmlFor="rememberMe">
                    Ghi nhớ đăng nhập
                  </label>
                </div>
                <a href="#" className="link-primary text-decoration-none">Quên mật khẩu?</a>
              </div>
              
              <button type="submit" className="btn btn-primary w-100 py-2">Đăng Nhập</button>
              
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